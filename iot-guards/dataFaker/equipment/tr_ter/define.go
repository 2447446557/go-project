package tr_ter

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 5
	code        = "tr_ter"
	name        = "新风空调机组"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st"value:"运行状态"`         // 运行状态
	Te      float32 `json:"te"value:"温度"`           // 温度
	Th      float32 `json:"th"value:"湿度"`           // 湿度
	Ps      float32 `json:"ps"value:"压力"`           // 压力
	Co2     float32 `json:"co2"value:"二氧化碳浓度"`      // 二氧化碳浓度
	Co1     float32 `json:"co1"value:"一氧化碳浓度"`      // 一氧化碳浓度
	Pm      float32 `json:"pm"value:"pm2.5"`        // pm2.5
	Md      int     `json:"md"value:"工作模式 0制冷 1制热"` // 工作模式 0制冷 1制热
	Season  int     `json:"season"value:"季节设定"`     // 季节设定
	Cm      int     `json:"cm"value:"控制模式 0自动 1手动"` // 控制模式 0自动 1手动
	Ste     float32 `json:"ste"value:"设置送风温度"`      // 设置送风温度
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
	return []string{"st", "te", "th", "ps", "co2", "co1", "pm", "md", "season", "cm", "ste"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":   now,
		"st":     s.St,
		"te":     s.Te,
		"th":     s.Th,
		"ps":     s.Ps,
		"co2":    s.Co2,
		"co1":    s.Co1,
		"pm":     s.Pm,
		"md":     s.Md,
		"season": s.Season,
		"cm":     s.Cm,
		"ste":    s.Ste,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Te,
		s.Th,
		s.Ps,
		s.Co2,
		s.Co1,
		s.Pm,
		s.Md,
		s.Season,
		s.Cm,

		s.Ste,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = rand.Intn(2)                  //TODO：应该枚举范围内，随机选择一个
	s.Te = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Th = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Ps = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Co2 = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Co1 = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Pm = tools.GetRandFloat32(10, 20)  // TODO: 需要根据实际情况调整上下限
	s.Md = rand.Intn(2)                  // TODO: 需要根据实际情况调整上下限
	s.Season = rand.Intn(2)              // TODO: 需要根据实际情况调整上下限
	s.Cm = rand.Intn(2)                  // TODO: 需要根据实际情况调整上下限
	s.Ste = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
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
