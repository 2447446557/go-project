package main

/*
PID 控制
*/
import (
	"math"
	"sync"
	"time"

	"github.com/gogf/gf/os/gtime"

	"github.com/einride/pid-go"

	"github.com/gogf/gf/frame/g"

	log "github.com/gogf/gf/os/glog"
)

var (
	min       = g.Cfg().GetFloat64("pid.outLowLimit")
	max       = g.Cfg().GetFloat64("pid.outHighLimit")
	precision = g.Cfg().GetFloat64("pid.precision")
	svChannel = g.Cfg().GetString("pid.svChannel")
	wg        sync.WaitGroup
)

type pidProc struct {
	t    *time.Ticker
	done *chan bool
}

type Config struct {
	SV           float64
	PID          []float64
	PidFrequency time.Duration
}
type Handle struct {
	Running      bool
	c            *Config
	t            *Valve
	pid          *pid.Controller
	pidProc      *pidProc
	pidOutput    float64
	previousData *gtime.Time
}

func StartPIDServer() {
	c := &Config{
		SV:           float64(PARA.Sv) / 10,
		PID:          []float64{float64(PARA.Kp) / 100, float64(PARA.Ki) / 100, float64(PARA.Kd) / 100},
		PidFrequency: time.Duration(PARA.Ts) * time.Second,
	}
	t := &Valve{
		InputChannel:  channel,
		OutputChannel: svChannel,
	}
	log.Debug("pid config", c)
	handle := New(c, t)
	handle.Start(c)
}

// New creates a Handle
func New(c *Config, t *Valve) Handle {
	h := Handle{}
	h.c = c
	h.t = t
	h.Running = false
	return h
}

// Start - starts a new PID
func (h *Handle) Start(c *Config) {
	if !h.Running {
		log.Info("start new pid")
		// 执行时间
		for {
			temp, err := h.t.Get()
			if err != nil {
				log.Errorf("Error reading temperature! %v\n", err)
				return
			}
			// 如果温度相差0.3 度，就执行
			if math.Abs(temp.Temp-h.c.SV) > float64(PARA.TempPrecision)/10.0 {
				// 启动
				wg.Add(1)
				go start(h)
			} else {
				log.Infof("the temperature difference between CV and SV is less than %v,sv:%v,cv:%v",
					float64(PARA.TempPrecision)/10.0, h.c.SV, temp.Temp)
			}
			wg.Wait()
			time.Sleep(h.c.PidFrequency)
		}
	}
}

func start(h *Handle) {
	ticker := time.NewTicker(h.c.PidFrequency)
	done := make(chan bool, 1)
	h.pidProc = &pidProc{
		t:    ticker,
		done: &done,
	}
	log.Info("NewPIDController")
	pid1 := pid.Controller{
		Config: pid.ControllerConfig{
			ProportionalGain: h.c.PID[0],
			IntegralGain:     h.c.PID[1],
			DerivativeGain:   h.c.PID[2],
		},
	}
	h.pid = &pid1
	h.Running = true
	temp, err := h.t.Get()
	h.c.SV = float64(PARA.Sv) / 10
	if err != nil {
		log.Errorf("Error reading temperature! %v\n", err)
		wg.Done()
		return
	}
	pid1.State.ControlError = float64(PARA.Sv/10) - temp.Temp
	pid1.Update(pid.ControllerInput{
		ReferenceSignal:  h.c.SV,
		ActualSignal:     temp.Temp,
		SamplingInterval: h.c.PidFrequency,
	})
	h.previousData = temp.Time
	i := 1
	for {
		log.Debug("ctl loop", i)
		temp, err := h.t.Get()
		if err != nil {
			log.Errorf("Error reading temperature! %v\n", err)
			wg.Done()
			return
		}
		// 如果两次的时间相同，说明没有数据更新，那么就先跳过
		if h.previousData.Unix() != temp.Time.Unix() {
			// 如果达到要求就直接退出本次设定
			if math.Abs(temp.Temp-h.c.SV) <= precision {
				log.Info("this round of adjustment has been completed")
				wg.Done()
				return
			}
			pid1.Update(pid.ControllerInput{
				ReferenceSignal:  h.c.SV,
				ActualSignal:     temp.Temp,
				SamplingInterval: temp.Time.Sub(h.previousData),
			})
			h.pidOutput = pid1.State.ControlSignal
			err = h.t.Put(h.pidOutput)
			if err != nil {
				wg.Done()
				return
			}
			log.Debug("cv:", temp.Temp, "\tsv:", h.c.SV, "\tpid_out:", h.pidOutput)
			h.previousData = temp.Time
			<-h.pidProc.t.C
		} else {
			log.Warning("cv not change")
			time.Sleep(h.c.PidFrequency)
		}
		i++
	}
}

// Output returns the current PID output
func (h *Handle) Output() float64 {
	return h.pidOutput
}

// Stop - stops the running PID
func (h *Handle) Stop() {
	if h.Running && h.pidProc != nil {
		log.Println("Sending quit signal to PID")
		h.pidProc.t.Stop()
		h.Running = false
		h.pidProc = nil
	}
}
