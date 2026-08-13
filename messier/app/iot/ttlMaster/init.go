package ttlMaster

import (
	"fmt"
	"net"
	"time"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/net/gtcp"
)

// 初始化socket连接
func InitSock(idx int, addr string, timeout int) (*Sock, error) {

	glog.Debug(idx, addr, timeout)
	// Client
	conn, err := gtcp.NewConn(addr, time.Duration(timeout)*time.Millisecond)
	if err != nil {
		return &Sock{
			conn:      conn,
			Index:     idx,
			Connected: false,
			Timeout:   time.Duration(timeout) * time.Millisecond,
			Chan:      make(chan CommChan, 2),
			Retchan:   make(chan CommChan, 2),
			quitMain:  make(chan bool),
		}, err
	}
	//防止tcp请求time_wait连接过多，退出后强制关闭
	//仅对tcp有效
	conn.Conn.(*net.TCPConn).SetLinger(0)
	s := &Sock{
		conn:      conn,
		Index:     idx,
		Connected: true,
		Timeout:   time.Duration(timeout) * time.Millisecond,
		Chan:      make(chan CommChan, 2),
		Retchan:   make(chan CommChan, 2),
		quitMain:  make(chan bool),
	}

	go s.handler()
	//阻塞main gorouting,等待for select 处理完成
	return s, nil
}

func New(idx int, timeout int) (*Sock, error) {
	addr := fmt.Sprintf("%v:%v", HOST, 1030+idx-1)
	// Client
	conn, err := gtcp.NewConn(addr, time.Duration(timeout)*time.Millisecond)
	if err != nil {
		return &Sock{
			conn:      conn,
			Index:     idx,
			Connected: false,
			Timeout:   time.Duration(timeout) * time.Millisecond,
			Chan:      make(chan CommChan, 2),
			Retchan:   make(chan CommChan, 2),
			quitMain:  make(chan bool),
		}, err
	}
	//防止tcp请求time_wait连接过多，退出后强制关闭
	//仅对tcp有效
	conn.Conn.(*net.TCPConn).SetLinger(0)
	s := &Sock{
		conn:      conn,
		Index:     idx,
		Connected: true,
		Timeout:   time.Duration(timeout) * time.Millisecond,
		Chan:      make(chan CommChan, 2),
		Retchan:   make(chan CommChan, 2),
		quitMain:  make(chan bool),
	}

	go s.handler()
	//阻塞main gorouting,等待for select 处理完成
	return s, nil
}
