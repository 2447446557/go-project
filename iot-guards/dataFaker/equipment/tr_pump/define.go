package tr_pump

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 2
	code        = "tr_pump"
	name        = "循环泵"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st"value:"0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用"` // 0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
	Rt      int     `json:"rt"value:"运行时间"`                                                                                                                                                                       // 运行时间
	P       float32 `json:"p"value:"功率"`                                                                                                                                                                          // 功率
	F       float32 `json:"f"value:"频率"`                                                                                                                                                                          // 频率
	U       float32 `json:"u"value:"电压"`                                                                                                                                                                          // 电压
	I       float32 `json:"i"value:"电流"`                                                                                                                                                                          // 电流
	Fw      float32 `json:"fw"value:"流量"`                                                                                                                                                                         // 流量
	Alm_    float32 `json:"alm_"value:"报警状态"`                                                                                                                                                                     // 报警状态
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
	return []string{"st", "rt", "p", "f", "u", "i", "fw", "alm_"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{

		"st":   s.St,
		"rt":   s.Rt,
		"p":    s.P,
		"f":    s.F,
		"u":    s.U,
		"i":    s.I,
		"fw":   s.Fw,
		"alm_": s.Alm_,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Rt,
		s.P,
		s.F,
		s.U,
		s.I,
		s.Fw,
		s.Alm_,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                    //TODO：应该枚举范围内，随机选择一个
	s.Rt = rand.Intn(2)                    //TODO：应该枚举范围内，随机选择一个
	s.P = tools.GetRandFloat32(15, 110)    //
	s.F = tools.GetRandFloat32(25, 50)     //
	s.U = tools.GetRandFloat32(100, 230)   //
	s.I = s.P * 1000 / s.U                 //
	s.Fw = tools.GetRandFloat32(100, 3000) //
	s.Alm_ = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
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
