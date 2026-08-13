package nbe0923

import (
	"hash/crc32"
	"sync"
	"time"

	"github.com/baiqingenergy/guards/internal/app/nb/nbconn"
)

func NewNbe0923Server(server string) {

	log.Info("nbe server start...", server)
	err := nbconn.NewServer(server, func(conn *nbconn.Conn) {
		defer conn.Close()
		log.Info(conn.RemoteAddr(), "connected to ", server)
		//通讯循环处理
		InitProcess(conn)
		conn.Close()
		log.Info(conn.RemoteAddr(), "closed by ", server)
	})
	if err != nil {
		log.Error("nbe server error:", err)
	}
}

func NewNbe0923ReadServer(server string) {
	Init()
	log.Info("nbe server start...", server)
	err := nbconn.NewServer(server, func(conn *nbconn.Conn) {
		defer conn.Close()
		log.Info(conn.RemoteAddr(), "connected to ", server)
		//通讯循环处理
		ReadProcess(conn)
		conn.Close()
		log.Info(conn.RemoteAddr(), "closed by ", server)
	})
	if err != nil {
		log.Error("nbe server error:", err)
	}
}

func Nbe0923GuardServer(server, checkinUrl string, liveCheckTimeoutSeconds int64) {
	//数据缓存
	valueCache := InitLiveData(liveCheckTimeoutSeconds)

	log.Info("nbe server start...", server)
	err := nbconn.NewServer(server, func(conn *nbconn.Conn) {
		defer conn.Close()
		log.Info(conn.RemoteAddr(), "connected to ", server)

		//通讯循环处理
		GuardProcess(conn, valueCache, checkinUrl)

		conn.Close()
		log.Info(conn.RemoteAddr(), "closed by ", server)
	})
	if err != nil {
		log.Error("nbe server error:", err)
	}
}

type LiveData struct {
	timeOut   int64
	devices   map[int]string
	sendOrnot map[int]bool

	mu   sync.Mutex
	data map[int]int64
}

func InitLiveData(timeout int64) LiveData {
	return LiveData{
		timeOut:   timeout,
		devices:   make(map[int]string),
		sendOrnot: make(map[int]bool),
		data:      make(map[int]int64),
	}
}

func (c *LiveData) Add(channel string) {
	hc := hashCode(channel)
	c.devices[hc] = channel
	c.Update(hc, time.Now().Unix())
}

// 更新方法
func (c *LiveData) Update(channel int, timeStamp int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[channel] = timeStamp
}

// 比较并更新
func (c *LiveData) CheckLiveAndUpdate(channel int, timeStamp int64) bool {
	c.mu.Lock()
	//读取对应channel的时间戳数据
	value, ok := c.data[channel]
	c.mu.Unlock()
	//更新数据
	c.Update(channel, timeStamp)

	// 存在channel数据
	if ok {
		if (timeStamp - value) < c.timeOut {
			return true
		} else {
			return false
		}
	}
	//不存在，运行后第一次上报、不做超时处理
	return true
}

// String hashes a string to a unique hashcode.
// https://github.com/hashicorp/terraform/blob/master/helper/hashcode/hashcode.go
// crc32 returns a uint32, but for our use we need
// and non negative integer. Here we cast to an integer
// and invert it if the result is negative.
func hashCode(s string) int {

	v := int(crc32.ChecksumIEEE([]byte(s)))
	if v >= 0 {
		return v
	}
	if -v >= 0 {
		return -v
	}
	// v == MinInt
	return 0
}
