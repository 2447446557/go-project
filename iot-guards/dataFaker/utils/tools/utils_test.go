package tools

import (
	"github.com/gogf/gf/os/glog"
	"math/rand"
	"testing"
)

func TestGetRandFloat32(t *testing.T) {

	type args struct {
		start float64
		end   float64
	}
	tests := []struct {
		name string
		args args
		want float64
	}{}
	for i := 0; i < 100; i++ {
		a := 10 * 1.0
		b := float64(rand.Intn(20)) + 10
		tests = append(tests, struct {
			name string
			args args
			want float64
		}{args: args{
			start: a,
			end:   b,
		}})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetRandFloat32(tt.args.start, tt.args.end)
			glog.Infof("a:%v,b:%v,r:%v", tt.args.start, tt.args.end, got)
		})
	}
}
