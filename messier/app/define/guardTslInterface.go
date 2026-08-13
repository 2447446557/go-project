package define

import "messier/app/iot/guard/device"

type AddInterface struct {
	CollectInterfaceName string `json:"collInterfaceName"` // 采集接口名字
	CommInterfaceName    string `json:"commInterfaceName"` // 通信接口名字
	PollPeriod           int    `json:"pollPeriod"`
	OfflinePeriod        int    `json:"offlinePeriod"`
}

type ID struct {
	Id uint `json:"id"` // 采集接口ID
}

type CollectInterfaceTemplate struct {
	CollInterfaceName   string                 `json:"collInterfaceName"`   //采集接口
	CommInterfaceName   string                 `json:"commInterfaceName"`   //通信接口 		//通信队列
	PollPeriod          int                    `json:"pollPeriod"`          //采集周期
	OfflinePeriod       int                    `json:"offlinePeriod"`       //离线超时周期
	DeviceNodeCnt       int                    `json:"deviceNodeCnt"`       //设备数量
	DeviceNodeOnlineCnt int                    `json:"deviceNodeOnlineCnt"` //设备在线数量
	DeviceNodeMap       []*device.NodeTemplate `json:"deviceNodeMap"`       //节点表
	Duration            string                 `json:"duration"`
}

type InterfaceParamTemplate struct {
	Id                  uint   `json:"id"`
	CollInterfaceName   string `json:"collInterfaceName"`   // 采集接口
	CommInterfaceName   string `json:"commInterfaceName"`   // 通信接口
	PollPeriod          int    `json:"pollPeriod"`          // 采集周期
	OfflinePeriod       int    `json:"offlinePeriod"`       // 离线超时周期
	DeviceNodeCnt       int    `json:"deviceNodeCnt"`       // 设备数量
	DeviceNodeOnlineCnt int    `json:"deviceNodeOnlineCnt"` // 设备在线数量
	Status              int    `json:"status"`
}

type ServiceInfo struct {
	CollId     uint   `json:"collId"`
	DirectData string `json:"directData"`
}

type ServiceInfoFormat struct {
	Message string `json:"message"`
}

type SetInterfaceStatus struct {
	Id     uint `json:"id" v:"required#id不能为空"`
	Status int  `json:"status" v:"required|in:1,2#状态不能为空|状态只能为1或2"`
}
