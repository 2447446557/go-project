package define

type Email struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	From     string `json:"from"`
	User     string `json:"user"`
	Password string `json:"password"`
	Pool     int    `json:"pool"`
}

type DingRobot struct {
	DingSecret string `json:"ding_secret"`
}

type DingGroup struct {
	AppKey    string `json:"app_key"`
	AppSecret string `json:"app_secret"`
	AgentId   int    `json:"agent_id"`
	Cropid    int    `json:"cropid"`
}

type Sms struct {
	AliasesKey      string `json:"aliases_key"`
	AliasesSecretly string `json:"aliases_secretly"`
}

type AddNoticeSetting struct {
	Name   string      `json:"name" v:"required#名称不能为空"` // 名称
	Type   int         `json:"type" v:"min:1"`           // 类型,1 邮件 2 短信 3 钉钉群 4 钉钉 5 webapi 6 mqtt
	Status int         `json:"status" v:"min:0"`         // 0 停用 1启用
	Param  interface{} `json:"param"`
}

type EditNoticeSetting struct {
	*AddNoticeSetting
	Id int `json:"id"`
}

type SetNotifyStatus struct {
	Id     int `json:"id" v:"required#id不能为空"`
	Status int `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}

type SysNotifySearchReq struct {
	NotifyName string `p:"notifyName"` //名称
	Type       int    `p:"type"`       //类型
	Status     int    `p:"status" v:"min:0#状态参数有误"`
}

type NotifyList struct {
	Total int          `json:"total"` // 总数
	List  []*SysNotify `json:"list"`  // 用户列表
}

type SysNotify struct {
	Id       int                    `json:"id"`   //
	Name     string                 `json:"name"` //
	Type     int                    `json:"type"` //
	TypeName string                 `json:"type_name"`
	Param    map[string]interface{} `json:"param"` //
	Status   int                    `json:"status"`
}
