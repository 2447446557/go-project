package tr_dts

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 26
	code        = "tr_dts"
	name        = "三相电能表"
	description = ""
)

type Stt struct {
	channel string

	Ua float32 `json:"ua"`             //
	Ub float32 `json:"ub"`             //
	Uc float32 `json:"uc"`             //
	Ia float32 `json:"ia"`             //
	Ib float32 `json:"ib"`             //
	Ic float32 `json:"ic"`             //
	P  float32 `json:"p"value:"总有功功率"` // 总有功功率
	Eq float32 `json:"eq"value:"无功电能"` // 无功电能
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
	return []string{"ua", "ub", "uc", "ia", "ib", "ic", "p", "eq"}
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

		"ua": s.Ua,
		"ub": s.Ub,
		"uc": s.Uc,
		"ia": s.Ia,
		"ib": s.Ib,
		"ic": s.Ic,
		"p":  s.P,
		"eq": s.Eq,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.Ua,
		s.Ub,
		s.Uc,
		s.Ia,
		s.Ib,
		s.Ic,
		s.P,
		s.Eq,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {

	s.Ua = tools.GetRandFloat32(200, 240)                                                                 // TODO: 需要根据实际情况调整上下限
	s.Ub = tools.GetRandFloat32(200, 240)                                                                 // TODO: 需要根据实际情况调整上下限
	s.Uc = tools.GetRandFloat32(200, 240)                                                                 // TODO: 需要根据实际情况调整上下限
	s.Ia = tools.GetRandFloat32(0, 20)                                                                    // TODO: 需要根据实际情况调整上下限
	s.Ib = tools.GetRandFloat32(0, 20)                                                                    // TODO: 需要根据实际情况调整上下限
	s.Ic = tools.GetRandFloat32(0, 20)                                                                    // TODO: 需要根据实际情况调整上下限
	s.P = tools.ToFixedFloat32(float64((s.Ua*s.Ia+s.Ub*s.Ib+s.Uc*s.Ic)*(0.9+0.1*rand.Float32())/1000), 3) // TODO: 需要根据实际情况调整上下限
	s.Eq = tools.GetRandFloat32(200, 200000)                                                              // TODO: 需要根据实际情况调整上下限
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
