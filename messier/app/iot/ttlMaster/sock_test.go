package ttlMaster

import (
	"fmt"
	"github.com/gogf/gf/os/glog"
	"testing"
	"time"
)

func Test_InitSocks(t *testing.T) {
	// Server
	time.Sleep(time.Second)
	host := HOST
	// interval := gcfg.Instance().GetInt("TTL.loopInterval")
	commTimeout := 3000
	glog.Debug("RPG.")

	var cnt = 1
	for {
		for i := 0; i < 16; i++ {
			go func(i, cnt int) {
				start := time.Now() // 获取当前时间
				//初始化socket连接
				s, err := InitSock(i, fmt.Sprintf("%s:%d", host, 1030+i), 1000)
				if err != nil {
					glog.Error(i, err)
				}

				glog.Debug(cnt, i)
				if cnt == 20 {
					s.Chan <- CommChan{
						Cnt:   cnt,
						Index: i,
						Code:  10,
						Data:  []byte("data"),
					}

				} else {
					s.Chan <- CommChan{
						Cnt:   cnt,
						Index: i,
						Data:  []byte("data"),
					}
				}

				//等待返回
				select {
				case msg1 := <-s.Retchan:
					glog.Debug(msg1.Cnt, msg1.Index, string(msg1.Data))
					if msg1.Index == -1 {
						// go sock.Handler(i,host, interval)
					}
				case <-time.After(time.Millisecond * time.Duration(commTimeout*2)):
					glog.Debug(cnt, i, "waiting timeout")
					break
				}
				s.Close()

				elapsed := time.Since(start) // 计算此时与start的时间差

				glog.Debug("app run time", elapsed)
			}(i, cnt)

			cnt++
		}

		time.Sleep(2 * time.Second)
	}
}
