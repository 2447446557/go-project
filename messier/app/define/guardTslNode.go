package define

type ModifyNodes struct {
	CollId        uint     `json:"collId"`
	InterfaceName string   `json:"collInterfaceName"`
	DType         string   `json:"type"`
	Name          []string `json:"name"`
}

type GetNode struct {
	CollId uint   `json:"collId"`
	Addr   string `json:"addr"`
}

type DeleteNodes struct {
	CollId uint     `json:"collId"`
	DName  []string `json:"name"`
}

type GetNodeVariableFromCache struct {
	Id         uint   `json:"id,omitempty"`
	CollId     uint   `json:"collId" json:"collId,omitempty"`
	Addr       string `json:"addr"`
	PluginType string `json:"pluginType"`
	Offset     string `json:"offset"`
}

type VariableTemplate struct {
	Index     int         `json:"index"` // 变量偏移量
	Name      string      `json:"name"`  // 变量名
	Label     string      `json:"lable"` // 变量标签
	Value     interface{} `json:"value"` // 变量值
	Explain   interface{} `json:"explain"`
	TimeStamp string      `json:"timestamp"` // 变量时间戳
	Type      string      `json:"type"`      // 变量类型
	HasVerify bool        `json:"hasVerify"`
}

type GetNodeHistoryVariableFromCache struct {
	CollId       uint   `json:"collId"`
	Addr         string `json:"addr"`
	VariableName string `json:"variableName"`
}

type GetNodeReadVariable struct {
	CollId            uint   `json:"collId"`
	CollInterfaceName string `json:"collInterfaceName"`
	Addr              string `json:"addr"`
}

type InvokeService struct {
	CollId            uint                   `json:"collId"`
	CollInterfaceName string                 `json:"collInterfaceName"`
	DeviceName        string                 `json:"deviceName"`
	ServiceName       string                 `json:"serviceName"`
	ServiceParam      map[string]interface{} `json:"serviceParam"`
}

type Import struct {
	Text string `json:"text"`
}

// 验证相关的结构体
type GetNodeVerify struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

type GetNodeVerifyRes struct {
	Id     uint        `json:"id"`
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Params interface{} `json:"params"`
}

type UpdateNodeVerify struct {
	Id     uint        `json:"id"`
	Name   string      `json:"name"`
	Type   string      `json:"type"`
	Params interface{} `json:"params"`
}
