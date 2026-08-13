package base

import (
	"context"
	v1 "dirac/api/v1/base/v1"
	"dirac/internal/cmd"
	"github.com/gogf/gf/v2/frame/g"
	"reflect"
	"testing"
)

func Test_register(t *testing.T) {
	type args struct {
		manufacturer string
		data         []string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := register(context.TODO(), tt.args.manufacturer, tt.args.data); (err != nil) != tt.wantErr {
				t.Errorf("register() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_sDevice_GetRegisterHistory(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.GetRegisterHistoryReq
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.GetRegisterHistoryRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.GetRegisterHistoryReq{
					MessageId: "cq2i1vllbifaek6p3hug",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sDevice{}
			got, err := c.GetRegisterHistory(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetRegisterHistory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			g.Dump(got)
		})
	}
}

func Test_sDevice_GetDeviceControlHistory(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.GetDeviceControlHistoryReq
	}
	tests := []struct {
		name    string
		args    args
		wantRes *v1.GetDeviceControlHistoryRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.GetDeviceControlHistoryReq{
					MessageId: "cq3o33llbifc70fdbgt0",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sDevice{}
			gotRes, err := c.GetDeviceControlHistory(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetDeviceControlHistory() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotRes, tt.wantRes) {
				t.Errorf("GetDeviceControlHistory() gotRes = %v, want %v", gotRes, tt.wantRes)
			}
			g.Dump(gotRes)
		})
	}
}

func Test_sDevice_UpdateFrequency(t *testing.T) {
	cmd.BaseInit(context.TODO())
	type args struct {
		ctx context.Context
		req *v1.UpdateFrequencyReq
	}
	tests := []struct {
		name    string
		args    args
		wantRes *v1.UpdateFrequencyRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: &v1.UpdateFrequencyReq{
					ChannelId: "micn-test",
					Interval:  10,
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sDevice{}
			gotRes, err := c.UpdateFrequency(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateFrequency() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotRes, tt.wantRes) {
				t.Errorf("UpdateFrequency() gotRes = %v, want %v", gotRes, tt.wantRes)
			}
		})
	}
}
