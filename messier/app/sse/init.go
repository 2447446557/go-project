package sse

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"github.com/google/uuid"

	"github.com/antage/eventsource"
)

const (
	DefaultTimeInterval = 30
	EventMessage        = "message"
	EventError          = "error"
)

type IntervalData struct {
	Interval int `json:"interval"`
}

type client struct {
	E        *eventsource.EventSource
	Interval int
	Key      string
}

var Client = sync.Map{}

type sData struct {
	Topic string      `json:"topic"`
	Data  interface{} `json:"data"`
}

func NewServerSendEvents() eventsource.EventSource {
	es := eventsource.New(
		eventsource.DefaultSettings(),
		func(req *http.Request) [][]byte {
			return [][]byte{
				[]byte("X-Accel-Buffering: no"),
				[]byte("Access-Control-Allow-Origin: *"),
				[]byte("Cache-Control: no-store"),
				[]byte("Connection:keep-alive"),
			}
		},
	)
	return es
}

func NewTicker(interval int) *time.Ticker {
	if interval == 0 {
		interval = DefaultTimeInterval
	}
	return time.NewTicker(time.Duration(interval) * time.Second)
}

func (c *client) NotFoundAnyCustomers() bool {
	return (*c.E).ConsumersCount() == 0
}

func Handler(r *ghttp.Request) {
	var (
		data *IntervalData
		es   = NewServerSendEvents()
	)
	es.ServeHTTP(r.Response.ResponseWriter, r.Request)

	if err := r.Parse(&data); err != nil {
		es.SendEventMessage("结构体转化错误", EventError, gconv.String(gtime.Now().Unix()))
		es.Close()
		return
	}

	key := newClientKey()
	c := &client{
		E:        &es,
		Interval: data.Interval,
		Key:      key,
	}

	Client.Store(key, c)
	go newMonitorServer(c)
}

func newClientKey() string {
	key := fmt.Sprintf("%x", uuid.New().String())
	_, ok := Client.Load(key)
	for ok != false {
		key = fmt.Sprintf("%x", uuid.New().String())
		_, ok = Client.Load(key)
	}
	return key
}

func (c *client) close() {
	(*c.E).Close()
	Client.Delete(c.Key)
}
