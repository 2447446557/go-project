package tr_o2

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 48
	code        = "tr_o2"
	name        = "氧气传感器"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st" value:"运行状态"`   // 运行状态
	Per     float32 `json:"per" value:"浓度百分比"` // 浓度百分比
	l       *tools.Linear
}

// 返回数据
func (s *Stt) Info() *define.Label {
	// 结构体Tag写进g.Map
	t := reflect.TypeOf(*s)
	des := g.Map{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Tag.Get("json") != "" {
			des[sf.Tag.Get("json")] = sf.Tag.Get("value")
		}
	}

	var c Ctrl
	cInfo := c.Info()
	return &define.Label{
		ID:              id,
		Code:            code,
		Name:            name,
		FieldNumber:     len(s.Fields()),
		Description:     description,
		Detail:          des,
		CtrlFieldNumber: cInfo.CtrlFieldNumber,
		CtrlDetail:      cInfo.CtrlDetail,
	}
}

type Ctrl struct {
}

func (c *Ctrl) Fields() []string {
	return []string{}
}

// 返回Ctrl数据
func (c *Ctrl) Info() *define.Label {
	// 结构体Tag写进g.Map
	t := reflect.TypeOf(*c)
	des := g.Map{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Tag.Get("json") != "" {
			des[sf.Tag.Get("json")] = sf.Tag.Get("value")
		}
	}

	return &define.Label{
		ID:              id,
		Code:            code,
		Name:            name,
		Description:     description,
		Detail:          des,
		CtrlFieldNumber: len(c.Fields()),
		CtrlDetail:      des,
	}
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
	return []string{"st", "per"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"st":  s.St,
		"per": s.Per,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Per,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                  //TODO：应该枚举范围内，随机选择一个
	s.Per = tools.GetRandFloat32(16, 25) // TODO: 需要根据实际情况调整上下限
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

//OneFake 返回map型假数据
func (s *Stt) OneFakeMap(on int, now time.Time) map[string]interface{} {
	//随机假数据
	s.rand(now)
	return s.retMap(now)
}
