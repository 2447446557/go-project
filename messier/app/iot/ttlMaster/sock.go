package ttlMaster

import (
	"errors"
	"time"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/net/gtcp"
)

type Sock struct {
	conn      *gtcp.Conn
	Index     int
	Connected bool
	Timeout   time.Duration
	Chan      chan CommChan
	Retchan   chan CommChan
	quitMain  chan bool
}

// 通讯通道定义
type CommChan struct {
	Cnt   int
	Index int    //端口序号
	Code  int    //通讯代码
	Data  []byte //数据
}

// 通讯处理逻辑
// 会阻塞，要用go 起新协程方式调用
func (s *Sock) handler() {

	//结束信号
	//阻塞main gorouting,等待for select 处理完成

	go func() {
		for { //使用select来等待这两个通道的值，然后输出
			select {
			case msg := <-s.Chan: //接收到消息
				glog.Debug("recv msg", msg)
				switch msg.Code {
				case 0: //写入请求
					s.process(msg)
				case 10: //结束处理逻辑
					glog.Debug("recv quit")
					s.quitMain <- true
				default:

				}

			}
		}
	}()

	//退出handler协程
	<-s.quitMain
	s.conn.Close()
	// //发送结束信息，防止阻塞请求逻辑
	// s.Retchan <- CommChan{
	// 	Index: -1,
	// 	Code:  -1, //直接返回
	// 	Data:  []byte{},
	// }

}

// process 发送socket，并返回结果
func (s *Sock) process(msg CommChan) {
	if len(msg.Data) < 1 {
		//发送数据长度为0
		s.Retchan <- CommChan{
			Cnt:   msg.Cnt,
			Index: msg.Index,
			Code:  -1, //直接返回
		}
	}

	code := 0
	_, err := s.Send(msg.Data)
	if err != nil {
		code = -2
	}
	s.Retchan <- CommChan{
		Cnt:   msg.Cnt,
		Index: msg.Index,
		Code:  code,
	}
}

func (s *Sock) Send(buf []byte) (int, error) {
	if s.Connected {
		//socket连接成功
		return s.conn.Write(buf)
	}
	//socket未连接
	return -1, errors.New("disconnected")
}

func (s *Sock) Read(data []byte) (int, error) {
	n, err := s.conn.Read(data)
	if err != nil {
		return 0, err
	}
	s.Retchan <- CommChan{
		Cnt:  n,
		Code: 0,
		Data: data,
	}
	return n, nil
}

func (s *Sock) Close() {
	s.quitMain <- true
}
