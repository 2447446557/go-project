package libs

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	log "github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"strconv"
	"strings"
	"time"
)

const SttVersion = "HX01,stt"
const CtlVersion = "HX01,ctl"
const RepVersion = "HX01,rep"

var ctx = context.Background()

func EndcodeUircpSttString(channel string, dataArr map[string]interface{}, createTime time.Time) string {
	// 无需保存的数据
	delete(dataArr, "nltsp")
	delete(dataArr, "channel")
	delete(dataArr, "type")

	dataStrArrangement := interfaceToString(dataArr)
	// 数据字符串为空时
	// 不能小于3
	if len(dataStrArrangement) < 2 {
		return ""

	}
	t := createTime.UnixNano()
	messageStr := SttVersion + ":" + channel + ":" + dataStrArrangement + ":" + fmt.Sprintf("%d", t) + ":"
	messageStrMd5 := fmt.Sprintf("%x", md5.Sum([]byte(messageStr)))[2:10]
	messageStrSrc := messageStr + messageStrMd5
	return messageStrSrc
}

func DecodeUircpSttString(dataSting string) (bool, []string, string) {
	dataArray := strings.Split(dataSting, ":")
	if len(dataArray) != 5 && len(dataArray) != 6 {
		return false, nil, "500:MessageFormat_error"
	}
	// 指令格式：
	// 协议版本:		(项目id )          通道号:			指令数据:		时间戳:		校验码
	// version:		(projectId )      ChannnelId: 	    CmdData: 	    tsp:		CRC
	// 以冒号分割消息字符串
	// 其中数据目标格式为：项目ip频段,数据采集时间戳，例15,15623214.....
	s := dataSting[0 : len(dataSting)-8] //除取长度
	b := []byte(s)                       //转数组 为b
	// 数据存储到influx
	// channel_id即dataArray[3]为表名
	// dataArray[4]为存储的键值对，格式为xx,xx;yy,yy，需做处理

	if len(dataArray) == 5 {
		v := fmt.Sprintf("%x", md5.Sum(b))[2:10] //加密
		if v != dataArray[4] {
			return false, nil, ":400:CrcCheck_failed"
		}
		// 校验版本协议
		if dataArray[0] != "HX01,stt" && dataArray[0] != "bq00,stt" {
			hxbr := string(dataArray[2] + ":400:Version_error")
			log.Error(context.TODO(), dataArray[0], dataArray[0] == "bq00,stt")
			return false, nil, hxbr
		}

		// 校验通道号
		if len(dataArray[1]) <= 0 {
			hxbr := string(dataArray[2] + ":400:Channelid_error")

			return false, nil, hxbr
		}
		// 校验指令数据
		if len(dataArray[2]) < 3 || !strings.Contains(dataArray[2], ",") {
			hxbr := string(dataArray[2] + ":400:Cmdcontrol_error")

			return false, nil, hxbr
		}
	} else {
		v := fmt.Sprintf("%x", md5.Sum(b))[2:10] //加密
		if v != dataArray[5] {
			return false, nil, ":400:CrcCheck_failed"
		}
		// 校验版本协议
		if dataArray[0] != "HX01,stt" && dataArray[0] != "bq00,stt" {
			hxbr := string(dataArray[3] + ":400:Version_error")
			log.Error(context.TODO(), dataArray[0], dataArray[0] == "bq00,stt")
			return false, nil, hxbr
		}

		// 校验通道号
		if len(dataArray[2]) <= 0 {
			hxbr := string(dataArray[3] + ":400:Channelid_error")

			return false, nil, hxbr
		}
		// 校验指令数据
		if len(dataArray[3]) < 3 || !strings.Contains(dataArray[3], ",") {
			hxbr := string(dataArray[3] + ":400:Cmdcontrol_error")

			return false, nil, hxbr
		}
	}

	return true, dataArray, "ok"

}

// AnalysisSttDataString stt-data string where from nsq to map like map[string]interface{}{}
func AnalysisSttDataString(str string) map[string]interface{} {
	dataCmdArr := strings.Split(str, ";")
	fields := map[string]interface{}{} // 具体数据
	for i := 0; i < len(dataCmdArr); i++ {
		oneData := strings.Split(dataCmdArr[i], ",")
		if len(oneData) < 2 {
			continue
		}
		if oneData[0] == "st" || oneData[0] == "sc" || oneData[0] == "sf" || oneData[0] == "fa_co" {
			fields[oneData[0]] = gconv.Int(oneData[1])
		} else {
			data, _ := strconv.ParseFloat(oneData[1], 64) // to float64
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

// EncodeUircpCmdString() 组装通信指令
// @para [4]string 4元素字符串数组，数据顺序[通信标志,控制来源,通道号,指令数据]
// @ret string 通信指令
// 指令格式：
// 0:		1:			2:				3:				4:			5
// 协议版本:	通信标志:		控制来源:			通道号:			指令数据:		校验码
// version:	CommFlag: 	CtrlSource: 	ChannnelId: 	CmdData: 	CRC
// 以冒号分割消息字符串
func EncodeUircpCmdString(request [4]string, statusCode int, msg string) string {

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
	if channel == "" {
		return ""
	}
	if cmdData == "" {
		return ""
	}

	data := fmt.Sprintf("%s:%s:%s:%s:%s:", CtlVersion, commFlag, ctrlSource, channel, cmdData)
	md5Crc := fmt.Sprintf("%x", md5.Sum([]byte(data)))[2:10]
	return fmt.Sprintf("%s%s", data, string(md5Crc))
}

// GetUircpNacoReplyString
// 指令格式：
// 0:		1:			2:				3:				4:			5
// 协议版本:	控制来源:		状态码:			通道号:			消息内容:		校验码
// version:	CtrlSource: StatusCode: 	ChannnelId: 	Message: 	CRC
// 以冒号分割消息字符串
func GetUircpReplyString(cmdArrays []string, statusCode int, message string) string {
	ctrlSource := cmdArrays[2]
	channel := cmdArrays[3]

	data := fmt.Sprintf("%s:%s:%d:%s:%s:", RepVersion, ctrlSource, statusCode, channel, message)
	md5Crc := fmt.Sprintf("%x", md5.Sum([]byte(data)))[2:10]
	return data + string(md5Crc)
}

// DecodeUircpCmdData 指令数据解析
// 二维数组
// [0]：指令代号
// [1]：设置值
func DecodeUircpCmdData(cmdData string) [][]string {
	dataArray := strings.Split(cmdData, ";")
	var results [][]string
	for _, v := range dataArray {
		d := strings.Split(v, ",")
		results = append(results, d)
	}
	log.Debug(ctx, "cmd data: ", results)
	return results
}

// DecodeUircpCmdString() 控制指令字符串解析
// @ret bool 指令解析结果true or false
// @ret []string 指令字符串数组[协议版本,通信标志,控制来源,通道号,指令数据,校验码]
// @ret string 解析false时为原因；解析true时为空
func DecodeUircpCmdString(cmdString string) (bool, []string, string) {
	cmdArray := strings.Split(cmdString, ":")
	if len(cmdArray) == 6 {

		// 指令格式正确
		s := cmdString[0 : len(cmdString)-8]
		b := []byte(s)
		// TODO
		// 学信网
		v := fmt.Sprintf("%x", md5.Sum(b))[2:10]
		// v := fmt.Sprintf("%x", md5.Sum(b))[0:8]
		//beego.Debug("v:", v, "dataArray:", cmdArray[5])
		if v == cmdArray[5] {
			// 指令校验正确，返回
			return true, cmdArray, ""
		} else {
			// 指令校验错误，返回
			return false, nil, "crc failed"
		}
	} else {
		// 指令格式错误，返回
		return false, nil, "wrong cmd string format"
	}
}

// CrcCmdData() 校验完整指令协议
// @ret error 协议正确：nil  协议错误：错误信息
func CrcCmdData(dataArray []string, instruction string) error {
	//指令格式：
	//0协议版本:		1通信标志:		2控制来源:			3通道号:			4指令数据:		5校验码
	//version:		CommFlag: 		CtrlSource: 		ChannnelId: 	CmdData: 		CRC

	// 校验指令长度
	if len(dataArray) != 6 {
		err := errors.New("Incomplete control command")
		log.Error(ctx, err.Error())
		return err
	}

	s := instruction[0 : len(instruction)-8] //除取长度
	b := []byte(s)                           //转数组 为b

	v := fmt.Sprintf("%x", md5.Sum(b))[2:10] //加密

	// 校验指令格式
	if v != dataArray[5] {
		err := errors.New("CRC control command")
		log.Error(ctx, err.Error())
		return err
	}

	// 校验版本协议
	if dataArray[0] != CtlVersion {
		err := errors.New("Version agreement error")
		log.Error(ctx, err.Error())
		return err
	}

	// 校验通信标志
	if len(dataArray[1]) < 3 || !strings.Contains(dataArray[1], ",") {
		err := errors.New("Communication flag error")
		log.Error(ctx, err.Error())
		return err
	}

	// 校验控制来源
	if len(dataArray[2]) < 3 || !strings.Contains(dataArray[2], ",") {
		err := errors.New("Control source error")
		log.Error(ctx, err.Error())
		return err
	}

	// 校验通道号
	if len(dataArray[3]) <= 0 {
		err := errors.New("Channel error")
		log.Error(ctx, err.Error())
		return err
	}
	// 校验指令数据
	if len(dataArray[4]) < 3 || !strings.Contains(dataArray[4], ",") {
		err := errors.New("Control data error")
		log.Error(ctx, err.Error())
		return err
	}
	return nil
}
