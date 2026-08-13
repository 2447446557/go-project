package tr_dds

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 45
	code        = "tr_dds"
	name        = "单相电能表"
	description = ""
)

type Stt struct {
	channel string

	U  float32 `json:"u" value:"电压V"`
	I  float32 `json:"i" value:"电流A"`
	P  float32 `json:"p" value:"瞬时有功"`
	Q  float32 `json:"q" value:"瞬时无功"`
	S  float32 `json:"s" value:"瞬时视在功率"`
	Pf float32 `json:"pf" value:"功率因数"`
	F  float32 `json:"f" value:"频率"`
	Eq float32 `json:"eq" value:"有功电能"`
	l  *tools.Linear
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
	return stt
}

func (s *Stt) Channel() string {
	return s.channel
}

func (s *Stt) Fields() []string {
	return []string{"u", "i", "p", "q", "s", "pf", "f", "eq"}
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

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"u":  s.U,
		"i":  s.I,
		"p":  s.P,
		"q":  s.Q,
		"s":  s.S,
		"pf": s.Pf,
		"f":  s.F,
		"eq": s.Eq,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.U,
		s.I,
		s.P,
		s.Q,
		s.S,
		s.Pf,
		s.F,
		s.Eq,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	rand.Seed(now.UnixNano())
	s.U = tools.GetRandFloat32(200, 240)                                            // TODO: 需要根据实际情况调整上下限
	s.I = tools.GetRandFloat32(0, 20)                                               // TODO: 需要根据实际情况调整上下限
	s.P = tools.ToFixedFloat32(float64((s.U*s.I)*(0.9+0.1*rand.Float32())/1000), 3) // TODO: 需要根据实际情况调整上下限
	s.Q = tools.GetRandFloat32(0, 3)
	s.Pf = tools.GetRandFloat32(0, 5)
	s.F = tools.GetRandFloat32(48, 51)
	s.Eq = tools.GetRandFloat32(200, 200000) // TODO: 需要根据实际情况调整上下限
}

//OneShot 返回map型模拟数据
func (s *Stt) OneShot(on int, now time.Time) map[string]interface{} {
	s.simulate(on, now)
	return s.retMap(now)
}

//OneFake 返回数组型假数据
func (s *Stt) OneFake(on int, now time.Time) []interface{} {
	//随机假数据
	s.rand(now)
	return s.retInterface(now)
}

//OneFakeMap 返回map型假数据
func (s *Stt) OneFakeMap(on int, now time.Time) map[string]interface{} {
	//随机假数据
	s.rand(now)
	return s.retMap(now)
}
