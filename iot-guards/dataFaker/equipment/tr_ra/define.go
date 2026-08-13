package tr_ra

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 1
	code        = "tr_ra"
	name        = "制冷机组"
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
	Ecw_    float32 `json:"ecw_"value:"冷冻入口温度(Modbus 通讯读)"`                                                                                                                                                       // 冷冻入口温度(Modbus 通讯读)
	Ecw     float32 `json:"ecw"value:"冷冻入口温度(温度传感器)"`                                                                                                                                                             // 冷冻入口温度(温度传感器)
	Lcw_    float32 `json:"lcw_"value:"冷冻水出口温度(Modbus 通讯读)"`                                                                                                                                                      // 冷冻水出口温度(Modbus 通讯读)
	Lcw     float32 `json:"lcw"value:"冷冻水出口温度(温度传感器)"`                                                                                                                                                            // 冷冻水出口温度(温度传感器)
	Ert_    float32 `json:"ert_"value:"蒸发温度"`                                                                                                                                                                     // 蒸发温度
	Erp_    float32 `json:"erp_"value:"蒸发压力"`                                                                                                                                                                     // 蒸发压力
	Ecdw_   float32 `json:"ecdw_"value:"冷却水入口温度(Modbus 通讯读)"`                                                                                                                                                     // 冷却水入口温度(Modbus 通讯读)
	Ecdw    float32 `json:"ecdw"value:"冷却水入口温度(温度传感器)"`                                                                                                                                                           // 冷却水入口温度(温度传感器)
	Lcdw_   float32 `json:"lcdw_"value:"冷却水出口温度"`                                                                                                                                                                 // 冷却水出口温度
	Lcdw    float32 `json:"lcdw"value:"冷却水入口温度(温度传感器)"`                                                                                                                                                           // 冷却水入口温度(温度传感器)
	Crt_    float32 `json:"crt_"value:"冷凝温度"`                                                                                                                                                                     // 冷凝温度
	Crp_    float32 `json:"crp_"value:"冷凝压力"`                                                                                                                                                                     // 冷凝压力
	Deml_   float32 `json:"deml_"value:"负荷限制"`                                                                                                                                                                    // 负荷限制
	Kw_     float32 `json:"kw_"value:"电机功率百分比"`                                                                                                                                                                   // 电机功率百分比
	Ecp     float32 `json:"ecp"value:"冷冻水入口压力"`                                                                                                                                                                   // 冷冻水入口压力
	Lcp     float32 `json:"lcp"value:"冷冻水出口压力"`                                                                                                                                                                   // 冷冻水出口压力
	Ecdp    float32 `json:"ecdp"value:"冷却水入口压力"`                                                                                                                                                                  // 冷却水入口压力
	Lcdp    float32 `json:"lcdp"value:"冷却水出口压力"`                                                                                                                                                                  // 冷却水出口压力
	Cprst1  int     `json:"cprst1"value:"压缩机状态，按位读取、最低位为1#压缩机；0表示关，1标识开"`                                                                                                                                         // 压缩机状态，按位读取、最低位为1#压缩机；0表示关，1标识开
	Cprst2  int     `json:"cprst2"value:"压缩机状态，按位读取、最高位为32#压缩机；0表示关，1标识开"`                                                                                                                                        // 压缩机状态，按位读取、最高位为32#压缩机；0表示关，1标识开
	Cgj     float32 `json:"cgj"value:"预留"`                                                                                                                                                                        // 预留
	Cdgj    float32 `json:"cdgj"value:"预留"`                                                                                                                                                                       // 预留
	Cfr     float32 `json:"cfr"value:"预留"`                                                                                                                                                                        // 预留
	Cdfr    float32 `json:"cdfr"value:"预留"`                                                                                                                                                                       // 预留
	Cfw     float32 `json:"cfw"value:"预留"`                                                                                                                                                                        // 预留
	Cdfw    float32 `json:"cdfw"value:"预留"`                                                                                                                                                                       // 预留
	Cdul    float32 `json:"cdul"value:"冷却水上限"`                                                                                                                                                                    // 冷却水上限
	Cdll    float32 `json:"cdll"value:"冷却水下限"`                                                                                                                                                                    // 冷却水下限
	Cop     float32 `json:"cop"value:"能效比"`                                                                                                                                                                       // 能效比
	The     float32 `json:"the"value:"平均运行电流"`                                                                                                                                                                    // 平均运行电流
	Md      int     `json:"md"value:"工作模式 0 制冷 1制热"`                                                                                                                                                              // 工作模式 0 制冷 1制热
	P       float32 `json:"p"value:"功率"`                                                                                                                                                                          // 功率
	Lcws_   float32 `json:"lcws_"value:"制冷设定温度"`                                                                                                                                                                  // 制冷设定温度
	Lcwr_   float32 `json:"lcwr_"value:"制冷复归温度"`                                                                                                                                                                  // 制冷复归温度
	Lcdws_  float32 `json:"lcdws_"value:"制热设定温度"`                                                                                                                                                                 // 制热设定温度
	Lcdwr_  float32 `json:"lcdwr_"value:"制热复归温度"`                                                                                                                                                                 // 制热复归温度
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
	return []string{"sc", "md_", "st", "st_", "alm_", "rt_", "rt", "ecw_", "ecw", "lcw_", "lcw", "ert_", "erp_", "ecdw_", "ecdw", "lcdw_", "lcdw", "crt_", "crp_", "deml_", "kw_", "ecp", "lcp", "ecdp", "lcdp", "cprst1", "cprst2", "cgj", "cdgj", "cfr", "cdfr", "cfw", "cdfw", "cdul", "cdll", "cop", "the", "md", "p", "lcws_", "lcwr_", "lcdws_", "lcdwr_"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":   now,
		"sc":     s.Sc,
		"md_":    s.Md_,
		"st":     s.St,
		"st_":    s.St_,
		"alm_":   s.Alm_,
		"rt_":    s.Rt_,
		"rt":     s.Rt,
		"ecw_":   s.Ecw_,
		"ecw":    s.Ecw,
		"lcw_":   s.Lcw_,
		"lcw":    s.Lcw,
		"ert_":   s.Ert_,
		"erp_":   s.Erp_,
		"ecdw_":  s.Ecdw_,
		"ecdw":   s.Ecdw,
		"lcdw_":  s.Lcdw_,
		"lcdw":   s.Lcdw,
		"crt_":   s.Crt_,
		"crp_":   s.Crp_,
		"deml_":  s.Deml_,
		"kw_":    s.Kw_,
		"ecp":    s.Ecp,
		"lcp":    s.Lcp,
		"ecdp":   s.Ecdp,
		"lcdp":   s.Lcdp,
		"cprst1": s.Cprst1,
		"cprst2": s.Cprst2,
		"cgj":    s.Cgj,
		"cdgj":   s.Cdgj,
		"cfr":    s.Cfr,
		"cdfr":   s.Cdfr,
		"cfw":    s.Cfw,
		"cdfw":   s.Cdfw,
		"cdul":   s.Cdul,
		"cdll":   s.Cdll,
		"cop":    s.Cop,
		"the":    s.The,
		"md":     s.Md,
		"p":      s.P,
		"lcws_":  s.Lcws_,
		"lcwr_":  s.Lcwr_,
		"lcdws_": s.Lcdws_,
		"lcdwr_": s.Lcdwr_,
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
		s.Ecw_,
		s.Ecw,
		s.Lcw_,
		s.Lcw,
		s.Ert_,
		s.Erp_,
		s.Ecdw_,
		s.Ecdw,
		s.Lcdw_,
		s.Lcdw,
		s.Crt_,
		s.Crp_,
		s.Deml_,
		s.Kw_,
		s.Ecp,
		s.Lcp,
		s.Ecdp,
		s.Lcdp,
		s.Cprst1,
		s.Cprst2,
		s.Cgj,
		s.Cdgj,
		s.Cfr,
		s.Cdfr,
		s.Cfw,
		s.Cdfw,
		s.Cdul,
		s.Cdll,
		s.Cop,
		s.The,
		s.Md,
		s.P,
		s.Lcws_,
		s.Lcwr_,
		s.Lcdws_,
		s.Lcdwr_,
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
	s.Ecw_ = tools.GetRandFloat32(12, 14)     //
	s.Ecw = tools.GetRandFloat32(12, 14)      //
	s.Lcw_ = tools.GetRandFloat32(8, 10)      //
	s.Lcw = tools.GetRandFloat32(8, 10)       //
	s.Ert_ = tools.GetRandFloat32(6, 7)       //
	s.Erp_ = tools.GetRandFloat32(150, 170)   //
	s.Ecdw_ = tools.GetRandFloat32(25, 28)    //
	s.Ecdw = tools.GetRandFloat32(25, 28)     //
	s.Lcdw_ = tools.GetRandFloat32(27, 31)    //
	s.Lcdw = tools.GetRandFloat32(27, 31)     //
	s.Crt_ = tools.GetRandFloat32(28, 33)     //
	s.Crp_ = tools.GetRandFloat32(200, 220)   //
	s.Deml_ = tools.GetRandFloat32(0.7, 0.95) //
	s.Kw_ = tools.GetRandFloat32(40, 101)     //
	s.Ecp = tools.GetRandFloat32(1000, 1200)  //
	s.Lcp = tools.GetRandFloat32(900, 1050)   //
	s.Ecdp = tools.GetRandFloat32(600, 700)   //
	s.Lcdp = tools.GetRandFloat32(500, 600)   //
	s.Cprst1 = rand.Intn(2)                   //
	s.Cprst2 = rand.Intn(2)                   //
	//s.Cgj = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	//s.Cdgj = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	//s.Cfr = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	//s.Cdfr = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	//s.Cfw = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	//s.Cdfw = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Cdul = tools.GetRandFloat32(33, 36)   //
	s.Cdll = tools.GetRandFloat32(20, 222)  //
	s.Cop = tools.GetRandFloat32(3.5, 5.5)  //
	s.The = s.P / 380 / 0.9                 //
	s.Md = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.P = tools.GetRandFloat32(200, 500)    //
	s.Lcws_ = tools.GetRandFloat32(8, 10)   //
	s.Lcwr_ = tools.GetRandFloat32(7, 8)    //
	s.Lcdws_ = tools.GetRandFloat32(40, 45) //
	s.Lcdwr_ = tools.GetRandFloat32(35, 37) //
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
