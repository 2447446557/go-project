package tr_gzyh_fcc

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 83
	code        = "tr_gzyh_fcc"
	name        = "广州亚禾-风机盘管温控器"
	description = ""
)

type Stt struct {
	channel          string
	St               int     `json:"st"value:"运行状态，0：停止、1：运行、2：防冻"`            // st：运行状态，0：停止、1：运行、2：防冻
	Fc               int     `json:"fc"value:"风速，0：高速、1：中速、2：低速、3：自动"`         // fc：风速，0：高速、1：中速、2：低速、3：自动
	Md               int     `json:"md"value:"模式，1：制冷、2：制热、3：送风"`              // md：模式，1：制冷、2：制热、3：送风
	Ste              float32 `json:"ste"value:"温度设定值，浮点数（1位小数）"`               // ste：设定温度，浮点数（1位小数）
	Te               float32 `json:"te"value:"室内温度，浮点数（1位小数）"`                 // te：室内温度，浮点数（1位小数）
	Ls               int     `json:"ls"value:"锁定状态，0：未锁定、1：锁定所有"`              // ls：锁定状态，0：未锁定、1：锁定所有
	Af               int     `json:"af"value:"防冻状态（暂未使用），0：关、1：开"`             // af：防冻状态（暂未使用），0：关、1：开
	RtFcAutoMinute   int     `json:"rt_fc_auto_minute" value:"累计自动运行时间(分钟)"`   // rt_fc_auto_minute: 累计自动运行时间(分钟)
	RtFcLowerMinute  int     `json:"rt_fc_lower_minute" value:"累计低速运行时间(分钟)"`  // rt_fc_lower_minute: 累计自动运行时间(分钟)
	RtFcMiddleMinute int     `json:"rt_fc_middle_minute" value:"累计中速运行时间(分钟)"` // rt_fc_middle_minute: 累计中速运行时间(分钟)
	RtFcHighMinute   int     `json:"rt_fc_high_minute" value:"累计高速运行时间(分钟)"`   // rt_fc_high_minute: 累计高速运行时间(分钟)
	l                *tools.Linear
}

type Ctrl struct {
	St int     `json:"st"value:"开关，0：停止、1：启动"`                //开关
	Cm int     `json:"cm"value:"设置模式，1：制冷、2：制热、3：送风"`         //设置模式
	Ws int     `json:"ws"value:"设置风速，1：低风速、2：中风速、3：高风速、4：自动"` //设置风速
	Te float32 `json:"te"value:"设置温度，浮点数（1位小数）"`              //设置温度
}

func (c *Ctrl) Fields() []string {
	return []string{"st", "cm", "ws", "te"}
}

// 返回Ctrl数据
func (c *Ctrl) Info() *define.Label {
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

// 返回Stt数据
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
	return []string{"st", "fc", "md", "ste", "te", "ls", "af"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{

		"st":                  s.St,
		"fc":                  s.Fc,
		"md":                  s.Md,
		"ste":                 s.Ste,
		"te":                  s.Te,
		"ls":                  s.Ls,
		"af":                  s.Af,
		"rt_fc_auto_minute":   s.RtFcAutoMinute,
		"rt_fc_lower_minute":  s.RtFcLowerMinute,
		"rt_fc_middle_minute": s.RtFcMiddleMinute,
		"rt_fc_high_minute":   s.RtFcHighMinute,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Fc,
		s.Md,
		s.Ste,
		s.Te,
		s.Ls,
		s.Af,
		s.RtFcAutoMinute,
		s.RtFcLowerMinute,
		s.RtFcMiddleMinute,
		s.RtFcHighMinute,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                            // st：运行状态，0：停止、1：运行、2：防冻
	s.Fc = rand.Intn(4)                            // fc：风速，0：高速、1：中速、2：低速、3：自动
	s.Md = tools.GetRandInt(1, 3)                  // md：模式，1：制冷、2：制热、3：送风
	s.Ste = tools.GetToFixedRandFloat32(20, 28, 1) // ste：设定温度，浮点数（1位小数）
	s.Te = tools.GetToFixedRandFloat32(10, 30, 1)  // te：室内温度，浮点数（1位小数）
	s.Ls = rand.Intn(2)                            // ls：锁定状态，0：未锁定、1：锁定所有
	s.Af = rand.Intn(2)                            // af：防冻状态（暂未使用），0：关、1：开
}

// OneShot 返回map型模拟数据
func (s *Stt) OneShot(on int, now time.Time) map[string]interface{} {
	s.simulate(on, now)
	return s.retMap(now)
}

// OneFake 返回数组型假数据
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
