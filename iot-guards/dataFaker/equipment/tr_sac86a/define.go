package tr_sac86a

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 33
	code        = "tr_sac86a"
	name        = "分体空调智能控制器（调温）"
	description = ""
)

type Stt struct {
	channel string
	Md      int     `json:"md" value:"0：制冷；1：制热"`
	Ste     float32 `json:"ste" value:"空调设定温度，单位：摄氏度"`
	Fc      int     `json:"fc" value:"空调风速 1 自动 0：自动"`
	Rly     int     `json:"rly" value:"主继电器开断控制 0 断 1 开"`
	Cprst1  int     `json:"cprst_1" value:"压缩机运行状态 0 关机; 1 待机(压缩机未运行)；2 运行（压缩机运行）"`
	St      int     `json:"st" value:"空调开关机状态 0：停止；1：正常；1000：运行； 9000停用"`
	Ep      float32 `json:"ep" value:"电能：总有功电能（总用电量）（从出厂开始，累积的用电量，原则上不能清零）"`
	U       float32 `json:"u" value:"电压，单位：V"`
	I       float32 `json:"i" value:"电流（总），单位：A"`
	P       float32 `json:"p" value:"功率（总），单位：W"`
	Pf      float32 `json:"pf" value:"功率因数"`
	Te      float32 `json:"te" value:"室内温度、环境温度，单位：摄氏度"`
	Od      float32 `json:"od" value:"开度"`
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
		Ste:     tools.ToFixedFloat32(22+3*rand.Float64(), 2),
		U:       tools.ToFixedFloat32(220+20*rand.Float64(), 2),
		Te:      tools.ToFixedFloat32(24+4*rand.Float64(), 2),
		Od:      tools.ToFixedFloat32(45+4*rand.Float64(), 2),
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
		"time":   now,
		"st":     s.St,
		"md":     s.Md,
		"ste":    s.Ste,
		"te":     s.Te,
		"fc":     s.Fc,
		"rly":    s.Rly,
		"cprst1": s.Cprst1,
		"ep":     s.Ep,
		"u":      s.U,
		"i":      s.I,
		"p":      s.P,
		"pf":     s.Pf,
		"od":     s.Od,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Md,
		s.Ste,
		s.Te,
		s.Fc,
		s.Rly,
		s.Cprst1,
		s.Ep,
		s.U,
		s.I,
		s.P,
		s.Pf,
		s.Od,
	}
}
func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据

	s.St = on
	switch s.St {
	case 9000:

	case 1000:
		if s.Md == 0 {
			//制冷运行
			s.Ep = tools.ToFixedFloat32(s.l.CalcY(now), 2)
			s.I = tools.ToFixedFloat32(16*rand.Float64(), 3)
			s.P = tools.ToFixedFloat32(7*rand.Float64(), 3)
			s.Pf = tools.ToFixedFloat32(0.89+rand.Float64()*0.1, 4)
		} else if s.Md == 1 {
			//制热运行
			s.Ep = tools.ToFixedFloat32(s.l.CalcY(now), 2)
			s.I = tools.ToFixedFloat32(16*rand.Float64(), 3)
			s.P = tools.ToFixedFloat32(7*rand.Float64(), 3)
			s.Pf = tools.ToFixedFloat32(0.89+rand.Float64()*0.1, 4)
		}
	default: //关机
		s.Pf = 0
		s.P = 0
		s.I = 0
		s.St = 0
	}

}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                     //TODO：应该枚举范围内，随机选择一个
	s.Md = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Fc = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Rly = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Ste = tools.GetRandFloat32(10, 25)    //TODO：应该枚举范围内，随机选择一个
	s.Te = tools.GetRandFloat32(10, 35)     //TODO：应该枚举范围内，随机选择一个
	s.Ep = tools.GetRandFloat32(200, 20000) // TODO: 需要根据实际情况调整上下限
	s.U = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.I = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.P = tools.GetRandFloat32(0, 1000)     // TODO: 需要根据实际情况调整上下限
	s.Pf = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Od = tools.GetRandFloat32(10, 90)     // TODO: 需要根据实际情况调整上下限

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

//OneFakeMap 返回map型假数据
func (s *Stt) OneFakeMap(on int, now time.Time) map[string]interface{} {
	//随机假数据
	s.rand(now)
	return s.retMap(now)
}
