package communication

import (
	"context"
	"encoding/json"
	"messier/app/dao"
	"messier/app/iot/setting"
	"messier/app/util/common"
	"messier/app/util/remote"
	"net"
	"os/exec"
	"time"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/os/glog"

	"github.com/go-ping/ping"
	"github.com/gogf/gf/frame/g"
)

var (
	ApiKey            = g.Cfg().GetString("center.apiKey")
	ApiSecret         = g.Cfg().GetString("center.apiSecret")
	ClientId          = g.Cfg().GetString("gw.clientId")
	CenterEnable      = g.Cfg().GetBool("center.enable")
	LocalCenterEnable = g.Cfg().GetBool("localCenter.enable")
	isBeating         = false
	isFailed          = 0
)

const (
	Cloud      = "/ossp-center"
	Local      = "/bq-base-business"
	ApiHeart   = "/api/deviceDocking/receiveGatewayHeart"
	ApiGateway = "/api/deviceDocking/gatewayInitialization"
	ApiPlugin  = "/api/deviceDocking/gatewayPluginRenew"
)

// 测网口是否插入网线
func Wlan() bool {
	bo := true
	if common.SystemType == "linux" {
		cmd := "mii-tool eth0"
		_, err := exec.Command("/bin/sh", "-c", cmd).Output()
		if err != nil {
			bo = false
		}
	} else {
		bo = false
	}
	return bo
}

func Wlan2() bool {
	bo := true
	if common.SystemType == "linux" {
		cmd := "mii-tool eth1"
		_, err := exec.Command("/bin/sh", "-c", cmd).Output()
		if err != nil {
			bo = false
		}
	} else {
		bo = false
	}
	return bo
}

type GuardDeviceTsl struct {
	Name     string      `json:"name"`
	Explain  string      `json:"explain"`
	Plugin   string      `json:"plugin"`
	Protocol string      `json:"protocol"`
	Version  string      `json:"version"`
	Source   string      `json:"source"`
	Date     *gtime.Time `json:"date"`
	Status   int         `json:"status"`
}

type PluginApi struct {
	Name                  string      `json:"name"`
	MouldInfo             string      `json:"mouldInfo"`
	PluginType            string      `json:"pluginType"`
	CommunicationProtocol string      `json:"communicationProtocol"`
	VersionCode           string      `json:"versionCode"`
	InstallTime           *gtime.Time `json:"installTime"`
	Status                int         `json:"status"`
	GatewaySerialNumber   string      `json:"gatewaySerialNumber"`
	//Source                string      `json:"source"`
}

type NetworkApi struct {
	Name    string `json:"name"`
	IP      string `json:"ip"`
	Netmask string `json:"netmask"`
	Gateway string `json:"gateway"`
}

type ApiToken struct {
	Code int       `json:"code"`
	Data ProjectId `json:"data"`
}

type ProjectId struct {
	ProjectId string `json:"projectId"`
}

func Heart(uri string, category string) {
	switch category {
	case "local":
		uri = uri + Local
		if !LocalCenterEnable {
			isBeating = false
			isFailed = 0
			return
		}
		if !Wlan2() {
			isBeating = false
			isFailed = 0
			return
		}
		break
	case "cloud":
		uri = uri + Cloud
		if !CenterEnable {
			isBeating = false
			isFailed = 0
			return
		}
		if !Wlan() {
			isBeating = false
			isFailed = 0
			return
		}
		break
	default:
	}
	//if isFailed < 3 {
	header := g.Map{
		"apiKey":       ApiKey,
		"apiSecret":    ApiSecret,
		"Content-Type": "application/json",
	}
	version := common.SystemVersion
	data := g.Map{
		"dataTime": gtime.Now(),
		"sn":       ClientId,
		"version":  gconv.String(version),
	}
	res, err := remote.HTTPPost(uri+ApiHeart, data, header)
	if err != nil {
		glog.Error(category, "心跳链接失败: ", err)
		isFailed += 1
	} else {
		if !isBeating {
			// 从心跳返回中获取项目id
			var ret *ApiToken
			prjId := ""
			err = json.Unmarshal(res, &ret)
			if err != nil && len(ret.Data.ProjectId) > 0 {
				prjId = ret.Data.ProjectId
			}
			if len(prjId) > 0 {
				_, err := dao.Project.Ctx(context.TODO()).Where(1).Update(g.Map{
					dao.Project.Columns.Projectid: prjId,
				})
				if err != nil {
					glog.Error("mysql错误: ", err)
				}
			}
			// 网关插件列表信息
			var tsl []*PluginApi
			err = dao.GuardDeviceTsl.Ctx(context.TODO()).
				Fields("name as name", "explain as mouldInfo", "plugin as pluginType",
					"protocol as communicationProtocol", "version as versionCode", "date as installTime",
					"status as status").Scan(&tsl)
			if err != nil {
				glog.Error(category, err)
			}
			for _, v := range tsl {
				v.GatewaySerialNumber = ClientId
			}
			plugin := g.Map{
				"gatewayPluginList": tsl,
				"serialNumber":      ClientId,
			}
			_, err = remote.HTTPPost(uri+ApiPlugin, plugin, header)
			if err != nil {
				glog.Error(category, err)
			}
			// 网关基础信息
			network, err := setting.GetNetworkParam()
			if err != nil {
				glog.Error(category, err)
			}
			networkList := make([]*NetworkApi, 0)
			if len(network.NetworkParam) > 0 {
				for _, v := range network.NetworkParam {
					if v.ConfigEnable {
						networkList = append(networkList, &NetworkApi{
							Name:    v.Name,
							IP:      v.IP,
							Netmask: v.Netmask,
							Gateway: v.Gateway,
						})
					}
				}
			}
			gateway := g.Map{
				"versionCode":            common.SystemVersion,
				"serialNumber":           ClientId,
				"networkInformationList": networkList,
			}
			_, err = remote.HTTPPost(uri+ApiGateway, gateway, header)
			if err != nil {
				glog.Error(category, err)
			} else {
				isBeating = true
			}
		}
	}
	//}
}

func Ping(ip string) bool {
	addr := net.ParseIP(ip)
	if addr == nil {
		return false
	}
	pinger, err := ping.NewPinger(ip)
	if err != nil {
		return false
	}
	pinger.Count = 5
	pinger.Timeout = time.Second * 10
	pinger.SetPrivileged(true)

	err = pinger.Run()
	if err != nil {
		return false
	}
	stats := pinger.Statistics()
	// 如果回包大于等于1则ping通
	if stats.PacketsRecv >= 1 {
		return true
	} else {
		return false
	}
}
