package tr_gzyh_ac360

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 84
	code        = "tr_gzyh_ac360"
	name        = "广州亚禾分体空调"
	description = ""
)

type Stt struct {
	channel string
	Md      int     `json:"md" value:"0：制冷；1：制热"`
	Ste     float32 `json:"ste" value:"空调设定温度，单位：摄氏度"`
	Fc      int     `json:"fc" value:"空调风速 1 自动 0：自动"`
	Rly     int     `json:"rly" value:"主继电器开断控制 0 断 1 开"`
	St      int     `json:"st" value:"空调开关机状态 0：停止；1：正常；1000：运行； 9000停用"`
	Ep      float32 `json:"ep" value:"电能：总有功电能（总用电量）（从出厂开始，累积的用电量，原则上不能清零）"`
	Te      float32 `json:"te" value:"室内温度、环境温度，单位：摄氏度"`
	Hum     float32 `json:"hum" value:"湿度"`
	Ua      float32 `json:"ua" value:"A相电压，单位：V"`
	Ub      float32 `json:"ub" value:"B相电压，单位：V"`
	Uc      float32 `json:"uc" value:"C相电压，单位：V"`
	Ia      float32 `json:"ia" value:"A相电流，单位：A"`
	Ib      float32 `json:"ib" value:"B相电流，单位：A"`
	Ic      float32 `json:"ic" value:"C相电流，单位：A"`
	Q       float32 `json:"q" value:"无功功率"`
	Alm     float32 `json:"alm" value:"报警"`
	l       *tools.Linear
}

// 返回数据
func (s *Stt) Info() *define.Label {
	// 结构体Tag写进g.Map
	var u Stt
	t := reflect.TypeOf(u)
	des := g.Map{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Tag.Get("json") != "" {
			des[sf.Tag.Get("json")] = sf.Tag.Get("value")
		}
	}
	return &define.Label{
		ID:          id,
		Code:        code,
		Name:        name,
		FieldNumber: len(s.Fields()),
		Description: description,
		Detail:      des,
	}
}

type Ctrl struct {
}

// 返回Ctrl数据
func (c *Ctrl) Info() *define.Label {
	return &define.Label{}
}

func NewChannel(channel string, sv int, max, sa float64, t time.Time) *Stt {

	stt := &Stt{
		channel: channel,
		Ste:     tools.ToFixedFloat32(22+3*rand.Float64(), 2),
		Te:      tools.ToFixedFloat32(24+4*rand.Float64(), 2),
		l: tools.NewLinearGen(
			time.Date(2022, 3, 29, 0, 0, 0, 0, time.Local),
			time.Date(2023, 3, 29, 0, 0, 0, 0, time.Local),
			0,
			max+sa),
	}
	//stt.ep = tools.ToFixedFloat32(stt.l.CalcY(t), 2)
	return stt
}
func (s *Stt) Channel() string {
	return s.channel
}
func (s *Stt) Fields() []string {
	return []string{"st", "md", "ste", "te", "fc", "rly", "cprst1", "ep", "u", "i", "p", "pf"}
}
func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time": now,
		"st":   s.St,
		"md":   s.Md,
		"ste":  s.Ste,
		"te":   s.Te,
		"fc":   s.Fc,
		"rly":  s.Rly,
		"ep":   s.Ep,
		"hum":  s.Hum,
		"ua":   s.Ua,
		"ub":   s.Ub,
		"uc":   s.Uc,
		"ia":   s.Ia,
		"ib":   s.Ib,
		"ic":   s.Ic,
		"q":    s.Q,
		"alm":  s.Alm,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Md,
		s.Ste,
		s.Te,
		s.Fc,
		s.Rly,
		s.Ep,
		s.Hum,
		s.Ua,
		s.Ub,
		s.Uc,
		s.Ia,
		s.Ib,
		s.Ic,
		s.Q,
		s.Alm,
	}
}
func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据

	s.St = on
	switch s.St {
	case 9000:

	case 1000:
		if s.Md == 0 {
			//制冷运行
			s.Ep = tools.ToFixedFloat32(s.l.CalcY(now), 2)
		} else if s.Md == 1 {
			//制热运行
			s.Ep = tools.ToFixedFloat32(s.l.CalcY(now), 2)
		}
	default: //关机
		s.St = 0
	}

}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                     //TODO：应该枚举范围内，随机选择一个
	s.Md = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Fc = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Rly = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Ste = tools.GetRandFloat32(10, 25)    //TODO：应该枚举范围内，随机选择一个
	s.Te = tools.GetRandFloat32(10, 35)     //TODO：应该枚举范围内，随机选择一个
	s.Ep = tools.GetRandFloat32(200, 20000) // TODO: 需要根据实际情况调整上下限
}

func (s *Stt) OneShot(on int, now time.Time) map[string]interface{} {
	s.simulate(on, now)
	return s.retMap(now)
}
func (s *Stt) OneFake(on int, now time.Time) []interface{} {
	//随机假数据
	s.rand(now)
	return s.retInterface(now)
}

// OneFakeMap 返回map型假数据
func (s *Stt) OneFakeMap(on int, now time.Time) map[string]interface{} {
	//随机假数据
	s.rand(now)
	return s.retMap(now)
}
