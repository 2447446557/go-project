// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// DeviceRegister is the golang structure for table device_register.
type DeviceRegister struct {
	DeviceId   uint   `json:"deviceId"   orm:"device_id"   ` // 设备ID
	RegisterId string `json:"registerId" orm:"register_id" ` // 注册ID
	Status     uint   `json:"status"     orm:"status"      ` // 注册的结果 0 未响应 1 已注册 2 已安装 3 注册失败 4 安装失败 5 已删除
	Remark     string `json:"remark"     orm:"remark"      ` // 备注
}
