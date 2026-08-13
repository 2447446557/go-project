package strategy

import (
	"context"
	"dirac/internal/dao"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/glog"
	"testing"
)

func TestDoStrategy(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name string
		args args
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			DoStrategy(tt.args.ctx)
		})
	}
}

func Test_doSun(t *testing.T) {
	type args struct {
		ctx context.Context
		c   *Task
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				ctx: context.TODO(),
				c: &Task{
					StrategyId: "13",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doSun(tt.args.ctx, tt.args.c)
		})
	}
}

func TestInitTask(t *testing.T) {
	sT, err := dao.ControlStrategy.GetList(context.TODO())
	if err != nil {
		t.Error("err:", err)
	}
	glog.Info(context.TODO(), sT)
}

func TestInit(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name string
		args args
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Init(tt.args.ctx)
		})
	}
}
