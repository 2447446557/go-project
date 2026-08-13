package broker

import (
	"context"
	v1 "dirac/api/v1/broker"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/frame/g"
	"reflect"
	"strings"
	"testing"
)

func Test_sBroker_CreateBroker(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.CreateBrokerReq
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.CreateBrokerRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.CreateBrokerReq{
					Name:     "dirac-micn-dev",
					ClientID: "dirac-micn-dev-local",
					Ip:       "tcp://10.253.253.247",
					Port:     1883,
					Location: "micn@231",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sBroker{}
			got, err := c.CreateBroker(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateBroker() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("CreateBroker() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_sBroker_GetBrokerList(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.GetBrokerListReq
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.GetBrokerListRes
		wantErr bool
	}{
		{
			args: args{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sBroker{}
			got, err := c.GetBrokerList(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetBrokerList() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			g.Dump(got)
		})
	}
}

func Test_sBroker_BindManufacturer(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.BindGatewayReq
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.BindGatewayReq
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.BindGatewayReq{
					BrokerId: "cq2ere5lbif1c1s5rjq0",
					Gateway:  "sjwh",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sBroker{}
			got, err := c.BindGateway(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("BindManufacturer() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BindManufacturer() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestC(t *testing.T) {
	a := "01034442C7CCCD42C7CCCD00000001000DBF0B41BD999A4179999A4247999A00013C54B01A"
	s := []string{}
	for i := 0; i < len(a)/2; i++ {
		s = append(s, a[2*i:2*i+2])
	}
	t.Log(strings.Join(s, ",0x"))
}
