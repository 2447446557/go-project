package message

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"messier/app/dao"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/eventBus"
	"messier/app/iot/setting"
	"messier/app/util/tools"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/gogf/gf/util/gconv"

	lua "github.com/yuin/gopher-lua"

	"github.com/gogf/gf/os/gfile"

	"github.com/gogf/gf/os/glog"
)

// PluginInstall 插件下载安装
func PluginInstall(ctx context.Context, messageId string, data map[string]interface{}) error {
	glog.Debug(ctx, "plugin", messageId, data)
	data["messageId"] = messageId
	url := gconv.String(data["pluginUrl"])
	name := gconv.String(data["pluginFileName"])
	//url := "http://10.253.253.247:9000/ossp-center/file/gz/2024/5/20/20240520140832293f7531.tar.gz"
	//name := "tr_ct_s7-S7-v0.0.1.tar.gz"
	dir := gfile.SelfDir()
	// 插件压缩包保存路径
	path := dir + "/plugin-release/" + name
	// 插件解压路径
	public := dir + "/plugin/"

	fileName := strings.Split(name, ".tar.gz")
	fileName = strings.Split(fileName[0], "-")
	if len(fileName) < 3 {
		return fmt.Errorf("文件格式不正确")
	}
	fileDir := public + fileName[0] + "/" + fileName[2]

	// 下载安装包
	err := downTarGz(path, url)
	if err != nil {
		return err
	}

	// 解压安装包
	err = unTarGz(name, path, fileDir)
	if err != nil {
		return err
	}

	// 解析文件
	pluginInfo, err := getPluginExplain(fileDir)
	if err != nil {
		return err
	}
	// 更新模板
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
			Source:     "online",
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
		return device.ModifyDeviceTSLOnlinePlugin(pluginInfo)
	}
	return nil
}
func downTarGz(path string, url string) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	_, err = io.Copy(out, res.Body)
	if err != nil {
		return err
	}
	return nil
}
func unTarGz(name string, path string, fileDir string) error {
	err := tools.Ungzip(path, fileDir)
	if err != nil {
		glog.Errorf("un gzip err %s %v", name, err)
		return err
	}
	return nil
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
