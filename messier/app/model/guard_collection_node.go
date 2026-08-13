package model

type GuardCollectionNode struct {
	Id         int    `orm:"id"          json:"id"`         //
	CollId     int    `orm:"coll_id"     json:"collId"`     //
	Name       string `orm:"name"        json:"name"`       //
	Addr       string `orm:"addr"        json:"addr"`       //
	Type       string `orm:"type"        json:"type"`       //
	Channel    string `orm:"channel"     json:"channel"`    //
	PluginType string `orm:"plugin_type" json:"pluginType"` //
	Offset     string `orm:"offset"      json:"offset"`     //
	Status     int    `orm:"status"      json:"status"`
}

type TslNode struct {
	CollId        uint   `json:"collId"`
	InterfaceName string `json:"collInterfaceName"`
	DAddr         string `json:"addr"`
	DType         string `json:"type"`
	DName         string `json:"name"`
	DChannel      string `json:"channel"`
	PluginType    string `json:"pluginType"` //
	Offset        string `json:"offset"`     //
	Status        int    `json:"status"`     //
}

type ModifyTslNode struct {
	Id uint `json:"id" v:"required|min:1#NodeID必填|NodeID最小为1"`
	TslNode
}

type ModifyTslNodeStatus struct {
	CollId uint   `json:"collId"`
	Ids    []uint `json:"ids" v:"required"`
	Status int    `json:"status" v:"required"` // 1开启，2关闭
}
