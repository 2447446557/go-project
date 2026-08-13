package handler

import (
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"testing"
)

func Test_updateLatest(t *testing.T) {
	type args struct {
		channel string
		date    string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				channel: "532532220450001",
				date:    gconv.String(gtime.Now().Unix()),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			//updateLatest(tt.args.channel, tt.args.date)
		})
	}
}
