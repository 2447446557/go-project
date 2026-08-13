package define

type CommunicationInterfaceTemplate struct {
	Id     uint        `json:"id"`
	Name   string      `json:"name"`   // 接口名称
	Type   string      `json:"type"`   // 接口类型,比如serial,TcpClient,udp,http
	Param  interface{} `json:"param"`  // 接口参数
	Status int         `json:"status"` // 状态 1 启用 2停用
}

type CommunicationInterfaceManageTemplate struct {
	InterfaceCnt int                              `json:"interfaceCnt"`
	InterfaceMap []CommunicationInterfaceTemplate `json:"interfaceMap"`
}

type AddCommInterface struct {
	Id    uint                   `orm:"id,omitempty" json:"id,omitempty"`
	Name  string                 `json:"name"` // 接口名称
	Type  string                 `json:"type"` // 接口类型,比如serial,TcpClient,udp,http
	Param map[string]interface{} `json:"param"`
}

type ModifyCommInterface struct {
	Id     uint                   `orm:"id,omitempty" json:"id,omitempty"`
	Name   string                 `json:"name"` // 接口名称
	Type   string                 `json:"type"` // 接口类型,比如serial,TcpClient,udp,http
	Param  map[string]interface{} `json:"param"`
	Status int                    `json:"status"`
}

type DeleteCommInterface struct {
	Id uint `json:"id"`
}

type SetCommInterfaceStatus struct {
	Id     uint `json:"id" v:"required|min:1#通讯接口ID必填|设备模板ID最小为1"`
	Status int  `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}
type Status struct {
	Status int `json:"status" v:"in:0,1,2#状态只能为0,1或2"`
}
