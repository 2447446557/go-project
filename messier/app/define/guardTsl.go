package define

import (
	"github.com/gogf/gf/os/gtime"
	"messier/app/iot/guard/device"
	"messier/app/iot/setting"
	"messier/app/model/request"

	"github.com/gogf/gf/net/ghttp"
)

type TslId struct {
	Id uint `json:"id" v:"required|min:1#设备模板ID必填|设备模板ID最小为1"`
}

type TslInfo struct {
	TSLName    string `json:"name"`    // 名称
	TSLExplain string `json:"explain"` // 描述
}

type ModifyTslInfo struct {
	TslId
	TslInfo
}

type SetTslStatus struct {
	TslId
	Status int `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}

type TslList struct {
	request.Page
	Status int `json:"status" v:"in:0,1,2#状态只能为0,1或2"`
}

type TSLInfoTemplate struct {
	Id      uint        `json:"id"`
	Name    string      `json:"name"`    // 模板名字
	Explain string      `json:"explain"` // 模板信息
	Plugin  string      `json:"plugin"`  // 模板标识符
	Source  string      `json:"source"`  // 安装源
	Status  int         `json:"status"`  // 状态
	Version string      `json:"version"` // 安装版本
	Date    *gtime.Time `json:"date"`    // 更新时间
}

type TSLInfoTemplateRes struct {
	Total int                `json:"total"`
	List  []*TSLInfoTemplate `json:"list"`
}
type TslPlugin struct {
	Plugin string `json:"plugin" v:"required#插件类型不能为空"`
}

type PluginId struct {
	PlugId int `json:"plug_id" v:"required#插件ID不能为空"`
}

type TslName struct {
	TSLName string `json:"tslName"`
}
type DeviceTSLPropertyIntUintParamTemplate struct {
	Min         string  `json:"min"`         //最小
	Max         string  `json:"max"`         //最大
	MinMaxAlarm bool    `json:"minMaxAlarm"` //范围报警
	Step        string  `json:"step"`        //步长
	StepAlarm   bool    `json:"stepAlarm"`   //阶跃报警
	Trend       int     `json:"trend"`       // 趋势
	TrendAlarm  bool    `json:"trendAlarm"`  // 趋势报警
	Rate        float64 `json:"rate"`        // 数据变化率
	RateAlarm   bool    `json:"rateAlarm"`   // 数据变化率报警
}

type DeviceTSLPropertyDoubleParamTemplate struct {
	Min         string  `json:"min"`         //最小
	Max         string  `json:"max"`         //最大
	MinMaxAlarm bool    `json:"minMaxAlarm"` //范围报警
	Step        string  `json:"step"`        //步长
	StepAlarm   bool    `json:"stepAlarm"`   //阶跃报警
	Decimals    string  `json:"decimals"`    //小数位数
	Trend       int     `json:"trend"`       // 趋势
	TrendAlarm  bool    `json:"trendAlarm"`  // 趋势报警
	Rate        float64 `json:"rate"`        // 数据变化率
	RateAlarm   bool    `json:"rateAlarm"`   // 数据变化率报警
}

type DeviceTSLPropertyStringParamTemplate struct {
	DataLength      string `json:"dataLength,omitempty"`      //字符串长度
	DataLengthAlarm bool   `json:"dataLengthAlarm,omitempty"` //字符长度报警
}

type DeviceTSLPropertyTemplateInfo struct {
	Name         string      `json:"name"`       //属性名称，只可以是字母和数字的组合
	Explain      string      `json:"explain"`    //属性解释
	AccessMode   int         `json:"accessMode"` //读写属性
	Type         int         `json:"type"`       //类型 uint32 int32 double string
	Ct           string      `json:"ct"`
	IsCollection bool        `json:"isCollection"`
	Unit         string      `json:"unit"`
	Params       interface{} `json:"params"`
}

type DeviceTSLTemplateInfo struct {
	Properties []DeviceTSLPropertyTemplateInfo   `json:"properties"` //属性
	Services   []device.DeviceTSLServiceTempalte `json:"services"`   //服务
}

type ImportDeviceTSLPluginReq struct {
	File *ghttp.UploadFile `json:"file"`
}

type DevicePluginBase struct {
	TemplateName    string `json:"templateName"`
	TemplateType    string `json:"templateType"`
	TemplateMessage string `json:"templateMessage"`
	Protocol        string `json:"protocol"`
	Version         string `json:"version"`
	Date            string `json:"date"`
	Variables       []*setting.VariableTemplate
}

type AddDeviceTSLPropertyReq struct {
	TSLName  string                           `json:"tSLName"`  // 名称
	Property device.DeviceTSLPropertyTemplate `json:"property"` //
}
type PropertyNameTemplate struct {
	Name string `json:"name"`
}
type DeleteDeviceTSLPropertiesReq struct {
	TSLName    string                 `json:"tSLName"`    // TSL名称
	Properties []PropertyNameTemplate `json:"properties"` // 属性名称
}

type AddDeviceTSLServiceReq struct {
	TSLName string                           `json:"tSLName"` // 名称
	Service *device.DeviceTSLServiceTempalte `json:"service"` //
}

type DeleteDeviceTSLServiceReq struct {
	TSLName  string   `json:"tSLName"`  // 名称
	Services []string `json:"services"` //
}
