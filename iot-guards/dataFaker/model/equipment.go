package model

import "github.com/gogf/gf/v2/frame/g"

// 新增
type EquipmentInsertReq struct {
	g.Meta      `path:"/equipment/insert" method:"post"`
	ID          int    `p:"id"           v:"required#序号不能为空"         dc:"序号"`
	Code        string `p:"code"         v:"required#代号不能为空"         dc:"代号"`
	Name        string `p:"name"         v:"required#名称不能为空"         dc:"名称"`
	Description string `p:"description"                                  dc:"描述说明"`
	SttDetail   g.Map  `p:"stt_detail"                                   dc:"采集字段详情"`
	CtrlDetail  g.Map  `p:"ctrl_detail"                                  dc:"控制字段详情"`
}
type EquipmentInsertRes struct {
}

type GetEquipmentReq struct {
	g.Meta `path:"/equipment/data" method:"get"`
}
type GetEquipmentRes struct {
	Equipment []*EquipmentInfo `json:"equipment"`
}

// 序号、代号、名称、字段数量、描述说明、详情
type EquipmentInfo struct {
	ID              int    `json:"id"                  dc:"序号"`
	Code            string `json:"code"                dc:"代号"`
	Name            string `json:"name"                dc:"名称"`
	Description     string `json:"description"         dc:"描述说明"`
	SttFieldNumber  int    `json:"stt_field_number"    dc:"采集字段数量"`
	SttDetail       g.Map  `json:"detail"              dc:"采集字段详情"`
	CtrlFieldNumber int    `json:"ctrl_field_number"   dc:"控制字段数量"`
	CtrlDetail      g.Map  `json:"ctrl_detail"         dc:"控制字段详情"`
}

type DeleteEquipmentReq struct {
	ID int `p:"id"           v:"required#序号不能为空"         dc:"序号"`
}
