package cam4G100

import (
	"fmt"
	"time"

	"github.com/gogf/gf/net/gtcp"
	log "github.com/gogf/gf/os/glog"
)

// 读取并验证TCP数据
func RecvCam4GDataWithTimeout(conn *gtcp.Conn, timeOut time.Duration) (data []byte, err error) {
	//if packet, err := conn.RecvWithTimeout(0, timeOut); err != nil {
	if packet, err := conn.RecvTil([]byte(ENDSTRINGS)); err != nil {
		return data, err
	} else {
		//初步长度判断
		if len(packet) < MINFRAMEBYTECOUNT {
			log.Debug("recv", packet)
			return data, fmt.Errorf("TCP Frame error: packet less than %d bytes", MINFRAMEBYTECOUNT)
		}

		//头检查
		pre := string(packet[0:len(STARTINGS)])
		if pre != STARTINGS {
			log.Debug("recv", packet)
			return data, fmt.Errorf("TCP Frame error: start string is %s, not %s", pre, STARTINGS)
		}
		//尾检查
		endIndex := len(packet) - len(ENDSTRINGS)
		end := string(packet[endIndex:])
		if end != ENDSTRINGS {
			log.Debug("recv", packet)
			return data, fmt.Errorf("TCP Frame error: end string is %s, not %s", end, ENDSTRINGS)
		}
		//有效数据截取
		data := packet[len(STARTINGS):endIndex]
		if len(data) < 10 {
			log.Debug("recv", packet)
			return []byte{}, fmt.Errorf("TCP Frame error: end string is %s, not %s", end, ENDSTRINGS)
		}
		//返回
		return data, nil
	}
	return data, nil
}

//func SendToCam4G(conn *gtcp.Conn, res interface{})
