package main

import (
	"math"
	"strings"
	"testing"
	"time"

	pid2 "github.com/einride/pid-go"

	log "github.com/gogf/gf/os/glog"

	"github.com/felixge/pidctrl"

	"github.com/gogf/gf/util/gconv"
)

func TestA(t *testing.T) {
	str := "0.2,0.9,1.09,1.293,1.24410,1.17317,1.05773"
	data := []*CurrentTemp{}
	for _, s := range strings.Split(str, ",") {
		data = append(data, &CurrentTemp{
			//Time: gconv.GTime(strings.Split(s, "|")[0]),
			Temp: gconv.Float64(strings.Split(s, "|")[0]),
		})
	}
	// 测试数据
	for i, datum := range data {

		pid := pidctrl.NewPIDController(0.5, 0.5, 0.3)
		pid.Set(1)
		if i == 0 {

		}
		//if datum.Temp == 40 {
		//	continue
		//}
		out := pid.UpdateDuration(datum.Temp, 1*time.Second)
		log.Info("sv ", 1, "cv ", datum.Temp, "result ", out)
		//time.Sleep(1 * time.Second)
	}
}

func TestAA(t *testing.T) {
	str := "0.2,0.9,1.09,1.293,1.24410,1.17317,1.05773"
	data := []*CurrentTemp{}
	for _, s := range strings.Split(str, ",") {
		data = append(data, &CurrentTemp{
			//Time: gconv.GTime(strings.Split(s, "|")[0]),
			Temp: gconv.Float64(strings.Split(s, "|")[0]),
		})
	}
	pid := pid2.Controller{
		Config: pid2.ControllerConfig{
			ProportionalGain: 0.5,
			IntegralGain:     0.5,
			DerivativeGain:   0.3,
		},
	}
	a1 := []float64{}
	a2 := []float64{}
	// 默认初始化时，就设定
	for i, datum := range data {
		if i == 0 {
			pid.State.ControlError = (1 - datum.Temp)
		}
		//if datum.Temp == 40 {
		//	continue
		//}
		pid.Update(pid2.ControllerInput{
			ReferenceSignal:  1,
			ActualSignal:     datum.Temp,
			SamplingInterval: 1 * time.Second,
		})
		a1 = append(a1, pid.State.ControlSignal)
		//time.Sleep(1 * time.Second)
	}
	pid3 := pid2.Controller{
		Config: pid2.ControllerConfig{
			ProportionalGain: 0.5,
			IntegralGain:     0.5,
			DerivativeGain:   0.3,
		},
	}
	for i, datum := range data {
		if i == 0 {
			pid3.State.ControlError = (1 - datum.Temp)
		}
		//if datum.Temp == 40 {
		//	continue
		//}
		pid3.Update(pid2.ControllerInput{
			ReferenceSignal:  1,
			ActualSignal:     datum.Temp,
			SamplingInterval: 1 * time.Second,
		})
		log.Info(pid3.State)
		a2 = append(a2, pid3.State.ControlError)
		log.Debug("cv", datum.Temp, "sv", 1, "pidOut", pid3.State.ControlError, "proper", pid3.State.ControlError/math.Abs(datum.Temp-1))
	}
	log.Info("1s ", a1)
	log.Info("30s ", a2)
}
