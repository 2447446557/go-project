package tr_soft

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 53
	code        = "tr_soft"
	name        = "软启动器"
	description = ""
)

type Stt struct {
	channel  string
	St       int     `json:"st"value:"运行状态"`          // 运行状态
	U        float32 `json:"u"value:"电压"`             // 电压
	I        float32 `json:"i"value:"电流"`             // 电流
	Pf       float32 `json:"pf"value:"功率"`            // 功率
	Rt       int     `json:"rt"value:"运行时间"`          // 运行时间
	StStatus int     `json:"st_status"value:"软驱设定状态"` // 软驱设定状态
	Ec       string  `json:"ec"value:"错误代码"`          // 错误代码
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
	return stt
}

func (s *Stt) Channel() string {
	return s.channel
}

func (s *Stt) Fields() []string {
	return []string{"st", "u", "i", "pf", "rt", "st_status", "ec"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{

		"st":        s.St,
		"u":         s.U,
		"i":         s.I,
		"pf":        s.Pf,
		"rt":        s.Rt,
		"st_status": s.StStatus,
		"ec":        s.Ec,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.U,
		s.I,
		s.Pf,
		s.Rt,
		s.StStatus,
		s.Ec,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                   //TODO：应该枚举范围内，随机选择一个
	s.U = tools.GetRandFloat32(210, 230)  //
	s.I = tools.GetRandFloat32(210, 230)  //
	s.Pf = tools.GetRandFloat32(210, 230) //
	s.Rt = rand.Intn(210)                 //
	s.StStatus = rand.Intn(2)             //
	s.Ec = string(rand.Intn(210))         //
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
