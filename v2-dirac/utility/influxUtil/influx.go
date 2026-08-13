package influxUtil

import (
	"context"
	"dirac/utility/message"
	"fmt"
	"time"

	"baiqingenergy.com/bqComponent/bq-db/influx"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
)

type D struct {
	Time  *gtime.Time
	Value float64
}

const TopicPost = ":meter:read"

func CreateMinuteAndHourData(ctx context.Context, channel string, start *gtime.Time, end *gtime.Time, prjId string) (isChange bool) {
	isChange = true
	// 1 查询数据
	sql := fmt.Sprintf(`SELECT * FROM "%v" where time >= %v and time <= %v`, channel, start.UnixNano(), end.UnixNano())
	data, err := influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Errorf(ctx, "err:%v", err)
		isChange = false
		return
	}

	if len(data) == 0 || len(data[0].Series) == 0 || len(data[0].Series[0].Values) == 0 {
		isChange = false
		return
	}
	var d = make([]*D, 0, len(data[0].Series[0].Values))

	for _, value := range data[0].Series[0].Values {
		if len(value) != 3 {
			continue
		}
		d = append(d, &D{
			Time:  gtime.New(value[0]).Add(8 * time.Hour),
			Value: gconv.Float64(value[2]),
		})
	}

	// 2 聚合分钟和小时的数据
	minuteData := []map[string]interface{}{}
	hourMapData := map[string]float64{}
	for i := 0; i < len(d)-1; i++ {
		value := d[i+1].Value - d[i].Value
		minuteData = append(minuteData, map[string]interface{}{
			"time":  d[i].Time.Format("Y-m-d H:i:s"),
			"value": value,
		})
		hourMapData[d[i].Time.Format("Y-m-d H:0:0")] += value
	}

	hourData := make([]map[string]interface{}, 0, len(hourMapData))
	for s, f := range hourMapData {
		hourData = append(hourData, map[string]interface{}{
			"time":  s,
			"value": f,
		})
	}
	// 3 插入数据
	enable, err := g.Cfg().Get(ctx, "message.enable")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}
	env, _ := g.Cfg().Get(ctx, "env")
	topic := "bq:" + prjId + ":" + gconv.String(env) + TopicPost
	err = influx.Entity.InsertExec(ctx, channel+S.MinuteSuffix, nil, minuteData)
	if err != nil {
		glog.Errorf(ctx, "influx insert err:%v", err)
	} else {
		if enable.Bool() {
			for _, i2 := range minuteData {
				guuid := uuid.New()
				dataMap := g.Map{
					"channel":   channel + S.MinuteSuffix,
					"sql":       "",
					"data":      i2,
					"date":      gtime.Now(),
					"projectId": prjId,
				}
				// 发送消息
				err = message.Pub(ctx, topic, guuid, dataMap)
				if err != nil {
					glog.Errorf(ctx, "send message failed,err:%v", err)
				}
			}
		}
	}

	err = influx.Entity.InsertExec(ctx, channel+S.HourSuffix, nil, hourData)
	if err != nil {
		glog.Errorf(ctx, "influx insert err:%v", err)
		isChange = false
	} else {
		if enable.Bool() {
			for _, datum := range hourData {
				guuid := uuid.New()
				dataMap := g.Map{
					"channel":   channel + S.HourSuffix,
					"sql":       "",
					"data":      datum,
					"date":      gtime.Now(),
					"projectId": prjId,
				}
				// 发送消息
				err = message.Pub(ctx, topic, guuid, dataMap)
				if err != nil {
					glog.Errorf(ctx, "send message failed,err:%v", err)
				}
			}
		}
	}
	return
}

// CreateChannelValue 从原始表查询 ep/value 并写入月表 channel_value_YYYYMM。
// 成功路径（查到数据且写入成功）与历史一致：SQL、跨月拆分、ep 补齐、measurement 命名不变。
// 失败侧：查询/写入错误会返回 error 供重试；跨月时尽量写完各月（与历史 best-effort 一致），再汇总错误。
// 全部时间段都查不到数据时也返回 error（供抄表重试；历史是静默跳过）。
func CreateChannelValue(ctx context.Context, channel string, start *gtime.Time, end *gtime.Time, prjId string) error {
	if start == nil || end == nil {
		return fmt.Errorf("channel_value: start/end is nil, channel=%s projectId=%s", channel, prjId)
	}
	startYm := start.Format("Ym")
	endYm := end.Format("Ym")
	if startYm == endYm {
		wrote, err := writeChannelValueRange(ctx, channel, start, end, startYm)
		if err != nil {
			return err
		}
		if wrote == 0 {
			glog.Warningf(ctx, "channel_value query empty, channel=%s start=%v end=%v", channel, start, end)
			return fmt.Errorf("channel_value query empty, channel=%s range=[%v,%v]", channel, start, end)
		}
		return nil
	}
	totalWrote := 0
	var firstErr error
	for i := start.StartOfMonth(); i.Before(end.AddDate(0, 1, 0).StartOfMonth()); i = i.AddDate(0, 1, 0) {
		starts := i
		ends := i.EndOfMonth()
		if i.Format("Ym") == start.Format("Ym") {
			starts = start
		}
		if i.Format("Ym") == end.Format("Ym") {
			ends = end
		}
		wrote, err := writeChannelValueRange(ctx, channel, starts, ends, i.Format("Ym"))
		totalWrote += wrote
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		return firstErr
	}
	if totalWrote == 0 {
		glog.Warningf(ctx, "channel_value query empty for all months, channel=%s start=%v end=%v", channel, start, end)
		return fmt.Errorf("channel_value query empty, channel=%s range=[%v,%v]", channel, start, end)
	}
	return nil
}

// writeChannelValueRange 写入一个月表区间。
// 查空：wrote=0, err=nil。查询失败：wrote=0, err!=nil。
// 多 series 写入：某个 Insert 失败时继续写其余 series（与历史忽略单次 Insert 错误、继续循环一致），最后返回首个错误。
func writeChannelValueRange(ctx context.Context, channel string, start, end *gtime.Time, yearMonth string) (int, error) {
	measurement := "channel_value_" + yearMonth
	sqlS := fmt.Sprintf(`select ep , value  FROM "%v" where time >= '%v' and time <= '%v' TZ('Asia/Shanghai')`, channel, start, end)
	q, err := influx.Entity.QueryExec(sqlS)
	if err != nil {
		glog.Errorf(ctx, "channel_value query failed, channel=%s measurement=%s start=%v end=%v err=%v", channel, measurement, start, end, err)
		return 0, fmt.Errorf("channel_value query failed, channel=%s range=[%v,%v]: %w", channel, start, end, err)
	}
	v := influx.GetMulSeriesData(&q)
	wrote := 0
	var firstErr error
	for k, i := range v {
		if len(i) == 0 {
			continue
		}
		insert := i
		if len(gconv.String(i[0]["ep"])) == 0 {
			insert = make([]map[string]interface{}, 0, len(i))
			for _, y := range i {
				insertData := map[string]interface{}{}
				ep := gconv.String(y["value"])
				if _, ok := y["ep"]; ok && len(gconv.String(y["ep"])) > 0 {
					ep = gconv.String(y["ep"])
				}
				insertData["time"] = gtime.New(y["time"]).UnixNano()
				insertData["ep"] = gconv.String(ep)
				insertData["value"] = gconv.String(y["value"])
				insert = append(insert, insertData)
			}
		}
		if err = influx.Entity.InsertExec(ctx, measurement, map[string]string{
			"channel": k,
		}, insert); err != nil {
			glog.Errorf(ctx, "channel_value insert failed, channel=%s measurement=%s tagChannel=%s count=%d err=%v", channel, measurement, k, len(insert), err)
			if firstErr == nil {
				firstErr = fmt.Errorf("channel_value insert failed, channel=%s measurement=%s: %w", channel, measurement, err)
			}
			continue
		}
		wrote += len(insert)
		glog.Infof(ctx, "channel_value insert ok, channel=%s measurement=%s tagChannel=%s count=%d", channel, measurement, k, len(insert))
	}
	if wrote == 0 && firstErr == nil {
		glog.Debugf(ctx, "channel_value no rows in range, channel=%s measurement=%s start=%v end=%v", channel, measurement, start, end)
	}
	return wrote, firstErr
}
