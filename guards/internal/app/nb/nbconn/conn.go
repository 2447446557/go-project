// Package nbconn gtcp 兼容适配器：将原 nbe0923 依赖的 gogf gtcp.Conn
// 替换为标准 net.Conn 实现，保持 RecvWithTimeout/SendWithTimeout/SendPkg/RecvPkg
// 语义一致，使协议代码可原样迁移。
package nbconn

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Conn 包装 net.Conn，提供 gtcp 兼容接口。
type Conn struct {
	net.Conn
}

// NewConn 包装已有连接。
func NewConn(c net.Conn) *Conn {
	return &Conn{Conn: c}
}

// RecvWithTimeout 在超时时间内接收数据。
// length 为 0 时读取当前可用的全部数据（读一次）；否则读满 length 字节。
// 超时返回 net.Error（可用 IsTimeout 判断）。
func (c *Conn) RecvWithTimeout(length int, timeout time.Duration) ([]byte, error) {
	if timeout > 0 {
		_ = c.SetReadDeadline(time.Now().Add(timeout))
	}
	if length > 0 {
		buf := make([]byte, length)
		if _, err := io.ReadFull(c.Conn, buf); err != nil {
			return nil, err
		}
		return buf, nil
	}
	buf := make([]byte, 8192)
	n, err := c.Conn.Read(buf)
	if err != nil {
		return nil, err
	}
	return buf[:n], nil
}

// SendWithTimeout 在超时时间内发送数据。
func (c *Conn) SendWithTimeout(data []byte, timeout time.Duration) error {
	if timeout > 0 {
		_ = c.SetWriteDeadline(time.Now().Add(timeout))
	}
	_, err := c.Conn.Write(data)
	return err
}

// SendPkg 以 4 字节大端长度前缀发送消息包（与 gtcp 一致）。
func (c *Conn) SendPkg(data []byte) error {
	msg := make([]byte, 4+len(data))
	binary.BigEndian.PutUint32(msg[:4], uint32(len(data)))
	copy(msg[4:], data)
	return c.SendWithTimeout(msg, 10*time.Second)
}

// RecvPkg 接收 4 字节大端长度前缀消息包。
func (c *Conn) RecvPkg() ([]byte, error) {
	head := make([]byte, 4)
	if _, err := io.ReadFull(c.Conn, head); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(head)
	if length > 10*1024*1024 {
		return nil, errors.New("package too large")
	}
	buf := make([]byte, length)
	if _, err := io.ReadFull(c.Conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

// RemoteAddr 远端地址（gtcp 兼容）。
func (c *Conn) RemoteAddr() net.Addr {
	return c.Conn.RemoteAddr()
}

// IsTimeout 判断错误是否为超时。
func IsTimeout(err error) bool {
	var ne net.Error
	if errors.As(err, &ne) {
		return ne.Timeout()
	}
	return false
}

// NewTCPConn 建立 TCP 连接（供测试/读服务使用）。
func NewTCPConn(addr string, timeout time.Duration) (*Conn, error) {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return nil, fmt.Errorf("dial %s failed: %w", addr, err)
	}
	return NewConn(conn), nil
}

// NewServer 启动 TCP 服务（gtcp.NewServer 兼容）。
// handler 在每连接 goroutine 中执行；服务阻塞运行直到监听失败。
func NewServer(addr string, handler func(*Conn)) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s failed: %w", addr, err)
	}
	logf("server listen %s", addr)
	for {
		conn, err := ln.Accept()
		if err != nil {
			return err
		}
		go handler(NewConn(conn))
	}
}

// 包内日志（避免引入额外依赖循环，仅启动日志）。
func logf(format string, args ...interface{}) {
	_ = fmt.Sprintf(format, args...)
}
