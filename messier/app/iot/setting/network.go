package setting

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"messier/app/iot/guard/utils"
	"messier/app/util/common"
	"net"
	"os/exec"
	"runtime"
	"strings"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/glog"
)

type NetworkNameListTemplate struct {
	Name []string `json:"Name"`
}

type NetworkParamTemplate struct {
	Index        int                        `json:"Index"` // positive integer that starts at one, zero is never used
	MTU          int                        `json:"MTU"`   // maximum transmission unit
	Name         string                     `json:"Name"`  // e.g., "en0", "lo0", "eth0.100"
	MAC          string                     `json:"MAC"`   // IEEE MAC-48, EUI-48 and EUI-64 form
	Flags        string                     `json:"Flags"` // e.g., FlagUp, FlagLoopback, FlagMulticast
	IP           string                     `json:"IP"`
	Netmask      string                     `json:"Netmask"`
	Gateway      string                     `json:"Gateway"`
	ConfigEnable bool                       `json:"config_enable"` // 是否启用配置 1启用 0 停用
	ConfigParam  NetworkConfigParamTemplate `json:"ConfigParam"`
}

type NetworkConfigParamTemplate struct {
	Name          string `json:"Name"`                                // 网卡名称
	ConfigEnable  bool   `json:"ConfigEnable"`                        // 是否启用配置 1启用 0 停用
	DHCPEnable    bool   `json:"DHCPEnable"`                          // 自动还是手动 1 自动 0 手动
	ConfigIP      string `json:"ConfigIP" v:"required#IP不能为空"`        // ip
	ConfigNetmask string `json:"ConfigNetmask" v:"required#子网掩码不能为空"` // 子网掩码
	ConfigGateway string `json:"ConfigGateway"`                       // 网关
	ProjectIp     string `json:"ProjectIp"`                           // 本地项目IP
	ProjectPort   string `json:"ProjectPort"`                         // 本地项目端口
}

type NetworkParamMapTemplate struct {
	NetworkParam map[string]NetworkParamTemplate `json:"NetworkParam"`
}

var NetworkParamMap = &NetworkParamMapTemplate{
	NetworkParam: make(map[string]NetworkParamTemplate, 0),
}

var NetworkConfigParamList = make(map[string]NetworkConfigParamTemplate, 0)

func init() {

}

// 获取当前网络参数
func GetNetworkParam() (ret NetworkParamMapTemplate, err error) {
	inters, err := net.Interfaces()
	if err != nil {
		glog.Errorf("获取网卡信息错误 %v", err)
		return ret, err
	}
	ret = NetworkParamMapTemplate{
		NetworkParam: make(map[string]NetworkParamTemplate, len(inters)),
	}
	param := NetworkParamTemplate{}
	for _, v := range inters {
		configEnable := false
		if strings.Contains(gconv.String(v.Flags), "up") {
			configEnable = true
		}
		param.Index = v.Index
		param.Name = v.Name
		param.MTU = v.MTU
		param.MAC = strings.ToUpper(hex.EncodeToString(v.HardwareAddr))
		param.Flags = v.Flags.String()
		param.IP, param.Netmask = GetIPAndMask(v.Name)
		param.Gateway = GetGateway(v.Name)
		param.ConfigEnable = configEnable
		param.ConfigParam = NetworkConfigParamList[v.Name]
		ret.NetworkParam[v.Name] = param
	}
	return ret, err
}

func GetNetwork(name string) (ret NetworkParamTemplate, err error) {
	inters, err := net.Interfaces()
	if err != nil {
		glog.Errorf("获取网卡信息错误 %v", err)
		return ret, err
	}
	ret = NetworkParamTemplate{}
	param := NetworkParamTemplate{}
	for _, v := range inters {
		configEnable := false
		if strings.Contains(gconv.String(v.Flags), "up") {
			configEnable = true
		}
		if name == v.Name {
			param.Index = v.Index
			param.Name = v.Name
			param.MTU = v.MTU
			param.MAC = strings.ToUpper(hex.EncodeToString(v.HardwareAddr))
			param.Flags = v.Flags.String()
			param.IP, param.Netmask = GetIPAndMask(v.Name)
			param.Gateway = GetGateway(v.Name)
			param.ConfigEnable = configEnable
			param.ConfigParam = NetworkConfigParamList[v.Name]
			ret = param
			break
		}
	}
	return ret, nil
}

func GetIPAndMask(name string) (ip, netmask string) {

	inter, err := net.InterfaceByName(name)
	if err != nil {
		return "", ""
	}
	address, _ := inter.Addrs()
	for _, addr := range address {
		if ip, ok := addr.(*net.IPNet); ok && !ip.IP.IsLoopback() {
			if ip.IP.To4() != nil {
				return ip.IP.String(), net.IP(ip.Mask).String()
			}
		}
	}

	return "", ""
}

func GetGateway(name string) string {
	if runtime.GOOS == "linux" {
		out, err := exec.Command("/bin/sh", "-c",
			fmt.Sprintf("route -n | grep %s | grep UG | awk '{print $2}'", name)).Output()
		if err != nil {
			return ""
		}
		return strings.Trim(string(out), "\n")
	}

	return ""
}

func AddNetworkConfigParam(configParam NetworkConfigParamTemplate) error {
	param, ok := NetworkParamMap.NetworkParam[configParam.Name]
	if ok == false {
		return errors.New("网卡名字不存在")
	}
	NetworkConfigParamList[configParam.Name] = configParam
	param.ConfigParam = configParam
	NetworkParamMap.NetworkParam[configParam.Name] = param
	NetworkParaWrite()

	return nil
}

// 修改网络参数
func ModifyNetworkConfigParam(configParam NetworkConfigParamTemplate) error {
	_, err := GetNetwork(configParam.Name)
	if err != nil {
		return err
	}

	return nil
}

// 删除网络参数
func DeleteNetworkConfigParam(name string) error {
	param, ok := NetworkParamMap.NetworkParam[name]
	if ok == false {
		return errors.New("网卡名字不存在")
	}

	delete(NetworkConfigParamList, name)
	NetworkParaWrite()

	configParam := NetworkConfigParamTemplate{}
	param.ConfigParam = configParam
	NetworkParamMap.NetworkParam[name] = param

	return nil
}

func (n *NetworkParamTemplate) CmdSetDHCP() error {

	//非阻塞,动态获取IP有可能不成功
	if common.SystemType == "linux" {
		out, err := exec.Command("/bin/sh", "-c",
			fmt.Sprintf("udhcpc -i %s", n.Name)).Output()
		if err != nil {
			glog.Debugf("网卡[%s]动态获取IP失败 %s %v", n.Name, string(out), err)
			return err
		}
		glog.Debugf("网卡[%s]动态获取IP成功 %s", n.Name, string(out))
	}

	return nil
}

func (n *NetworkParamTemplate) CmdSetStaticIP() {

	//strNetMask := "netmask " + n.Netmask
	//cmd := exec.Command("ifconfig",
	//	n.Name,
	//	n.IP,
	//	strNetMask)
	//
	//var out bytes.Buffer
	//cmd.Stdout = &out
	//cmd.Start() //执行到此,直接往后执行

	if common.SystemType == "linux" {
		out, err := exec.Command("/bin/sh", "-c",
			fmt.Sprintf("ifconfig %s %s netmask %s", n.Name, n.ConfigParam.ConfigIP, n.ConfigParam.ConfigNetmask)).Output()
		if err != nil {
			glog.Debugf("网卡[%s]设置IP[%s]Netmask[%s]失败 %s %v", n.Name, n.ConfigParam.ConfigIP, n.ConfigParam.ConfigNetmask, string(out), err)
		} else {
			glog.Debugf("网卡[%s]设置IP[%s]Netmask[%s]成功", n.Name, n.ConfigParam.ConfigIP, n.ConfigParam.ConfigNetmask)
		}

		out, err = exec.Command("/sbin/route", "add", "default", "gw", n.ConfigParam.ConfigGateway).Output()
		if err != nil {
			glog.Debugf("网卡[%s]添加默认网关[%s]失败 %s %v", n.Name, n.ConfigParam.ConfigGateway, string(out), err)
			return
		}
		glog.Debugf("网卡[%s]添加默认网关[%s]成功", n.Name, n.ConfigParam.ConfigGateway)
	}

}

func NetworkParaRead() bool {
	data, err := utils.FileRead("/selfpara/networkPara.json")
	if err != nil {
		if strings.Contains(err.Error(), "no such directory") {
			glog.Debug("打开网络配置json文件失败")
		} else {
			glog.Debugf("打开网络配置json文件失败 %v", err)
		}
		return false
	}

	err = json.Unmarshal(data, &NetworkConfigParamList)
	if err != nil {
		glog.Errorf("格式化网络配置json文件失败 %v", err)
		return false
	}
	glog.Debug("打开网络配置json文件成功")

	GetNetworkParam()
	for _, v := range NetworkParamMap.NetworkParam {
		if v.ConfigParam.ConfigEnable == false {
			continue
		}
		if v.ConfigParam.DHCPEnable == true {
			_ = v.CmdSetDHCP()
		} else {
			v.CmdSetStaticIP()
		}
	}

	return true
}

func NetworkParaWrite() {
	utils.DirIsExist("./selfpara")
	sJson, _ := json.Marshal(NetworkConfigParamList)

	err := utils.FileWrite("/selfpara/networkPara.json", sJson)
	if err != nil {
		glog.Warningf("写入网络配置json文件失败 %v", err)
		return
	}
	glog.Debugf("写入网络配置json文件成功")
}
