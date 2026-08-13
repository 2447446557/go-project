package libs

import (
	"crypto/md5"
	"fmt"
	"strings"
	"time"
)

const SttVersion = "HX01,stt"
const CtlVersion = "HX01,ctl"
const RepVersion = "HX01,rep"

func EncodeUircpSttString(channel string, dataMap map[string]interface{}) string {
	createTime := time.Now().UnixNano()
	dataStr := interfaceToString(dataMap)
	messageStr := SttVersion + ":" + channel + ":" + dataStr + ":" + fmt.Sprintf("%d", createTime) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	return messageStrSrc
}

// 数据类型转换 map[string]interface{} to k,v string
func interfaceToString(messageArr map[string]interface{}) (resultStr string) {
	dataStr := ""
	for key, val := range messageArr {
		str := ""
		switch val.(type) {
		case int:
			str = fmt.Sprintf("%d", val)
		case uint:
			str = fmt.Sprintf("%d", val)
		case uint8:
			str = fmt.Sprintf("%d", val)
		case int8:
			str = fmt.Sprintf("%d", val)
		case uint16:
			str = fmt.Sprintf("%d", val)
		case int16:
			str = fmt.Sprintf("%d", val)
		case uint32:
			str = fmt.Sprintf("%d", val)
		case int32:
			str = fmt.Sprintf("%d", val)
		case uint64:
			str = fmt.Sprintf("%d", val)
		case int64:
			str = fmt.Sprintf("%d", val)
		case float32:
			str = fmt.Sprintf("%.2f", val)
		case float64:
			str = fmt.Sprintf("%.2f", val)
		default:
		}
		if str != "" {
			dataStr += key + "," + str + ";"
		}
	}
	resultStr = strings.TrimRight(dataStr, ";")
	return
}
