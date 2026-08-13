package define

import (
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
)

type OnlineData struct {
	Path   string `json:"path"`                        // 路径
	Name   string `json:"name" v:"required#文件名未传"`     // 解压文件夹名
	Local  string `json:"local" v:"required#本地版本号未传"`  // 本地版本
	Online string `json:"online" v:"required#线上版本号未传"` // 线上版本

}

type SysInfo struct {
	HostInfo            *host.InfoStat         `json:"host_info"`
	MemInfo             *mem.VirtualMemoryStat `json:"mem_info"`
	DiskInfo            *disk.UsageStat        `json:"disk_info"`
	GwInfo              *Gw                    `json:"gw_info"`
	SoftVersion         string                 `json:"soft_version"`          // 软件版本
	BuiltTime           string                 `json:"built_time"`            // 发布时间
	CpuPercent          float64                `json:"cpu_percent"`           // cpu 已用百分比
	DeviceOnlinePercent float64                `json:"device_online_percent"` // 设备在线百分比
	DevicePacketLoss    float64                `json:"device_packet_loss"`    // 设备丢包率
	DeviceOnlineCount   int                    `json:"device_online_count"`   // 设备在线数
	DeviceOfflineCount  int                    `json:"device_offline_count"`  // 设备离线数
}

type Percent struct {
	Percent float64 `json:"percent"`
}

type Gw struct {
	Name string `json:"name"`
	Id   string `json:"id"`
}
