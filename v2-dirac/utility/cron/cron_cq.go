package cron

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	"dirac/internal/dao"
	"dirac/utility/influxUtil"
	"dirac/utility/message"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/google/uuid"
	"strings"
	"time"
)

type CqCfg struct {
	Num       int `json:"num"`
	ShortTerm int `json:"shortTerm"`
	LongTerm  int `json:"longTerm"`
}

var Cq CqCfg

type MessageList struct {
	ChannelId string      `json:"channelId"`
	StartTime *gtime.Time `json:"startTime"`
	EndTime   *gtime.Time `json:"endTime"`
}

type Message struct {
	ChangeType           int            `json:"changeType"`
	DataChangeDetailList []*MessageList `json:"dataChangeDetailList"`
	OperatorId           int            `json:"operatorId"`
}

func InitCqCfg(ctx context.Context) {
	conf, err := g.Cfg().Get(context.TODO(), "continuousQuery")
	if err != nil {
		glog.Error(ctx, "InitCqCfg err: ", err)
	}

	err = conf.Scan(&Cq)
	if err != nil {
		glog.Error(ctx, "InitCqCfg scan err: ", err)
	}
	CqCron(ctx)
}

func CqCron(ctx context.Context) {
	// 每隔10分钟执行
	_, err := gcron.AddSingleton(ctx, "@every 600s", func(ctx context.Context) {
		ReExecute(ctx, "short")
	})
	if err != nil {
		glog.Errorf(ctx, "Add continuousQuery CqShort cron err:%v", err)
	} else {
		glog.Info(ctx, "continuousQuery CqShort cron success")
	}

	// 每2个小时执行一次
	_, err = gcron.AddSingleton(ctx, "@every 7200s", func(ctx context.Context) {
		ReExecute(ctx, "long")
	})
	if err != nil {
		glog.Errorf(ctx, "Add continuousQuery CqLong cron err:%v", err)
	} else {
		glog.Info(ctx, "continuousQuery CqLong cron success")
	}
}

func ReExecute(ctx context.Context, term string) {
	cq, hourMeasurements, minuteMeasurements := GetAllCq(ctx)
	start := gtime.Now().Add(-time.Duration(Cq.ShortTerm) * time.Hour).UnixNano()
	if term == "short" {
		CheckCq(ctx, cq, start, minuteMeasurements, Cq.ShortTerm*Cq.Num)
		return
	}
	start = gtime.Now().Add(-2 * time.Hour).UnixNano()
	CheckCq(ctx, cq, start, hourMeasurements, 1)
	start = gtime.Now().Add(-10 * time.Minute).UnixNano()
	CheckCq(ctx, cq, start, minuteMeasurements, 1)
}

func CheckCq(ctx context.Context, cq map[string]string, start int64, measurements []string, num int) {
	count, err := GetInfluxDataCount(ctx, measurements, start)
	if err != nil {
		glog.Errorf(ctx, "Get InfluxData Count err:%v", err)
		return
	}
	needSendMessage := Message{
		ChangeType:           4,
		DataChangeDetailList: []*MessageList{},
	}

	prjId, _ := dao.ProjectDatabase.GetProjectId(ctx)

	for _, measurement := range measurements {
		v, ok := count[measurement]
		if ok && len(v) != 0 && gconv.Int(v[0]["count_value"]) >= num {
			continue
		}

		latestData, e := influx.Entity.GetInfluxLastOne(ctx, measurement)
		if e != nil {
			glog.Errorf(ctx, "get influx latest err:%v", e)
		}
		lastTime := gconv.GTime(latestData["time"])
		isLatest, e := checkTime(lastTime, measurement)
		if isLatest {
			continue
		}

		value := cq[measurement]
		// SELECT difference(last(value)) AS value INTO dirac_test.autogen."2025testw_ep_value_minute" FROM dirac_test.autogen."2025testw" WHERE time >= '2025-01-01' GROUP BY time(1m) fill(linear)
		cqSql := fmt.Sprintf("%s WHERE %s %s;", gstr.StrTillEx(value, "WHERE"), fmt.Sprintf("time >= %d", lastTime.UnixNano()), gstr.SubStrFrom(value, "GROUP"))
		exec, err := influx.Entity.QueryExec(cqSql)
		if err != nil {
			glog.Error(ctx, "ReExecute cq err: ", err)
		}
		if len(exec) == 0 || len(exec[0].Series) == 0 {
			return
		}
		if strings.Contains(measurement, "ep_value_minute") {
			continue
		}

		// 再重新获取一次历史数据，判断两次历史数据时间的差值。
		latestData, e = influx.Entity.GetInfluxLastOne(ctx, measurement)
		if e != nil {
			glog.Errorf(ctx, "get influx latest err:%v", e)
		}
		newLastTime := gconv.GTime(latestData["time"])
		if newLastTime.UnixNano() != lastTime.UnixNano() {
			channel := strings.Split(measurement, "_")[0]
			Update(ctx, []string{channel}, lastTime, newLastTime, prjId)
			needSendMessage.DataChangeDetailList = append(needSendMessage.DataChangeDetailList, &MessageList{
				ChannelId: channel,
				StartTime: lastTime,
				EndTime:   newLastTime,
			})
		}
	}

	if len(needSendMessage.DataChangeDetailList) > 0 {
		guuid := uuid.New()
		dataMap := gconv.Map(needSendMessage)
		// 发送消息
		topic := getTopic(prjId)
		err = message.Pub(ctx, topic, guuid, dataMap)
		if err != nil {
			glog.Errorf(context.TODO(), "send message failed,err:%v", err)
		}
	}

	return
}

func getTopic(prjId string) string {
	ctx := context.TODO()
	env, _ := g.Cfg().Get(ctx, "env")
	topic, _ := g.Cfg().Get(ctx, "message.topic.recalculate")
	return fmt.Sprintf("bq:%v:%v:%v", prjId, env, topic)
}

// checkTime
// 小时的，查看最近2个小时有没有数据
// 分钟的，查看最近5分钟有没有数据
func checkTime(t *gtime.Time, channel string) (bool, error) {
	var ok bool

	if strings.Contains(channel, "hour") && t.After(gtime.Now().Add(-2*time.Hour)) {
		ok = true
	} else if strings.Contains(channel, "_ep_value_minute") && t.After(gtime.Now().Add(-1*time.Minute)) {
		ok = true
	} else {
		return false, gerror.New(fmt.Sprintf("channel [%v] is valid", channel))
	}
	return ok, nil
}

func GetInfluxDataCount(ctx context.Context, channelId []string, start int64) (map[string][]map[string]interface{}, error) {
	sql := fmt.Sprintf("select count(*) from \"%v\" where time >= %v;", strings.Join(channelId, `","`), start)
	query, err := influx.Entity.QueryExec(sql)
	if err != nil {
		glog.Error(ctx, "select count influx failed,sql:%v,err: ", sql, err)
		return nil, err
	}
	vs := influx.GetMulSeriesData(&query)
	return vs, nil
}

func GetAllCq(ctx context.Context) (result map[string]string, hourMeasurements []string, minuteMeasurements []string) {
	result = make(map[string]string, 0)
	hourMeasurements = make([]string, 0)
	minuteMeasurements = make([]string, 0)
	exec, err := influx.Entity.QueryExec(`SHOW CONTINUOUS QUERIES;`)
	if err != nil {
		glog.Error(ctx, "sql SHOW CONTINUOUS QUERIES err: ", err)
	}
	if len(exec) == 0 || len(exec[0].Series) == 0 {
		glog.Debug(ctx, "CONTINUOUS QUERIES is nil")
		return
	}
	for _, value := range exec[0].Series {
		if len(value.Values) == 0 || value.Name != influx.Entity.Cfg.DBName {
			continue
		}
		for _, v := range value.Values {
			if len(v) < 2 {
				continue
			}
			cq := gconv.String(v[1])
			if !strings.Contains(cq, influxUtil.S.HourSuffix) && !strings.Contains(cq, "_ep_value_minute") {
				continue
			}
			index := gstr.Pos(cq, "FROM")
			if index == -1 {
				glog.Warning(ctx, "measurement not found in cq: ", cq)
				continue
			}
			key := gstr.Trim(gstr.SubStrFromEx(cq[:index], "autogen."), "\"")
			sql := gstr.Trim(gstr.SubStrFrom(cq, "SELECT"), "END")
			if len(sql) == 0 || len(key) == 0 {
				continue
			}
			result[key] = gstr.Trim(gstr.SubStrFrom(cq, "SELECT"), "END")
			if gstr.HasSuffix(key, influxUtil.S.HourSuffix) {
				hourMeasurements = append(hourMeasurements, key)
			} else if gstr.HasSuffix(key, "_ep_value_minute") {
				minuteMeasurements = append(minuteMeasurements, key)
			}
		}
	}

	return
}
