package tr_pd

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 21
	code        = "tr_pd"
	name        = "三相多功能电表"
	description = ""
)

type Stt struct {
	channel  string
	St       int     `json:"st"value:"运行状态"`          // 运行状态
	Ua       float32 `json:"ua"value:"A相电压"`          // A相电压
	Ub       float32 `json:"ub"value:"B相电压"`          // B相电压
	Uc       float32 `json:"uc"value:"C相电压"`          // C相电压
	Ia       float32 `json:"ia"value:"A相电流"`          // A相电流
	Ib       float32 `json:"ib"value:"B相电流"`          // B相电流
	Ic       float32 `json:"ic"value:"C相电流"`          // C相电流
	F        float32 `json:"f"value:"频率"`             // 频率
	P        float32 `json:"p"value:"总有功功率"`          // 总有功功率
	Qm       float32 `json:"qm"value:"总无功功率"`         // 总无功功率
	Sm       float32 `json:"sm"value:"总视在功率"`         // 总视在功率
	Pf       float32 `json:"pf"value:"功率因数"`          // 功率因数
	Ep       float32 `json:"ep"value:"有功电能（电量）"`      // 有功电能（电量）
	Eq       float32 `json:"eq"value:"无功电能"`          // 无功电能
	Uab      float32 `json:"uab"value:"AB线电压"`        // AB线电压
	Ubc      float32 `json:"ubc"value:"BC线电压"`        // BC线电压
	Uca      float32 `json:"uca"value:"CA线电压"`        // CA线电压
	Pfa      float32 `json:"pfa"value:"A相功率因数"`       // A相功率因数
	Pfb      float32 `json:"pfb"value:"B相功率因数"`       // B相功率因数
	Pfc      float32 `json:"pfc"value:"C相功率因数"`       // C相功率因数
	Pa       float32 `json:"pa"value:"A相有功功率"`        // A相有功功率
	Pb       float32 `json:"pb"value:"B相有功功率"`        // B相有功功率
	Pc       float32 `json:"pc"value:"C相有功功率"`        // C相有功功率
	Qa       float32 `json:"qa"value:"A相无功功率"`        // A相无功功率
	Qb       float32 `json:"qb"value:"B相无功功率"`        // B相无功功率
	Qc       float32 `json:"qc"value:"C相无功功率"`        // C相无功功率
	Aa       float32 `json:"aa"value:"A相视在功率"`        // A相视在功率
	Ab       float32 `json:"ab"value:"B相视在功率"`        // B相视在功率
	Ac       float32 `json:"ac"value:"C相视在功率"`        // C相视在功率
	Thdi     float32 `json:"thdi"value:"总电流谐波畸变率"`    // 总电流谐波畸变率
	Thdia    float32 `json:"thdia"value:"A相电流谐波畸变率"`  // A相电流谐波畸变率
	Thdib    float32 `json:"thdib"value:"B相电流谐波畸变率"`  // B相电流谐波畸变率
	Thdic    float32 `json:"thdic"value:"C相电流谐波畸变率"`  // C相电流谐波畸变率
	Thdu     float32 `json:"thdu"value:"C相电流谐波畸变率"`   // C相电流谐波畸变率
	Thdua    float32 `json:"thdua"value:"A相电压谐波畸变率"`  // A相电压谐波畸变率
	Thdub    float32 `json:"thdub"value:"B相电压谐波畸变率"`  // B相电压谐波畸变率
	Thduc    float32 `json:"thduc"value:"C相电压谐波畸变率"`  // C相电压谐波畸变率
	Unbalani float32 `json:"unbalani"value:"三相不平衡电流"` // 三相不平衡电流
	Unbalanu float32 `json:"unbalanu"value:"三相不平衡电压"` // 三相不平衡电压
	Degree   float32 `json:"degree" value:"用电量"`
	l        *tools.Linear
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
	return []string{"degree", "st", "ua", "ub", "uc", "ia", "ib", "ic", "f", "p", "qm", "sm", "pf", "ep", "eq", "uab", "ubc", "uca", "pfa", "pfb", "pfc", "pa", "pb", "pc", "qa", "qb", "qc", "aa", "ab", "ac", "thdi", "thdia", "thdib", "thdic", "thdu", "thdua", "thdub", "thduc", "unbalani", "unbalanu"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"time":     now,
		"degree":   tools.ToFixedFloat32(float64(s.Ep+s.Eq), 2),
		"st":       s.St,
		"ua":       s.Ua,
		"ub":       s.Ub,
		"uc":       s.Uc,
		"ia":       s.Ia,
		"ib":       s.Ib,
		"ic":       s.Ic,
		"f":        s.F,
		"p":        s.P,
		"qm":       s.Qm,
		"sm":       s.Sm,
		"pf":       s.Pf,
		"ep":       s.Ep,
		"eq":       s.Eq,
		"uab":      s.Uab,
		"ubc":      s.Ubc,
		"uca":      s.Uca,
		"pfa":      s.Pfa,
		"pfb":      s.Pfb,
		"pfc":      s.Pfc,
		"pa":       s.Pa,
		"pb":       s.Pb,
		"pc":       s.Pc,
		"qa":       s.Qa,
		"qb":       s.Qb,
		"qc":       s.Qc,
		"aa":       s.Aa,
		"ab":       s.Ab,
		"ac":       s.Ac,
		"thdi":     s.Thdi,
		"thdia":    s.Thdia,
		"thdib":    s.Thdib,
		"thdic":    s.Thdic,
		"thdu":     s.Thdu,
		"thdua":    s.Thdua,
		"thdub":    s.Thdub,
		"thduc":    s.Thduc,
		"unbalani": s.Unbalani,
		"unbalanu": s.Unbalanu,
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		tools.ToFixedFloat32(float64(s.Ep+s.Eq), 2),
		s.St,
		s.Ua,
		s.Ub,
		s.Uc,
		s.Ia,
		s.Ib,
		s.Ic,
		s.F,
		s.P,
		s.Qm,
		s.Sm,
		s.Pf,
		s.Ep,
		s.Eq,
		s.Uab,
		s.Ubc,
		s.Uca,
		s.Pfa,
		s.Pfb,
		s.Pfc,
		s.Pa,
		s.Pb,
		s.Pc,
		s.Qa,
		s.Qb,
		s.Qc,
		s.Aa,
		s.Ab,
		s.Ac,
		s.Thdi,
		s.Thdia,
		s.Thdib,
		s.Thdic,
		s.Thdu,
		s.Thdua,
		s.Thdub,
		s.Thduc,
		s.Unbalani,
		s.Unbalanu,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	s.Degree = tools.GetRandFloat32(200, 240)
	s.St = rand.Intn(2)                       //TODO：应该枚举范围内，随机选择一个
	s.Ua = tools.GetRandFloat32(200, 240)     //TODO：应该枚举范围内，随机选择一个
	s.Ub = tools.GetRandFloat32(200, 240)     //TODO：应该枚举范围内，随机选择一个
	s.Uc = tools.GetRandFloat32(200, 240)     //TODO：应该枚举范围内，随机选择一个
	s.Ia = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Ib = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Ic = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.F = tools.GetRandFloat32(10, 20)        //TODO：应该枚举范围内，随机选择一个
	s.P = tools.GetRandFloat32(10, 20)        //TODO：应该枚举范围内，随机选择一个
	s.Qm = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Sm = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Pf = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Ep = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Eq = tools.GetRandFloat32(10, 20)       //TODO：应该枚举范围内，随机选择一个
	s.Uab = tools.GetRandFloat32(360, 400)    // TODO: 需要根据实际情况调整上下限
	s.Ubc = tools.GetRandFloat32(360, 400)    // TODO: 需要根据实际情况调整上下限
	s.Uca = tools.GetRandFloat32(360, 400)    // TODO: 需要根据实际情况调整上下限
	s.Pfa = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.Pfb = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.Pfc = tools.GetRandFloat32(10, 20)      // TODO: 需要根据实际情况调整上下限
	s.Pa = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Pb = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Pc = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Qa = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Qb = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Qc = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Aa = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Ab = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Ac = tools.GetRandFloat32(10, 20)       // TODO: 需要根据实际情况调整上下限
	s.Thdi = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Thdia = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Thdib = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Thdic = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Thdu = tools.GetRandFloat32(10, 20)     // TODO: 需要根据实际情况调整上下限
	s.Thdua = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Thdub = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Thduc = tools.GetRandFloat32(10, 20)    // TODO: 需要根据实际情况调整上下限
	s.Unbalani = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
	s.Unbalanu = tools.GetRandFloat32(10, 20) // TODO: 需要根据实际情况调整上下限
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
