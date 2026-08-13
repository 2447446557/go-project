// Package clearflux InfluxDB 脏数据清洗（原 clearFluxAgent）。
// 清理 Influx 中的错误数据：空洞检测（相邻 >1h）、合法性校验（ep/degree 非 0 递增）、
// 删除空洞区间后按小时整点 +1s 线性插值补点。
package clearflux

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/influxx"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/spf13/viper"
	influx "github.com/influxdata/influxdb1-client/v2"
)

// Config 配置（对应旧 config.toml 的 url / projects / flux 段）。
type Config struct {
	URL      URLConfig   `mapstructure:"url"`
	Projects []int       `mapstructure:"projects"`
	Flux     FluxConfig  `mapstructure:"flux"`
}

// URLConfig 对应 [url] 段。
type URLConfig struct {
	List string `mapstructure:"list"`
}

// FluxConfig 对应 [flux] 段。
type FluxConfig struct {
	Host     string `mapstructure:"host"`
	Dbname   string `mapstructure:"dbname"`
	Interval int    `mapstructure:"interval"`
}

// LoadConfig 从 viper 加载配置。
func LoadConfig(v *viper.Viper) (*Config, error) {
	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, err
	}
	if cfg.Flux.Interval == 0 {
		cfg.Flux.Interval = 500
	}
	return cfg, nil
}

// Service clearflux 服务。
type Service struct {
	cfg         *Config
	flux        *influxx.Client
	timeNow     time.Time // 清洗基准日
	inputChannel string
}

// New 创建服务。
func New(cfg *Config) *Service {
	return &Service{cfg: cfg, timeNow: time.Now()}
}

// SetArgs 设置命令行参数（日期 / 指定 channel）。
func (s *Service) SetArgs(args []string) {
	if len(args) > 0 {
		if t, err := time.Parse("2006-01-02", args[0]); err == nil {
			s.timeNow = t
		}
	}
	if len(args) > 1 && len(args[1]) > 0 {
		s.inputChannel = args[1]
	}
}

// Run 执行清洗：遍历项目 → channel → 三轮回溯修复（SETUP 1/2/3）。
func (s *Service) Run(ctx context.Context) error {
	s.flux = influxx.New(ctx, influxx.Config{
		Enable: true,
		Addr:   s.cfg.Flux.Host,
		Database: s.cfg.Flux.Dbname,
		Timeout: 30 * time.Second,
	})
	defer s.flux.Close()

	for _, p := range s.cfg.Projects {
		_, channelData, err := s.list(p, s.timeNow.Format("2006-01-02"))
		if err != nil {
			logx.S.Errorf("List error: %v", err)
			continue
		}
		if len(channelData) == 0 {
			logx.S.Warnf("no channel data")
			continue
		}
		logx.S.Infof("get channel id success, count: %d", len(channelData))
		for i, datum := range channelData {
			if len(s.inputChannel) > 0 && datum != s.inputChannel {
				continue
			}
			logx.S.Infof("[%d/%d] cur fix channel %s", i+1, len(channelData), datum)
			prevDate := s.timeNow.AddDate(0, 0, 1)
			nextDate := s.timeNow
			// 当天
			prev, next, err := s.fix(datum, s.timeNow, s.timeNow.AddDate(0, 0, 1), "SETUP 1")
			if err != nil {
				logx.S.Errorf("%v", err)
				continue
			}
			// 前一天 + 当天
			if prev != nil {
				prevDate = *prev
			}
			if _, _, err := s.fix(datum, s.timeNow.AddDate(0, 0, -1), prevDate, "SETUP 2"); err != nil {
				return err
			}
			// 当天 + 后一天
			if next != nil {
				nextDate = *next
			}
			if _, _, err := s.fix(datum, nextDate, s.timeNow.AddDate(0, 0, 2), "SETUP 3"); err != nil {
				return err
			}
		}
	}
	return nil
}

// fix 对 channel 的 [start, end) 区间执行一轮清洗修复。
func (s *Service) fix(channel string, start, end time.Time, setup string) (*time.Time, *time.Time, error) {
	logx.S.Debugf("fix %v channel %v start %v end %v", setup, channel, start, end)
	data := s.get(channel, start, end)

	var prevDate, nextDate *time.Time
	lens := 0
	for _, rows := range data {
		logx.S.Infof("flux.Get, data count: %d", len(rows))
		if len(rows) == 0 {
			continue
		}
		lens = len(rows)
		// 验证数据
		curBlank := getIntervalData(rows)
		if len(curBlank) == 0 {
			logx.S.Warnf("channel %v, not found dirty-data-point", channel)
			continue
		}
		logx.S.Debugf("fount dirty-data-point: %d", len(curBlank))
		// 修复数据
		if err := s.fixIntervalData(curBlank, channel, setup); err != nil {
			return nil, nil, err
		}
		// 保存当天起始/结束位置
		if prevDate == nil {
			d := curBlank[0].StartDate
			prevDate = &d
		}
		if nextDate == nil {
			d := curBlank[len(curBlank)-1].EndDate
			nextDate = &d
		}
	}
	logx.S.Infof("%s: get channel %s data success, len: %d", setup, channel, lens)
	time.Sleep(time.Duration(s.cfg.Flux.Interval) * time.Millisecond)
	return prevDate, nextDate, nil
}

// Blank 空洞区间（起止时间与起止值）。
type Blank struct {
	StartDate  time.Time
	EndDate    time.Time
	StartValue map[string]interface{}
	EndValue   map[string]interface{}
}

// getIntervalData 检测空洞：相邻两条数据时间差 > 1 小时且两端数据合法。
func getIntervalData(data []map[string]interface{}) []*Blank {
	ret := []*Blank{}
	for i := 0; i < len(data)-1; i++ {
		startT, ok1 := parseMapTime(data[i]["time"])
		endT, ok2 := parseMapTime(data[i+1]["time"])
		if !ok1 || !ok2 {
			continue
		}
		if endT.Sub(startT).Hours() > 1 {
			if !checkDataIsValid(data[i], data[i+1]) {
				continue
			}
			ret = append(ret, &Blank{
				StartValue: data[i],
				StartDate:  startT,
				EndDate:    endT,
				EndValue:   data[i+1],
			})
		}
	}
	return ret
}

// checkDataIsValid 校验数据合法性：ep/degree 存在时两端非 0 且递增。
func checkDataIsValid(first, second map[string]interface{}) bool {
	for _, field := range []string{"ep", "degree"} {
		if _, ok := first[field]; ok {
			f := toFloat64(first[field])
			sv := toFloat64(second[field])
			if f == 0 {
				logx.S.Warnf("begin data invalid, first: %v, second: %v", first, second)
				return false
			}
			if sv == 0 {
				logx.S.Warnf("begin data invalid, first: %v, second: %v", first, second)
				return false
			}
			if f > sv {
				logx.S.Warnf("data invalid, first: %v, second: %v", first, second)
				return false
			}
		}
	}
	return true
}

// fixIntervalData 修复：按线性函数 y=k*x+b 每小时 +1s 补点，先删后插。
func (s *Service) fixIntervalData(blanks []*Blank, channel, setup string) error {
	for i, bl := range blanks {
		x := map[string]float64{}
		b := map[string]float64{}
		// 1 形成时间的线性函数
		for field, v := range bl.StartValue {
			if field == "time" {
				continue
			}
			x[field] = (toFloat64(bl.EndValue[field]) - toFloat64(v)) / float64(bl.EndDate.Unix()-bl.StartDate.Unix())
			b[field] = toFloat64(bl.StartValue[field]) - (float64(bl.StartDate.Unix()) * x[field])
		}
		// 2 每隔一个整点的 01 秒补充数据
		start := bl.StartDate
		yy := []map[string]interface{}{}
		logx.S.Infof("%s, %s", bl.StartDate.Format("2006-01-02 15:04:05"), bl.EndDate.Format("2006-01-02 15:04:05"))
		for start.Unix() < bl.EndDate.Unix() {
			start = start.Add(1 * time.Hour)
			t := start.Truncate(time.Hour).Add(1 * time.Second)
			if t.Unix() > bl.EndDate.Unix() {
				continue
			}
			y := map[string]interface{}{"time": t}
			for field := range x {
				y[field] = round2(float64(t.Unix())*x[field] + b[field])
			}
			yy = append(yy, y)
		}
		// 3 删除数据
		if err := s.delete(channel, bl.StartDate, bl.EndDate); err != nil {
			return err
		}
		// 4 插入数据到 influx
		if err := s.insertExec(channel, yy); err != nil {
			return err
		}
		logx.S.Infof("%s: [%d/%d] finish", setup, i+1, len(blanks))
	}
	return nil
}

// get 查询 channel 区间数据，按表名分组。
func (s *Service) get(channel string, start, end time.Time) map[string][]map[string]interface{} {
	if !s.flux.ClientIsExit() {
		return nil
	}
	sql := fmt.Sprintf("SELECT * FROM \"%v\" WHERE time >= '%v' AND time < '%v';", channel, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
	rows, err := s.queryExec(sql)
	if err != nil {
		logx.S.Errorf("influx get err: %v", err)
		return nil
	}
	return getMulColFromInfluxDB(rows)
}

// queryExec 执行查询。
func (s *Service) queryExec(command string) ([]influx.Result, error) {
	q := influx.NewQuery(command, s.cfg.Flux.Dbname, "")
	response, err := s.flux.Query(q)
	if err != nil {
		return nil, err
	}
	if response.Error() != nil {
		return nil, response.Error()
	}
	return response.Results, nil
}

// delete 删除空洞区间数据。
func (s *Service) delete(channel string, start, end time.Time) error {
	sql := fmt.Sprintf(`delete from "%s" where time > '%s' AND time < '%s'`,
		channel, start.UTC().Format(time.RFC3339), end.UTC().Format(time.RFC3339))
	logx.S.Infof("%v", sql)
	q := influx.NewQuery(sql, s.cfg.Flux.Dbname, "")
	response, err := s.flux.Query(q)
	if err != nil {
		logx.S.Infof("delete err1 %v", err)
		return err
	}
	if response.Error() != nil {
		logx.S.Infof("delete err2 %v", response.Error())
		return response.Error()
	}
	return nil
}

// insertExec 批量插入补点数据。
func (s *Service) insertExec(channel string, data []map[string]interface{}) error {
	if len(data) == 0 {
		return nil
	}
	points := make([]*influx.Point, 0, len(data))
	for i := range data {
		t, ok := parseMapTime(data[i]["time"])
		if !ok {
			continue
		}
		data[i]["st"] = toInt(data[i]["st"])
		pt, err := influx.NewPoint(channel, map[string]string{}, data[i], t.UTC())
		if err != nil {
			logx.S.Errorf("NewPoint err: %v", err)
			continue
		}
		points = append(points, pt)
	}
	if len(points) == 0 {
		return nil
	}
	logx.S.Infof("insert new data, %d points", len(points))
	return s.flux.WritePoints(points, s.cfg.Flux.Dbname)
}

// getMulColFromInfluxDB 转换查询结果为按表分组的 map 列表。
// 与原实现一致：time 字段转成 time.Time 对象。
func getMulColFromInfluxDB(cs []influx.Result) map[string][]map[string]interface{} {
	res := map[string][]map[string]interface{}{}
	for _, c := range cs {
		if c.Series == nil {
			continue
		}
		series := c.Series[0]
		name := series.Name
		col := series.Columns
		for i := 0; i < len(series.Values); i++ {
			r := map[string]interface{}{}
			vali := series.Values[i]
			// time 字段转 time.Time
			if t, ok := parseTimeValue(vali[0]); ok {
				r["time"] = t
			} else {
				r["time"] = vali[0]
			}
			for j := 1; j < len(col); j++ {
				r[col[j]] = vali[j]
			}
			if _, ok := res[name]; !ok {
				res[name] = []map[string]interface{}{}
			}
			res[name] = append(res[name], r)
		}
	}
	return res
}

// list 获取项目 channel 列表。
func (s *Service) list(project int, date string) (bool, []string, error) {
	urlWithQuery := ""
	if date == "1970-01-01" {
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d", s.cfg.URL.List, project)
	} else {
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d&date=%s", s.cfg.URL.List, project, date)
	}
	logx.S.Infof("%v", urlWithQuery)

	// 复用 libs.List 的响应结构：data 为 [{channel, ct, hours_without_data}]
	var res struct {
		Head    int    `json:"head"`
		Message string `json:"message"`
		Data    []struct {
			Channel string `json:"channel"`
		} `json:"data"`
	}
	body, err := httpGet(urlWithQuery)
	if err != nil {
		return false, nil, err
	}
	if err := jsonUnmarshal([]byte(body), &res); err != nil {
		return false, nil, err
	}
	if res.Head != 200 {
		return false, nil, fmt.Errorf("%d: %s", res.Head, res.Message)
	}
	channels := make([]string, 0, len(res.Data))
	for _, d := range res.Data {
		channels = append(channels, d.Channel)
	}
	return true, channels, nil
}

// 工具函数
func parseMapTime(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case time.Time:
		return val, true
	case string:
		// 兼容 RFC3339 与 "2006-01-02 15:04:05" 格式
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, val); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

func parseTimeValue(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case string:
		return parseMapTime(val)
	case time.Time:
		return val, true
	case float64:
		return time.Unix(int64(val), 0), true
	}
	return time.Time{}, false
}

func toFloat64(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	case string:
		var f float64
		fmt.Sscanf(val, "%f", &f)
		return f
	default:
		return 0
	}
}

func toInt(v interface{}) int {
	switch val := v.(type) {
	case int:
		return val
	case float64:
		return int(val)
	case string:
		var n int
		fmt.Sscanf(val, "%d", &n)
		return n
	default:
		return 0
	}
}

func round2(f float64) float64 {
	// 与原实现一致：fmt.Sprintf("%.2f") 再解析
	var out float64
	fmt.Sscanf(strings.TrimSpace(fmt.Sprintf("%.2f", f)), "%f", &out)
	return out
}
