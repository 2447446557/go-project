package pid

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/redis/go-redis/v9"
	"go.einride.tech/pid"
)

// 输出限幅（由配置初始化）
var (
	maxOutput float64
	minOutput float64
	precision float64
	svChannel string
	wg        sync.WaitGroup
)

// InitLimits 初始化输出限幅（cfg.PID.OutHighLimit/OutLowLimit/Precision）。
func InitLimits(cfg *Config) {
	maxOutput = cfg.PID.OutHighLimit
	minOutput = cfg.PID.OutLowLimit
	precision = cfg.PID.Precision
	svChannel = cfg.PID.SvChannel
}

type pidProc struct {
	t    *time.Ticker
	done chan bool
}

// Handle PID 控制器句柄。
type Handle struct {
	Running      bool
	c            *Config
	t            *Valve
	pid          *pid.Controller
	pidProc      *pidProc
	pidOutput    float64
	previousData *time.Time
}

// NewHandle 创建 PID 句柄。
func NewHandle(c *Config, v *Valve) *Handle {
	return &Handle{c: c, t: v}
}

// Start 启动 PID 服务：检测温差，超差则启动调节。
func (h *Handle) Start() {
	if h.Running {
		return
	}
	logx.S.Infof("start new pid")
	freq := h.c.BatchInterval()
	for {
		temp, err := h.t.Get()
		if err != nil {
			logx.S.Errorf("Error reading temperature! %v", err)
			return
		}
		// 温差超过精度范围则执行调节
		if math.Abs(temp.Temp-float64(PARA.Sv)/10) > float64(PARA.TempPrecision)/10.0 {
			wg.Add(1)
			go h.adjust()
		} else {
			logx.S.Infof("the temperature difference between CV and SV is less than %v, sv: %v, cv: %v",
				float64(PARA.TempPrecision)/10.0, float64(PARA.Sv)/10, temp.Temp)
		}
		wg.Wait()
		time.Sleep(freq)
	}
}

// adjust 一轮 PID 调节循环。
func (h *Handle) adjust() {
	defer wg.Done()
	freq := h.c.BatchInterval()
	ticker := time.NewTicker(freq)
	defer ticker.Stop()
	done := make(chan bool, 1)
	h.pidProc = &pidProc{t: ticker, done: done}

	logx.S.Infof("NewPIDController")
	ctrl := pid.Controller{
		Config: pid.ControllerConfig{
			ProportionalGain: float64(PARA.Kp) / 100,
			IntegralGain:     float64(PARA.Ki) / 100,
			DerivativeGain:   float64(PARA.Kd) / 100,
		},
	}
	h.pid = &ctrl
	h.Running = true
	defer func() { h.Running = false }()

	temp, err := h.t.Get()
	if err != nil {
		logx.S.Errorf("Error reading temperature! %v", err)
		return
	}
	ctrl.State.ControlError = float64(PARA.Sv)/10 - temp.Temp
	ctrl.Update(pid.ControllerInput{
		ReferenceSignal:  float64(PARA.Sv) / 10,
		ActualSignal:     temp.Temp,
		SamplingInterval: freq,
	})
	prev := temp.Time

	for {
		temp, err := h.t.Get()
		if err != nil {
			logx.S.Errorf("Error reading temperature! %v", err)
			return
		}
		// 两次时间相同说明数据未更新，跳过
		if prev.Unix() != temp.Time.Unix() {
			// 达到目标精度则退出本轮调节
			if math.Abs(temp.Temp-float64(PARA.Sv)/10) <= precision {
				logx.S.Infof("this round of adjustment has been completed")
				return
			}
			ctrl.Update(pid.ControllerInput{
				ReferenceSignal:  float64(PARA.Sv) / 10,
				ActualSignal:     temp.Temp,
				SamplingInterval: temp.Time.Sub(prev),
			})
			h.pidOutput = ctrl.State.ControlSignal
			if err := h.t.Put(h.pidOutput); err != nil {
				logx.S.Errorf("%v", err)
				return
			}
			logx.S.Debugf("cv: %v, sv: %v, pid_out: %v", temp.Temp, float64(PARA.Sv)/10, h.pidOutput)
			prev = temp.Time
			<-ticker.C
		} else {
			logx.S.Warnf("cv not change")
			time.Sleep(freq)
		}
	}
}

// Output 当前 PID 输出。
func (h *Handle) Output() float64 {
	return h.pidOutput
}

// Stop 停止 PID。
func (h *Handle) Stop() {
	if h.Running && h.pidProc != nil {
		logx.S.Infof("Sending quit signal to PID")
		h.pidProc.t.Stop()
		h.Running = false
		h.pidProc = nil
	}
}

// StartPIDServer 初始化并启动 PID 服务。
func StartPIDServer(ctx context.Context, cfg *Config, cli *redis.Client) {
	v := NewValve(cfg.PID.CvChannel, svChannel, cli)
	handle := NewHandle(cfg, v)
	logx.S.Debugf("pid config: %+v", cfg.PID)
	handle.Start()
}
