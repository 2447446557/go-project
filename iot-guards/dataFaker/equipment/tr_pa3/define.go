package tr_pa3

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 22
	code        = "tr_pa3"
	name        = "三相数显电流表"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st" value:"运行状态"` // 状态
	Ia      float32 `json:"ia" value:"A相电流"` // IA
	Ib      float32 `json:"ib" value:"B相电流"` // IB
	Ic      float32 `json:"ic" value:"C相电流"` // IC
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
	return []string{"st", "ia", "ib", "ic"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{

		"st": s.St,
		"ia": s.Ia,
		"ib": s.Ib,
		"ic": s.Ic,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Ia,
		s.Ib,
		s.Ic,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                 //TODO：应该枚举范围内，随机选择一个
	s.Ia = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Ib = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Ic = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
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
