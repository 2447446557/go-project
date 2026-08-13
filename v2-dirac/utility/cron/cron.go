package cron

import (
	"context"
	"dirac/internal/dao"
	"dirac/utility/influxUtil"
	"dirac/utility/message"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"baiqingenergy.com/bqComponent/bq-common/tools"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/google/uuid"

	"baiqingenergy.com/bqComponent/bq-db/influx"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

const TopicPost = ":meter:read"

func Init(ctx context.Context) {
	InitCfg(ctx)
	doBusiness(ctx, gtime.Now().StartOfDay(), gtime.Now())
	_, err := gcron.Add(ctx, C.Express, func(ctx context.Context) {
		doBusiness(ctx, gtime.Now().Add(-30*time.Minute), gtime.Now())
	})
	if err != nil {
		glog.Errorf(ctx, "init config err:%v", err)
	}
	// 变压器负载计算定时任务
	_, err = gcron.Add(ctx, transformerLoad.Cron, func(ctx context.Context) {
		TransformerLoadCalculate(ctx)
	})
	if err != nil {
		glog.Errorf(ctx, "init TransformerLoadCalculate cron err:%v", err)
	} else {
		glog.Info(ctx, "TransformerLoadCalculate cron success")
	}
	// 电、水表汇聚channel_value表
	_, err = gcron.Add(ctx, transformerLoad.Cron, func(ctx context.Context) {
		doSaveChannelValue(ctx)
	})
	if err != nil {
		glog.Errorf(ctx, "init config err:%v", err)
	}
	// 抄表月表汇聚失败重试
	_, err = gcron.AddSingleton(ctx, influxUtil.ChannelValueRetryCron(ctx), func(ctx context.Context) {
		influxUtil.ProcessChannelValueRetries(ctx)
	})
	if err != nil {
		glog.Errorf(ctx, "init channel_value retry cron err:%v", err)
	} else {
		glog.Info(ctx, "channel_value retry cron success")
	}
	// 连续查询检测定时任务
	//CqCron(ctx)
}

func doBusiness(ctx context.Context, start *gtime.Time, end *gtime.Time) {
	// 1 获取所有的channel
	channel := GetDefaultChannel(ctx)
	if len(channel) == 0 {
		return
	}
	// 获取项目id
	prj, err := dao.ProjectDatabase.Get(ctx)
	if err != nil {
		glog.Errorf(ctx, "mysql err:%v", err)
	}
	Update(ctx, channel, start, end, prj.ProjectId)
}

func Update(ctx context.Context, channel []string, start *gtime.Time, end *gtime.Time, prjId string) {
	var wg sync.WaitGroup
	data, err := getMinuteData(ctx, channel, &(start.Time), &(end.Time))
	if err != nil {
		return
	}
	wg.Add(1)
	go func(d map[string][]map[string]interface{}) {
		defer wg.Done()
		updateData(ctx, influxUtil.S.ChannelDataMinute, d, prjId)
	}(data)

	data, err = getHourData(ctx, channel, &(start.StartOfHour().Time), &(end.Time))
	if err != nil {
		return
	}
	wg.Add(1)
	go func(d map[string][]map[string]interface{}) {
		defer wg.Done()
		updateData(ctx, influxUtil.S.ChannelDataHour, d, prjId)
	}(data)
	wg.Wait()
}

func getHourData(ctx context.Context, channel []string, start *time.Time, end *time.Time) (map[string][]map[string]interface{}, error) {
	newChannel := make([]string, 0, len(channel))
	for _, s := range channel {
		newChannel = append(newChannel, s+influxUtil.S.HourSuffix)
	}
	data, err := influx.Entity.GetInfluxRangeData(ctx, newChannel, start, end, "value as v")
	if err != nil {
		return nil, err
	}
	return data, nil
}

func updateData(ctx context.Context, measurement string, data map[string][]map[string]interface{}, prjId string) {
	env, err := g.Cfg().Get(context.TODO(), "env")
	if err != nil {
		glog.Errorf(context.TODO(), "acquire info from config failed,err:%v", err)
	}
	topic := "bq:" + prjId + ":" + gconv.String(env) + TopicPost

	for s, i := range data {
		for _, m := range i {
			m["v"] = gconv.Float64(m["v"])
		}
		channel := strings.Split(s, "_")[0]
		err = influx.Entity.InsertExec(ctx, measurement, map[string]string{
			"channel": channel,
		}, i)
		if err != nil {
			glog.Errorf(ctx, "update data:%v", err)
		} else {
			for _, d := range i {
				guuid := uuid.New()
				dataMap := g.Map{
					"channel":   measurement,
					"sql":       "",
					"data":      d,
					"date":      gtime.Now(),
					"projectId": prjId,
					"tag":       g.Map{"channel": channel},
				}
				// 发送消息
				err = message.Pub(ctx, topic, guuid, dataMap)
				if err != nil {
					glog.Errorf(context.TODO(), "send message failed,err:%v", err)
				}
			}
		}
	}
}

func getMinuteData(ctx context.Context, channel []string, start *time.Time, end *time.Time) (map[string][]map[string]interface{}, error) {
	newChannel := make([]string, 0, len(channel))
	for _, s := range channel {
		newChannel = append(newChannel, s+influxUtil.S.MinuteSuffix)
	}
	data, err := influx.Entity.GetInfluxRangeData(ctx, newChannel, start, end, "value as v")
	if err != nil {
		return nil, err
	}
	return data, nil
}

func GetDefaultChannel(ctx context.Context) []string {
	var result []string
	exec, err := influx.Entity.QueryExec(`SHOW MEASUREMENTS;`)
	if err != nil {
		return result
	}
	if len(exec) == 0 || len(exec[0].Series) == 0 || len(exec[0].Series[0].Values) == 0 {
		return result
	}
	for _, value := range exec[0].Series[0].Values {
		if len(value) == 0 {
			continue
		}
		v := gconv.String(value[0])
		if !strings.Contains(v, "hour") {
			continue
		}
		s := strings.Split(v, "_")
		if len(s) == 2 {
			result = append(result, s[0])
		}
	}

	return result

}

func TransformerLoadCalculate(ctx context.Context) {
	//{"cron":"1m","device":[{"capacity":800,"k":1,"meter":["1","2"],"transformer":"11"},{"capacity":800,"k":1,"meter":["1","2"],"transformer":"22"}]}
	for _, d := range transformerLoad.Device {
		// 查每个设备最新的数据，视在功率相加算出总的
		count := 0.0
		iaT, ibT, icT := 0.0, 0.0, 0.0
		ln := tools.SaveTwoDecimal(2, d.Capacity/math.Sqrt(3)/0.4)
		for _, m := range d.Meter {
			redisRes, err := g.Redis("realData").Get(ctx, fmt.Sprintf("data:real:%v", m))
			if err != nil {
				continue
			}

			data := redisRes.Map()
			// 如果最新数据为5分钟前的则跳过
			if t, ok := data["time"]; ok && gtime.New(t).Add(5*time.Minute).Before(gtime.Now()) {
				continue
			}
			// [(A相电流/容量)+(B相电流/容量)+(C相电流/容量)]/3*100%
			ia := gconv.Float64(data["ia"])
			ib := gconv.Float64(data["ib"])
			ic := gconv.Float64(data["ic"])

			iaT += ia
			ibT += ib
			icT += ic
			count++
		}
		coff := 1.0
		switch d.Transformer {
		case "2519990070290001", "2519990070290002", "2519990070290006", "2519990070290007":
			coff = 0.5
			break
		case "2519990070290004":
			coff = 0.44
			break
		case "2519990070290005":
			coff = 0.56
			break
		}
		maxAB := math.Max(iaT, ibT)
		imax := math.Max(maxAB, icT) * coff

		// 计算变压器负载
		if count > 0 {
			value := tools.SaveTwoDecimal(2, imax*100/ln)
			// 值存入数据库
			err := influx.Entity.InsertExec(ctx, d.Transformer, map[string]string{}, []map[string]interface{}{{"value": value}})
			if err != nil {
				glog.Errorf(ctx, "TransformerLoad insert influx err: %v", err)
				continue
			}
			_, err = g.Redis("realData").Set(ctx, fmt.Sprintf("data:real:%v", d.Transformer), g.Map{"value": value, "time": gtime.Now()})
			if err != nil {
				glog.Error(ctx, "TransformerLoad insert redis err: ", err)
				continue
			}
			//glog.Debug(ctx, "channel", d.Transformer, "value")
		}
	}
}

func doSaveChannelValue(ctx context.Context) {
	// 1 获取所有的channel
	channel := GetDefaultChannel(ctx)
	if len(channel) == 0 {
		return
	}
	for _, m := range channel {
		redisRes, err := g.Redis("realData").Get(ctx, fmt.Sprintf("data:real:%v", m))
		if err != nil {
			continue
		}

		data := redisRes.Map()
		// 如果最新数据为5分钟前的则跳过
		if t, ok := data["time"]; ok && gtime.New(t).Add(5*time.Minute).Before(gtime.Now()) {
			continue
		}
		// 如果是离线数据则跳过
		if f, ok := data["sc"]; ok && f == 1 {
			continue
		}
		// 如果是value=0则跳过
		if f, ok := data["value"]; ok && f == 0 {
			continue
		}
		start1 := gtime.NewFromStr(gconv.String(data["time"]))
		yearMonth := start1.Format("Ym")
		measurement := "channel_value_" + yearMonth
		insertData := map[string]interface{}{}
		insertData["time"] = gtime.New(data["time"]).UnixNano()
		ep := data["value"]
		if _, ok := data["ep"]; ok && len(gconv.String(data["ep"])) > 0 {
			ep = gconv.String(data["ep"])
		}
		insertData["ep"] = ep
		insertData["value"] = data["value"]
		i := make([]map[string]interface{}, 0)
		i = append(i, insertData)
		influx.Entity.InsertExec(ctx, measurement, map[string]string{
			"channel": m,
		}, i)
	}
}
