package tr_gzyh_smartsocket

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 85
	code        = "tr_gzyh_smartsocket"
	name        = "广州亚禾智能插座"
	description = ""
)

type Stt struct {
	channel  string
	U        float32 `json:"u" value:"电压，单位：V"`
	I        float32 `json:"i" value:"电流，单位：A"`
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
		"u":         s.U,
		"i":         s.I,
		"p":         s.P,
		"ep":        s.Ep,
		"rt_minute": s.RtMinute,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.U,
		s.I,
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
