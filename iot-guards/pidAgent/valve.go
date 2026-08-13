package main

import (
	"fmt"
	"math/rand"
	"pidAgent/hxredis"

	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
)

/**
阀门
*/

type CurrentTemp struct {
	Temp float64     `json:"temp"`
	Time *gtime.Time `json:"time"`
}

type Valve struct {
	InputChannel  string
	OutputChannel string
}

// 获取最新的温度和时间
func (t *Valve) Get() (*CurrentTemp, error) {
	data, err := hxredis.GetByChannel(t.InputChannel)
	if err != nil {
		return nil, err
	}
	if data == nil {
		data = map[string]interface{}{}
		return nil, fmt.Errorf("not found any redis data,channel:%v", t.InputChannel)
	}
	if data["te"] == nil {
		//data["te"] = rand.Float64()*10 + 40
		return nil, fmt.Errorf("get redis info failed,data te not found,channel:%v", t.InputChannel)
	}
	if data["time"] == nil {
		data["time"] = "2021-10-11 00:10:" + fmt.Sprintf("%02d", rand.Intn(10))
		return nil, fmt.Errorf("get redis info failed,data time not found,channel:%v", t.InputChannel)
	}
	return &CurrentTemp{
		Temp: gconv.Float64(data["te"]),
		Time: gconv.GTime(data["time"]),
	}, nil
}

//TODO
//控制输出结果处理
func (t *Valve) Put(value float64) error {

	log.Info("control scale:", value)
	// 1 获取
	channel := t.OutputChannel

	data, err := hxredis.GetByChannel(channel)
	if err != nil {
		return err
	}

	// 2 在上次的基础上累加
	var curValue float64
	if data != nil && data["od"] != nil {
		curValue = gconv.Float64(data["od"])
	} else {
		return fmt.Errorf("get redis info failed,data od not found")
	}
	curValue += value
	if curValue > max {
		curValue = max
	}
	if curValue < min {
		curValue = min
	}
	log.Info("control new value:", curValue)
	err = hxredis.SaveSimpleToRedis("pid_out_"+t.OutputChannel, curValue)
	if err != nil {
		return err
	}
	return nil
}
