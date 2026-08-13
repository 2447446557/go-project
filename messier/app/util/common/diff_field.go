package common

import (
	"github.com/gogf/gf/frame/g"
)

var (
	DiffValue map[string]string
)

func InitDiffValue() {
	DiffValue = g.Cfg().GetMapStrStr("diff")
}
