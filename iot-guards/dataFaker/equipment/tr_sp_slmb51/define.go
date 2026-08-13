package tr_sp_slmb51

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 44
	code        = "tr_sp_slmb51"
	name        = "恒压供水机组（特定品牌：青岛三利）"
	description = ""
)

type Stt struct {
	channel string
	Sc      int     `json:"sc" value:"通讯状态"`          // 通讯状态
	Alm_    int     `json:"alm_" value:"过程和报警序号"`     // 机组过程和报警序号故障指示
	Spp     int     `json:"Spp" value:"设定压力，单位：kPa"`  // 设定压力
	F       float32 `json:"f" value:"变频器频率，单位：Hz"`    // 变频器频率
	Ewp     int     `json:"ewp" value:"进水口压力，单位：kPa"` // 进水口压力
	Lwp     int     `json:"lwp" value:"出水进压力，单位：kPa"` // 出水进压力
	P1i     float32 `json:"p1i" value:"1#泵电流，单位：A"`   // 1#泵电流
	P2i     float32 `json:"p2i" value:"2#泵电流，单位：A"`   // 2#泵电流
	P3i     float32 `json:"p3i" value:"3#泵电流，单位：A"`   // 3#泵电流
	P4i     float32 `json:"p4i" value:"4#泵电流，单位：A"`   // 4#泵电流
	P5i     float32 `json:"p5i" value:"5#泵电流，单位：A"`   // 5#泵电流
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
	return []string{"sc", "alm_", "spp", "f", "ewp", "lwp", "p1i", "p2i", "p3i", "p4i", "p5i"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time": now,
		"sc":   s.Sc,
		"alm_": s.Alm_,
		"spp":  s.Spp,
		"f":    s.F,
		"ewp":  s.Ewp,
		"lwp":  s.Lwp,
		"p1i":  s.P1i,
		"p2i":  s.P2i,
		"p3i":  s.P3i,
		"p4i":  s.P4i,
		"p5i":  s.P5i,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.Sc,
		s.Alm_,
		s.Spp,
		s.F,
		s.Ewp,
		s.Lwp,
		s.P1i,
		s.P2i,
		s.P3i,
		s.P4i,
		s.P5i,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.Sc = rand.Intn(2)                            // TODO: 需要根据实际情况调整上下限
	s.Alm_ = rand.Intn(2)                          // TODO: 需要根据实际情况调整上下限
	s.Spp = tools.GetRandInt(1200, 1300)           // TODO: 需要根据实际情况调整上下限
	s.Ewp = tools.GetRandInt(400, 600)             // TODO: 需要根据实际情况调整上下限
	s.Lwp = tools.GetRandInt(1100, 1400)           // TODO: 需要根据实际情况调整上下限
	s.F = tools.GetToFixedRandFloat32(10, 20, 1)   // TODO: 需要根据实际情况调整上下限
	s.P1i = tools.GetToFixedRandFloat32(0, 20, 1)  // TODO: 需要根据实际情况调整上下限
	s.P2i = tools.GetToFixedRandFloat32(10, 20, 1) // TODO: 需要根据实际情况调整上下限
	s.P3i = tools.GetToFixedRandFloat32(10, 20, 1) // TODO: 需要根据实际情况调整上下限
	s.P4i = tools.GetToFixedRandFloat32(10, 20, 1) // TODO: 需要根据实际情况调整上下限
	s.P5i = tools.GetToFixedRandFloat32(10, 20, 1) // TODO: 需要根据实际情况调整上下限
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
