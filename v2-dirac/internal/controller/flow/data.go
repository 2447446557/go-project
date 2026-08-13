package flow

import (
	"context"
	v1 "dirac/api/v1/flow"
	"github.com/gogf/gf/v2/errors/gerror"
)

type realTimeDataController struct{}

func RealTimeData() *realTimeDataController {
	return &realTimeDataController{}
}

// CreateRealTimeData @summary 新增实时数据
func (c *realTimeDataController) CreateRealTimeData(ctx context.Context, req *v1.CreateRealTimeDataReq) (res *v1.CreateRealTimeDataRes, err error) {
	if len(req.Channel) == 0 {
		return nil, gerror.New("channel不能为空")
	}
	if req.Data == nil || len(*req.Data) == 0 {
		return nil, gerror.New("数据不能为空")
	}

	return v1.RegisterRealTimeDataAPIHTTPServer().CreateRealTimeData(ctx, req)
}

// ManualReadData @summary 新增手工抄表实时数据
func (c *realTimeDataController) ManualReadData(ctx context.Context, req *v1.ManualReadDataReq) (res *v1.ManualReadDataRes, err error) {
	if len(req.Channel) == 0 {
		return nil, gerror.New("channel不能为空")
	}
	if len(req.ProjectId) == 0 {
		return nil, gerror.New("projectId不能为空")
	}
	if len(req.Sql) == 0 && (req.Data == nil || len(*req.Data) == 0) {
		return nil, gerror.New("数据不能为空")
	}

	return v1.RegisterRealTimeDataAPIHTTPServer().ManualReadData(ctx, req)
}
