package service

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/eventBus"
	"messier/app/iot/setting"
	"messier/app/util/tools"
	"os"
	"path"
	"strings"

	"github.com/gogf/gf/os/gfile"
	"github.com/gogf/gf/os/glog"
	lua "github.com/yuin/gopher-lua"
)

// ImportDeviceTSLPlugin
// @Summary 导入设备物模型插件
// @Description 导入设备物模型插件
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Product json
// @Param file formData []byte true "设备物模型插件"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/tsl/plugin [POST]
func ImportDeviceTSLPlugin(data *define.ImportDeviceTSLPluginReq) error {
	// 1 获取文件并解压
	pathName, err := saveAndUngzipPlugin(data)
	if err != nil {
		return err
	}
	// 2 解析文件
	pluginInfo, err := getPluginExplain(pathName)
	if err != nil {
		return err
	}
	// 3 更新模板
	tsl, err := dao.GuardDeviceTsl.Get(pluginInfo.TemplateType)
	if err != nil {
		return err
	}
	if tsl == nil {
		t := &device.DeviceTSLTemplate{
			Name:       pluginInfo.TemplateName,
			Explain:    pluginInfo.TemplateMessage,
			Plugin:     pluginInfo.TemplateType,
			Protocol:   pluginInfo.Protocol,
			Version:    pluginInfo.Version,
			Date:       pluginInfo.Date,
			Source:     "local",
			Properties: make([]device.DeviceTSLPropertyTemplate, 0),
			Services:   make([]device.DeviceTSLServiceTempalte, 0),
			Event:      eventBus.NewBus(),
			Status:     1,
		}
		err = t.ReloadProperties(pluginInfo.Variables)
		if err != nil {
			return err
		}

		return device.AddDeviceTSL(t)

	} else {
		return device.ModifyDeviceTSLPlugin(pluginInfo)
	}
}

func saveAndUngzipPlugin(data *define.ImportDeviceTSLPluginReq) (string, error) {
	var (
		name   string
		dir    string
		public string
	)
	dir = gfile.SelfDir()
	public = dir + "/plugin/"
	fileName := strings.Split(data.File.Filename, ".tar.gz")
	if len(fileName) != 2 {
		return "", fmt.Errorf("文件格式不正确")
	}
	fileName = strings.Split(fileName[0], "-")
	if len(fileName) < 3 {
		return "", fmt.Errorf("文件格式不正确")
	}

	fileDir := public + fileName[0] + "/" + fileName[2]
	name = public + data.File.Filename
	//保存文件到服务器本地
	subFile, err := os.Open(name)
	if err == nil {
		subFile.Close()
	} else if subFile != nil {
		_ = os.Remove(name)
		return "", fmt.Errorf("save file fail")
	}

	err = tools.SaveFileToLocal(data.File.FileHeader, name)
	if err != nil {
		return "", err
	}
	defer os.Remove(name)

	err = tools.Ungzip(name, fileDir)
	if err != nil {
		glog.Errorf("un gzip err %s", fileName)
		return "", err
	}
	return fileDir, nil
}

func getPluginExplain(pathName string) (*device.PluginBase, error) {
	version := path.Base(pathName)
	fileType := path.Base(strings.TrimSuffix(pathName, version))
	pluginDir := pathName
	pluginName := fileType

	plugin, err := ioutil.ReadDir(pathName)
	if err != nil {
		glog.Errorf("open plugin directory failed,err:%v", err)
		return nil, fmt.Errorf("打开插件文件失败")
	}

	var (
		baseInfo  *device.PluginBase
		variables []*setting.VariableTemplate
	)
	for _, f := range plugin {
		switch f.Name() {
		case pluginName + ".json":
			base, err := ioutil.ReadFile(pluginDir + "/" + f.Name())
			if err != nil {
				glog.Errorf("open json file failed,err:%v", err)
				return nil, fmt.Errorf("打开JSON文件失败")
			}
			err = json.Unmarshal(base, &baseInfo)
			if err != nil {
				glog.Errorf("json unmarshal failed,err:%v", err)
				return nil, fmt.Errorf("JSON 文件解析失败")
			}
		case pluginName + ".lua":
			L := lua.NewState()
			defer L.Close()

			if err := L.DoFile(pluginDir + "/" + f.Name()); err != nil {
				glog.Warningf("open %v fail %v", pluginDir+"/"+f.Name(), err)
				return nil, fmt.Errorf("解析 Lua 文件失败")
			}
			variable, err := setting.LuaCallNewVariables(L)
			if err != nil {
				return nil, err
			}
			variables = variable
		}
	}

	if baseInfo == nil {
		return nil, fmt.Errorf("JSON文件解析失败")
	}
	baseInfo.Variables = variables
	return baseInfo, nil
}

// ExportDeviceTSLPlugin
// @Summary 导出设备物模型插件
// @Description 导出设备物模型插件
// @X-module  {"name":"guard"}
// @Tags tsl,20221101NEW
// @Accept json
// @Produce  octet-stream
// @Param tslName body string true "设备模板名字"
// @Success 200 {object} []byte "返回模型插件"
// @Router /api/v1/guard/device/tsl/plugin [GET]
func ExportDeviceTSLPlugin(data *define.TslName) (string, error) {
	deviceTsl, err := dao.GuardDeviceTsl.Get(data.TSLName)
	if err != nil {
		return "", err
	}
	status, pathName := device.ExportDeviceTSLPlugin(deviceTsl.Plugin, deviceTsl.Version, deviceTsl.Protocol)
	if status == true {
		return pathName + "/" + deviceTsl.Plugin + "/" +
			deviceTsl.Plugin + "-" + deviceTsl.Protocol + "-" + deviceTsl.Version + ".tar.gz", nil
	} else {
		return "", fmt.Errorf("设备模型插件找不到")
	}
}
