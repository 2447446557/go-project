package network

import (
	"dataFaker/equipment/define"
	"dataFaker/utils/tools"
	"github.com/gogf/gf/v2/frame/g"
	"math/rand"
	"reflect"
	"time"
)

var (
	id          = 0
	code        = "network"
	name        = "网关信息"
	description = "channel下网关状态信息"
)

type Stt struct {
	channel      string
	Id           string  `json:"id" value:"网关ID"`
	CpuPercent   float64 `json:"cpu_percent" value:"CPU使用率"`
	DisPercent   float64 `json:"dis_percent" value:"磁盘使用率"`
	MemPercent   float64 `json:"mem_percent" value:"内存使用率"`
	DiskTotal    uint64  `json:"disk_total" value:"磁盘总大小(MB)"`
	DiskFree     uint64  `json:"disk_free" value:"磁盘可用大小(MB)"`
	DiskUsed     uint64  `json:"disk_used" value:"磁盘已使用大小(MB)"`
	MemTotal     uint64  `json:"mem_total" value:"内存总大小(MB)"`
	MemAvailable uint64  `json:"mem_available" value:"内存可用大小(MB)"`
	MemUsed      uint64  `json:"mem_used" value:"内存使用大小(MB)"`
	BootTime     uint64  `json:"boot_time" value:"上电时间"`
	Uptime       uint64  `json:"up_time" value:"运行时长"`
	RemoteIp     string  `json:"remote_ip" value:"IP地址"`
	l            *tools.Linear
}

// 返回数据
func (s *Stt) Info() *define.Label {
	// 结构体Tag写进g.Map
	t := reflect.TypeOf(*s)
	des := g.Map{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Tag.Get("json") != "" {
			des[sf.Tag.Get("json")] = sf.Tag.Get("value")
		}
	}

	var c Ctrl
	cInfo := c.Info()
	return &define.Label{
		ID:              id,
		Code:            code,
		Name:            name,
		FieldNumber:     len(s.Fields()),
		Description:     description,
		Detail:          des,
		CtrlFieldNumber: cInfo.CtrlFieldNumber,
		CtrlDetail:      cInfo.CtrlDetail,
	}
}

type Ctrl struct {
}

func (c *Ctrl) Fields() []string {
	return []string{}
}

// 返回Ctrl数据
func (c *Ctrl) Info() *define.Label {
	// 结构体Tag写进g.Map
	t := reflect.TypeOf(*c)
	des := g.Map{}
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Tag.Get("json") != "" {
			des[sf.Tag.Get("json")] = sf.Tag.Get("value")
		}
	}

	return &define.Label{
		ID:              id,
		Code:            code,
		Name:            name,
		Description:     description,
		Detail:          des,
		CtrlFieldNumber: len(c.Fields()),
		CtrlDetail:      des,
	}
}

func NewChannel(channel string, sv int, max, sa float64, t time.Time) *Stt {

	stt := &Stt{
		channel: channel,
		l: tools.NewLinearGen(
			time.Date(2022, 3, 29, 0, 0, 0, 0, time.Local),
			time.Date(2023, 3, 29, 0, 0, 0, 0, time.Local),
			0,
			max+sa),
	}
	return stt
}

func (s *Stt) Channel() string {
	return s.channel
}

func (s *Stt) Fields() []string {
	return []string{"id", "cpu_percent", "dis_percent", "mem_percent", "disk_total", "disk_free", "disk_used", "mem_total", "mem_available", "mem_used", "boot_time", "up_time", "remote_ip"}
}

func (s *Stt) retMap(now time.Time) map[string]interface{} {
	return map[string]interface{}{
		"id":            "230220",
		"cpu_percent":   20,
		"dis_percent":   40,
		"mem_percent":   50,
		"disk_total":    2048,
		"disk_free":     1024,
		"disk_used":     1024,
		"mem_total":     4096,
		"mem_available": 1024,
		"mem_used":      3072,
		"boot_time":     now.Unix(),
		"up_time":       time.Since(now),
		"remote_ip":     "192.168.1.2",
	}
}

func (s *Stt) retInterface(now time.Time) []interface{} {
	return []interface{}{
		now,
		s.Id,
		s.CpuPercent,
		s.DisPercent,
		s.MemPercent,
		s.DiskTotal,
		s.DiskFree,
		s.DiskUsed,
		s.MemTotal,
		s.MemAvailable,
		s.MemUsed,
		s.BootTime,
		s.Uptime,
		s.RemoteIp,
	}
}

func (s *Stt) simulate(on int, now time.Time) {
	//TODO: 模拟数据
}
func (s *Stt) rand(now time.Time) {
	rand.Seed(now.UnixNano())
	s.Id = "230220"
	s.CpuPercent = rand.Float64() * 100
	s.DisPercent = rand.Float64() * 100
	s.MemPercent = rand.Float64() * 100
	s.DiskTotal = 2048
	s.DiskFree = 1024
	s.DisPercent = 1024
	s.MemTotal = 4096
	s.MemAvailable = 1024
	s.MemUsed = 3072
	s.BootTime = uint64(now.Unix())
	s.Uptime = 3000
	s.RemoteIp = "192.168.1.2"
}

//OneShot 返回map型模拟数据
func (s *Stt) OneShot(on int, now time.Time) map[string]interface{} {
	s.simulate(on, now)
	return s.retMap(now)
}

//OneFake 返回数组型假数据
func (s *Stt) OneFake(on int, now time.Time) []interface{} {
	//随机假数据
	s.rand(now)
	return s.retInterface(now)
}

//OneFake 返回map型假数据
func (s *Stt) OneFakeMap(on int, now time.Time) map[string]interface{} {
	//随机假数据
	s.rand(now)
	return s.retMap(now)
}
