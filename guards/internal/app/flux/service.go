// Package flux 小时能耗上报（原 fluxAgent）。
// 从 InfluxDB 取 {channel}_hour 小时数据（degree 或 ep×CT），
// 计算小时用量差值，HTTP 提交平台 submit 接口。
package flux

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/viper"
)

// 任务模式
const (
	FLUSH_ALL_HOURS = "flush" // 完全重算指定日期全部小时
	FIX_HOURS       = "fix"   // 补算缺少的小时
	REALTIME_CALC   = "realtime"
)

// Config 配置（对应旧 config.toml）。
type Config struct {
	LogLevel     string
	TaskNum      int    // 任务协程数量
	TaskInterval int    // 任务派发间隔（毫秒）
	Projects     []int  // 项目 id 列表
	URL          URLConfig `mapstructure:"url"`
	Flux         FluxConfig `mapstructure:"flux"`
}

// URLConfig 对应 [url] 段。
type URLConfig struct {
	List    string `mapstructure:"list"`
	Submmit string `mapstructure:"submmit"`
	Interval int64 `mapstructure:"interval"`
}

// FluxConfig 对应 [flux] 段。
type FluxConfig struct {
	Host     string `mapstructure:"host"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Dbname   string `mapstructure:"dbname"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{
		TaskNum:      v.GetInt("taskNum"),
		TaskInterval: v.GetInt("taskInterval"),
		Projects:     v.GetIntSlice("projects"),
		LogLevel:     v.GetString("logLevel"),
	}
	if cfg.TaskNum <= 0 {
		cfg.TaskNum = 16
	}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.URL.Interval == 0 {
		cfg.URL.Interval = 3600
	}
	return cfg, nil
}

// ResponseData channel 列表项。
type ResponseData struct {
	Channel          string   `json:"channel"`
	Ct               string   `json:"ct"`
	HoursWithoutData []string `json:"hours_without_data"`
}

// ResponseDefine 平台统一响应。
type ResponseDefine struct {
	Head    int            `json:"head"`
	Message string         `json:"message"`
	Data    []ResponseData `json:"data"`
}

// RetData 提交给平台的能耗数据。
type RetData struct {
	Channel    string  `json:"channel"`
	StartTime  int64   `json:"start_time"`
	StartValue float64 `json:"start_value"`
	EndTime    int64   `json:"end_time"`
	EndValue   float64 `json:"end_value"`
	Value      float64 `json:"value"`
}

// Service flux 服务。
type Service struct {
	cfg       *Config
	chTask    []chan task
	taskID    int
	taskCount int
	channelCount int
	channels  sync.Map
	wg        sync.WaitGroup
	rangeDate time.Time // 指定日期（零值表示实时模式）
	mode      string
	inputCh   string
}

// task 任务单元。
type task struct {
	id       uint32
	callback chan int
	channel  string
	ct       float64
	tsp      time.Time
}

// New 创建服务。
func New(cfg *Config) *Service {
	return &Service{
		cfg:     cfg,
		chTask:  make([]chan task, cfg.TaskNum),
		mode:    FLUSH_ALL_HOURS,
		rangeDate: time.Unix(0, 0),
	}
}

// SetArgs 设置命令行参数（日期 / 模式 / 指定 channel）。
func (s *Service) SetArgs(args []string) {
	if len(args) > 0 {
		if t, err := time.Parse("2006-01-02", args[0]); err == nil {
			s.rangeDate = t
		}
	}
	if len(args) > 1 {
		if args[1] == "fix" {
			s.mode = args[1]
		} else {
			s.inputCh = args[1]
		}
	}
	if len(args) > 2 {
		s.inputCh = args[2]
	}
}

// Run 启动任务协程池并进入主循环，阻塞直到 ctx 取消。
func (s *Service) Run(ctx context.Context) error {
	// 任务协程就绪
	s.taskInit()
	s.wg.Wait() // 等待所有任务协程就绪

	ticker := time.NewTicker(time.Duration(s.cfg.URL.Interval) * time.Second)
	defer ticker.Stop()

	for {
		s.processAll(ctx)

		if s.rangeDate.Unix() == 0 {
			// 实时模式：等待下一轮
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		} else {
			// 指定日期：处理完即退出
			return nil
		}
	}
}

// taskInit 启动任务协程。
func (s *Service) taskInit() {
	for i := 0; i < s.cfg.TaskNum; i++ {
		s.wg.Add(1)
		s.chTask[i] = make(chan task)
		go s.working(s.chTask[i], i)
	}
}

// processAll 遍历所有项目，获取 channel 列表并派发任务。
func (s *Service) processAll(ctx context.Context) {
	s.channels = sync.Map{}
	s.channelCount = 0
	s.taskCount = 0

	for _, p := range s.cfg.Projects {
		_, channelData, err := list(s.cfg.URL.List, p, s.rangeDate.Format("2006-01-02"))
		if err != nil {
			logx.S.Errorf("List error: %v", err)
			continue
		}
		if len(channelData) == 0 {
			logx.S.Warnf("no channel data")
			continue
		}
		logx.S.Infof("total channel count: %d", len(channelData))
		for _, ch := range channelData {
			if len(s.inputCh) > 0 && ch.Channel != s.inputCh {
				continue
			}
			if s.rangeDate.Unix() != 0 && len(ch.HoursWithoutData) == 0 {
				continue
			}
			s.channels.Store(ch.Channel, ch)
			s.channelCount++
			s.taskCount += len(ch.HoursWithoutData)
		}
	}

	if s.channelCount == 0 {
		return
	}
	logx.S.Infof("channel to process: %d", s.channelCount)
	t1 := s.rangeDate

	s.channels.Range(func(key, value interface{}) bool {
		ch := value.(ResponseData)
		ct, err := ParseCtStringToFloat64(ch.Ct)
		if err != nil {
			logx.S.Warnf("channel %v ct error: %v", ch.Channel, err)
		}
		if t1.Unix() == 0 {
			// 无指定日期：实时模式
			if len(ch.HoursWithoutData) > 1 {
				// 补算缺少的小时数据
				logx.S.Infof("channel %v leak count: %d", ch.Channel, len(ch.HoursWithoutData))
				cnt, _ := updateChannelLast24HourByTime(s.cfg.Flux, ch.Channel, time.Now())
				if cnt > 0 {
					for _, v := range ch.HoursWithoutData {
						t, err := time.Parse("2006-01-02 15:04:05", v)
						if err != nil {
							logx.S.Errorf("channel %v, %v", ch.Channel, err)
							continue
						}
						if t.Add(-8*time.Hour).UnixNano() > time.Now().UnixNano() {
							continue // 超出当前时间不处理
						}
						logx.S.Infof("[%d/%d] %v: %v", s.taskID+1, s.taskCount, ch.Channel, v)
						s.wg.Add(1)
						s.process2(ch.Channel, ct, t, false)
						time.Sleep(time.Duration(s.cfg.TaskInterval) * time.Millisecond)
					}
				} else {
					s.taskID += len(ch.HoursWithoutData)
					logx.S.Warnf("[%d/%d] %v 无法补上遗漏的数据", s.taskID, s.taskCount, ch.Channel)
				}
			} else {
				s.wg.Add(1)
				s.process2(ch.Channel, ct, t1, true)
				time.Sleep(time.Duration(s.cfg.TaskInterval) * time.Millisecond)
			}
		} else {
			// 指定日期处理
			if s.mode == FLUSH_ALL_HOURS {
				// 完全重算模式：更新指定日期的全部小时数据
				t := t1
				for i := 1; i < 25; i++ {
					t = t.Add(time.Duration(3600+1) * time.Second)
					logx.S.Infof("channel %v: %v", ch.Channel, t)
					s.wg.Add(1)
					s.process2(ch.Channel, ct, t, false)
					time.Sleep(time.Duration(s.cfg.TaskInterval) * time.Millisecond)
				}
			} else if s.mode == FIX_HOURS {
				// 补数据模式
				logx.S.Infof("channel %v fix count: %d", ch.Channel, len(ch.HoursWithoutData))
				for _, v := range ch.HoursWithoutData {
					t, err := time.Parse("2006-01-02 15:04:05", v)
					if err != nil {
						logx.S.Errorf("channel %v, %v", ch.Channel, err)
						continue
					}
					if t.Add(-8*time.Hour).UnixNano() > time.Now().UnixNano() {
						continue
					}
					logx.S.Infof("[%d/%d] %v: %v", s.taskID+1, s.taskCount, ch.Channel, v)
					s.wg.Add(1)
					s.process2(ch.Channel, ct, t, false)
					time.Sleep(time.Duration(s.cfg.TaskInterval) * time.Millisecond)
				}
			}
		}
		return true
	})
}

// process2 派发任务并等待结果。
func (s *Service) process2(channel string, ct float64, tsp time.Time, delete bool) {
	s.taskID++
	id := s.taskID
	callback := make(chan int)
	t := task{id: uint32(id), channel: channel, ct: ct, tsp: tsp, callback: callback}
	chTasks := s.chTask[id%s.cfg.TaskNum]
	chTasks <- t

	msg := <-callback
	if msg < 0 {
		logx.S.Warnf("[ %d / %d ] channel %s, task %v, worker %v, failed", id, s.taskCount, channel, id%s.cfg.TaskNum, msg)
		switch msg {
		case -99999, -88999: // 查询失败（非查询结果为空）
			s.channels.Delete(channel)
			s.channelCount--
			logx.S.Infof("[ %d / %d ] channel %s removed", id, s.taskCount, channel)
		case -99404, -88404: // 不存在 channel
		}
	} else {
		if delete {
			s.channels.Delete(channel)
			s.channelCount--
		}
		logx.S.Infof("[%d / %d] channel %s, task %v, worker %v, finished", id, s.taskCount, channel, id%s.cfg.TaskNum, msg)
	}
	s.wg.Done()
}

// working 任务协程：查询小时数据 → 计算差值 → 提交。
func (s *Service) working(chTasks chan task, num int) {
	logx.S.Infof("task %v standby...", num)
	s.wg.Done()
	for t := range chTasks {
		num = int(t.id)
		_, ok := s.channels.Load(t.channel)
		if !ok {
			logx.S.Infof("[%d/%d] %v already removed from lists, quit", t.id, s.taskCount, t.channel)
			t.callback <- num * -1
			continue
		}

		var data *influxRow
		var err error
		if t.tsp.Unix() == 0 {
			// 实时计算模式
			logx.S.Infof("[%d/%d] %v, ct: %v, realtime: %v", t.id, s.taskCount, t.channel, t.ct, time.Now().Format("2006-01-02 15:00:00"))
			data, err = getChannel(s.cfg.Flux, t.channel)
			if err != nil {
				if err == ErrChannelIsNotExisted {
					num = -99404
				} else {
					logx.S.Errorf("[%d/%d] %v, %v", t.id, s.taskCount, t.channel, err)
					num = -99999
				}
				t.callback <- num
				continue
			}
		} else {
			// fix 模式
			logx.S.Infof("[%d/%d] %v, ct: %v, fix: %v", t.id, s.taskCount, t.channel, t.ct, t.tsp.Format("2006-01-02 15:00:00"))
			data, err = getChannelByTime(s.cfg.Flux, t.channel, t.tsp.Add(-7*time.Hour).Add(1*time.Second))
			if err != nil {
				if err == ErrChannelIsNotExisted {
					num = -88404
				} else {
					logx.S.Errorf("[%d/%d] %v, %v", t.id, s.taskCount, t.channel, err)
					num = -88999
				}
				t.callback <- num
				continue
			}
		}
		if err == nil && data != nil && len(data.Columns) > 1 {
			ret := s.calcRet(t, data)
			// 无论成败，均按成功返回
			go submit(s.cfg.URL.Submmit, ret, t.id, s.taskCount)
			t.callback <- num
			continue
		}
		num = num * -1
		t.callback <- num
	}
}

// calcRet 根据小时数据计算能耗差值。
// 时区处理与原实现保持一致（Add(-7h)/Add(-8h)/UTC 混用为历史行为，不修正）。
func (s *Service) calcRet(t task, data *influxRow) *RetData {
	ret := &RetData{}
	degreeIndex := 1
	isDegree := false
	for k, v := range data.Columns {
		if v == "degree" {
			degreeIndex = k
			isDegree = true
			break
		}
	}
	if len(data.Values) != 2 {
		return ret
	}
	// channel，开始时间，开始值；结束时间，结束值；差值
	ret.Channel = t.channel
	ret.StartTime = parseTimeUnix(data.Values[1][0])
	if t.tsp.Unix() == 0 {
		// 不指定时间：返回数据的开始时间必须是上一个小时
		if ret.StartTime != time.Now().Truncate(time.Hour).Add(-1*time.Hour).Unix() {
			logx.S.Debugf("[%d/%d] %v 实时数据缺失，上次上报时间为: %v", t.id, s.taskCount, t.channel, data.Values[1][0])
			return &RetData{}
		}
	} else {
		// fix 模式：返回数据的开始时间必须是指定时间的上一个小时
		if ret.StartTime != t.tsp.Add(-8*time.Hour).Unix() {
			logx.S.Errorf("[%d/%d] %v 历史数据缺失，上次上报时间为: %v", t.id, s.taskCount, t.channel, data.Values[1][0])
			return &RetData{}
		}
	}

	if isDegree {
		ret.StartValue = Float2Float(toFloat(data.Values[1][degreeIndex]))
	} else {
		ret.StartValue = Float2Float(toFloat(data.Values[1][degreeIndex]) * t.ct)
	}

	ret.EndTime = parseTimeUnix(data.Values[0][0])
	if isDegree {
		ret.EndValue = Float2Float(toFloat(data.Values[0][degreeIndex]))
	} else {
		ret.EndValue = Float2Float(toFloat(data.Values[0][degreeIndex]) * t.ct)
	}
	ret.Value = Float2Float(ret.EndValue - ret.StartValue)
	return ret
}

// submit 提交处理结果到后端服务保存。
func submit(url string, ret *RetData, id uint32, taskCount int) {
	_, rep, err := submitData(url, ret)
	if err != nil {
		logx.S.Errorf("[%d/%d] submmit error: %v", id, taskCount, err)
		return
	}
	if rep.Head != 201 {
		logx.S.Warnf("[%d/%d] submmit failed: %v", id, taskCount, rep.Message)
	}
}

// --- 工具函数 ---

// Float2Float 保留 6 位小数（字符串格式化实现，与原一致）。
func Float2Float(num float64) float64 {
	f, _ := strconv.ParseFloat(fmt.Sprintf("%.6f", num), 64)
	return f
}

// ParseCtStringToFloat64 解析互感比 "big/little"。
func ParseCtStringToFloat64(ct string) (float64, error) {
	ctStrArr := strings.Split(ct, "/")
	if len(ctStrArr) != 2 {
		return 1, fmt.Errorf("错误的互感比表达式")
	}
	big, err := strconv.ParseFloat(ctStrArr[0], 64)
	if err != nil {
		return 1, fmt.Errorf("非数值")
	}
	if big == 0 {
		return 1, fmt.Errorf("数值不能等于0")
	}
	little, err := strconv.ParseFloat(ctStrArr[1], 64)
	if err != nil {
		return 1, fmt.Errorf("非数值")
	}
	if little == 0 {
		return 1, fmt.Errorf("数值不能等于0")
	}
	return Float2Float(big / little), nil
}

// list 获取项目 channel 列表。
func list(url string, project int, date string) (bool, []ResponseData, error) {
	urlWithQuery := ""
	if date == "1970-01-01" {
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d", url, project)
	} else {
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d&date=%s", url, project, date)
	}
	logx.S.Infof("%v", urlWithQuery)

	client := &http.Client{Timeout: 3 * time.Second}
	var res *ResponseDefine
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		resp, err := client.Get(urlWithQuery)
		if err != nil {
			lastErr = err
			time.Sleep(time.Second)
			continue
		}
		body := readAll(resp)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			lastErr = fmt.Errorf("%s", body)
			break
		}
		if err := jsonUnmarshal([]byte(body), &res); err != nil {
			lastErr = err
			break
		}
		if res.Head != 200 {
			lastErr = fmt.Errorf("%d: %s", res.Head, res.Message)
			break
		}
		return true, res.Data, nil
	}
	return false, nil, lastErr
}

// submitData 提交能耗数据（重试 2 次）。
func submitData(url string, data *RetData) (bool, *ResponseDefine, error) {
	retryCount := 2
	var err error
	for {
		if retryCount == 0 {
			break
		}
		body, _ := jsonMarshal(data)
		resp, e := http.Post(url, "application/json", strings.NewReader(string(body)))
		if e != nil {
			logx.S.Errorf("%v", e)
			err = e
			retryCount--
			time.Sleep(1 * time.Second)
			continue
		}
		ret := readAll(resp)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			logx.S.Errorf("%v", ret)
			err = fmt.Errorf("%s", ret)
			break
		}
		var res *ResponseDefine
		if e := jsonUnmarshal([]byte(ret), &res); e != nil {
			err = e
			break
		}
		if res.Head != 201 {
			err = fmt.Errorf("%d: %s", res.Head, res.Message)
			break
		}
		return true, res, nil
	}
	return false, nil, err
}
