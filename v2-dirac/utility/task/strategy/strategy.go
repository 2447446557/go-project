package strategy

import (
	"context"
	"dirac/internal/consts"
	"dirac/internal/dao"
	"dirac/internal/model"
	"dirac/internal/model/entity"
	"dirac/utility/control"
	"dirac/utility/control/controlParam"
	"dirac/utility/message"
	"dirac/utility/mqtt/device"
	"dirac/utility/sunraise"
	"dirac/utility/task/stime"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"baiqingenergy.com/bqComponent/bq-db/influx"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"github.com/rs/xid"
)

// 定时任务的统一管理。

var (
	timeStartOn       = 1
	timeStartOff      = 2
	taskStart    uint = 1
)

var (
	reportModeNone  = 1 // 不重复
	reportModeYear  = 2 // 按年重复
	reportModeDay   = 3 // 按日重复
	reportModeSun   = 4 // 日出日落
	reportModeWeek  = 5 // 按周
	reportCondition = 6 // 按照条件重复
)

var (
	afterSundown  = "afterSundown"  // 日落后
	beforeSundown = "beforeSundown" // 日落前
	afterSunrise  = "afterSunrise"  //  日出后
	beforeSunrise = "beforeSunrise" // 日出前
)

type ExecTime struct {
	Start     string
	End       string
	Command   []*Param
	StartType string
}

type ExecList struct {
	t             string
	f             int // 1 开启 2 关闭
	executionTime int // 1 只执行一次；2 执行多次
}

type Param struct {
	Cmd     string
	Value   string
	Chinese string
}
type Message struct {
	RecordId  string
	UserId    int
	GateWay   string
	ChannelId string
	Port      string
	System    string
	Param     []*Param `json:"param"`
}

type Preconditions struct {
	// channelId
	ChannelId string
	// 参数
	Param string
	// 参数设置Left
	ParamValLeft string
	// 参数设置Right
	ParamValRight string
	// 运算符
	Operator string
}

type Condition struct {
	// 执行时间
	ExecuteFrequency int
	// 前置条件
	Preconditions []*Preconditions
	// 判断条件
	JudgingCondition int
}

type Task struct {
	//System         string      // 所属系统
	StrategyId string      // 策略ID
	PlanTime   *gtime.Time // 计划时间
	StartTime  string      // 开启时间
	EndTime    string      // 结束时间
	UserId     uint        // 用户ID
	Status     uint        // 策略状态 1 已开启 0 未开启
	ExecTime   []*ExecTime // 执行时间
	CronName   []string    // 创建的定时任务的名称
	//Command        []*Param    // 参数
	RepeatMode     int    // 重复模式
	StrategyStatus uint   // 策略运行状态 1 已开启 0 未开启
	PlanFrequency  string // 按周的计划周几
	Condition      *Condition
	Device         []*model.DeviceInfo
}

func (t *Task) Delete() {
	t.StrategyStatus = 0
	for _, sg := range t.CronName {
		gcron.Remove(sg)
	}
	Delete(t.StrategyId)
}

func (t *Task) checkInPlanDate() bool {
	var start, end *gtime.Time

	if t.RepeatMode == reportModeNone {
		if len(t.StartTime) > 0 {
			start = gtime.New(t.StartTime)
		}
		if len(t.EndTime) > 0 {
			end = gtime.New(t.EndTime).EndOfDay()
		}
	}

	if t.RepeatMode == reportModeYear {
		if len(t.StartTime) > 0 {
			start = gtime.New(fmt.Sprintf("%v-%v", gtime.Now().Year(), t.StartTime))
		}
		if len(t.EndTime) > 0 {
			end = gtime.New(fmt.Sprintf("%v-%v", gtime.Now().Year(), t.EndTime)).EndOfDay()
		}
		// 起止时间跨年，例如12-01 到 03-01  2024-12-01 到 2025-03-01 和 2025-12-01 到 2025-12-31
		if start.After(end) && gtime.Now().Before(end) {
			start = gtime.New(fmt.Sprintf("%v-%v", gtime.Now().AddDate(-1, 0, 0).Year(), t.StartTime))
		} else if start.After(end) && gtime.Now().After(end) {
			end = gtime.New(fmt.Sprintf("%v-%v", gtime.Now().AddDate(1, 0, 0).Year(), t.EndTime)).EndOfDay()
		}
	}

	if end != nil && !end.IsZero() && gtime.Now().Unix() > end.Unix() {
		return false
	}
	// 如果未到起止时间的开始时间，不执行
	if start != nil && !start.IsZero() && gtime.Now().Unix() < start.Unix() {
		return false
	}

	// 如果未到执行时间不执行
	if gtime.Now().Unix() < t.PlanTime.Unix() {
		return false
	}
	return true
}

var (
	MapStrategy    = sync.Map{} // map[uint][]*Client{}
	ConditionDelay = 300 * time.Second
)

func Init(ctx context.Context) {
	delay, _ := g.Cfg().Get(ctx, "strategy.delay")
	if delay != nil && delay.Int() > 0 {
		ConditionDelay = delay.Duration() * time.Second
		glog.Debug(ctx, "init strategy condition", ConditionDelay)
	}

	// 定时策略的初始化
	list, err := dao.ControlStrategy.GetList(ctx)
	if err != nil {
		return
	}

	for _, s := range list {
		t := initTask(ctx, s)
		if t == nil {
			continue
		}
		MapStrategy.Store(s.StrategyId, t)
		glog.Debugf(ctx, "init s: %v, t: %v", s, t)
	}

}

func initTask(ctx context.Context, s *entity.ControlStrategy) *Task {
	t := &Task{
		StrategyId:    s.StrategyId,
		PlanTime:      s.ExecutionTime,
		StartTime:     s.PlanStart,
		EndTime:       s.PlanEnd,
		UserId:        0,
		CronName:      make([]string, 0),
		RepeatMode:    s.RepeatMode,
		Status:        s.Status,
		PlanFrequency: s.PlanFrequency,
	}
	//t.Command = getStrategyParam(ctx, s.Param)

	sT, err := dao.ControlStrategyTime.GetTimeListByStrategyId(ctx, []string{s.StrategyId})
	if err != nil {
		return nil
	}
	for _, st := range sT[s.StrategyId] {
		t.ExecTime = append(t.ExecTime, &ExecTime{
			Start:     st.DayStartTime,
			End:       st.DayEndTime,
			Command:   getStrategyParam(ctx, st.Param),
			StartType: st.StartType,
		})
	}

	// 初始化条件表达式
	if s.RepeatMode == reportCondition {
		t.Condition, err = getCondition(ctx, s.StrategyId)
		if err != nil {
			return nil
		}
	}

	strategyDevice, err := dao.ControlStrategy.GetDevice(ctx, s.StrategyId)
	if err != nil {
		return nil
	}
	t.Device = strategyDevice
	return t
}

func getCondition(ctx context.Context, strategyId string) (*Condition, error) {
	var condition *entity.ControlStrategyCondition
	err := dao.ControlStrategyCondition.Ctx(ctx).Where(dao.ControlStrategyCondition.Columns().StrategyId, strategyId).
		Scan(&condition)
	if err != nil || condition == nil {
		glog.Errorf(ctx, "get condition err:%v", err)
		return nil, err
	}

	res := &Condition{
		ExecuteFrequency: condition.ExecuteFrequency,
		JudgingCondition: condition.JudgingCondition,
	}
	err = gconv.Structs(condition.Preconditions, &res.Preconditions)
	if err != nil {
		glog.Errorf(ctx, "parse condition failed,data:%v,err:%v", condition.Preconditions, err)
	}
	return res, nil
}

func DoStrategy(ctx context.Context) {
	for {
		MapStrategy.Range(func(key, value interface{}) bool {
			v := value.(*Task)
			// 如果不启用，直接删除
			if v.Status != 1 {
				v.Delete()
				return true
			}

			ok := v.checkInPlanDate()
			if !ok {
				return true
			}

			if v.StrategyStatus == taskStart {
				return true
			}

			if v.RepeatMode == reportModeSun {
				doSun(ctx, v)
			} else if v.RepeatMode == reportCondition {
				doCondition(ctx, v)
			} else {
				doOther(ctx, v)
			}

			v.StrategyStatus = taskStart
			return true
		})
		time.Sleep(200 * time.Millisecond)
	}
}

func doOther(ctx context.Context, v *Task) {
	for _, s := range v.ExecTime {
		if len(s.Start) > 0 {
			// 创建定时任务
			createCron(ctx, v, &ExecList{
				t: s.Start,
				//f: timeStartOn,
			})
		}
	}
}

// 日出日落
func doSun(ctx context.Context, c *Task) {
	// 1 获取配置
	s, err := dao.ControlStrategyTime.GetTimeListByStrategyId(ctx, []string{c.StrategyId})
	if err != nil {
		return
	}
	if len(s[c.StrategyId]) == 0 {
		return
	}
	// 3 默认初始化创建一个
	createSunCron(ctx, c, s[c.StrategyId])

	// 4 每天凌晨2点10分创建定时任务
	name := fmt.Sprintf("strategy-sun-%v", c.StrategyId)

	cron := "0 10 2 * * *"

	res, _ := gcron.AddSingleton(ctx, cron, func(ctx context.Context) {
		// 如果旧的存在，就先删除
		for _, entry := range gcron.Entries() {
			if strings.Contains(entry.Name, name+"-") {
				gcron.Remove(entry.Name)
			}
		}
		createSunCron(ctx, c, s[c.StrategyId])
	}, name)
	c.CronName = append(c.CronName, res.Name)
}

func createSunCron(ctx context.Context, c *Task, strategyTime []*entity.ControlStrategyTime) {
	sun, err := sunraise.GetSunRiseAndSunset(context.TODO(), gtime.Now())
	if err != nil {
		glog.Errorf(ctx, "get sun raise:%v", err)
		return
	}

	for _, y := range strategyTime {
		start := getTime(sun, y.DayStartTime, y.StartType) //   .Add(-4 * time.Hour) 测试用
		if start != nil && start.Unix() > gtime.Now().Unix() {
			createCron(ctx, c, &ExecList{
				t: start.String(),
				//f:             timeStartOn,
				executionTime: 1,
			})
		}
	}
}

func getTime(sun *sunraise.Sun, durationMin string, sunType string) *gtime.Time {
	var t *gtime.Time
	switch sunType {
	case beforeSunrise:
		t = gtime.New(fmt.Sprintf("%v %v", gtime.Now().Format("Y-m-d"), sun.Rise)).Add(-1 * time.Duration(gconv.Float64(durationMin)) * time.Minute)
	case afterSunrise:
		t = gtime.New(fmt.Sprintf("%v %v", gtime.Now().Format("Y-m-d"), sun.Rise)).Add(time.Duration(gconv.Float64(durationMin)) * time.Minute)
	case beforeSundown:
		t = gtime.New(fmt.Sprintf("%v %v", gtime.Now().Format("Y-m-d"), sun.Down)).Add(-1 * time.Duration(gconv.Float64(durationMin)) * time.Minute)
	case afterSundown:
		t = gtime.New(fmt.Sprintf("%v %v", gtime.Now().Format("Y-m-d"), sun.Down)).Add(time.Duration(gconv.Float64(durationMin)) * time.Minute)
	default:
		t = nil
	}
	return t
}

func createCron(ctx context.Context, c *Task, s *ExecList) {
	if gtime.New(s.t).IsZero() {
		s.t = gtime.New(fmt.Sprintf("%v %v:00", gtime.Now().Format("Y-m-d"), s.t)).String()
	}
	tt := strings.Split(gtime.New(s.t).Format("H:i"), ":")
	t := stime.TimingTask("0", tt[1], tt[0], "*", "*", c.PlanFrequency)
	glog.Debug(ctx, "cronTask time = ", t)

	var res *gcron.Entry

	if s.executionTime == 1 {
		name := fmt.Sprintf("strategy-sun-%v-%v", c.StrategyId, s.t)
		exist := false
		for _, entry := range gcron.Entries() {
			if entry.Name == name {
				exist = true
			}
		}
		if !exist {
			res, _ = gcron.AddOnce(ctx, t, func(ctx context.Context) {
				do(ctx, c, s)
			}, name)
		}
	} else {
		res, _ = gcron.AddSingleton(ctx, t, func(ctx context.Context) {
			do(ctx, c, s)
		}, fmt.Sprintf("strategy-%v-%v-%v", c.StrategyId, s.f, s.t))
	}

	if res != nil {
		c.CronName = append(c.CronName, res.Name)
	}

}

// do 定时任务具体的业务逻辑
func do(ctx context.Context, c *Task, s *ExecList) {
	if c.RepeatMode == reportModeNone {
		now := gtime.Now()
		if now.UnixNano() < gtime.New(c.StartTime).UnixNano() || now.UnixNano() > gtime.New(c.EndTime).EndOfDay().UnixNano() {
			return
		}
	}
	// 生成操作记录
	recordId := gstr.TrimAll(uuid.New().String(), "-")
	record := g.Map{
		"recordId":   recordId,
		"strategyId": c.StrategyId,
		"remark":     "成功",
		"content":    "",
	}
	// 1 查询设备
	strategyDevice, err := dao.ControlStrategy.GetDevice(ctx, c.StrategyId)
	if err != nil {
		record["remark"] = "失败"
		// 发送消息
		_ = message.Pub(ctx, message.StrategyTopic, gtime.TimestampMilliStr(), record)
		return
	}
	if len(strategyDevice) == 0 {
		return
	}

	var (
		param   = make([]*Param, 0)
		content = make([]string, 0)
	)

	sun, err := sunraise.GetSunRiseAndSunset(context.TODO(), gtime.Now())
	if err != nil {
		glog.Errorf(ctx, "get sun raise:%v", err)
		return
	}
	for _, y := range c.ExecTime {
		for _, comm := range y.Command {
			start := y.Start
			if c.RepeatMode == reportModeSun {
				start = getTime(sun, y.Start, y.StartType).Format("H:i")
			}
			if gtime.Now().Format("H:i") == start {
				chinese, cmd := controlParam.GetCmd(comm.Cmd, gconv.Float64(comm.Value))
				if gstr.Equal(chinese, cmd) && comm.Chinese != "" {
					chinese = comm.Chinese
				}
				param = append(param, &Param{
					Cmd:   cmd,
					Value: comm.Value,
				})
				if comm.Value != "" {
					content = append(content, fmt.Sprintf("%s%v", chinese, comm.Value))
				} else {
					content = append(content, chinese)
				}
			}
		}
	}
	record["content"] = fmt.Sprintf("执行定时策略，%s", strings.Join(content, ";"))
	_ = message.Pub(ctx, message.StrategyTopic, gtime.TimestampMilliStr(), record)
	glog.Debug(ctx, "定时策略 task ", c)

	for _, d := range strategyDevice {
		err = sendMessageToBroker(ctx, &Message{
			RecordId:  recordId,
			GateWay:   d.Gateway,
			ChannelId: d.ChannelId,
			Param:     param,
		})
		time.Sleep(200 * time.Millisecond)
	}
}

// doCondition
// 按条件执行
// 1 根据频次执行定时任务
// 2 每次执行的定时任务如下
// 2.0 查询任务的有效性，即是否启用、在计划范围内、在启用时间以后
// 2.1 查询前置条件，查询时，
//
//	先查询redis的数据，如果数据最近五分钟以内算有效数据；
//	否则查询实时数据，实时数据来自influx或者 TDEngine
//	否则，插入历史，说明最近数据不存在。触发报警？
//
// 2.2 当前置条件符合时，执行对应的设备操作命令
// 2.3 无论是否符合前置条件，都要存结果
// 2.4 设备执行后也要存储历史数据。
func doCondition(ctx context.Context, c *Task) {
	express := fmt.Sprintf("@every %ds", c.Condition.ExecuteFrequency)
	name := fmt.Sprintf("strategy-condition-%s", c.StrategyId)
	res, err := gcron.AddSingleton(ctx, express, func(ctx context.Context) {
		valid := c.checkInPlanDate()
		if !valid {
			gcron.Remove(name)
			return
		}
		recordId := gstr.TrimAll(uuid.New().String(), "-")
		record := g.Map{
			"recordId":   recordId,
			"strategyId": c.StrategyId,
			"remark":     "成功",
			"content":    "",
		}
		// 如果没有设备，直接返回
		if len(c.Device) == 0 {
			record["content"] = "策略未绑定设备，不执行"
			_ = message.Pub(ctx, message.StrategyTopic, gtime.TimestampMilliStr(), record)
			return
		}
		// 验证前置条件是否符合
		preconditionValidContent, ok := checkPreconditionValid(ctx, c.Condition.Preconditions, c.Condition.JudgingCondition)
		if !ok {
			record["content"] = preconditionValidContent
			record["remark"] = "失败"
			_ = message.Pub(ctx, message.StrategyTopic, gtime.TimestampMilliStr(), record)
			return
		}
		// 符合条件，发送指令
		content, ok := doSendCommand(ctx, c, recordId)
		record["content"] = preconditionValidContent + content
		if !ok {
			record["remark"] = "失败"
		}
		_ = message.Pub(ctx, message.StrategyTopic, gtime.TimestampMilliStr(), record)
	}, name)
	if err != nil {
		glog.Errorf(ctx, "start strategy failed,err:%v", err)
		return
	}
	c.CronName = append(c.CronName, name)
	res.Start()
}

// checkPreconditionValid
// 检查前置调试是否符合
// 如果返回空，则为符合条件，不为空，则不符合
func checkPreconditionValid(ctx context.Context, preconditions []*Preconditions, judgingCondition int) (string, bool) {
	var result = true
	if len(preconditions) == 0 {
		return "前置条件为空，不做控制", false
	}
	var content []string
	if judgingCondition == 2 {
		for _, precondition := range preconditions {
			// 1 检查redis
			contentRedis, ok, exist := checkPreconditionByRedis(ctx, precondition)
			if ok {
				continue
			}
			if exist && len(contentRedis) > 0 {
				content = append(content, contentRedis)
				result = false
				break
			}
			// 2 检查influxdb
			contentInflux, ok, exist := checkPreconditionByInflux(ctx, precondition)
			content = append(content, contentInflux)
			if ok {
				continue
			}
			if exist && len(contentInflux) > 0 {
				result = false
				break
			}
			// 3 TODO 检查TDEngine
			content = append(content, fmt.Sprintf("设备[%s]最近%v没有数据", precondition.ChannelId, ConditionDelay))
			result = false
			break
		}
	} else {
		for k, precondition := range preconditions {
			// 1 检查redis
			contentRedis, ok, exist := checkPreconditionByRedis(ctx, precondition)
			if ok {
				break
			}
			if exist && len(contentRedis) > 0 {
				continue
			}
			// 2 检查influxdb
			contentInflux, ok, exist := checkPreconditionByInflux(ctx, precondition)
			content = append(content, contentInflux)
			if ok {
				break
			}
			if exist && len(contentInflux) > 0 {
				continue
			}
			if k == len(preconditions)-1 {
				content = append(content, fmt.Sprintf("设备[%s]最近%v没有数据", precondition.ChannelId, ConditionDelay))
				result = false
				break
			}
		}
	}

	return strings.Join(content, ";"), result
}

func checkPreconditionByRedis(ctx context.Context, p *Preconditions) (string, bool, bool) {
	// 1 查询数据
	redisRes, err := g.Redis("realData").Get(ctx, fmt.Sprintf("data:real:%v", p.ChannelId))
	if err != nil {
		return "查询redis缓存错误" + err.Error(), false, false
	}

	data := redisRes.Map()
	t, ok := data["time"]
	if !ok {
		return "缓存实时数据不存在", false, false
	}
	if gtime.New(t).Add(ConditionDelay).Before(gtime.Now()) {
		return "缓存实时数据未更新", false, false
	}
	// 2 字段解析，运算符匹配
	if _, exist := data[p.Param]; !exist {
		return fmt.Sprintf("设备[%v]中的参数[%v]不存在", p.ChannelId, p.Param), false, true
	}
	content, ok := calc(p, gconv.Float64(data[p.Param]))
	return content, ok, true
}

func checkPreconditionByInflux(ctx context.Context, p *Preconditions) (string, bool, bool) {
	data, err := influx.Entity.GetInfluxLastOne(ctx, p.ChannelId, p.Param)
	if err != nil {
		return "时序数据库查询失败" + err.Error(), false, false
	}
	t, ok := data["time"]
	if !ok {
		return "时序数据不存在", false, false
	}
	if gtime.New(t).Add(ConditionDelay).Before(gtime.Now()) {
		return "时序数据未更新", false, false
	}
	// 2 字段解析，运算符匹配
	if _, exist := data[p.Param]; !exist {
		return fmt.Sprintf("设备[%v]中的参数[%v]不存在", p.ChannelId, p.Param), false, true
	}
	content, ok := calc(p, gconv.Float64(data[p.Param]))
	return content, ok, true
}

func calc(p *Preconditions, f float64) (string, bool) {
	content := ""
	ok := false
	switch p.Operator {
	case ">":
		if f > gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf(`本次[%v等于%v],符合[%v大于%v];`, p.Param, f, p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf(`本次[%v等于%v],不符合[%v大于%v];`, p.Param, f, p.Param, p.ParamValRight)
		}
	case ">=":
		if f >= gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v大于或等于%v];", p.Param, f, p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v大于或等于%v],不执行", p.Param, f, p.Param, p.ParamValRight)
		}
	case "<":
		if f < gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v小于%v];", p.Param, f, p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v小于%v],不执行", p.Param, f, p.Param, p.ParamValRight)
		}
	case "<=":
		if f <= gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v小于或等于%v];", p.Param, f, p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v小于或等于%v],不执行", p.Param, f, p.Param, p.ParamValRight)
		}
	case "=":
		glog.Debug(context.TODO(), p, f)
		if math.Abs(f-gconv.Float64(p.ParamValRight)) <= 0.0001 {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v等于%v];", p.Param, f, p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v等于%v],不执行", p.Param, f, p.Param, p.ParamValRight)
		}
	case "()":
		if f > gconv.Float64(p.ParamValLeft) && f < gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v大于%v 并且%v小于%v];",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v大于%v 并且%v小于%v],不执行",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		}
	case "(]":
		if f > gconv.Float64(p.ParamValLeft) && f <= gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v大于%v 并且 %v小于或等于%v];",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v大于%v 并且 %v小于或等于%v],不执行",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		}
	case "[)":
		if f >= gconv.Float64(p.ParamValLeft) && f < gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v大于或等于%v 并且 %v小于%v];",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v大于或等于%v 并且 %v小于%v],不执行",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		}
	case "[]":
		if f >= gconv.Float64(p.ParamValLeft) && f <= gconv.Float64(p.ParamValRight) {
			ok = true
			content = fmt.Sprintf("本次[%v等于%v],符合[%v大于或等于%v 并且 %v小于或等于%v];",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		} else {
			content = fmt.Sprintf("本次[%v等于%v],不符合[%v大于或等于%v 并且 %v小于或等于%v],不执行",
				p.Param, f,
				p.Param, p.ParamValLeft,
				p.Param, p.ParamValRight)
		}
	default:
		content = "暂不支持运算符" + p.Operator
	}
	return content, ok
}

func doSendCommand(ctx context.Context, c *Task, recordId string) (string, bool) {
	var (
		param   = make([]*Param, 0)
		content = make([]string, 0)
		err     error
	)
	for _, y := range c.ExecTime {
		for _, comm := range y.Command {
			chinese, cmd := controlParam.GetCmd(comm.Cmd, gconv.Float64(comm.Value))
			if gstr.Equal(chinese, cmd) && comm.Chinese != "" {
				chinese = comm.Chinese
			}
			param = append(param, &Param{
				Cmd:   cmd,
				Value: comm.Value,
			})
			if comm.Value != "" {
				content = append(content, fmt.Sprintf("%s%v", chinese, comm.Value))
			} else {
				content = append(content, chinese)
			}
		}
	}

	for _, d := range c.Device {
		err = sendMessageToBroker(ctx, &Message{
			RecordId:  recordId,
			GateWay:   d.Gateway,
			ChannelId: d.ChannelId,
			Param:     param,
		})
		if err != nil {
			glog.Errorf(ctx, "send mqtt broker failed,err:%v", err)
			return "发送命令失败:" + err.Error(), false
		}
		time.Sleep(200 * time.Millisecond)
	}
	result := ""
	if len(content) > 0 {
		result = "执行控制:" + strings.Join(content, ";")
	}
	return result, true
}

// sendMessageToBroker 向MqttBroker发送消息
func sendMessageToBroker(ctx context.Context, req *Message) error {
	if len(req.Param) == 0 {
		return nil
	}

	if len(req.GateWay) == 0 {
		glog.Warning(ctx, req.ChannelId, "not config gateway")
		return gerror.New("设备网关不存在或未配置")
	}

	for _, param := range req.Param {
		id := xid.New().String()
		device.Control(id, req.GateWay, req.ChannelId, req.RecordId, param.Cmd, param.Value)
		data := &entity.DeviceControlHistory{
			MessageId: id,
			RecordId:  req.RecordId,
			ChannelId: req.ChannelId,
			Command:   param.Cmd,
			Value:     param.Value,
		}
		err := dao.DeviceControlHistory.Insert(ctx, data)
		if err != nil {
			glog.Error(ctx, "DeviceControlHistory insert err: ", err)
			continue
		}
		gcron.AddOnce(context.TODO(), consts.UnresponsiveTime, func(ctx context.Context) {
			control.ControlUnresponsiveSend(ctx, id)
		})
		time.Sleep(200 * time.Millisecond)
	}

	return nil
}
