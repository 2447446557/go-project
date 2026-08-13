package main

import (
	"clearFluxAgent/flux"
	"math/rand"
	"reflect"
	"testing"
	"time"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/gtime"
)

func Test_getIntervalData(t *testing.T) {
	// 情况一: 内部存在
	// 情况二: 起始值存在空缺
	// 情况三: 结束值存在空缺
	start := gtime.Now().StartOfDay()
	data := []map[string]interface{}{}
	for i := 1; i <= 300; i++ {
		rand.Seed(gtime.Now().UnixNano())
		b := rand.Intn(2)
		if b != 0 {
			b = rand.Intn(200)
		}
		n := rand.Intn(3) + 1
		data = append(data, map[string]interface{}{
			"time":  start,
			"value": b,
		})
		start = start.Add(time.Duration(n) * time.Hour)
	}
	type args struct {
		data []map[string]interface{}
	}
	tests := []struct {
		name string
		args args
		want []*Blank
	}{
		{
			args: args{
				data: data,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getIntervalData(tt.args.data); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("getIntervalData() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_fixIntervalData(t *testing.T) {
	channel := "insert_20220100000"
	start := flux.Get(channel, gtime.New("2022-09-06").UTC(), gtime.New("2022-09-08 23:59:59").UTC())
	data1 := []*Blank{}
	temp := &Blank{}
	glog.Infof("%+v", start[channel][0])
	temp.StartDate = gconv.GTime(start[channel][0]["time"])
	temp.StartValue = start[channel][0]
	temp.EndDate = gconv.GTime(start[channel][1]["time"])
	temp.EndValue = start[channel][1]
	data1 = append(data1, temp)
	err := fixIntervalData(data1, channel, "SETUP 1")
	if err != nil {
		return
	}
}
