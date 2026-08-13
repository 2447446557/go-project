package ttlMaster

import (
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"time"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gconv"
)

// ttlMaster的IP地址
var HOST = g.Cfg().GetString("ttlMaster.ip")

// 系统信息
var get_SYS = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"sys"}}

func GetSys() string {
	return request("", get_SYS)
}

// 网口配置
var get_Net = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"net"}}

func GetNet() string {
	return request("", get_Net)
}

// TCP/IP 设置
var get_Tcp = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"tcp"}}

func GetTcp() string {
	return request("", get_Tcp)
}

// 串口详细
var get_Uart = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"uart"}}

func GetUart() string {
	return request("", get_Uart)
}

// Modbus主动查询
// 配置
var get_Poll = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"poll"}}

func GetPoll() string {
	return request("", get_Poll)
}

// 刷新当前值
var get_PollValue = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"pollvalue"}}

func GetPollValue() string {
	return request("", get_PollValue)
}

// 高级功能
// 8输入8输出IO
var get_Gpio = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"gpio"}}

func GetGpio() string {
	return request("", get_Gpio)
}

// 其他
var get_More = ReqBody{Rmtcfg: "get", Clientid: "adminadmin", Id: "0", Dev: []string{"more"}}

func GetMore() string {
	return request("", get_More)
}

// 请求数据定义
type ReqBody struct {
	Rmtcfg   string      `json:"rmtcfg"`   //
	Clientid string      `json:"clientid"` //
	Id       string      `json:"id"`       //
	Dev      interface{} `json:"dev"`      //
}

// 转换为字符串
func (r *ReqBody) String() string {
	return gconv.String(*r)
}

// 发送指令到ttlMaster
// POST方式提交
func request(query string, body ReqBody) string {
	str := body.String()
	glog.Debug(str)
	c := ghttp.NewClient().Timeout(5 * time.Second)
	if r, err := c.Post(
		HOST,
		str,
	); err != nil {
		glog.Error(err)
	} else {
		defer r.Close()
		glog.Debug(r.ReadAllString())
		//解析
	}
	return ""
}
