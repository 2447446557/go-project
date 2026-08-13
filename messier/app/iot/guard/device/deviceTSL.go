package device

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"messier/app/dao"
	"messier/app/iot/guard/eventBus"
	"messier/app/iot/guard/utils"
	"messier/app/iot/setting"
	"messier/app/model"
	"messier/app/util/tools"
	"os"
	"path/filepath"
	"strings"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/database/gdb"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gfile"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"

	lua "github.com/yuin/gopher-lua"
)

const (
	TSLAccessModeRead int = iota
	TSLAccessModeWrite
	TSLAccessModeReadWrite
)

const (
	PropertyTypeUInt32 int = iota
	PropertyTypeInt32
	PropertyTypeDouble
	PropertyTypeString
)

type DeviceTSLPropertyParamTempate struct {
	Min             string  `json:"min,omitempty"`             //最小
	Max             string  `json:"max,omitempty"`             //最大
	MinMaxAlarm     bool    `json:"minMaxAlarm,omitempty"`     //范围报警
	Step            string  `json:"step,omitempty"`            //步长
	StepAlarm       bool    `json:"stepAlarm,omitempty"`       //阶跃报警
	Decimals        string  `json:"decimals,omitempty"`        //小数位数
	DataLength      string  `json:"dataLength,omitempty"`      //字符串长度
	DataLengthAlarm bool    `json:"dataLengthAlarm,omitempty"` //字符长度报警
	Trend           int     `json:"trend,omitempty"`           // 趋势 -1 越来越小 0 保持不变 1 越来越大
	TrendAlarm      bool    `json:"trendAlarm,omitempty"`      // 趋势报警
	Rate            float64 `json:"rate,omitempty"`            // 数据变化率
	RateAlarm       bool    `json:"rateAlarm,omitempty"`       // 数据变化率报警
}

type DeviceTSLPropertyValueTemplate struct {
	Index     int         `json:"index"`
	Value     interface{} `json:"value"`   //变量值，不可以是字符串
	Explain   interface{} `json:"explain"` //变量值解释，必须是字符串
	TimeStamp string      `json:"timeStamp"`
}

type VerifyParams struct {
	Type   string `json:"type"`
	Params interface{}
}

type DeviceTSLPropertyTemplate struct {
	Name         string                           `json:"name"`         //属性名称，只可以是字母和数字的组合
	Explain      string                           `json:"explain"`      //属性解释
	AccessMode   int                              `json:"accessMode"`   //读写属性
	Type         int                              `json:"type"`         //类型 uint32 int32 double string
	Ct           string                           `json:"ct"`           // CT 变比
	IsCollection bool                             `json:"isCollection"` // 是否采集
	Unit         string                           `json:"unit"`         // 单位
	Params       DeviceTSLPropertyParamTempate    `json:"params"`
	Value        []DeviceTSLPropertyValueTemplate `json:"value"`
	VerifyParams []*VerifyParams                  `json:"verifyParams"`
}

type DeviceTSLServiceTempalte struct {
	Name     string                 `json:"name"`     //服务名称
	Explain  string                 `json:"explain"`  //服务名称说明
	CallType int                    `json:"callType"` //服务调用方式
	Params   map[string]interface{} `json:"params"`   //服务参数
}

// 物模型 Thing Specification Language
type DeviceTSLTemplate struct {
	Id         uint                        `json:"id"`
	Name       string                      `json:"name"`     //名称，只可以是字母和数字的组合
	Explain    string                      `json:"explain"`  //名称解释
	Plugin     string                      `json:"plugin"`   // 插件名称
	Protocol   string                      `json:"protocol"` // 通讯协议
	Version    string                      `json:"version"`  // 版本号
	Date       *gtime.Time                 `json:"date"`     // 发布时间
	Source     string                      `json:"source"`   // 安装来源
	RemoteId   uint                        `json:"remoteId"`
	Properties []DeviceTSLPropertyTemplate `json:"properties"` //属性
	Services   []DeviceTSLServiceTempalte  `json:"services"`   //服务
	Event      eventBus.Bus                `json:"-"`          //事件队列
	Status     int                         `json:"status"`     // 启停状态
}

type PluginBase struct {
	TemplateName    string      `json:"templateName"`
	TemplateType    string      `json:"templateType"`
	TemplateMessage string      `json:"templateMessage"`
	Protocol        string      `json:"protocol"`
	Version         string      `json:"version"`
	Date            *gtime.Time `json:"date"`
	Variables       []*setting.VariableTemplate
}

type DeviceTSLEventTemplate struct {
	Topic string
	Type  string
}

var DeviceTSLMap = make([]*DeviceTSLTemplate, 0)

func Init() {
	_ = InitDeviceTSLParam()
}

func InitDeviceTSLParam() error {
	deviceTsl, err := dao.GuardDeviceTsl.GetAllDeviceTsl()
	if err != nil {
		return err
	}
	DeviceTSLMap = make([]*DeviceTSLTemplate, 0)
	for _, tsl := range deviceTsl {
		t := &DeviceTSLTemplate{
			Id:       tsl.Id,
			Name:     tsl.Name,
			Explain:  tsl.Explain,
			Plugin:   tsl.Plugin,
			Version:  tsl.Version,
			RemoteId: uint(tsl.RemoteId),
			Status:   tsl.Status,
			Date:     tsl.Date,
		}

		if tsl.Properties != nil && len(tsl.Properties) > 0 {
			properties := make([]DeviceTSLPropertyTemplate, 0)
			err = json.Unmarshal(tsl.Properties, &properties)
			if err != nil {
				return err
			}
			if len(properties) > 0 {
				t.Properties = properties
			}
		}
		if tsl.Services != nil && len(tsl.Services) > 0 {
			services := make([]DeviceTSLServiceTempalte, 0)
			err = json.Unmarshal(tsl.Services, &services)
			if err != nil {
				return err
			}
			if len(services) > 0 {
				t.Services = services
			}
		}
		t.Event = eventBus.NewBus()
		DeviceTSLMap = append(DeviceTSLMap, t)
	}
	return nil
}

func NewDeviceTSL(tslId uint, tslName string, tslExplain string) *DeviceTSLTemplate {
	return &DeviceTSLTemplate{
		Id:         tslId,
		Name:       tslName,
		Explain:    tslExplain,
		Plugin:     "",
		Properties: make([]DeviceTSLPropertyTemplate, 0),
		Services:   make([]DeviceTSLServiceTempalte, 0),
		Event:      eventBus.NewBus(),
	}
}

func AddDeviceTSL(tsl *DeviceTSLTemplate) error {
	propertiesJson, _ := json.Marshal(tsl.Properties)
	serviceJson, _ := json.Marshal(tsl.Services)
	lastId, err := dao.GuardDeviceTsl.InsertAndGetId(&model.GuardDeviceTsl{
		Name:       tsl.Name,
		Explain:    tsl.Explain,
		Plugin:     tsl.Plugin,
		Protocol:   tsl.Protocol,
		Version:    tsl.Version,
		Date:       tsl.Date,
		Properties: propertiesJson,
		Source:     tsl.Source,
		RemoteId:   int(tsl.RemoteId),
		Services:   serviceJson,
		Status:     1,
	})
	tsl.Id = uint(lastId)
	tsl.Event = eventBus.NewBus()
	DeviceTSLMap = append(DeviceTSLMap, tsl)

	if err != nil {
		glog.Errorf("want insert data to guard device tsl,failed,err:%v", err)
		return fmt.Errorf("数据库错误")
	}
	return nil
}

func DeleteDeviceTSL(tslId uint, tslType string, tx *gdb.TX) error {
	for _, v := range CollectInterfaceMap.Coll {
		for _, d := range v.DeviceNodeMap {
			if d.Type == tslType {
				return errors.New("物模型已被使用，不可以删除")
			}
		}
	}

	for k := 0; k < len(DeviceTSLMap); k++ {
		if DeviceTSLMap[k].Id == tslId {
			deleteLocalFile(DeviceTSLMap[k].Plugin, DeviceTSLMap[k].Version)
			DeviceTSLMap = append(DeviceTSLMap[:k], DeviceTSLMap[k+1:]...)
			return dao.GuardDeviceTsl.DoDelete(g.Map{"id": tslId}, tx)
		}
	}

	return gerror.New("设备模板不存在")
}

func SetDeviceTSLStatus(tslId uint, tslType string, status int) error {
	if status == 2 {
		for _, v := range CollectInterfaceMap.Coll {
			for _, d := range v.DeviceNodeMap {
				if d.Type == tslType {
					return errors.New("设备模板已被使用，不可以停用")
				}
			}
		}
	}
	exist := false
	for k := 0; k < len(DeviceTSLMap); k++ {
		if DeviceTSLMap[k].Id == tslId {
			DeviceTSLMap[k].Status = status
			exist = true
		}
	}
	if !exist {
		return gerror.New("设备模板不存在")
	}
	return nil
}

// deleteLocalFile 通讯插件删除时，移除本地文件
func deleteLocalFile(plugin string, version string) {
	dir := gfile.SelfDir()
	public := dir + "/plugin"
	fileDir := gfile.Join(public, plugin, version)
	_ = gfile.Remove(fileDir)
}

func ModifyDeviceTSLExplain(id uint, name string, explain string) error {

	index := -1
	for k := 0; k < len(DeviceTSLMap); k++ {
		if DeviceTSLMap[k].Id == id {
			index = k
			break
		}
	}

	if index == -1 {
		return errors.New("设备模板不存在")
	}

	DeviceTSLMap[index].Explain = explain
	DeviceTSLMap[index].Name = name
	return nil
}

func ModifyDeviceTSLPlugin(plugin *PluginBase) error {
	index := -1
	for k := 0; k < len(DeviceTSLMap); k++ {
		if DeviceTSLMap[k].Plugin == plugin.TemplateType {
			index = k
			break
		} else {
			glog.Error("找不到设备模型 ", DeviceTSLMap[k].Name, plugin.TemplateName)
		}
	}

	if index == -1 {
		return errors.New("设备模板不存在")
	}
	DeviceTSLMap[index].Version = plugin.Version
	DeviceTSLMap[index].Date = plugin.Date
	DeviceTSLMap[index].Protocol = plugin.Protocol
	err := DeviceTSLMap[index].ReloadProperties(plugin.Variables)
	if err != nil {
		return err
	}

	err = dao.GuardDeviceTsl.UpdateProperties(DeviceTSLMap[index].Id, DeviceTSLMap[index].Properties)
	if err != nil {
		return err
	}

	err = dao.GuardDeviceTsl.UpdateBaseInfo(&model.GuardDeviceTsl{
		Id:       DeviceTSLMap[index].Id,
		Protocol: plugin.Protocol,
		Version:  plugin.Version,
		Date:     plugin.Date,
		Name:     plugin.TemplateName,
		Explain:  plugin.TemplateMessage,
		Source:   "local",
	})
	if err != nil {
		return err
	}

	glog.Debugf("物模型[%s]Plugin[%s]插件发生变化", DeviceTSLMap[index].Name, plugin.TemplateType)
	eventMsg := DeviceTSLEventTemplate{
		Type:  DeviceTSLMap[index].Name,
		Topic: "modify",
	}
	_ = DeviceTSLMap[index].Event.Publish("modify", eventMsg)
	return nil
}

// 遍历plugin
func DeviceTSLTraversePlugin(path string, files []*os.File) ([]*os.File, error) {

	rd, err := ioutil.ReadDir(path)
	if err != nil {
		log.Println("readDir err,", err)
		return files, err
	}

	for _, fi := range rd {
		if fi.IsDir() {
			fullDir := path + "/" + fi.Name()
			files, _ = DeviceTSLTraversePlugin(fullDir, files)
		} else {
			fullName := path + "/" + fi.Name()
			if strings.Contains(fi.Name(), ".json") {
				file, err := os.Open(fullName)
				if err != nil {
					return nil, err
				}
				files = append(files, file)
			} else if strings.Contains(fi.Name(), ".lua") {
				file, err := os.Open(fullName)
				if err != nil {
					return nil, err
				}
				files = append(files, file)
			}
		}
	}

	return files, nil
}

func ExportDeviceTSLPlugin(pluginName, version, protocol string) (bool, string) {

	dir := gfile.SelfDir()
	public := dir + "/plugin/"

	//遍历文件
	pluginPath := public + pluginName + "/" + version
	fileNameMap := make([]*os.File, 0)
	fileNameMap, _ = DeviceTSLTraversePlugin(pluginPath, fileNameMap)
	dest := public + pluginName + "/" + pluginName + "-" + protocol + "-" + version + ".tar.gz"
	err := tools.Gzip(fileNameMap, dest)
	if err != nil {
		glog.Error("err", err)
		return false, ""
	}
	return true, public
}

func (d *DeviceTSLTemplate) DeviceTSLOpenPlugin() (error, *lua.LState) {
	lState := &lua.LState{}
	status := false

	exeCurDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))

	//遍历json和lua文件
	utils.DirIsExist("./plugin")
	pluginPath := exeCurDir + "/plugin"
	fileInfoMap, err := ioutil.ReadDir(pluginPath)

	if err != nil {
		glog.Errorf("打开plugin目录失败 %v", err)
		return err, nil
	}
	for _, v := range fileInfoMap {
		//文件夹并且文件名字和物模型plugin相同
		if (v.IsDir() == true) && (v.Name() == d.Plugin) {
			if len(d.Version) == 0 {
				glog.Errorf("模型没有获取到版本号")
			}
			fileDirName := pluginPath + "/" + v.Name() + "/" + d.Version
			fileMap, _ := ioutil.ReadDir(fileDirName)
			index := -1
			for k, f := range fileMap {
				fileFullName := fileDirName + "/" + f.Name()
				if strings.Contains(f.Name(), ".lua") {
					//lua文件和设备模版名字一样
					if strings.EqualFold(f.Name(), d.Plugin+".lua") == true {
						index = k
						lState, err = setting.LuaOpenFile(fileFullName)
						if err != nil {
							glog.Errorf("Lua主文件[%s]打开失败 %v", f.Name(), err)
							continue
						} else {
							glog.Debugf("Lua主文件[%s]打开成功", f.Name())
							status = true
						}
						lState.SetGlobal("GetCRCModbus", lState.NewFunction(setting.GetCRCModbus))
						lState.SetGlobal("CheckCRCModbus", lState.NewFunction(setting.CheckCRCModbus))
						lState.SetGlobal("GetCRCModbusLittleEndian", lState.NewFunction(setting.GetCRCModbusLittleEndian))
						break
					}
				}
			}
			if index == -1 {
				continue
			}

			for _, f := range fileMap {
				fileFullName := fileDirName + "/" + f.Name()
				if strings.Contains(f.Name(), ".lua") {
					//lua文件和设备模版名字不一样
					if strings.Contains(f.Name(), d.Plugin) == false {
						err = lState.DoFile(fileFullName)
						if err != nil {
							glog.Errorf("Lua子文件[%s]打开失败 %v", f.Name(), err)
						} else {
							glog.Debugf("Lua子文件[%s]打开成功", f.Name())
						}
					}
				}
			}
		}
	}

	if status == false {
		lState = nil
	}
	return nil, lState
}

func (d *DeviceTSLTemplate) DeviceTSLPropertiesAdd(property DeviceTSLPropertyTemplate) error {
	index := -1
	for k, v := range d.Properties {
		if v.Name == property.Name {
			d.Properties[k] = property
			index = k
		}
	}
	if index != -1 {
		return fmt.Errorf("设备模型属性已存在")
	}
	d.Properties = append(d.Properties, property)
	return dao.GuardDeviceTsl.UpdateProperties(d.Id, d.Properties)
}

func (d *DeviceTSLTemplate) DeviceTSLPropertiesDelete(propertiesName []string) error {

	cnt := 0
	for _, p := range propertiesName {
		for k := 0; k < len(d.Properties); k++ {
			if d.Properties[k].Name == p {
				glog.Debugf("Properties index %v", k)
				cnt++
				d.Properties = append(d.Properties[:k], d.Properties[k+1:]...)
				glog.Debugf("Properties %v", d.Properties)
			}
		}
	}
	if cnt != len(propertiesName) {
		return errors.New("property is not exist")
	}
	return dao.GuardDeviceTsl.UpdateProperties(d.Id, d.Properties)

}

func (d *DeviceTSLTemplate) DeviceTSLPropertiesModify(property *DeviceTSLPropertyTemplate) error {

	properties := make([]DeviceTSLPropertyTemplate, 0)
	for _, v := range d.Properties {
		properties = append(properties, v)
	}
	index := -1
	for k, v := range properties {
		if v.Name == property.Name {
			properties[k] = *property
			index = k
		}
	}
	if index != -1 {
		d.Properties = properties
		return dao.GuardDeviceTsl.UpdateProperties(d.Id, d.Properties)
	}

	return errors.New("property is not exist")
}

func (d *DeviceTSLTemplate) DeviceTSLServicesAdd(service *DeviceTSLServiceTempalte) error {

	index := -1
	for k, v := range d.Services {
		if v.Name == service.Name {
			d.Services[k] = *service
			index = k
		}
	}
	if index == -1 {
		d.Services = append(d.Services, *service)
		return dao.GuardDeviceTsl.UpdateServices(d.Name, d.Services)
	}

	return fmt.Errorf("设备模型服务已存在")
}

func (d *DeviceTSLTemplate) DeviceTSLServicesDelete(servicesName []string) error {
	cnt := 0
	for _, p := range servicesName {
		for k := 0; k < len(d.Services); k++ {
			if d.Services[k].Name == p {
				glog.Debugf("Services index %v", k)
				cnt++
				d.Services = append(d.Services[:k], d.Services[k+1:]...)
				glog.Debugf("Services %v", d.Services)
			}
		}
	}
	if cnt != len(servicesName) {
		return errors.New("servicesName is not exist")
	}
	return dao.GuardDeviceTsl.UpdateServices(d.Name, d.Services)
}

func (d *DeviceTSLTemplate) DeviceTSLServicesModify(service *DeviceTSLServiceTempalte) error {

	for k, v := range d.Services {
		if v.Name == service.Name {
			d.Services[k] = *service
			return dao.GuardDeviceTsl.UpdateServices(d.Name, d.Services)
		}
	}
	return errors.New("service is not exist")
}

func (d *DeviceTSLTemplate) ReloadProperties(property []*setting.VariableTemplate) error {
	properties := make([]DeviceTSLPropertyTemplate, len(property))
	for index, p := range property {
		t := DeviceTSLPropertyTemplate{
			Name:         p.Name,
			Explain:      p.Label,
			Ct:           p.Ct,
			IsCollection: p.IsCollection,
		}

		switch p.Type {
		case "uint32":
			t.Type = PropertyTypeUInt32
		case "int32":
			t.Type = PropertyTypeInt32
		case "double":
			t.Type = PropertyTypeDouble
		case "string":
			t.Type = PropertyTypeString
		default:
			return fmt.Errorf("变量属性格式错误，仅支持 uint32, int32, double, string")
		}
		if len(d.Properties) > index {
			t.Params = d.Properties[index].Params
		}
		properties[p.Index] = t
	}
	d.Properties = properties
	return nil
}

func GetDeviceTslIndex(name string) (int, error) {
	index := -1
	for k, v := range DeviceTSLMap {
		if v.Name == name {
			index = k
		}
	}

	if index == -1 {
		return -1, fmt.Errorf("TSLName is not exist")
	}
	return index, nil
}

func ModifyDeviceTSLOnlinePlugin(plugin *PluginBase) error {
	index := -1
	for k := 0; k < len(DeviceTSLMap); k++ {
		if DeviceTSLMap[k].Plugin == plugin.TemplateType {
			index = k
			break
		} else {
			glog.Error("找不到设备模型 ", DeviceTSLMap[k].Name, plugin.TemplateName)
		}
	}

	if index == -1 {
		return errors.New("设备模板不存在")
	}
	DeviceTSLMap[index].Version = plugin.Version
	DeviceTSLMap[index].Date = plugin.Date
	DeviceTSLMap[index].Protocol = plugin.Protocol
	err := DeviceTSLMap[index].ReloadProperties(plugin.Variables)
	if err != nil {
		return err
	}

	err = dao.GuardDeviceTsl.UpdateProperties(DeviceTSLMap[index].Id, DeviceTSLMap[index].Properties)
	if err != nil {
		return err
	}

	err = dao.GuardDeviceTsl.UpdateBaseInfo(&model.GuardDeviceTsl{
		Id:       DeviceTSLMap[index].Id,
		Protocol: plugin.Protocol,
		Version:  plugin.Version,
		Date:     plugin.Date,
		Source:   "online",
		Name:     plugin.TemplateName,
		Explain:  plugin.TemplateMessage,
	})
	if err != nil {
		return err
	}

	glog.Debugf("物模型[%s]Plugin[%s]插件发生变化", DeviceTSLMap[index].Name, plugin.TemplateType)
	eventMsg := DeviceTSLEventTemplate{
		Type:  DeviceTSLMap[index].Name,
		Topic: "modify",
	}
	_ = DeviceTSLMap[index].Event.Publish("modify", eventMsg)
	return nil
}
