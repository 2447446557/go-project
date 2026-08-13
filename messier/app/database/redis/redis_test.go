package redis

import (
	"reflect"
	"testing"

	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/util/gconv"
)

func TestAddListMQ(t *testing.T) {
	tests := []struct {
		name string
	}{
		{},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			PushListMQ("001|2000", gconv.Bytes(`{a:23}`))
		})
	}
}

func TestGetListMQ(t *testing.T) {
	type args struct {
		key string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				key: "realTimeData:1:253231045001",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mq, err := GetListMQ(tt.args.key)
			if err != nil {
				return
			}
			g.Dump(mq.Strings())
		})
	}
}

func TestPopListMQ(t *testing.T) {
	type args struct {
		key string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				key: "001|2000",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			PopListMQ(tt.args.key)
		})
	}
}

func TestLenListMQ(t *testing.T) {
	type args struct {
		key string
	}
	tests := []struct {
		name string
		args args
		want int
	}{
		{args: args{
			"001|2000",
		}, want: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LenListMQ(tt.args.key); got != tt.want {
				t.Errorf("LenListMQ() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetPatternKey(t *testing.T) {
	type args struct {
		pattern string
	}
	tests := []struct {
		name    string
		args    args
		want    []string
		wantErr bool
	}{
		{
			args: args{
				pattern: "realTimeData*",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetPatternKey(tt.args.pattern)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPatternKey() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetPatternKey() got = %v, want %v", got, tt.want)
			}
		})
	}
}
