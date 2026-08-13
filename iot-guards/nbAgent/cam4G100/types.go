package cam4G100

const STARTINGS = "C28C0DB26D39331A"
const ENDSTRINGS = "15B86F2D013B2618"

var MINFRAMEBYTECOUNT = len(STARTINGS) + len(ENDSTRINGS) + 2

type Frame struct {
	StartString string //开始标志，固定内容：C28C0DB26D39331A
	JsonString  string
	EndString   string //结束标志，固定内容：15B86F2D013B2618
}

// cam -> server
type camHeartBeatRequest struct {
	Err             int     `json:"err"`              //是  错误号
	MsgType         int     `json:"msg_type"`         //是  1：心跳数据
	FirmwareVersion string  `json:"firmware_version"` //是  固件版本
	DeviceId        string  `json:"device_id"`        //是  设备 ID
	Timestamp       int     `json:"timestamp"`        //是  时间戳
	Battery         float32 `json:"battery"`          //是  电池电压
	Signal          string  `json:"signal"`           //是  4G 信号强度，范围：-30  到-110，-30 为最强。
	TempEnv         int     `json:"temp_env"`         //是  环境温度
	TempCpu         int     `json:"temp_cpu"`         //是  CPU 温度
	Icharge         float32 `json:"icharge"`          //否  充电电流（带充电模块支持）
	Iload           float32 `json:"iload"`            //否  负载电流（带充电模块支持）
	Vcharge         float32 `json:"vcharge"`          //否  充电电压（带充电模块支持）
}

// server -> cam
type camHeartbeatResponse struct {
	MsgType   int `json:"msg_type"`  //是  2：心跳响应数据
	Timestamp int `json:"timestamp"` //是  时间戳
}

// server -> cam
type camOneShotByHttpRequset struct {
	MsgType   int    `json:"msg_type"`  //是  4：下发指令
	Timestamp int    `json:"timestamp"` //是  时间戳
	Action    int    `json:"action"`    //是  0 –  抓拍图像； 1 –  录制视频；
	HttpUrl   string `json:"http_url"`  //否  上传 HTTP URL，如果没有改字段，则以 CAMPARAM 配置的上传地址为准
	Channel   int    `json:"channel"`   //否  取值范围：0-4 如果摄像头是多通道，可以指定工作通道
	Count     int    `json:"count"`     //否  如果 action=0,  抓拍数量，默认为 1 张; 如果 action=1，录制视频文件时长，单位秒
	Width     int    `json:"width"`     //否  默认为  1080
	Height    int    `json:"height"`    //否  默认为  720
	Codec     int    `json:"codec"`     // 否  0 –  默认，H.265 1 – H.264 2 – H.265
	Wdr       int    `json:"wdr"`       //否  0 –  普通模式4 -  宽动态模式
}

// 长链接图像抓拍请求（下行）
// server -> cam
type camOneShotByTcpRequset struct {
	MsgType   int `json:"msg_type"`  //是  6：下发指令
	Timestamp int `json:"timestamp"` //是  时间戳
	Channel   int `json:"channel"`   //否  取值范围：0-4 如果摄像头是多通道，可以指定工作通道
}

// 长链接图像抓拍响应（上行）
// cam -> server
type camOneShotByTcpResponse struct {
	Err             int     `json:"err"`              //是  错误号
	MsgType         int     `json:"msg_type"`         //是  5:上报数据
	FirmwareVersion string  `json:"firmware_version"` //是  固件版本
	DeviceId        string  `json:"device_id"`        //是  设备 ID
	Timestamp       int     `json:"timestamp"`        //是  时间戳
	Battery         float32 `json:"battery"`          //是  电池电压
	Signal          string  `json:"signal"`           //是  4G 信号强度
	Image           string  `json:"Image"`            //是  图像数据格式为 mjpeg, Base64编码
}
