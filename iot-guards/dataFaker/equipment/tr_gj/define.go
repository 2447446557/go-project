package tr_gj

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 15
	code        = "tr_gj"
	name        = "冷热量计"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st"value:"运行状态"`       // 运行状态
	H       float32 `json:"h"value:"累计热量值（单位gj）"` // 累计热量值（单位gj）
	C       float32 `json:"c"value:"累计冷量值（单位gj）"` // 累计冷量值（单位gj）
	Tein    float32 `json:"tein"value:"入口温度"`     // 入口温度
	Teout   float32 `json:"teout"value:"出口温度"`    // 出口温度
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
	return []string{"st", "h", "c", "tein", "teout"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":  now,
		"st":    s.St,
		"h":     s.H,
		"c":     s.C,
		"tein":  s.Tein,
		"teout": s.Teout,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.H,
		s.C,
		s.Tein,
		s.Teout,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                    //TODO：应该枚举范围内，随机选择一个
	s.H = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.C = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Tein = tools.GetRandFloat32(30, 50)  // TODO: 需要根据实际情况调整上下限
	s.Teout = tools.GetRandFloat32(20, 40) // TODO: 需要根据实际情况调整上下限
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
