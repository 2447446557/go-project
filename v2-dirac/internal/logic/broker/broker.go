package broker

import (
	"context"
	v1 "dirac/api/v1/broker"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/rs/xid"
)

type sBroker struct{}

func Broker() *sBroker {
	return &sBroker{}
}

// @summary 新增Broker
func (c *sBroker) CreateBroker(ctx context.Context, req *v1.CreateBrokerReq) (*v1.CreateBrokerRes, error) {
	// TODO 配置唯一性校验
	err := dao.Broker.Insert(ctx, &entity.Broker{
		Id:       xid.New().String(),
		Ip:       req.Ip,
		Port:     req.Port,
		Name:     req.Name,
		ClientID: req.ClientID,
		Location: req.Location,
	})
	return nil, err
}

// @summary 获取Broker列表
func (c *sBroker) GetBrokerList(ctx context.Context, req *v1.GetBrokerListReq) (*v1.GetBrokerListRes, error) {
	res := &v1.GetBrokerListRes{
		List: make([]*v1.GetBrokerList, 0),
	}
	err := dao.Broker.Ctx(ctx).Scan(&res.List)
	if err != nil {
		glog.Errorf(ctx, "failed to get broker,err:%v", err)
		return nil, err
	}

	for _, list := range res.List {
		list.Gateway, err = getGateway(ctx, list.Id)
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

func getGateway(ctx context.Context, brokerId string) ([]*v1.Gateway, error) {
	res := []*v1.Gateway{}
	err := dao.Gateway.Ctx(ctx).As("a").
		LeftJoin(dao.BrokerGateway.Table(), "b", "a.flag = b.gateway").
		Where(g.Map{"b.broker_id": brokerId}).
		Fields("a.name", "a.flag").
		Scan(&res)
	if err != nil {
		glog.Errorf(ctx, "failed to get broker gateway,err:%v", err)
		return nil, err
	}
	return res, err
}

// @summary 绑定网关
func (c *sBroker) BindGateway(ctx context.Context, req *v1.BindGatewayReq) (*v1.BindGatewayRes, error) {
	// TODO 合法校验

	err := dao.BrokerGateway.Insert(ctx, &entity.BrokerGateway{
		BrokerId: req.BrokerId,
		Gateway:  req.Gateway,
	})
	return nil, err
}
