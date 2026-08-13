package alarm

import (
	"context"
	v1 "dirac/api/v1/alarm"
	"dirac/internal/model"
	"dirac/internal/service"
	"github.com/gogf/gf/v2/errors/gerror"
)

type alarmRuleController struct{}

func AlarmRule() *alarmRuleController {
	return &alarmRuleController{}
}

// AlarmRuleSet 设置告警条件
func (c *alarmRuleController) AlarmRuleSet(ctx context.Context, req *v1.RuleSetReq) (res *v1.RuleSetRes, err error) {
	if len(req.ChannelIds) == 0 {
		return nil, gerror.New("channelId不能为空")
	}
	if len(req.ParamCode) == 0 {
		return nil, gerror.New("paramCode不能为空")
	}
	if len(req.ConditionList) == 0 {
		return nil, gerror.New("conditionList不能为空")
	}
	if len(req.RuleId) == 0 {
		return nil, gerror.New("ruleId不能为空")
	}

	return service.Alarm().AlarmRuleSet(ctx, req)
}

// AlarmRuleDelete 删除告警条件
func (c *alarmRuleController) AlarmRuleDelete(ctx context.Context, req *v1.RuleDeleteReq) (res *v1.RuleDeleteRes, err error) {
	if len(req.RuleId) == 0 {
		return nil, gerror.New("ruleId不能为空")
	}
	return service.Alarm().AlarmRuleDelete(ctx, req)
}

func (c *alarmRuleController) SubmitAlert(ctx context.Context, data *model.InfluxAlertReq) (ret *model.InfluxAlertRes, err error) {
	return service.Alarm().SubmitAlert(ctx, data)
}
