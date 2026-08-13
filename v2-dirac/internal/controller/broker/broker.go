package broker

import (
	"context"
	v1 "dirac/api/v1/broker"
)

type brokerController struct{}

func Broker() *brokerController {
	return &brokerController{}
}

// CreateBroker @summary 新增Broker
func (c *brokerController) CreateBroker(ctx context.Context, req *v1.CreateBrokerReq) (res *v1.CreateBrokerRes, err error) {
	return v1.RegisterMqttBrokerAPIHTTPServer().CreateBroker(ctx, req)
}

// GetBrokerList @summary 获取Broker列表
func (c *brokerController) GetBrokerList(ctx context.Context, req *v1.GetBrokerListReq) (res *v1.GetBrokerListRes, err error) {
	return v1.RegisterMqttBrokerAPIHTTPServer().GetBrokerList(ctx, req)
}

// BindManufacturer @summary 绑定生产厂家
func (c *brokerController) BindManufacturer(ctx context.Context, req *v1.BindGatewayReq) (res *v1.BindGatewayRes, err error) {
	return v1.RegisterMqttBrokerAPIHTTPServer().BindGateway(ctx, req)
}
