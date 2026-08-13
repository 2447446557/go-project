package tr_achp

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"math/rand"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

var (
	id          = 69
	code        = "tr_acho"
	name        = "风冷热泵"
	description = ""
)

type Stt struct {
	channel string
	Sc      int     `json:"sc"value:"通讯状态"`                                                                                                                                                                       // 通讯状态
	Md_     int     `json:"md_"value:"运行模式"`                                                                                                                                                                      // 运行模式
	St      int     `json:"st"value:"0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用"` // 0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
	St_     int     `json:"st_"value:"运行状态"`                                                                                                                                                                      // 运行状态
	Alm_    int     `json:"alm_"value:"报警状态"`                                                                                                                                                                     // 报警状态
	Rt_     float32 `json:"rt_"value:"运行时间"`                                                                                                                                                                      // 运行时间
	Rt      float32 `json:"rt"value:"运行时间"`                                                                                                                                                                       // 运行时间
	Ecw     float32 `json:"ecw"value:"冷冻入口温度(温度传感器)"`                                                                                                                                                             // 冷冻入口温度(温度传感器)
	Lcw     float32 `json:"lcw"value:"冷冻水出口温度(温度传感器)"`                                                                                                                                                            // 冷冻水出口温度(温度传感器)
	Deml_   float32 `json:"deml_"value:"负荷限制"`                                                                                                                                                                    // 负荷限制
	Kw_     float32 `json:"kw_"value:"电机功率百分比"`                                                                                                                                                                   // 电机功率百分比
	Ecp     float32 `json:"ecp"value:"冷冻水入口压力"`                                                                                                                                                                   // 冷冻水入口压力
	Lcp     float32 `json:"lcp"value:"冷冻水出口压力"`                                                                                                                                                                   // 冷冻水出口压力
	Cop     float32 `json:"cop"value:"能效比"`                                                                                                                                                                       // 能效比
	The     float32 `json:"the"value:"平均运行电流"`                                                                                                                                                                    // 平均运行电流
	Md      int     `json:"md"value:"工作模式 0 制冷 1制热"`                                                                                                                                                              // 工作模式 0 制冷 1制热
	P       float32 `json:"p"value:"功率"`                                                                                                                                                                          // 功率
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
	return []string{"sc", "md_", "st", "st_", "alm_", "rt_", "rt", "ecw", "lcw", "deml_", "kw_", "ecp", "lcp", "cop", "the", "md", "p"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":  now,
		"sc":    s.Sc,
		"md_":   s.Md_,
		"st":    s.St,
		"st_":   s.St_,
		"alm_":  s.Alm_,
		"rt_":   s.Rt_,
		"rt":    s.Rt,
		"ecw":   s.Ecw,
		"lcw":   s.Lcw,
		"deml_": s.Deml_,
		"kw_":   s.Kw_,
		"ecp":   s.Ecp,
		"lcp":   s.Lcp,
		"cop":   s.Cop,
		"the":   s.The,
		"md":    s.Md,
		"p":     s.P,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.Sc,
		s.Md_,
		s.St,
		s.St_,
		s.Alm_,
		s.Rt_,
		s.Rt,
		s.Ecw,
		s.Lcw,
		s.Deml_,
		s.Kw_,
		s.Ecp,
		s.Lcp,
		s.Cop,
		s.The,
		s.Md,
		s.P,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.Sc = rand.Intn(2)                       //TODO：应该枚举范围内，随机选择一个
	s.Md_ = rand.Intn(2)                      // TODO: 需要根据实际情况调整上下限
	s.St = rand.Intn(2)                       //TODO：应该枚举范围内，随机选择一个
	s.St_ = rand.Intn(2)                      //TODO：应该枚举范围内，随机选择一个
	s.Alm_ = rand.Intn(2)                     //TODO：应该枚举范围内，随机选择一个
	s.Rt_ = tools.GetRandFloat32(10, 20000)   //TODO：应该枚举范围内，随机选择一个
	s.Rt = tools.GetRandFloat32(10, 20000)    //TODO：应该枚举范围内，随机选择一个
	s.Ecw = tools.GetRandFloat32(12, 14)      //
	s.Lcw = tools.GetRandFloat32(8, 10)       //
	s.Deml_ = tools.GetRandFloat32(0.7, 0.95) //
	s.Kw_ = tools.GetRandFloat32(40, 101)     //
	s.Ecp = tools.GetRandFloat32(1000, 1200)  //
	s.Lcp = tools.GetRandFloat32(900, 1050)   //
	s.Cop = tools.GetRandFloat32(3.5, 5.5)    //
	s.The = s.P / 380 / 0.9                   //
	s.Md = rand.Intn(2)                       // TODO: 需要根据实际情况调整上下限
	s.P = tools.GetRandFloat32(200, 500)      //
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
