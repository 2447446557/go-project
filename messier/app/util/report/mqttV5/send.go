package mqttV5

import (
	"crypto/md5"
	"fmt"
	"strings"
)

// 发送消息处理

const SttVersion = "HX01,stt"

// SendMessage 日常数据上报
func SendMessage(channel string, data string) {
	field := strings.Split(data, ";")
	if len(field[0]) < 5 {
		return
	}
	projectId := field[1]
	messageStr := SttVersion + ":" + channel + ":" + strings.Join(field[2:], ";") + ":" + fmt.Sprintf("%v", field[0][5:]) + ":"
	if projectId != "" {
		messageStr = SttVersion + ":" + projectId + ":" + channel + ":" + strings.Join(field[2:], ";") + ":" + fmt.Sprintf("%v", field[0][5:]) + ":"
	}
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	for _, gw := range ReportServiceGWList {
		_ = gw.PublishData([]byte(messageStrSrc))
	}

}
