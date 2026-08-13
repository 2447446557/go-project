package alarm

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	v1 "dirac/api/v1/alarm"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
	"math/rand"
	"testing"
	"time"
)

func TestInsertInfluxData(t *testing.T) {
	ctx := context.TODO()
	influxInit(ctx)
	for i := 1; i < 10; i++ {
		rand.Float64()
		//te := gconv.Float64(grand.N(0, 20))
		te := gconv.Float64(grand.N(0, 15)) + rand.Float64()
		t.Logf("i=%d te=%v", i, te)
		//t.Logf("te=%v", te)
		data := g.Map{
			"st":   1,
			"te":   te,
			"time": gtime.Timestamp(),
		}
		//err := influx.Entity.InsertExec(ctx, "test08291302", map[string]string{}, []map[string]interface{}{data})
		err := influx.NewFromDBName(influx.Entity.Cfg.DBName).InsertExec(ctx, "2131299891", map[string]string{}, []map[string]interface{}{data})
		if err != nil {
			t.Error("err: ", err)
		}
		time.Sleep(10 * time.Second)
	}

}

func influxInit(ctx context.Context) {
	url, err := g.Cfg().Get(context.TODO(), "influxdb.default.link")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}

	dbName, err := g.Cfg().Get(context.TODO(), "influxdb.default.dbname")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}

	var cfg influx.Config
	val, err := g.Cfg().Get(context.TODO(), "influxdb.config", cfg)
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
	}
	_ = val.Scan(&cfg)

	err = influx.New(url.String(), dbName.String(), cfg)
	if err != nil {
		glog.Errorf(ctx, "init influx:%v", err)
	}
}

func Test_AlarmRuleSet(t *testing.T) {
	ctx := context.Background()
	Init(ctx)
	req := &v1.RuleSetReq{
		RuleId:     "20240829",
		ChannelIds: []string{"test08290950"},
		ParamCode:  "te",
		ConditionList: []*v1.ConditionList{
			{Condition: ">=", ConditionVal: 40},
			//{Condition: "<=", ConditionVal: 40},
		},
	}
	_, err := AlarmRule().AlarmRuleSet(ctx, req)
	if err != nil {
		glog.Error(ctx, "")
	}
}

func Test_AlarmRuleDelete(t *testing.T) {
	ctx := context.Background()
	Init(ctx)
	oldInfluxAlert, err := getOldInfluxAlert(ctx, "alarmRule-")
	if err != nil {
		return
	}
	// 2 删除报警规则
	for _, task := range oldInfluxAlert {
		err = deleteInfluxAlert(ctx, task.Id)
		if err != nil {
			return
		}
	}
}
