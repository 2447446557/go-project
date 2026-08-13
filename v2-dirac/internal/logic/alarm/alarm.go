package alarm

import (
	"context"
	v1 "dirac/api/v1/alarm"
	"dirac/internal/consts"
	"dirac/internal/dao"
	"dirac/internal/model"
	"dirac/internal/service"
	"dirac/utility/message"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/google/uuid"
	"time"
)

func init() {
	service.RegisterIAlarm(AlarmRule())
}

type sAlarmRule struct{}

func AlarmRule() *sAlarmRule {
	return &sAlarmRule{}
}

type Config struct {
	PostURL   string `yaml:"postUrl"`
	InfluxURL string `yaml:"influxURL"`
	DbName    string `yaml:"dbName"`
}

var (
	cfg   *Config
	prjId string
)

func Init(ctx context.Context) {
	d, err := g.Cfg().Get(ctx, "alarm.influx")
	if err != nil {
		glog.Errorf(ctx, "init alarm config failed,err:%v", err)
		return
	}
	d.Scan(&cfg)

	prj, err := dao.ProjectDatabase.Get(ctx)
	if err != nil {
		glog.Errorf(ctx, "mysql err:%v", err)
	}
	prjId = prj.ProjectId
}

// AlarmRuleSet 更新influx的报警信息
func (s *sAlarmRule) AlarmRuleSet(ctx context.Context, req *v1.RuleSetReq) (res *v1.RuleSetRes, err error) {
	rule := "\n.crit(lambda: \"value\""
	for i, value := range req.ConditionList {
		operator := value.Condition
		if operator == "=" {
			operator = "=="
		}
		if i == 0 {
			rule = fmt.Sprintf("%s %s %v", rule, operator, value.ConditionVal)
		} else {
			rule = fmt.Sprintf("%s AND \"value\" %s %v", rule, operator, value.ConditionVal)
		}
	}

	timeRule := fmt.Sprintf(" AND hour(\"time\")>=%v AND hour(\"time\")<= %v", req.StartTime, req.EndTime)
	if req.StartTime > req.EndTime {
		timeRule = fmt.Sprintf(" AND hour(\"time\")>=%v OR hour(\"time\")<= %v", req.StartTime, req.EndTime)
	}
	rule = fmt.Sprintf("%s %s)", rule, timeRule)

	for _, channel := range req.ChannelIds {
		name := fmt.Sprintf("alarmRule-%v-%v-%v", req.RuleId, channel, req.ParamCode)
		// 数据库名称 channel_id 检测字段 任务名称 返回信息 检测字段 规则 POST提交地址
		t := fmt.Sprintf(template, cfg.DbName, channel, req.ParamCode, name, fmt.Sprintf("%v告警", req.ParamCode), req.ParamCode, rule, cfg.PostURL)
		glog.Debug(ctx, "t: ", t)
		err = updateInfluxAlert(ctx, name, t)
		if err != nil {
			return
		}
	}
	return
}

// AlarmRuleDelete 删除influx的报警规则
func (s *sAlarmRule) AlarmRuleDelete(ctx context.Context, req *v1.RuleDeleteReq) (res *v1.RuleDeleteRes, err error) {
	// 1 获取已有的报警规则
	oldInfluxAlert, err := getOldInfluxAlert(ctx, "alarmRule-"+req.RuleId)
	if err != nil {
		return
	}
	// 2 删除报警规则
	for _, task := range oldInfluxAlert {
		idArr := gstr.Split(task.Id, "-")
		if len(idArr) != 4 {
			glog.Error(ctx, "influx 规则id错误，id：", task.Id)
			continue
		}
		channelId := idArr[2]
		if !gstr.InArray(req.ChannelIds, channelId) {
			continue
		}

		err = deleteInfluxAlert(ctx, task.Id)
		if err != nil {
			return
		}
	}
	return
}

func (s sAlarmRule) SubmitAlert(ctx context.Context, req *model.InfluxAlertReq) (res *model.InfluxAlertRes, err error) {
	// 1 校验如果当前的等级小于之前，解除报警 "CRITICAL": 1, "WARNING": 2, "INFO": 3, "OK": 4
	alarm := 1
	if consts.AlarmInfluxLevel[req.Level] >= consts.AlarmInfluxLevel[req.PreviousLevel] {
		alarm = 0
	}
	req.Time = req.Time.Add(8 * time.Hour)
	idArr := gstr.Split(req.Id, "-")
	if len(idArr) != 4 {
		glog.Error(ctx, "influx 规则id错误，id：", req.Id)
		return nil, err
	}
	ruleId := idArr[1]
	channelId := idArr[2]
	paramCode := idArr[3]

	value := req.Data.Series[0].Values[0][1]
	//glog.Debug(ctx, value)

	data := g.Map{
		"alarm":     alarm,
		"ruleId":    ruleId,
		"channelId": channelId,
		"paramCode": paramCode,
		"alarmTime": req.Time,
		"dataVal":   value,
		"projectId": prjId,
	}
	guuid := uuid.New()
	err = message.Pub(ctx, fmt.Sprintf("bq:%v:%v", prjId, message.AlarmTopic), guuid, data)
	return nil, nil
}
