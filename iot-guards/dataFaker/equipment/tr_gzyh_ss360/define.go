package tr_gzyh_ss360

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 87
	code        = "tr_gzyh_ss360"
	name        = "广州亚禾开水控制器"
	description = ""
)

type Stt struct {
	channel  string
	Ua       float32 `json:"ua" value:"A相电压，单位：V"`
	Ub       float32 `json:"ub" value:"B相电压，单位：V"`
	Uc       float32 `json:"uc" value:"C相电压，单位：V"`
	Ia       float32 `json:"ia" value:"A相电流，单位：A"`
	Ib       float32 `json:"ib" value:"B相电流，单位：A"`
	Ic       float32 `json:"ic" value:"C相电流，单位：A"`
	P        float32 `json:"p" value:"功率"`
	St       int     `json:"st" value:"状态 0 关 1 开"`
	Ep       float32 `json:"ep" value:"用电量"`
	RtMinute float32 `json:"rt_minute" value:"累计运行时长(分钟)"`
	l        *tools.Linear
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
		"time":      now,
		"st":        s.St,
		"ua":        s.Ua,
		"ub":        s.Ub,
		"uc":        s.Uc,
		"ia":        s.Ia,
		"ib":        s.Ib,
		"ic":        s.Ic,
		"p":         s.P,
		"ep":        s.Ep,
		"rt_minute": s.RtMinute,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Ua,
		s.Ub,
		s.Uc,
		s.Ia,
		s.Ib,
		s.Ic,
		s.P,
		s.Ep,
		s.RtMinute,
	}
}
func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据

	s.St = on
	switch s.St {
	case 9000:

	case 1000:

	default: //关机
		s.St = 0
	}

}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                     //TODO：应该枚举范围内，随机选择一个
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
