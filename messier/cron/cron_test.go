package cron

import (
	"context"
	"testing"

	_ "github.com/logoove/sqlite"
)

func Test_clearDBLog(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				ctx: context.TODO(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearDBLog(tt.args.ctx)
		})
	}
}
