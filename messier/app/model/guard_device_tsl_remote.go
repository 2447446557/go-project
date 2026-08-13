package model

type GuardDeviceTslRemote struct {
	Id       int    `orm:"id,omitempty"        json:"id"` //
	RemoteId int    `orm:"remote_id" json:"remoteId"`     // 插件ID
	Param    []byte `orm:"param"     json:"param"`        // 插件详情
}
