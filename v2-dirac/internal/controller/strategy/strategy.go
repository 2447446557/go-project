package strategy

import (
	"context"
	v1 "dirac/api/v1/strategy"

	"github.com/gogf/gf/v2/errors/gerror"
)

type strategyController struct{}

func Strategy() *strategyController {
	return &strategyController{}
}

// StrategySet 设置运行策略
func (c *strategyController) StrategySet(ctx context.Context, req *v1.StrategySetReq) (res *v1.StrategySetRes, err error) {
	if len(req.StrategyId) == 0 {
		return nil, gerror.New("StrategyId不能为空")
	}
	if req.RepeatMode == 0 {
		return nil, gerror.New("RepeatMode不能为空")
	}
	if len(req.ExecutionTime) == 0 {
		return nil, gerror.New("ExecutionTime不能为空")
	}
	if len(req.DayTimeList) == 0 && req.RepeatMode != 6 {
		return nil, gerror.New("DayTimeList不能为空")
	}
	if req.RepeatMode == 6 && (req.Conditions == nil || len(req.Conditions.Preconditions) == 0) {
		return nil, gerror.New("条件模式下前置条件不能为空")
	}

	return v1.RegisterStrategyAPIHTTPServer().StrategySet(ctx, req)
}

func (c *strategyController) StrategySetNew(ctx context.Context, req *v1.StrategySetNewReq) (res *v1.StrategySetRes, err error) {
	if len(req.StrategyId) == 0 {
		return nil, gerror.New("StrategyId不能为空")
	}
	if req.RepeatMode == 0 {
		return nil, gerror.New("RepeatMode不能为空")
	}
	if len(req.ExecutionTime) == 0 {
		return nil, gerror.New("ExecutionTime不能为空")
	}
	if len(req.DayTimeList) == 0 && req.RepeatMode != 6 {
		return nil, gerror.New("DayTimeList不能为空")
	}
	if req.RepeatMode == 6 && (req.Conditions == nil || len(req.Conditions.Preconditions) == 0) {
		return nil, gerror.New("条件模式下前置条件不能为空")
	}

	return v1.RegisterStrategyAPIHTTPServer().StrategySetNew(ctx, req)
}

func (c *strategyController) StrategyStatus(ctx context.Context, req *v1.StrategyStatusReq) (ret *v1.StrategyStatusRes, err error) {
	if len(req.StrategyId) == 0 {
		return nil, gerror.New("strategyId不能为空")
	}
	if req.Status == 0 {
		return nil, gerror.New("Status不能为空")
	}
	return v1.RegisterStrategyAPIHTTPServer().StrategyStatus(ctx, req)
}

func (c *strategyController) StrategyDevice(ctx context.Context, req *v1.StrategyDeviceReq) (ret *v1.StrategyDeviceRes, err error) {
	if len(req.StrategyId) == 0 {
		return nil, gerror.New("strategyId不能为空")
	}
	if len(req.DeviceList) == 0 {
		// TODO 启用判断
	}
	return v1.RegisterStrategyAPIHTTPServer().StrategyDevice(ctx, req)
}

// StrategyDelete 删除运行策略
func (c *strategyController) StrategyDelete(ctx context.Context, req *v1.StrategyDeleteReq) (res *v1.StrategyDeleteRes, err error) {
	if len(req.StrategyId) == 0 {
		return nil, gerror.New("strategyId不能为空")
	}
	return v1.RegisterStrategyAPIHTTPServer().StrategyDelete(ctx, req)
}
