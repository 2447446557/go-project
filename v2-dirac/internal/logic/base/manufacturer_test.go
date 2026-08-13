package base

import (
	"baiqingenergy.com/bqComponent/bq-db/influx"
	"context"
	v1 "dirac/api/v1/base/v1"
	"dirac/internal/cmd"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/gtime"
	"reflect"
	"testing"
	"time"
)

func Test_sManufacturer_GetManufacturer(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.GetManufacturerReq
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.GetManufacturerRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.GetManufacturerReq{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sManufacturer{}
			got, err := c.GetManufacturer(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetManufacturer() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetManufacturer() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_sManufacturer_CreateManufacturer(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.CreateManufacturerReq
	}
	tests := []struct {
		name    string
		args    args
		wantRes *v1.CreateManufacturerRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.CreateManufacturerReq{
					Name: "测试",
					Flag: "test",
				},
			},
		}, {
			args: args{
				ctx: context.TODO(),
				req: &v1.CreateManufacturerReq{
					Name: "测试更新",
					Flag: "test",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sManufacturer{}
			gotRes, err := c.CreateManufacturer(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateManufacturer() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotRes, tt.wantRes) {
				t.Errorf("CreateManufacturer() gotRes = %v, want %v", gotRes, tt.wantRes)
			}
		})
	}
}

func TestC(t *testing.T) {
	cmd.BaseInit(context.TODO())
	i := 0
	for {
		i += 10
		influx.Entity.InsertExec(context.TODO(), "253012211", nil, []map[string]interface{}{
			{
				"time":  gtime.Now(),
				"value": i,
			},
		})
		time.Sleep(10 * time.Second)
	}
}
