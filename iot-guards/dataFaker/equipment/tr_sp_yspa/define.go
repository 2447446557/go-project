package tr_sp_yspa

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 43
	code        = "tr_sp_yspa"
	name        = "约克螺杆热泵机组（特定品牌：约克）占位"
	description = ""
)

type Stt struct {
	channel string
	Sc      int `json:"sc"value:"通讯状态"`            // 通讯状态
	St_     int `json:"st_"value:"运行模式，0：停机、1：开机"` // 运行模式
	Md_     int `json:"md_"value:"模式，0：制冷、1：制热"`   // 机组状态

	Lcws_  float32 `json:"lcws_"value:"制冷出水设置温度，4.0 ~ 18.0"`   // 制冷出水设置温度
	Lcdws_ float32 `json:"lcdws_"value:"制热出水设置温度，30.0 ~ 55.0"` // 制热出水设置温度
	Lcwr_  float32 `json:"lcwr_"value:"制冷回水设置温度，10.0 ~ 20.0"`  // 制冷回水设置温度
	Lcdwr_ float32 `json:"lcdwr_"value:"制热回水设置温度，30.0 ~ 55.0"` // 制热回水设置温度
	Ete_   float32 `json:"ete_"value:"环境温度"`                   // 环境温度

	Alm_    int `json:"alm_"value:"故障指示，0：无故障、1：有故障"`    // 机组故障指示
	Fdst_   int `json:"fdst_"value:"防冻运行，0：未防冻、1：在防冻"`   // 防冻运行
	Csmode_ int `json:"csmode_"value:"化霜模式，0：未化霜、1：在化霜"` // 除霜模式

	I_     float32 `json:"i_"value:"压缩机电流"`              // 压缩机电流
	Late_  float32 `json:"late_"value:"排气温度"`            // 排气温度
	Eate1_ float32 `json:"eate1_"value:"吸气温度1"`          // 吸气温度1
	Eate2_ float32 `json:"eate2_"value:"吸气温度2"`          // 吸气温度2
	Lcw_   float32 `json:"lcw_"value:"出水温度"`             // 出水温度
	Ecw_   float32 `json:"ecw_"value:"回水温度"`             // 回水温度
	Rt_    int     `json:"rt_"value:"压机累计运行时间"`          // 压机累计运行时间
	Cpcnt_ int     `json:"cpcnt_"value:"压缩机累计起停次数"`      // 压缩机累计起停次数
	Cprst_ int     `json:"cprst_"value:"压缩机状态（状态码含义不明）"` // 压缩机状态
	l      *tools.Linear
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
	return []string{"sc", "st_", "md_", "lcws_", "lcdws_", "lcwr_", "lcdwr_", "ete_", "alm_", "fdst_", "csmode_", "i_", "late_", "eate1_", "eate2_", "lcw_", "ecw_", "rt_", "cpcnt_", "cprst_"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":    now,
		"sc":      s.Sc,
		"st_":     s.St_,
		"md_":     s.Md_,
		"lcws_":   s.Lcws_,
		"lcdws_":  s.Lcdws_,
		"lcwr_":   s.Lcwr_,
		"lcdwr_":  s.Lcdwr_,
		"ete_":    s.Ete_,
		"alm_":    s.Alm_,
		"fdst_":   s.Fdst_,
		"csmode_": s.Csmode_,
		"i_":      s.I_,
		"late_":   s.Late_,
		"eate1_":  s.Eate1_,
		"eate2_":  s.Eate2_,
		"lcw_":    s.Lcw_,
		"ecw_":    s.Ecw_,
		"rt_":     s.Rt_,
		"cpcnt_":  s.Cpcnt_,
		"cprst_":  s.Cprst_,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.Sc,
		s.St_,
		s.Md_,
		s.Lcws_,
		s.Lcdws_,
		s.Lcwr_,
		s.Lcdwr_,
		s.Ete_,
		s.Alm_,
		s.Fdst_,
		s.Csmode_,
		s.I_,
		s.Late_,
		s.Eate1_,
		s.Eate2_,
		s.Lcw_,
		s.Ecw_,
		s.Rt_,
		s.Cpcnt_,
		s.Cprst_,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.Sc = rand.Intn(2)
	s.St_ = rand.Intn(2)
	s.Md_ = rand.Intn(2)

	s.Lcws_ = tools.GetToFixedRandFloat32(4, 18, 1)
	s.Lcwr_ = tools.GetToFixedRandFloat32(10.0, 20, 1)
	s.Lcdws_ = tools.GetToFixedRandFloat32(30.0, 50, 1)
	s.Lcdwr_ = tools.GetToFixedRandFloat32(30, 50, 1)
	s.Ete_ = tools.GetToFixedRandFloat32(-30, 50, 1)
	s.Alm_ = rand.Intn(2)
	s.Fdst_ = rand.Intn(2)
	s.Csmode_ = rand.Intn(2)
	s.I_ = tools.GetToFixedRandFloat32(0, 300, 1)
	s.Late_ = tools.GetToFixedRandFloat32(4, 50, 1)
	s.Eate1_ = tools.GetToFixedRandFloat32(4, 50, 1)
	s.Eate2_ = tools.GetToFixedRandFloat32(4, 50, 1)
	s.Lcw_ = tools.GetToFixedRandFloat32(6, 45, 1)
	s.Ecw_ = tools.GetToFixedRandFloat32(6, 45, 1)
	s.Rt_ = tools.GetRandInt(30000, 50000)
	s.Cpcnt_ = tools.GetRandInt(2000, 5000)
	s.Cprst_ = rand.Intn(10)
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
