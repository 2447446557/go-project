package parse

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"os"
	"strings"
	"testing"
)

func Test_parseCustomUpload(t *testing.T) {
	type args struct {
		ctx  context.Context
		data []byte
	}
	tests := []struct {
		name  string
		args  args
		want  string
		want1 bool
	}{
		{
			args: args{
				ctx:  context.TODO(),
				data: []byte{0x68, 0x29, 0x00, 0x19, 0x11, 0x23, 0x88, 0x68, 0x11, 0x04, 0x33, 0x32, 0x39, 0x35, 0xB6, 0x16},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := parseCustomUpload(tt.args.ctx, tt.args.data)
			if got != tt.want {
				t.Errorf("parseCustomUpload() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("parseCustomUpload() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func TestC(t *testing.T) {
	data, _ := os.ReadFile("/home/share/20240308.out")
	for _, s := range strings.Split(string(data), "\n") {
		if len(s) == 0 {
			continue
		}
		if s[len(s)-1:] == "]" && strings.Contains(s, "[DEBU]") {
			str := strings.Split(s, "[DEBU]")
			t1 := gconv.GTime(str[0])
			if t1 == nil || t1.IsZero() {
				continue
			}
			ss := strings.TrimSpace(str[1])
			process(t1, ss)
		}
	}
}

func process(t1 *gtime.Time, ss string) {
	data := strings.Split(ss[1:len(ss)-1], ":")
	if len(data) != 3 {
		glog.Error(context.TODO(), data)
		return
	}
	value := getByte(strings.ReplaceAll(strings.TrimSpace(data[2]), " ", ""))
	parseCustomUpload(context.TODO(), value)
}
