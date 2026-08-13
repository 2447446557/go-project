package tr_inver

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"reflect"
	"time"
)

var (
	id          = 49
	code        = "tr_inver"
	name        = "逆变器"
	description = ""
)

type Stt struct {
	channel string
	St      int     `json:"st"value:"运行状态"` // 运行状态
	Ua      float32 `json:"ua"value:"A相电压"` // A相电压
	Ub      float32 `json:"ub"value:"B相电压"` // B相电压
	Uc      float32 `json:"uc"value:"C相电压"` // C相电压
	Ia      float32 `json:"ia"value:"A相电流"` // A相电流
	Ib      float32 `json:"ib"value:"B相电流"` // B相电流
	Ic      float32 `json:"ic"value:"C相电流"` // C相电流
	F       float32 `json:"f"value:"频率"`    // 频率
	P       float32 `json:"p"value:"总有功功率"` // 总有功功率
	Pf      float32 `json:"pf"value:"功率因数"` // 功率因数
	U       float32 `json:"u"value:"直流电压"`  // 直流电压
	I       float32 `json:"i"value:"直流电流"`  // 直流电流
	Pw      float32 `json:"pw"value:"直流功率"` // 直流功率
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
	return []string{"st", "ua", "ub", "uc", "ia", "ib", "ic", "f", "p", "pf", "u", "i", "pw"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time": now,
		"st":   s.St,
		"ua":   s.Ua,
		"ub":   s.Ub,
		"uc":   s.Uc,
		"ia":   s.Ia,
		"ib":   s.Ib,
		"ic":   s.Ic,
		"f":    s.F,
		"p":    s.P,
		"pf":   s.Pf,
		"u":    s.U,
		"i":    s.I,
		"pw":   s.Pw,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.St,
		s.Ua,
		s.Ub,
		s.Uc,
		s.Ia,
		s.Ib,
		s.Ic,
		s.F,
		s.P,
		s.Pf,
		s.U,
		s.I,
		s.Pw,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.St = 1                              //TODO：应该枚举范围内，随机选择一个
	s.Ua = tools.GetRandFloat32(200, 240) //TODO：应该枚举范围内，随机选择一个
	s.Ub = tools.GetRandFloat32(200, 240) //TODO：应该枚举范围内，随机选择一个
	s.Uc = tools.GetRandFloat32(200, 240) //TODO：应该枚举范围内，随机选择一个
	s.Ia = tools.GetRandFloat32(10, 20)   //TODO：应该枚举范围内，随机选择一个
	s.Ib = tools.GetRandFloat32(10, 20)   //TODO：应该枚举范围内，随机选择一个
	s.Ic = tools.GetRandFloat32(10, 20)   //TODO：应该枚举范围内，随机选择一个
	s.F = tools.GetRandFloat32(10, 20)    //TODO：应该枚举范围内，随机选择一个
	s.P = tools.GetRandFloat32(10, 20)    //TODO：应该枚举范围内，随机选择一个
	s.Pf = tools.GetRandFloat32(10, 20)   //TODO：应该枚举范围内，随机选择一个
	s.U = tools.GetRandFloat32(200, 240)  //TODO：应该枚举范围内，随机选择一个
	s.I = tools.GetRandFloat32(10, 20)    //TODO：应该枚举范围内，随机选择一个
	s.Pw = tools.GetRandFloat32(10, 20)   // TODO: 需要根据实际情况调整上下限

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
