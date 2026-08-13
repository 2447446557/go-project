package tr_sp_tfsskr840ai

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 31
	code        = "tr_sp_tfsskr840ai"
	name        = "空气源热泵热水机(特定品牌：清华同方，tfsSKR840AI）"
	description = ""
)

type Stt struct {
	channel   string
	St        int     `json:"st"value:"0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用"` // 0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
	Sc        int     `json:"sc"value:"通讯状态"`                                                                                                                                                                       // 通讯状态
	Rt        float32 `json:"rt"value:"机组运行时间"`                                                                                                                                                                     // 机组运行时间
	Md_       int     `json:"md_"value:"机组状态"`                                                                                                                                                                      // 机组状态
	Alm_      int     `json:"alm_"value:"机组故障指示"`                                                                                                                                                                   // 机组故障指示
	Csst_     int     `json:"csst_"value:"模块除霜运行_1"`                                                                                                                                                                // 模块除霜运行_1
	Fdst_     int     `json:"fdst_"value:"防冻运行"`                                                                                                                                                                    // 防冻运行
	St_       int     `json:"st_"value:"运行模式"`                                                                                                                                                                      // 运行模式
	Pust_     int     `json:"pust_"value:"水泵状态"`                                                                                                                                                                    // 水泵状态
	Ephst_    int     `json:"ephst_"value:"电加热状态"`                                                                                                                                                                  // 电加热状态
	Infa_     int     `json:"infa_"value:"进水阀"`                                                                                                                                                                     // 进水阀
	Outfa_    int     `json:"outfa_"value:"给水阀"`                                                                                                                                                                    // 给水阀
	Ualm_     int     `json:"ualm_"value:"模块故障指示_1"`                                                                                                                                                                // 模块故障指示_1
	Mst1_     int     `json:"mst1_"value:"压缩机状态_1"`                                                                                                                                                                 // 压缩机状态_1
	Mst2_     int     `json:"mst2_"value:"压缩机状态_2"`                                                                                                                                                                 // 压缩机状态_2
	Ste_      float32 `json:"ste_"value:"给水温度"`                                                                                                                                                                     // 给水温度
	Tte_      float32 `json:"tte_"value:"水箱温度"`                                                                                                                                                                     // 水箱温度
	U1ete_    float32 `json:"u1ete_"value:"1#模块 环境温度"`                                                                                                                                                              // 1#模块 环境温度
	U1ste_    float32 `json:"u1ste_"value:"1#模块 进水温度"`                                                                                                                                                              // 1#模块 进水温度
	U1ote_    float32 `json:"u1ote_"value:"1#模块 出水 1 温度"`                                                                                                                                                           // 1#模块 出水 1 温度
	E1ote2_   float32 `json:"e1ote2_"value:"1#模块 出水 2 温度"`                                                                                                                                                          // 1#模块 出水 2 温度
	U1fte_    float32 `json:"u1fte_"value:"1#模块 冷排 1 温度"`                                                                                                                                                           // 1#模块 冷排 1 温度
	U1fte2_   float32 `json:"u1fte2_"value:"1#模块 冷排 2 温度"`                                                                                                                                                          // 1#模块 冷排 2 温度
	Teset     float32 `json:"teset"value:"制热控制温度"`                                                                                                                                                                  // 制热控制温度
	Dteset    float32 `json:"dteset"value:"制热控制温度回差"`                                                                                                                                                               // 制热控制温度回差
	Tank_     float32 `json:"tank_"value:"水箱容积模式"`                                                                                                                                                                  // 水箱容积模式
	Tesin_    int     `json:"tesin_"value:"恒温补水功能"`                                                                                                                                                                 // 恒温补水功能
	Fanlte_   float32 `json:"fanlte_"value:"风机低速运行温度"`                                                                                                                                                              // 风机低速运行温度
	Rte_      float32 `json:"rte_"value:"回水循环温度"`                                                                                                                                                                   // 回水循环温度
	Srte_     float32 `json:"srte_"value:"单压机循环加热温度"`                                                                                                                                                               // 单压机循环加热温度
	Sinfa_    int     `json:"sinfa_"value:"直热进水控制阀"`                                                                                                                                                                // 直热进水控制阀
	Startmode int     `json:"startmode"value:"开关机模式"`                                                                                                                                                               // 开关机模式
	Ucnt_     int     `json:"ucnt_"value:"从机个数"`                                                                                                                                                                    // 从机个数
	Uondelay  int     `json:"uondelay"value:"从机顺序延时"`                                                                                                                                                               // 从机顺序延时
	Ehonete   float32 `json:"ehonete"value:"启动辅电环境温度"`                                                                                                                                                              // 启动辅电环境温度
	Egontte   float32 `json:"egontte"value:"启动辅电水箱温度"`                                                                                                                                                              // 启动辅电水箱温度
	Htdelay_  int     `json:"htdelay_"value:"压机连续运行不到温时间"`                                                                                                                                                          // 压机连续运行不到温时间
	Dfpuinte  float32 `json:"dfpuinte"value:"防冻启水泵进水温度"`                                                                                                                                                            // 防冻启水泵进水温度
	Dfehinte  float32 `json:"dfehinte"value:"防冻启辅电进水温度"`                                                                                                                                                            // 防冻启辅电进水温度
	Dfoffinte float32 `json:"dfoffinte"value:"退出防冻进水温度"`                                                                                                                                                            // 退出防冻进水温度
	Fdelay    int     `json:"fdelay"value:"靶流检测延时"`                                                                                                                                                                 // 靶流检测延时
	Outteli   float32 `json:"outteli"value:"出水温差超限"`                                                                                                                                                                // 出水温差超限
	Monmint   int     `json:"monmint"value:"压机最小启动间隔"`                                                                                                                                                              // 压机最小启动间隔
	Csmode_   int     `json:"csmode_"value:"除霜模式"`                                                                                                                                                                  // 除霜模式
	Rt_       float32 `json:"rt_"value:"压机运行时间"`                                                                                                                                                                    // 压机运行时间
	Cstime_   int     `json:"cstime_"value:"除霜周期"`                                                                                                                                                                  // 除霜周期
	Csmaxt_   int     `json:"csmaxt_"value:"最大除霜时间"`                                                                                                                                                                // 最大除霜时间
	Csete     float32 `json:"csete"value:"易结霜环境温度"`                                                                                                                                                                 // 易结霜环境温度
	l         *tools.Linear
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
	return []string{"st", "sc", "rt", "md_", "alm_", "csst_", "fdst_", "st_", "pust_", "ephst_", "infa_", "outfa_", "ualm_", "mst1_", "mst2_", "ste_", "tte_", "u1ete_", "u1ste_", "u1ote_", "e1ote2_", "u1fte_", "u1fte2_", "teset", "dteset", "tank_", "tesin_", "fanlte_", "rte_", "srte_", "sinfa_", "startmode", "ucnt_", "uondelay", "ehonete", "egontte", "htdelay_", "dfpuinte", "dfehinte", "dfoffinte", "fdelay", "outteli", "monmint", "csmode_", "rt_", "cstime_", "csmaxt_", "csete"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":      now,
		"st":        s.St,
		"sc":        s.Sc,
		"rt":        s.Rt,
		"md_":       s.Md_,
		"alm_":      s.Alm_,
		"csst_":     s.Csst_,
		"fdst_":     s.Fdst_,
		"st_":       s.St_,
		"pust_":     s.Pust_,
		"ephst_":    s.Ephst_,
		"infa_":     s.Infa_,
		"outfa_":    s.Outfa_,
		"ualm_":     s.Ualm_,
		"mst1_":     s.Mst1_,
		"mst2_":     s.Mst2_,
		"ste_":      s.Ste_,
		"tte_":      s.Tte_,
		"u1ete_":    s.U1ete_,
		"u1ste_":    s.U1ste_,
		"u1ote_":    s.U1ote_,
		"e1ote2_":   s.E1ote2_,
		"u1fte_":    s.U1fte_,
		"u1fte2_":   s.U1fte2_,
		"teset":     s.Teset,
		"dteset":    s.Dteset,
		"tank_":     s.Tank_,
		"tesin_":    s.Tesin_,
		"fanlte_":   s.Fanlte_,
		"rte_":      s.Rte_,
		"srte_":     s.Srte_,
		"sinfa_":    s.Sinfa_,
		"startmode": s.Startmode,
		"ucnt_":     s.Ucnt_,
		"uondelay":  s.Uondelay,
		"ehonete":   s.Ehonete,
		"egontte":   s.Egontte,
		"htdelay_":  s.Htdelay_,
		"dfpuinte":  s.Dfpuinte,
		"dfehinte":  s.Dfehinte,
		"dfoffinte": s.Dfoffinte,
		"fdelay":    s.Fdelay,
		"outteli":   s.Outteli,
		"monmint":   s.Monmint,
		"csmode_":   s.Csmode_,
		"rt_":       s.Rt_,
		"cstime_":   s.Cstime_,
		"csmaxt_":   s.Csmaxt_,
		"csete":     s.Csete,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Sc,
		s.Rt,
		s.Md_,
		s.Alm_,
		s.Csst_,
		s.Fdst_,
		s.St_,
		s.Pust_,
		s.Ephst_,
		s.Infa_,
		s.Outfa_,
		s.Ualm_,
		s.Mst1_,
		s.Mst2_,
		s.Ste_,
		s.Tte_,
		s.U1ete_,
		s.U1ste_,
		s.U1ote_,
		s.E1ote2_,
		s.U1fte_,
		s.U1fte2_,
		s.Teset,
		s.Dteset,
		s.Tank_,
		s.Tesin_,
		s.Fanlte_,
		s.Rte_,
		s.Srte_,
		s.Sinfa_,
		s.Startmode,
		s.Ucnt_,
		s.Uondelay,
		s.Ehonete,
		s.Egontte,
		s.Htdelay_,
		s.Dfpuinte,
		s.Dfehinte,
		s.Dfoffinte,
		s.Fdelay,
		s.Outteli,
		s.Monmint,
		s.Csmode_,
		s.Rt_,
		s.Cstime_,
		s.Csmaxt_,
		s.Csete,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                        // TODO: 需要根据实际情况调整上下限
	s.Sc = rand.Intn(2)                        // TODO: 需要根据实际情况调整上下限
	s.Rt = tools.GetRandFloat32(10, 20)        // TODO: 需要根据实际情况调整上下限
	s.Md_ = rand.Intn(2)                       // TODO: 需要根据实际情况调整上下限
	s.Alm_ = rand.Intn(2)                      // TODO: 需要根据实际情况调整上下限
	s.Csst_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Fdst_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.St_ = rand.Intn(2)                       // TODO: 需要根据实际情况调整上下限
	s.Pust_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Ephst_ = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Infa_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Outfa_ = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Ualm_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Mst1_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Mst2_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Ste_ = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.Tte_ = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.U1ete_ = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.U1ste_ = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.U1ote_ = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.E1ote2_ = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.U1fte_ = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.U1fte2_ = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.Teset = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Dteset = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Tank_ = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Tesin_ = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Fanlte_ = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.Rte_ = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.Srte_ = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Sinfa_ = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Startmode = rand.Intn(2)                 // TODO: 需要根据实际情况调整上下限
	s.Ucnt_ = rand.Intn(2)                     // TODO: 需要根据实际情况调整上下限
	s.Uondelay = rand.Intn(2)                  // TODO: 需要根据实际情况调整上下限
	s.Ehonete = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.Egontte = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.Htdelay_ = rand.Intn(2)                  // TODO: 需要根据实际情况调整上下限
	s.Dfpuinte = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Dfehinte = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Dfoffinte = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Fdelay = rand.Intn(2)                    // TODO: 需要根据实际情况调整上下限
	s.Outteli = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限
	s.Monmint = rand.Intn(2)                   // TODO: 需要根据实际情况调整上下限
	s.Csmode_ = rand.Intn(2)                   // TODO: 需要根据实际情况调整上下限
	s.Rt_ = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Cstime_ = rand.Intn(2)                   // TODO: 需要根据实际情况调整上下限
	s.Csmaxt_ = rand.Intn(2)                   // TODO: 需要根据实际情况调整上下限
	s.Csete = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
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
