package mqttV5

import (
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"messier/app/iot/setting"
	"messier/app/util/tools"
	"strings"
	"time"
)

type OnlineData struct {
	Id           string  `json:"id"`
	CpuPercent   float64 `json:"cpu_percent"`
	DisPercent   float64 `json:"dis_percent"`
	MemPercent   float64 `json:"mem_percent"`
	DiskTotal    uint64  `json:"disk_total"`
	DiskFree     uint64  `json:"disk_free"`
	DiskUsed     uint64  `json:"disk_used"`
	MemTotal     uint64  `json:"mem_total"`
	MemAvailable uint64  `json:"mem_available"`
	MemUsed      uint64  `json:"mem_used"`
	BootTime     uint64  `json:"boot_time"`
	Uptime       uint64  `json:"up_time"`
	RemoteIp     string  `json:"remote_ip"`
}

func GetOnlineData() OnlineData {
	v, _ := mem.VirtualMemory()
	cc, _ := cpu.Percent(time.Second, false)
	d, _ := disk.Usage("/")
	n, _ := host.Info()

	ss := new(OnlineData)
	ss.Uptime = n.Uptime
	ss.BootTime = n.BootTime
	ss.MemPercent = tools.SaveTwoDecimal(2, v.UsedPercent)
	ss.CpuPercent = tools.SaveTwoDecimal(2, cc[0])
	ss.DisPercent = tools.SaveTwoDecimal(2, d.UsedPercent)
	ss.DiskTotal = d.Total / 1024 / 1024
	ss.DiskFree = d.Free / 1024 / 1024
	ss.DiskUsed = d.Used / 1024 / 1024
	ss.MemTotal = v.Total / 1024 / 1024
	ss.MemAvailable = v.Available / 1024 / 1024
	ss.MemUsed = v.Used

	ip, _ := setting.GetNetworkParam()
	for _, i := range ip.NetworkParam {
		if len(i.IP) == 0 {
			continue
		}
		if ss.RemoteIp == "" {
			ss.RemoteIp = i.IP
		} else if !strings.HasPrefix(i.IP, "192.") {
			ss.RemoteIp = i.IP
		}
	}
	return *ss
}
