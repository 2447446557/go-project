package service

import (
	"context"
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/iot/setting"
	"messier/app/util/common"
	"messier/app/util/tools"
	"net"
	"strconv"
	"time"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/os/gfile"

	"github.com/gogf/gf/util/gconv"

	"github.com/shirou/gopsutil/host"

	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/v3/cpu"

	"github.com/gogf/gf/frame/g"
)

type sysNetwork struct{}

var SysNetwork = new(sysNetwork)

// GetNetworkParam 获取当前网络参数
// @Summary 获取当前网络参数
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=setting.NetworkParamMapTemplate} "成功返回"
// @Router /system/monitor/network/list [get]
func (s *sysNetwork) GetNetworkParam() (setting.NetworkParamMapTemplate, error) {
	ret := setting.NetworkParamMapTemplate{
		NetworkParam: make(map[string]setting.NetworkParamTemplate, 0),
	}
	res, err := setting.GetNetworkParam()
	if err != nil {
		g.Log().Errorf("获取网卡信息错误 %v", err)
		return ret, err
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ret, err
	}
	var LoopBack []string
	for _, address := range addrs {
		// 检查ip地址判断是否回环地址
		if ipnet, ok := address.(*net.IPNet); ok && ipnet.IP.IsLoopback() {
			LoopBack = append(LoopBack, gconv.String(ipnet.IP))
		}
	}
	for k, v := range res.NetworkParam {
		if net.ParseIP(v.IP) == nil || tools.InArray(v.IP, LoopBack) || v.Name == "lo" {
			continue
		}
		ret.NetworkParam[k] = v
	}
	return ret, nil
}

// ModifyNetworkConfigParam 修改网络参数
// @Summary 修改网络参数
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Param data body setting.NetworkConfigParamTemplate true "参数"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/network/edit [put]
func (s *sysNetwork) ModifyNetworkConfigParam(data setting.NetworkConfigParamTemplate) error {
	// ifconfig 设置
	var err error
	if len(data.ProjectIp) > 0 {
		dataP := g.Map{}
		dataP["ip"] = data.ProjectIp
		if len(data.ProjectPort) > 0 {
			dataP["port"] = data.ProjectPort
		}
		_, err := dao.Project.Ctx(context.TODO()).Where(1).Update(dataP)
		if err != nil {
			glog.Error("mysql错误: ", err)
		}
	}
	if data.ConfigEnable == true {
		if data.DHCPEnable == true {
			_, err = setting.GetCommandLinuxCon("ifconfig " + data.Name + " up")
			glog.Debugf("ifconfig " + data.Name + " up")
			if err != nil {
				g.Log().Errorf("网卡启用失败： %v", err)
				return err
			}
		} else {
			// 手动
			_, err = setting.GetCommandLinuxCon("ifconfig " + data.Name + " " + data.ConfigIP + " netmask " + data.ConfigNetmask + " up")
			glog.Debugf("ifconfig " + data.Name + " " + data.ConfigIP + " netmask " + data.ConfigNetmask + " up")
			if err != nil {
				g.Log().Errorf("网卡设置失败： %v", err)
				return err
			}
			_, err = setting.GetCommandLinuxCon("ifconfig " + data.Name + " up")
			glog.Debugf("ifconfig " + data.Name + " " + data.ConfigIP + " netmask " + data.ConfigNetmask + " up")
			if err != nil {
				g.Log().Errorf("网卡设置失败： %v", err)
				return err
			}
		}
	} else {
		_, err = setting.GetCommandLinuxCon("ifconfig " + data.Name + " down")
		glog.Debugf("ifconfig " + data.Name + " down")
		if err != nil {
			g.Log().Errorf("网卡停用失败： %v", err)
			return err
		}
	}

	HostInfo, _ := host.Info()
	path := ""
	// 写入文件
	if HostInfo.KernelVersion == "4.14.111" {
		path = "/etc/network/interfaces"
		ret, err := s.GetNetworkParam()
		if err != nil {
			return err
		}
		ip0, netMask0, gateway0 := "", "", ""
		ip1, netMask1 := "", ""
		if data.Name == "eth0" {
			if _, ok := ret.NetworkParam["eth1"]; ok && data.Name != "eth1" {
				ip1 = "address " + ret.NetworkParam["eth1"].IP
				netMask1 = "netmask " + ret.NetworkParam["eth1"].Netmask
			}
			ip0 = "address " + data.ConfigIP
			netMask0 = "netmask " + data.ConfigNetmask
			gateway0 = "gateway " + data.ConfigGateway
		} else if data.Name == "eth1" {
			if _, ok := ret.NetworkParam["eth0"]; ok && data.Name != "eth0" {
				ip0 = "address " + ret.NetworkParam["eth0"].IP
				netMask0 = "netmask " + ret.NetworkParam["eth0"].Netmask
				gateway0 = "gateway " + ret.NetworkParam["eth0"].Gateway
			}
			ip1 = "address " + data.ConfigIP
			netMask1 = "netmask " + data.ConfigNetmask
		}
		gfile.Create(path)
		result := "auto lo\niface lo inet loopback\n\nauto eth0\nallow-hotplug eth0\niface eth0 inet static\n" + ip0 + "\n" + netMask0 + "\n" + gateway0 + "\n\nauto eth1\nallow-hotplug eth1\niface eth1 inet static\n" + ip1 + "\n" + netMask1 + "\n"
		gfile.PutContents(path, result)
	} else if HostInfo.KernelVersion == "4.4.83" {
		ip := "IPADDR=" + data.ConfigIP
		netMask := "NETMASK=" + data.ConfigNetmask
		if data.Name == "eth0" {
			path = "/etc/net.conf"
			gfile.Create(path)
			gateway := "GATEWAY=" + data.ConfigGateway
			result := "METHOD=STATIC\n" + ip + "\n" + netMask + "\n" + gateway
			gfile.PutContents(path, result)
		} else if data.Name == "eth1" {
			path = "/etc/net2.conf"
			gfile.Create(path)
			result := "METHOD=STATIC\n" + ip + "\n" + netMask + "\n"
			gfile.PutContents(path, result)
		}
	}
	// 修改前端请求地址
	dir := gfile.SelfDir()
	webPath := dir + "/public/js/api/api.js"
	gfile.Create(webPath)
	webResult := "var VUE_APP_BASE_API = 'http://" + data.ConfigIP + ":8080'\n" + "window.serverAPI = {" + "\n" + "VUE_APP_BASE_API" + "\n" + "}"
	gfile.PutContents(webPath, webResult)
	return nil
}

// GetNetwork 根据网络名称获取参数
// @Summary 根据网络名称获取参数
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Param name formData string true "网口名称"      example()
// @Success 0 {object} 	response.Response{data=setting.NetworkParamMapTemplate} "成功返回"
// @Router /system/monitor/network/get [get]
func (s *sysNetwork) GetNetwork(name string) (ret setting.NetworkParamTemplate, err error) {
	ret, err = setting.GetNetwork(name)
	if err != nil {
		g.Log().Errorf("获取网卡信息错误 %v", err)
		return ret, err
	}
	return ret, nil
}

// GetCpuPercent 获取当前cpu使用率
// @Summary 获取当前cpu使用率
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=define.Percent} "成功返回"
// @Router /system/monitor/network/cpu [get]
func (s *sysNetwork) GetCpuPercent() (define.Percent, error) {
	ret := define.Percent{}
	percent, err := cpu.Percent(time.Second, false)
	if err != nil {
		g.Log().Errorf("获取CPU信息错误 %v", err)
		return ret, err
	}
	ret.Percent, _ = strconv.ParseFloat(fmt.Sprintf("%.1f", percent[0]), 64)
	return ret, nil
}

// GetMemPercent 获取当前内存使用率
// @Summary 获取当前内存使用率
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=define.Percent} "成功返回"
// @Router /system/monitor/network/mem [get]
func (s *sysNetwork) GetMemPercent() (define.Percent, error) {
	ret := define.Percent{}
	memInfo, err := mem.VirtualMemory()
	if err != nil {
		g.Log().Errorf("获取内存信息错误 %v", err)
		return ret, err
	}
	ret.Percent, _ = strconv.ParseFloat(fmt.Sprintf("%.1f", memInfo.UsedPercent), 64)
	return ret, nil
}

// GetDiskPercent 获取当前硬盘使用率
// @Summary 获取当前硬盘使用率
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=define.Percent} "成功返回"
// @Router /system/monitor/network/disk [get]
func (s *sysNetwork) GetDiskPercent() (define.Percent, error) {
	ret := define.Percent{}
	parts, err := disk.Partitions(true)
	if err != nil {
		g.Log().Errorf("获取硬盘信息错误 %v", err)
		return ret, err
	}
	var diskInfo = &disk.UsageStat{}
	for _, v := range parts {
		if v.Mountpoint == "/" {
			diskInfo, err = disk.Usage(v.Mountpoint)
			if err != nil {
				g.Log().Errorf("获取硬盘信息错误 %v", err)
				return ret, err
			}
			break
		}
	}
	ret.Percent, err = strconv.ParseFloat(fmt.Sprintf("%.1f", diskInfo.UsedPercent), 64)
	return ret, nil
}

// GetHostInfo 获取本地host信息
// @Summary 获取本地host信息
// @X-module  {"name": "system"}
// @Tags 网络,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/network/info [get]
func (s *sysNetwork) GetHostInfo() (*define.SysInfo, error) {
	HostInfo, _ := host.Info()
	MemInfo, _ := mem.VirtualMemory()
	parts, _ := disk.Partitions(true)
	cpuInfo, _ := s.GetCpuPercent()
	gwInfo := &define.Gw{
		Name: g.Cfg().GetString("gw.name"),
		Id:   g.Cfg().GetString("gw.clientId"),
	}
	// top -p $(pidof 二进制)
	var diskInfo = &disk.UsageStat{}
	for _, v := range parts {
		if v.Mountpoint == "/" {
			diskInfo, _ = disk.Usage(v.Mountpoint)
			break
		}
	}
	commLossPercent := device.GetDevicePacketLoss()
	ret := define.SysInfo{
		HostInfo:         HostInfo,
		MemInfo:          MemInfo,
		DiskInfo:         diskInfo,
		GwInfo:           gwInfo,
		SoftVersion:      common.SystemVersion,
		BuiltTime:        common.BuiltTime,
		CpuPercent:       cpuInfo.Percent,
		DevicePacketLoss: commLossPercent,
	}
	dCount := device.GetDeviceCount()
	if dCount != nil {
		ret.DeviceOnlinePercent = dCount.Percent
		ret.DeviceOnlineCount = dCount.Online
		ret.DeviceOfflineCount = dCount.Offline
	}

	return &ret, nil
}
