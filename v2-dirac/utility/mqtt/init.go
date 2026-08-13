package mqtt

import (
	mqtt31 "baiqingenergy.com/bqComponent/bq-mq/mqtt3.1"
	"context"
	v1 "dirac/api/v1/broker"
	"dirac/internal/dao"
	"dirac/internal/logic/broker"
	"sync"
)

type Gateway struct {
	Name string
	Flag string
}

type BrokerTemplate struct {
	Id       string
	Name     string
	ClientID string
	Ip       string
	Port     uint
	Location string
	Gateways []*Gateway
	Client   *mqtt31.Client
	Open     bool
}

var (
	BrokerList = []*BrokerTemplate{}
	Mux        sync.Mutex
)

func Init(ctx context.Context) {
	err := getCfg(ctx)
	if err != nil {
		return
	}
	initBroker(ctx)
}

func getCfg(ctx context.Context) error {
	d, err := broker.Broker().GetBrokerList(ctx, &v1.GetBrokerListReq{})
	if err != nil {
		return err
	}

	res := make([]*BrokerTemplate, 0, len(d.List))
	for _, i2 := range d.List {
		t := &BrokerTemplate{
			Id:       i2.Id,
			Ip:       i2.Ip,
			Name:     i2.Name,
			Port:     i2.Port,
			ClientID: i2.ClientID,
			Location: i2.Location,
		}
		gateway, err := dao.BrokerGateway.GetBrokerManufacturer(ctx, t.Id)
		if err != nil {
			return err
		}
		for _, i3 := range gateway {
			t.Gateways = append(t.Gateways, &Gateway{
				Flag: i3.Gateway,
			})
		}
		res = append(res, t)
	}
	Mux.Lock()
	BrokerList = res
	Mux.Unlock()
	return nil
}
