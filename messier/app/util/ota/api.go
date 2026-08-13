package otaUtil

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"messier/app/dao"
	"messier/app/iot/guard/device"
	"messier/app/iot/setting"
	"messier/app/model"
	"messier/app/model/request"
	"messier/app/util/common"
	"messier/app/util/remote"
	"messier/app/util/tools"
	"os"
	"path"
	"strings"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/frame/g"

	lua "github.com/yuin/gopher-lua"

	"github.com/gogf/gf/os/gfile"

	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
)

// 远程更新

// 1 新建客户端。并获取对应的Key、Value
// 2 能够封装GET请求。分别获取 通讯插件列表、通讯插件详情。安装包最新版；安装包历史
// 3 能够测试远程服务是否好用

const (
	MiniLogin                  = "/system/miniLogin"
	ApiDeviceCommunicationInfo = "/custom/plugInUnit/get"
	ApiDeviceCommunicationList = "/custom/plugInUnit/smallList?plug_type=communicate"
	ApiRelease                 = "/custom/plugInUnit/smallList?plug_type=main"
	ApiInstall                 = "/custom/plugInUnit/downloadPlug"
	ApiAuthCheck               = "/system/auth/ping"
	ApiMainVersion             = "/custom/plugInUnit/mainVersion"
	ApiImageInfo               = "/custom/plugInUnit/downloadImg"
	ApiHistoryVersion          = "/custom/plugInUnit/historyVersion"
)

type Client struct {
	remoteUrl   string
	appId       string
	appKey      string
	appSecret   string
	accessToken string
}

type ApiRemotePlugin struct {
	Code int               `json:"code"`
	Data *RemotePluginResp `json:"data"`
	Msg  string            `json:"msg"`
}
type RemotePluginResp struct {
	Total int             `json:"total"`
	Data  []*RemotePlugin `json:"data"`
}
type RemotePlugin struct {
	Id             uint        `json:"id"`             // 插件ID
	TemplateName   string      `json:"name"`           // 插件名称
	TemplateType   string      `json:"nickname"`       // 插件类型
	Avatar         string      `json:"image"`          // 插件头像
	Install        bool        `json:"install"`        // 是否安装
	Updateable     bool        `json:"updateable"`     // 是否可更新
	InstallVersion string      `json:"installVersion"` // 安装版本
	Version        string      `json:"version"`        // 最新版本
	UpdatedAt      *gtime.Time `json:"updated_at"`     // 更新时间
	Size           string      `json:"size"`           // 上传大小
	Protocol       string      `json:"protocol"`       // 通讯协议
}

type RemotePluginFormat struct {
	Total int             `json:"total"`
	Data  []*RemotePlugin `json:"data"`
}

type ApiToken struct {
	Code int    `json:"code"`
	Data Token  `json:"data"`
	Msg  string `json:"msg"`
}

type Token struct {
	Token string `json:"token"`
}

func (c *Client) GetAccessToken() (string, error) {
	// 1 请求
	req := c.remoteUrl + MiniLogin
	data, err := remote.HTTPPost(req, g.Map{
		"app_id":     c.appId,
		"app_key":    c.appKey,
		"app_secret": c.appSecret,
	})
	if err != nil {
		return "", err
	}
	var ret *ApiToken
	err = json.Unmarshal(data, &ret)
	// 2 获取access_token 存缓存
	token := ret.Data.Token
	if len(token) > 0 {
		g.Redis().Do("SET", "accessToken", token)
		return token, nil
	}
	return "", fmt.Errorf("获取token失败")
}

func (c *Client) GetDeviceCommunicationPluginList() {

}

func (c *Client) GetDeviceCommunicationPluginInfo() {

}

func (c *Client) GetReleaseList() {

}

func (c *Client) GetReleaseInfo() {

}

func CheckValid(url *model.RemoteUrl, auth *model.SysConfigAuth) (bool, error) {
	if url == nil {
		return false, nil
	}
	req := url.Url + ApiAuthCheck
	if auth != nil {
		req += "?appId=" + auth.AppId
		req += "&appKey=" + auth.AppKey
		req += "&appSecret=" + auth.AppSecret
	}
	ret, err := remote.HTTPGet(req)
	if err != nil {
		return false, err
	}
	resp := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{}
	err = json.Unmarshal(ret, &resp)
	if err != nil {
		glog.Errorf("json unmarshal failed,err:%v", err)
	}
	if resp.Code != 0 {
		return false, gerror.New(resp.Message)
	}
	return true, nil
}

type RemotePluginExplain struct {
	Id        int         `json:"id"`         // 插件ID
	Name      string      `json:"name"`       // 插件名称
	Nickname  string      `json:"nickname"`   // 插件类型
	Version   string      `json:"version"`    // 最新版本
	CreatedAt *gtime.Time `json:"created_at"` // 创建时间
	Protocol  string      `json:"protocol"`   // 通讯协议
	Install   bool        `json:"install"`    // 是否安装
	Message   string      `json:"message"`    // 备注
	ModelName []string    `json:"model_name"` // 适配品牌和型号
	Author    string      `json:"author"`     // 插件作者
	Size      string      `json:"size"`       // 插件大小
}

type ApiRemotePluginExplain struct {
	Code int                  `json:"code"`
	Data *RemotePluginExplain `json:"data"`
	Msg  string               `json:"msg"`
}

type SysPlugInUnitFormat struct {
	Id        int         `json:"id"`         //
	Type      string      `json:"type"`       // 插件类型 main 主程序 communicate 通讯插件 function功能插件
	Name      string      `json:"name"`       // 插件名称
	Nickname  string      `json:"nickname"`   // 别名使用英文，数字，字符
	Version   string      `json:"version"`    // 最新版本
	CreatedAt *gtime.Time `json:"createdAt"`  //
	Protocol  string      `json:"protocol"`   // 通讯协议
	Message   string      `json:"message"`    // 备注
	Model     []int       `json:"model"`      // 型号
	ModelName []string    `json:"model_name"` // 型号名称
	Status    int         `json:"status"`     // 状态 0 草稿 1 发布
	Author    string      `json:"author"`     // 插件作者
	Size      string      `json:"size"`
}

type DownRemotePlugin struct {
	Name string              `json:"name"` // 插件名称
	File []byte              `json:"file"` // 文件流
	Info SysPlugInUnitFormat `json:"info"` // 插件信息
}

type ApiDownRemotePlugin struct {
	Code int               `json:"code"`
	Data *DownRemotePlugin `json:"data"`
	Msg  string            `json:"msg"`
}

type CommunicateFileInfo struct {
	Name     string
	Protocol string
	Version  string
}

type RemotePluginListReq struct {
	Model           string `json:"model" v:"required#请求参数错误"`
	Name            string `json:"name"` // 插件名称
	PluginInstallId string `json:"pluginInstallId"`
	request.Page
}

func (c *Client) getHeaderWithToken() g.Map {
	header := g.Map{}
	rToken, _ := c.GetAccessToken()
	if len(rToken) > 0 {
		header["Authorization"] = "Bearer " + rToken
	}

	return header
}

func (c *Client) getLocalToken() string {
	token, _ := g.Redis().Do("GET", "accessToken")
	return gconv.String(token)
}

func (c *Client) GetRemotePluginList(data *RemotePluginListReq) (*RemotePluginResp, error) {
	if c == nil || len(c.remoteUrl) == 0 {
		return &RemotePluginResp{}, nil
	}

	req := c.remoteUrl + ApiDeviceCommunicationList
	req += fmt.Sprintf("&pageSize=%v&pageNum=%v", data.PageSize, data.PageNum)
	// 如果是已安装或者可更新的，就取已安装的。否则制取未安装的。
	curInstallId, err := dao.GuardDeviceTslRemote.GetAllId()
	if err != nil {
		return nil, err
	}

	if data.Model == "installed" || data.Model == "updateable" {
		if len(curInstallId) == 0 {
			return &RemotePluginResp{
				Total: 0,
			}, nil
		}
		if len(curInstallId) > 0 {
			req += fmt.Sprintf("&pluginInstallId=%v&model=%v", strings.Join(gconv.Strings(curInstallId), ","), "installed")
		}
	} else {
		req += fmt.Sprintf("&pluginInstallId=%v&model=%v", strings.Join(gconv.Strings(curInstallId), ","), "install")
	}
	if len(data.Name) > 0 {
		req += fmt.Sprintf("&pluginName=%v", data.Name)
	}
	header := c.getHeaderWithToken()
	httpData, err := remote.HTTPGet(req, header)
	if err != nil {
		return nil, err
	}

	var ret *ApiRemotePlugin
	err = json.Unmarshal(httpData, &ret)
	if err != nil {
		glog.Errorf("parse data:%v to struct failed.err:%v", string(httpData), ret)
		return &RemotePluginResp{}, nil
	}
	if ret.Code != 0 {
		return nil, fmt.Errorf("远程仓库服务调用失败")
	}
	if len(ret.Data.Data) > 0 {
		ret.Data.Data = checkPluginInstall(ret.Data.Data)
		ret.Data.Data = checkModel(ret.Data.Data, data.Model)
		ret.Data.Total = len(ret.Data.Data)
	}
	return ret.Data, nil
}

func checkPluginInstall(data []*RemotePlugin) []*RemotePlugin {
	mDevice := map[uint]*device.DeviceTSLTemplate{}
	for _, t := range device.DeviceTSLMap {
		mDevice[t.RemoteId] = t
	}
	for _, datum := range data {
		if _, ok := mDevice[datum.Id]; ok {
			val := mDevice[datum.Id]
			datum.Install = true
			if datum.Version != val.Version {
				datum.Updateable = true
				datum.InstallVersion = val.Version
			}
		}
	}
	return data
}

func checkModel(data []*RemotePlugin, model string) []*RemotePlugin {
	ret := []*RemotePlugin{}
	switch model {
	case "install":
		for _, datum := range data {
			if datum.Install == false {
				ret = append(ret, datum)
			}
		}
		break
	case "installed":
		for _, datum := range data {
			if datum.Install == true {
				ret = append(ret, datum)
			}
		}
		break
	case "updateable":
		for _, datum := range data {
			if datum.Updateable == true {
				ret = append(ret, datum)
			}
		}
		break
	case "all":
		ret = data
		break
	default:
		ret = data
	}
	return ret
}

func (c *Client) GetRemotePluginInfo(id uint, version string) (*RemotePluginExplain, error) {
	if c == nil || len(c.remoteUrl) == 0 {
		return &RemotePluginExplain{}, nil
	}
	if id == 0 {
		return nil, fmt.Errorf("未选择任何插件")
	}

	req := c.remoteUrl + ApiDeviceCommunicationInfo + fmt.Sprintf("?plug_id=%d", id)
	if len(version) > 0 {
		req += fmt.Sprintf("&version=%v", version)
	}
	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return nil, err
	}
	var ret *ApiRemotePluginExplain
	err = json.Unmarshal(data, &ret)
	if err != nil {
		glog.Errorf("parse data:%v to struct failed.err:%v", string(data), ret)
		return &RemotePluginExplain{}, nil
	}
	if ret.Code != 0 {
		return nil, fmt.Errorf("远程仓库服务调用失败")
	}
	return ret.Data, nil
}

func (c *Client) GetInstall(id uint, version string) (*os.File, error) {
	ret, err := c.SlowGetPlugin(id, version)
	if err != nil {
		return nil, err
	}
	pluginInfo, err := c.UnzipAndInstall(ret)
	if err != nil {
		return nil, err
	}
	if pluginInfo == nil {
		return nil, gerror.New("安装包存在问题，请联系管理员")
	}
	// 3 更新模板
	tsl, err := dao.GuardDeviceTsl.Get(pluginInfo.TemplateType)
	if err != nil {
		return nil, err
	}
	if tsl == nil {
		t := &device.DeviceTSLTemplate{
			Name:     pluginInfo.TemplateName,
			Explain:  pluginInfo.TemplateMessage,
			Plugin:   pluginInfo.TemplateType,
			Protocol: pluginInfo.Protocol,
			Version:  pluginInfo.Version,
			Date:     pluginInfo.Date,
			RemoteId: id,
			Source:   "remote",
		}
		err = t.ReloadProperties(pluginInfo.Variables)
		if err != nil {
			return nil, err
		}
		err = device.AddDeviceTSL(t)
		if err != nil {
			return nil, err
		}
		return nil, c.CreateOrUpdateRemoteInfo(ret.Data.Info)
	} else {
		return nil, device.ModifyDeviceTSLPlugin(pluginInfo)
	}
}

func (c *Client) SlowGetPlugin(id uint, version string) (*ApiDownRemotePlugin, error) {
	req := c.remoteUrl + ApiInstall + fmt.Sprintf("?plug_id=%d", id)
	if len(version) > 0 {
		req += fmt.Sprintf("&version=%s", version)
	}
	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return nil, err
	}
	var ret *ApiDownRemotePlugin
	err = json.Unmarshal(data, &ret)
	if ret.Code != 0 {
		return nil, gerror.New(ret.Msg)
	}
	return ret, nil
}

func (c *Client) UnzipAndInstall(ret *ApiDownRemotePlugin) (*device.PluginBase, error) {

	dir := gfile.SelfDir()
	plugin := dir + "/plugin"
	fileName := gfile.Join(plugin, ret.Data.Name)
	newFile, err := gfile.Create(fileName)
	if err != nil {
		return nil, err
	}
	if newFile != nil {
		_, _ = newFile.Write(ret.Data.File)
		newFile.Close()
	}

	fileInfo := parseFileName(ret.Data.Name)
	if fileInfo == nil {
		return nil, gerror.New("远程通讯插件文件名错误，请联系插件市场供应商")
	}
	ok, err := dao.GuardDeviceTsl.CheckDeviceExistWithTypeAndVersion(fileInfo.Name, fileInfo.Version)
	if err != nil {
		return nil, err
	}
	if ok {
		return nil, gerror.New("插件已存在")
	}
	// 解压
	fileDir := gfile.Join(plugin, fileInfo.Name, fileInfo.Version)
	err = tools.Ungzip(fileName, fileDir)
	if err != nil {
		glog.Errorf("un gzip err %s", fileName)
		return nil, err
	}
	// 安装
	// 2 解析文件
	pluginInfo, err := getPluginExplain(fileDir)
	if err != nil {
		return nil, err
	}
	return pluginInfo, nil
}

func (c *Client) CreateOrUpdateRemoteInfo(info SysPlugInUnitFormat) error {
	j, err := json.Marshal(info)
	if err != nil {
		return gerror.New("结构体解析错误")
	}
	ok, err := dao.GuardDeviceTslRemote.CheckIsExist(info.Id)
	if err != nil {
		return err
	}
	if !ok {
		return dao.GuardDeviceTslRemote.Create(model.GuardDeviceTslRemote{
			RemoteId: info.Id,
			Param:    j,
		})
	}
	return dao.GuardDeviceTslRemote.Put(model.GuardDeviceTslRemote{
		RemoteId: info.Id,
		Param:    j,
	})
}

func (c *Client) GetMainInstall(id uint, version string) error {

	req := c.remoteUrl + ApiInstall + fmt.Sprintf("?plug_id=%d", id)
	if len(version) > 0 {
		req += fmt.Sprintf("&version=%s", version)
	}
	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return err
	}
	var ret *ApiDownRemotePlugin
	err = json.Unmarshal(data, &ret)
	if ret.Code != 0 {
		return gerror.New(ret.Msg)
	}
	base := strings.Split(ret.Data.Name, ".tar.gz")[0]
	s := strings.Split(base, "-")
	if len(s) < 4 {
		return gerror.New("安装包损坏")
	}
	name := s[0] + "-" + s[2] + "-" + s[3]
	if s[1] == common.SystemVersion {
		return gerror.New("已经是最新版本")
	}
	dir := gfile.SelfDir()
	plugin := dir + "/plugin/main"
	fileName := gfile.Join(plugin, ret.Data.Name)

	newFile, err := gfile.Create(fileName)
	if err != nil {
		return err
	}
	_, _ = newFile.Write(ret.Data.File)
	fileDir := gfile.Join(plugin, name)
	// 解压
	err = unzipUpdate(plugin, ret.Data.Name, fileDir)
	if err != nil {
		glog.Error(err)
		return gerror.New("安装包损坏")
	}
	return nil
}

type MainOnline struct {
	Code int            `json:"code"`
	Data *OnlineVersion `json:"data"`
	Msg  string         `json:"msg"`
}

type OnlineVersion struct {
	Version string `json:"version"`
	Id      int    `json:"id"`
}
type Version struct {
	Online string `json:"online"`
	Local  string `json:"local"`
	Id     int    `json:"id"`
}

func (c *Client) GetMainVersion() (*Version, error) {
	return &Version{
		Online: common.SystemVersion,
		Local:  common.SystemVersion,
	}, nil
	req := c.remoteUrl + ApiMainVersion

	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return &Version{
			Online: common.SystemVersion,
			Local:  common.SystemVersion,
		}, nil
	}
	var ret *MainOnline
	err = json.Unmarshal(data, &ret)
	if ret.Code != 0 {
		return nil, gerror.New(ret.Msg)
	}
	res := &Version{
		Online: ret.Data.Version,
		Local:  common.SystemVersion,
		Id:     ret.Data.Id,
	}
	return res, nil
}

type ImageOnline struct {
	Code int        `json:"code"`
	Data *ImageInfo `json:"data"`
	Msg  string     `json:"msg"`
}

type ImageInfo struct {
	File []byte `json:"file"`
	Name string `json:"name"`
}
type ImageFormat struct {
	Image []byte `json:"image"`
}

func (c *Client) GetImage(image string) (*ImageFormat, error) {
	req := c.remoteUrl + ApiImageInfo + fmt.Sprintf("?path=%v", image)
	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return nil, err
	}

	var ret *ImageOnline
	err = json.Unmarshal(data, &ret)
	if ret.Code != 0 {
		return nil, gerror.New(ret.Msg)
	}
	res := &ImageFormat{
		Image: ret.Data.File,
	}
	return res, nil
}

func parseFileName(name string) *CommunicateFileInfo {
	base := strings.Split(name, ".tar.gz")[0]
	s := strings.Split(base, "-")
	if len(s) < 3 {
		return nil
	}
	q := &CommunicateFileInfo{
		Name:     strings.Join(s[0:len(s)-2], "-"),
		Protocol: s[len(s)-2],
		Version:  s[len(s)-1],
	}
	return q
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

func unzipUpdate(tarPath string, fileName string, dirName string) error {
	dir := gfile.SelfDir()
	filePath := gfile.Join(tarPath, fileName)
	_, err := setting.GetCommandLinuxCon("tar -xvf " + filePath + " -C " + tarPath)
	if err != nil {
		return err
	}
	_, err = setting.GetCommandLinuxCon("rm " + dir + "/messier")
	if err != nil {
		return err
	}
	_, err = setting.GetCommandLinuxCon("cp " + dirName + "/messier " + dir)
	if err != nil {
		return err
	}
	return nil
}

type KeyValue struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type VersionFormat struct {
	Message   string      `json:"message"`   // 备注
	Protocol  string      `json:"protocol"`  // 通讯
	Version   string      `json:"version"`   // 版本
	UrlJson   []KeyValue  `json:"url_json"`  // 链接
	Size      string      `json:"size"`      // 大小
	CreatedAt *gtime.Time `json:"createdAt"` // 发布时间
	Author    string      `json:"author"`    // 作者
	IsUse     int         `json:"is_use"`    // 是否在用
}

type ApiHistoryVersionFormat struct {
	Code int              `json:"code"`
	Data []*VersionFormat `json:"data"`
	Msg  string           `json:"msg"`
}

func (c *Client) GetHistoryVersion(id int) ([]*VersionFormat, error) {
	if c == nil || len(c.remoteUrl) == 0 {
		return []*VersionFormat{}, nil
	}
	if id == 0 {
		return nil, fmt.Errorf("未选择任何插件")
	}
	req := c.remoteUrl + ApiHistoryVersion + fmt.Sprintf("?plug_id=%d", id)

	header := c.getHeaderWithToken()
	data, err := remote.HTTPGet(req, header)
	if err != nil {
		return nil, err
	}
	var ret *ApiHistoryVersionFormat
	err = json.Unmarshal(data, &ret)
	if err != nil {
		glog.Errorf("parse data:%v to struct failed.err:%v", string(data), ret)
		return []*VersionFormat{}, nil
	}
	if ret.Code != 0 {
		return nil, fmt.Errorf("远程仓库服务调用失败")
	}
	return ret.Data, nil
}
