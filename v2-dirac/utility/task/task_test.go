package task

import (
	"context"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"testing"
)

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
