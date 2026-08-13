package define

import (
	"github.com/gogf/gf/frame/g"
	"time"
)

// 序号、代号、名称、字段数量、描述说明、详情
type Label struct {
	ID          int    `json:"id" xlsx:"序号"`
	Code        string `json:"code" xlsx:"代号"`
	Name        string `json:"name" xlsx:"名称"`
	Description string `json:"description" xlsx:"描述说明"`
	FieldNumber int    `json:"field_number" xlsx:"字段数量"`
	Detail      g.Map  `json:"detail" xlsx:"详情"`

	CtrlFieldNumber int   `json:"ctrl_field_number" xlsx:"字段数量"`
	CtrlDetail      g.Map `json:"ctrl_detail" xlsx:"详情"`
}

type Labels []Label

// 获取此 slice 的长度
func (p Labels) Len() int { return len(p) }

// 根据元素的年龄降序排序 （此处按照自己的业务逻辑写）
func (p Labels) Less(i, j int) bool {
	return p[i].ID < p[j].ID
}

// 交换数据
func (p Labels) Swap(i, j int) { p[i], p[j] = p[j], p[i] }

type Equipment interface {
	Fields() []string
	OneShot(int, time.Time) map[string]interface{}
	OneFake(int, time.Time) []interface{}
	OneFakeMap(int, time.Time) map[string]interface{}
	Info() *Label
}
