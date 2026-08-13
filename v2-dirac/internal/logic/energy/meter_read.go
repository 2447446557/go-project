package energy

import (
	"context"
	v1 "dirac/api/v1/energy"
	energy "dirac/internal/shared"
	"dirac/utility/influxUtil"
	"dirac/utility/message"
	"fmt"
	"time"

	"baiqingenergy.com/bqComponent/bq-db/influx"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	"github.com/gogf/gf/v2/os/gtime"

	"github.com/gogf/gf/v2/os/glog"

	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/errors/gerror"
)

func init() {
	v1.RegisterIMeterRead(Read())
	env, _ := g.Cfg().Get(context.TODO(), "env")
	topic, _ := g.Cfg().Get(context.TODO(), "message.topic.recalculate")
	RecalculateTopic = fmt.Sprintf("%s:%s", gconv.String(env), topic)
}

type sRead struct{}

func Read() *sRead {
	return &sRead{}
}

const TopicPost = ":meter:read"

var RecalculateTopic string

type ChangeData struct {
	ChannelId string `json:"channelId"`
	EndTime   string `json:"endTime"`
	StartTime string `json:"startTime"`
}

func (s sRead) CreateMeterRead(ctx context.Context, req *v1.CreateMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	// 检查数据是否正确，抄表数需要大于之前时间小于之后时间
	if req.NextValue > 0 && req.NextValue < req.PreValue {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.Value > 0 && req.Value < req.PreValue {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.NextValue > 0 && req.NextValue < req.Value {
		return nil, gerror.New("开始值大于结束值")
	}
	// 检查数据是否正确，抄表数需要大于之前时间小于之后时间
	if req.NextEp > 0 && req.NextEp < req.PreEp {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.Ep > 0 && req.Ep < req.PreEp {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.NextEp > 0 && req.NextEp < req.Ep {
		return nil, gerror.New("开始值大于结束值")
	}
	// 是否不分摊
	if req.IsNotShare == 0 {
		// 分摊 初始化时间精度到 分钟
		err = addToGemsEnergyItem(ctx, req)
		if err != nil {
			return nil, err
		}
	} else {
		// 不分摊，只插入一条原始数据
		err = energy.InsertDataToInflux(ctx, []string{req.ChannelId}, req.Value, formatTime(req.Time), formatTime(req.Time), req.Value, req.ProjectId, req.Ep, req.Ep)
		if err != nil {
			return nil, err
		}
		// 汇聚到channel_value表（失败入重试队列）
		influxUtil.AsyncCreateChannelValue(ctx, req.ChannelId, formatTime(req.Time), formatTime(req.Time), req.ProjectId)
	}
	return nil, err
}

func (s sRead) DeleteMeterRead(ctx context.Context, req *v1.DeleteMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	// 参数校验
	if (req.PreTime == nil || req.PreTime.IsZero()) && (req.NextTime == nil || req.NextTime.IsZero()) {
		return nil, gerror.New("缺少参数")
	}
	err = deleteToGemsEnergyItem(ctx, req)
	if err != nil {
		return nil, err
	}
	return nil, nil
}

func (s sRead) UpdateMeterRead(ctx context.Context, req *v1.CreateMeterReadReq) (res *v1.CreateMeterReadRes, err error) {
	// 检查数据是否正确，抄表数需要大于之前时间小于之后时间
	if req.NextValue > 0 && req.NextValue < req.PreValue {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.Value > 0 && req.Value < req.PreValue {
		return nil, gerror.New("开始值大于结束值")
	}
	if req.NextValue > 0 && req.NextValue < req.Value {
		return nil, gerror.New("开始值大于结束值")
	}
	// TODO 假删除先注释掉
	// 删除
	//err = deleteToGemsEnergyItem(ctx, &v1.DeleteMeterReadReq{
	//	ChannelId: req.ChannelId,
	//	PreTime:   req.PreTime,
	//	NextTime: req.NextTime,
	//	Time: req.Time,
	//})
	//if err != nil {
	//	return nil, err
	//}
	// 新增
	// 是否不分摊
	if req.IsNotShare == 0 {
		// 分摊 初始化时间精度到 分钟
		err = addToGemsEnergyItem(ctx, req)
		if err != nil {
			return nil, err
		}
	} else {
		// 不分摊，只插入一条原始数据
		err = energy.InsertDataToInflux(ctx, []string{req.ChannelId}, req.Value, formatTime(req.Time), formatTime(req.Time), req.Value, req.ProjectId, req.Ep, req.Ep)
		if err != nil {
			return nil, err
		}
		// 历史 Update 不分摊不调月表；此处保持一致，避免改变原 Update 语义
	}

	return nil, err
}

func addToGemsEnergyItem(ctx context.Context, data *v1.CreateMeterReadReq) error {
	var (
		err   error
		start *gtime.Time
		end   *gtime.Time
	)
	channelId := data.ChannelId
	curTime := formatTime(data.Time)
	// 如果没有上一条抄表记录默认插入一条数据
	if data.PreTime == nil || data.PreTime.IsZero() {
		err = energy.InsertDataToInflux(ctx, []string{channelId}, data.Value, curTime, curTime, data.Value, data.ProjectId, data.Ep, data.Ep)
		if err != nil {
			return err
		}
		start = curTime
		end = curTime
	} else {
		// 插入上次抄表到本次抄表的数据
		preMeterReadingDate := formatTime(data.PreTime)
		preMeterReadingValue := data.PreValue
		// 时间差 分钟数
		preDifferMinute := gconv.Int(curTime.Sub(preMeterReadingDate).Minutes())
		// 每分钟的平均值
		preAvgValue := (data.Value - preMeterReadingValue) / gconv.Float64(preDifferMinute)
		preAvgEp := -1.0
		//有更新，没有创建
		if data.PreEp >= 0 && data.Ep >= 0 {
			preAvgEp = (data.Ep - data.PreEp) / gconv.Float64(preDifferMinute)
		}
		err = energy.InsertDataToInflux(ctx, []string{channelId}, preAvgValue, preMeterReadingDate.Add(time.Minute), curTime, data.Value, data.ProjectId, preAvgEp, data.Ep)
		if err != nil {
			return err
		}
		start = preMeterReadingDate
		end = curTime
	}
	influxUtil.AsyncCreateChannelValue(ctx, data.ChannelId, start, end, data.ProjectId)
	// 如果没有下一条抄表记录默认插入一条数据
	if data.NextTime != nil && !data.NextTime.IsZero() {
		// 插入本次抄表到下次抄表的数据
		postMeterReadingDate := formatTime(data.NextTime)
		postMeterReadingValue := data.NextValue
		// 时间差 分钟数  能耗平均值
		postDifferMinute := gconv.Int(postMeterReadingDate.Sub(curTime).Minutes())
		// 每分钟的平均值
		postAvgValue := (postMeterReadingValue - data.Value) / gconv.Float64(postDifferMinute)
		postAvgEp := -1.0
		//有更新，没有创建
		if data.NextEp >= 0 && data.Ep >= 0 {
			postAvgEp = (data.NextEp - data.Ep) / gconv.Float64(postDifferMinute)
		}
		err = energy.InsertDataToInflux(ctx, []string{channelId}, postAvgValue, curTime.Add(time.Minute), postMeterReadingDate, postMeterReadingValue, data.ProjectId, postAvgEp, data.NextEp)
		if err != nil {
			return err
		}
		start = curTime.Add(time.Minute)
		end = postMeterReadingDate
		influxUtil.AsyncCreateChannelValue(ctx, data.ChannelId, start, end, data.ProjectId)
	}
	//取消channel_hour表汇聚
	//go func() {
	//	ok := influxUtil.CreateMinuteAndHourData(ctx, data.ChannelId, start, end, data.ProjectId)
	//	cron.Update(ctx, []string{data.ChannelId}, start.StartOfDay(), end.EndOfDay(), data.ProjectId)
	//	if ok {
	//		SendMessage(ctx, data.OperatorId, data.ProjectId, &ChangeData{ChannelId: data.ChannelId, StartTime: start.String(), EndTime: end.String()})
	//	}
	//}()
	return nil
}

func deleteToGemsEnergyItem(ctx context.Context, data *v1.DeleteMeterReadReq) (err error) {
	var (
		channelId = data.ChannelId
		curTime   = formatTime(data.Time)
		start     *gtime.Time
		end       *gtime.Time
		stargF    string
		endF      string
	)
	env, err := g.Cfg().Get(context.TODO(), "env")
	if err != nil {
		glog.Errorf(context.TODO(), "acquire info from config failed,err:%v", err)
	}
	enable, _ := g.Cfg().Get(ctx, "message.enable")
	topic := "bq:" + data.ProjectId + ":" + gconv.String(env) + TopicPost
	if data.PreTime == nil || data.PreTime.IsZero() {
		nextTime := formatTime(data.NextTime)
		// 上次抄表开始时间是空，删除本次到下次抄表时间
		sql := fmt.Sprintf(`delete from "%v" where time >='%v' and time <'%v'`,
			channelId, curTime.UTC(), nextTime.UTC())
		stargF = ">="
		endF = "<"
		start = curTime
		end = nextTime
		// 执行influx查询
		_, err = influx.Entity.QueryExec(sql)
		if err != nil {
			glog.Errorf(ctx, "delete influxdb failed,err:%v", err)
			return err
		} else {
			if enable.Bool() {
				guuid := uuid.New()
				dataMap := g.Map{
					"channel":   channelId,
					"sql":       sql,
					"data":      g.Map{},
					"date":      gtime.Now(),
					"projectId": data.ProjectId,
				}
				// 发送消息
				err = message.Pub(ctx, topic, guuid, dataMap)
				if err != nil {
					return err
				}
			}
		}
	} else if data.NextTime == nil || data.NextTime.IsZero() {
		preTime := formatTime(data.PreTime)
		// 下次抄表开始时间是空，删除上次到本次抄表时间 TZ("Asia/Shanghai")
		sql := fmt.Sprintf(`delete from "%v" where time >'%v'  and time <='%v'`,
			channelId, preTime.UTC(), curTime.UTC())
		start = preTime
		end = curTime
		stargF = ">"
		endF = "<="

		// 删除原始表数据
		_, err = influx.Entity.QueryExec(sql)
		if err != nil {
			glog.Errorf(ctx, "delete influxdb failed,err:%v", err)
			return
		} else {
			if enable.Bool() {
				guuid := uuid.New()
				dataMap := g.Map{
					"channel":   channelId,
					"sql":       sql,
					"data":      g.Map{},
					"date":      gtime.Now(),
					"projectId": data.ProjectId,
				}
				// 发送消息
				err = message.Pub(ctx, topic, guuid, dataMap)
				if err != nil {
					return err
				}
			}
		}
	} else {
		// 上次，下次抄表均不为空 不做处理
	}
	if start == nil || end == nil {
		return
	}

	sql := fmt.Sprintf(`delete from "%v%v" where time %v%v  and time %v%v`,
		channelId, influxUtil.S.MinuteSuffix, stargF, start.Time.UnixNano(), endF, end.Time.UnixNano())
	_, err = influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Error(ctx, err)
	} else {
		if enable.Bool() {
			guuid := uuid.New()
			dataMap := g.Map{
				"channel":   channelId + influxUtil.S.MinuteSuffix,
				"sql":       sql,
				"data":      g.Map{},
				"date":      gtime.Now(),
				"projectId": data.ProjectId,
			}
			// 发送消息
			err = message.Pub(ctx, topic, guuid, dataMap)
			if err != nil {
				return err
			}
		}
	}

	sql = fmt.Sprintf(`delete from "%v%v" where time %v%v  and time %v%v`,
		channelId, influxUtil.S.HourSuffix, stargF, start.Time.UnixNano(), endF, end.Time.UnixNano())
	_, err = influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Error(ctx, err)
	} else {
		if enable.Bool() {
			guuid := uuid.New()
			dataMap := g.Map{
				"channel":   channelId + influxUtil.S.HourSuffix,
				"sql":       sql,
				"data":      g.Map{},
				"date":      gtime.Now(),
				"projectId": data.ProjectId,
			}
			// 发送消息
			err = message.Pub(ctx, topic, guuid, dataMap)
			if err != nil {
				return err
			}
		}
	}
	sql = fmt.Sprintf(`delete from "%v" where channel='%v' and time %v%v  and time %v%v`, influxUtil.S.ChannelDataMinute,
		channelId, stargF, start.Time.UnixNano(), endF, end.Time.UnixNano())
	_, err = influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Error(ctx, err)
	} else {
		if enable.Bool() {
			guuid := uuid.New()
			dataMap := g.Map{
				"channel":   influxUtil.S.ChannelDataMinute,
				"sql":       sql,
				"data":      g.Map{},
				"date":      gtime.Now(),
				"projectId": data.ProjectId,
			}
			// 发送消息
			err = message.Pub(ctx, topic, guuid, dataMap)
			if err != nil {
				return err
			}
		}
	}

	sql = fmt.Sprintf(`delete from "%v" where channel='%v' and time %v%v  and time%v%v`,
		influxUtil.S.ChannelDataHour, channelId, stargF, start.Time.UnixNano(), endF, end.Time.UnixNano())
	_, err = influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Error(ctx, err)
	} else {
		if enable.Bool() {
			SendMessage(ctx, data.OperatorId, data.ProjectId, &ChangeData{ChannelId: data.ChannelId, StartTime: start.String(), EndTime: end.String()})
			guuid := uuid.New()
			dataMap := g.Map{
				"channel":   influxUtil.S.ChannelDataHour,
				"sql":       sql,
				"data":      g.Map{},
				"date":      gtime.Now(),
				"projectId": data.ProjectId,
			}
			// 发送消息
			err = message.Pub(ctx, topic, guuid, dataMap)
			if err != nil {
				return err
			}
		}
	}
	return
}

//	func formatTime(date *gtime.Time) *gtime.Time {
//		minute := date.Minute()
//		formatPre := date.Format("Y-m-d H:")
//		formatNext := ":00"
//		mint := ""
//		if minute/5 < 2 {
//			mint = "0" + gconv.String(5*(minute/5))
//		} else {
//			mint = gconv.String(5 * (minute / 5))
//		}
//		return gtime.New(formatPre + mint + formatNext)
//	}
func formatTime(date *gtime.Time) *gtime.Time {
	formatPre := date.Format("Y-m-d H:i:00")
	return gtime.New(formatPre)
}

func SendMessage(ctx context.Context, operatorId string, projectId string, data *ChangeData) {
	dataMap := g.Map{
		"changeType":           3,
		"dataChangeDetailList": g.Slice{data},
		"operatorId":           operatorId,
	}
	// 发送消息
	topic := fmt.Sprintf("bq:%s:%s", projectId, RecalculateTopic)
	err := message.Pub(ctx, topic, uuid.New(), dataMap)
	if err != nil {
		glog.Errorf(ctx, "send message failed, err: %v", err)
	}
}
