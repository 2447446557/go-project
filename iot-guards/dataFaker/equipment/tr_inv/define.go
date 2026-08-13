package tr_inv

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 18
	code        = "tr_inv"
	name        = "变频器"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st"value:"运行状态"`  // 运行状态
	Sw      int     `json:"sw"value:"状态字"`   // 状态字
	P       float32 `json:"p"value:"功率"`     // 功率
	F       float32 `json:"f"value:"频率"`     // 频率
	V       float32 `json:"v"value:"电压"`     // 电压
	I       float32 `json:"i"value:"电流"`     // 电流
	Ep      float32 `json:"ep"value:"电量"`    // 电量
	Ec      int     `json:"ec"value:"错误状态码"` // 错误状态码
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
	return []string{"st", "sw", "p", "f", "v", "i", "ep", "ec"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{

		"st": s.St,
		"sw": s.Sw,
		"p":  s.P,
		"f":  s.F,
		"v":  s.V,
		"i":  s.I,
		"ep": s.Ep,
		"ec": s.Ec,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Sw,
		s.P,
		s.F,
		s.V,
		s.I,
		s.Ep,
		s.Ec,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                 //TODO：应该枚举范围内，随机选择一个
	s.Sw = rand.Intn(2)                 //TODO：应该枚举范围内，随机选择一个
	s.P = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.F = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.V = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.I = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Ep = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Ec = rand.Intn(1000)              // TODO: 需要根据实际情况调整上下限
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
