// Package uircp URICP/STT 协议编解码。
// 从 iot-guards 各 agent（mqSttAgent5/fluxAgent/nbAgent…）重复实现中收敛而来，
// 行为与原实现逐字节兼容（md5 摘要取 [2:10] 等）。
package uircp

import (
	"crypto/md5"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	// SttVersion 遥测上报版本
	SttVersion = "HX01,stt"
	// CtlVersion 控制指令版本
	CtlVersion = "HX01,ctl"
	// RepVersion 控制应答版本
	RepVersion = "HX01,rep"
)

// md5Crc 计算消息摘要，取十六进制 [2:10]（与原实现一致）。
func md5Crc(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))[2:10]
}

// EncodeSttString 组装遥测上报消息。
// 返回 "" 表示数据不足无法组包。
func EncodeSttString(channel string, dataArr map[string]interface{}, createTime int64) string {
	// 无需保存的数据
	delete(dataArr, "nltsp")
	delete(dataArr, "channel")
	delete(dataArr, "type")

	dataStr := InterfaceToString(dataArr)
	// 数据字符串为空时不能组装
	if len(dataStr) < 2 {
		return ""
	}

	messageStr := SttVersion + ":" + channel + ":" + dataStr + ":" + fmt.Sprintf("%d", createTime) + ":"
	return messageStr + md5Crc(messageStr)
}

// DecodeSttString 解析遥测上报消息。
// 格式：version[:projectId]:channel:data:tsp:md5（5 或 6 段，多项目时为 6 段）。
// 返回解析后的字段数组；解析失败返回 error（文案与原实现兼容）。
func DecodeSttString(dataString string) (bool, []string, error) {
	dataArray := strings.Split(dataString, ":")
	if len(dataArray) != 5 && len(dataArray) != 6 {
		return false, nil, errors.New("500:MessageFormat_error")
	}
	// 指令格式：
	// 协议版本: (项目id) 通道号: 指令数据: 时间戳: 校验码
	s := dataString[0 : len(dataString)-8]

	if len(dataArray) == 5 {
		if md5Crc(s) != dataArray[4] {
			return false, nil, errors.New(":400:CrcCheck_failed")
		}
		if dataArray[0] != SttVersion && dataArray[0] != "bq00,stt" {
			return false, nil, errors.New(dataArray[2] + ":400:Version_error")
		}
		if len(dataArray[1]) <= 0 {
			return false, nil, errors.New(dataArray[2] + ":400:Channelid_error")
		}
		if len(dataArray[2]) < 3 || !strings.Contains(dataArray[2], ",") {
			return false, nil, errors.New(dataArray[2] + ":400:Cmdcontrol_error")
		}
	} else {
		if md5Crc(s) != dataArray[5] {
			return false, nil, errors.New(":400:CrcCheck_failed")
		}
		if dataArray[0] != SttVersion && dataArray[0] != "bq00,stt" {
			return false, nil, errors.New(dataArray[3] + ":400:Version_error")
		}
		if len(dataArray[2]) <= 0 {
			return false, nil, errors.New(dataArray[3] + ":400:Channelid_error")
		}
		if len(dataArray[3]) < 3 || !strings.Contains(dataArray[3], ",") {
			return false, nil, errors.New(dataArray[3] + ":400:Cmdcontrol_error")
		}
	}

	return true, dataArray, nil
}

// AnalysisSttDataString 将 stt 数据段（"k,v;k,v;..."）解析为 map。
// 与原实现一致：st/sc/sf/fa_co 解析为 int，其余为 float64；
// 缺少 sc 时补 1，缺少 sf 时补 0/fa_co 0。
func AnalysisSttDataString(str string) map[string]interface{} {
	dataCmdArr := strings.Split(str, ";")
	fields := map[string]interface{}{}
	for i := 0; i < len(dataCmdArr); i++ {
		oneData := strings.Split(dataCmdArr[i], ",")
		if len(oneData) < 2 {
			continue
		}
		if oneData[0] == "st" || oneData[0] == "sc" || oneData[0] == "sf" || oneData[0] == "fa_co" {
			fields[oneData[0]] = atoi(oneData[1])
		} else {
			// 与原实现一致：解析失败也写入 0
			data, _ := strconv.ParseFloat(oneData[1], 64)
			fields[oneData[0]], _ = strconv.ParseFloat(fmt.Sprintf("%f", data), 64)
		}
	}
	if _, ok := fields["sc"]; !ok {
		fields["sc"] = 1
	}
	if _, ok := fields["sf"]; !ok {
		fields["sf"] = 0
		fields["fa_co"] = 0
	}
	return fields
}

// EncodeCmdString 组装通信指令。
// request 顺序：[通信标志, 控制来源, 通道号, 指令数据]。
func EncodeCmdString(request [4]string) string {
	commFlag := request[0]
	ctrlSource := request[1]
	channel := request[2]
	cmdData := request[3]

	if commFlag == "" {
		commFlag = "gw"
	}
	if ctrlSource == "" {
		ctrlSource = "0,0"
	}
	if channel == "" || cmdData == "" {
		return ""
	}

	data := fmt.Sprintf("%s:%s:%s:%s:%s:", CtlVersion, commFlag, ctrlSource, channel, cmdData)
	return data + md5Crc(data)
}

// GetReplyString 组装控制应答消息。
// cmdArrays 为解码后的指令数组（含 ctrlSource/channel）。
func GetReplyString(cmdArrays []string, statusCode int, message string) string {
	ctrlSource := cmdArrays[2]
	channel := cmdArrays[3]

	data := fmt.Sprintf("%s:%s:%d:%s:%s:", RepVersion, ctrlSource, statusCode, channel, message)
	return data + md5Crc(data)
}

// DecodeCmdData 解析指令数据段（"k,v;k,v;"）为二维数组。
func DecodeCmdData(cmdData string) [][]string {
	dataArray := strings.Split(cmdData, ";")
	var results [][]string
	for _, v := range dataArray {
		results = append(results, strings.Split(v, ","))
	}
	return results
}

// DecodeCmdString 解析控制指令字符串。
// 返回字段数组 [协议版本, 通信标志, 控制来源, 通道号, 指令数据, 校验码]。
func DecodeCmdString(cmdString string) (bool, []string, error) {
	cmdArray := strings.Split(cmdString, ":")
	if len(cmdArray) != 6 {
		return false, nil, errors.New("wrong cmd string format")
	}
	s := cmdString[0 : len(cmdString)-8]
	if md5Crc(s) != cmdArray[5] {
		return false, nil, errors.New("crc failed")
	}
	return true, cmdArray, nil
}

// CrcCmdData 校验完整控制指令协议。
func CrcCmdData(dataArray []string, instruction string) error {
	if len(dataArray) != 6 {
		return errors.New("Incomplete control command")
	}

	s := instruction[0 : len(instruction)-8]
	if md5Crc(s) != dataArray[5] {
		return errors.New("CRC control command")
	}
	if dataArray[0] != CtlVersion {
		return errors.New("Version agreement error")
	}
	if len(dataArray[1]) < 3 || !strings.Contains(dataArray[1], ",") {
		return errors.New("Communication flag error")
	}
	if len(dataArray[2]) < 3 || !strings.Contains(dataArray[2], ",") {
		return errors.New("Control source error")
	}
	if len(dataArray[3]) <= 0 {
		return errors.New("Channel error")
	}
	if len(dataArray[4]) < 3 || !strings.Contains(dataArray[4], ",") {
		return errors.New("Control data error")
	}
	return nil
}

// InterfaceToString map[string]interface{} 转 "k,v;k,v" 字符串。
// float 保留两位小数，其余整数按原样。
func InterfaceToString(messageArr map[string]interface{}) string {
	dataStr := ""
	for key, val := range messageArr {
		str := ""
		switch v := val.(type) {
		case int:
			str = strconv.Itoa(v)
		case uint:
			str = strconv.FormatUint(uint64(v), 10)
		case uint8:
			str = strconv.FormatUint(uint64(v), 10)
		case int8:
			str = strconv.FormatInt(int64(v), 10)
		case uint16:
			str = strconv.FormatUint(uint64(v), 10)
		case int16:
			str = strconv.FormatInt(int64(v), 10)
		case uint32:
			str = strconv.FormatUint(uint64(v), 10)
		case int32:
			str = strconv.FormatInt(int64(v), 10)
		case uint64:
			str = strconv.FormatUint(v, 10)
		case int64:
			str = strconv.FormatInt(v, 10)
		case float32:
			str = fmt.Sprintf("%.2f", v)
		case float64:
			str = fmt.Sprintf("%.2f", v)
		}
		if str != "" {
			dataStr += key + "," + str + ";"
		}
	}
	return strings.TrimRight(dataStr, ";")
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}
