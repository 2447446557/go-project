package service

import (
	"context"
	v1 "dirac/api/v1/alarm"
	"dirac/internal/model"
)

type IAlarm interface {
	AlarmRuleSet(ctx context.Context, req *v1.RuleSetReq) (res *v1.RuleSetRes, err error)
	AlarmRuleDelete(ctx context.Context, req *v1.RuleDeleteReq) (res *v1.RuleDeleteRes, err error)
	SubmitAlert(ctx context.Context, req *model.InfluxAlertReq) (res *model.InfluxAlertRes, err error)
}

var alarm IAlarm

func RegisterIAlarm(iAlarm IAlarm) {
	alarm = iAlarm
}

func Alarm() IAlarm {
	if alarm == nil {
		panic("implement not found for interface IAlarm, forgot register?")
	}
	return alarm
}
