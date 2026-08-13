package cam4G100

import (
	"encoding/json"
	"fmt"
	"nbiot-guard/libs"
	"strings"
	"time"

	"github.com/gogf/gf/net/gtcp"
	log "github.com/gogf/gf/os/glog"
	"github.com/tidwall/gjson"
)

type Request struct {
	Frame string
}

func NewRequestFrame(str string) *Request {
	return &Request{
		Frame: str,
	}
}
func (r *Request) MsgType() int {
	value := gjson.Get(r.Frame, "msg_type")
	return int(value.Int())
}

func loopProcess(conn *gtcp.Conn, timeOut time.Duration) {
	count := 0
	channel := ""
	for {
		frame, err := RecvCam4GDataWithTimeout(conn, timeOut)
		if err != nil {
			log.Error(channel, err)
			return
		}

		req := NewRequestFrame(string(frame))
		switch req.MsgType() {
		case 1: //心跳包
			var h camHeartBeatRequest
			err := json.Unmarshal(frame, &h)
			if err != nil {
				log.Error(err)
			}
			log.Info(h)

			//响应设备心跳
			res := camHeartbeatResponse{
				MsgType:   2,
				Timestamp: int(time.Now().Unix()),
			}
			msg, err := json.Marshal(res)
			if err != nil {
				log.Error(err)
			}
			buf := append([]byte(STARTINGS), msg...)
			buf = append(buf, []byte(ENDSTRINGS)...)
			_, err = conn.Write(buf)
			if err != nil {
				log.Error(err)
			}
			log.Info("response heartbeat sucess", res)
			if h.Battery < 3.8 {
				//电池电压低，发钉钉通知
				msg := CAM4G100_FLAG + ", " + h.DeviceId + " low battery " + fmt.Sprintf("%f", h.Battery)
				libs.SendDingding(msg)
				log.Warning("low battery", h.Battery)
				//不处理后续业务
				continue
			}

			time.Sleep(1 * time.Second)

			//上线或心跳业务处理
			var results []*libs.CommandResult

			//封装心跳包数据
			ret := &libs.CommandResult{
				Command:   "heartBeat",
				TimeStamp: time.Now().UnixNano(),
				Send:      "",
				Data:      h,
			}
			results = append(results, ret)
			//发送心跳包数据，请求指令
			_, resCheck, err := libs.Checkin(CAM4G100_CHECKINURL, h.DeviceId, "", conn.RemoteAddr().String(), results)
			if err != nil {
				//心跳请求出错，发钉钉通知
				msg := CAM4G100_FLAG + ", " + h.DeviceId + " heartBeat failed: " + err.Error()
				libs.SendDingding(msg)

				//保存上报数据到 nsq测试topic
				//msg = libs.EncodeUircpSttString(h.DeviceId, h)
				//libs.SendToNsqTestData(msg)
				return
			}
			if resCheck == nil {
				//未出错、但返回为空，需发钉钉通知
				msg := CAM4G100_FLAG + ", " + h.DeviceId + " heartBeat resopnse nil"
				libs.SendDingding(msg)

				//保存上报数据到 nsq测试topic
				//msg = libs.EncodeUircpSttString(h.DeviceId, h)
				//libs.SendToNsqTestData(msg)
				//return
			}
			if len(resCheck) > 1 {
				//单点，发钉钉通知
				msg := CAM4G100_FLAG + ", " + h.DeviceId + " too many response"
				libs.SendDingding(msg)
			} else {
				if resCheck[0].Channel == "" {
					//没有channel，发钉钉通知
					msg := CAM4G100_FLAG + ", " + h.DeviceId + " not set channel id"
					libs.SendDingding(msg)
				} else {
					channel = resCheck[0].Channel

					//
					if count%6 == 3 && h.Battery > 3.8 {
						log.Info("get one image")
						req2 := camOneShotByTcpRequset{
							MsgType:   6,
							Timestamp: int(time.Now().Unix()),
						}
						msg2, err := json.Marshal(req2)
						if err != nil {
							log.Error(err)
						}
						buf2 := append([]byte(STARTINGS), msg2...)
						buf2 = append(buf2, []byte(ENDSTRINGS)...)
						_, err = conn.Write(buf2)
						if err != nil {
							log.Error(err)
						}
					}
				}
			}
		case 2:
			log.Debug(frame)
		case 5: //图像响应
			var res camOneShotByTcpResponse
			//去除换行
			buf := strings.ReplaceAll(string(frame), "\r", "")
			buf = strings.ReplaceAll(buf, "\n", "")
			err := json.Unmarshal([]byte(buf), &res)
			if err != nil {
				//解析消息失败，发钉钉通知
				msg := CAM4G100_FLAG + ", " + res.DeviceId + "OneShotByTcp unmarshal failed: " + err.Error()
				libs.SendDingding(msg)

				log.Error(err)
				//不影响通讯，但不能继续保存
				continue
			}
			log.Info(CAM4G100_FLAG, res.DeviceId, "recv image")
			if channel == "" {
				//没有channel，保存到服务器本地
				log.Warning(CAM4G100_FLAG, res.DeviceId, "save image,because not set channel")
				ImageToFile(res.Image, fmt.Sprintf("%s_%d.jpg", res.DeviceId, time.Now().Unix()))
			} else {
				if CAM4G100_SAVEIMAGEURL == "" {
					//没有配置保存API，发钉钉通知
					msg := CAM4G100_FLAG + ", " + res.DeviceId + " not set save api url"
					libs.SendDingding(msg)

					log.Warning(CAM4G100_FLAG, res.DeviceId, "save image,because not set save api url")
					ImageToFile(res.Image, fmt.Sprintf("%s_%d.jpg", res.DeviceId, time.Now().Unix()))

				} else {
					_, err := libs.SaveBase64Image(CAM4G100_SAVEIMAGEURL, channel, res.Image, conn.RemoteAddr().String(), int64(res.Timestamp))
					if err != nil {
						log.Error(err)
						//没有保存成功，发钉钉通知
						msg := CAM4G100_FLAG + ", " + channel + "save failed: " + err.Error()
						libs.SendDingding(msg)
						//保存到服务器本地
						ImageToFile(res.Image, fmt.Sprintf("%s_%d.jpg", res.DeviceId, time.Now().Unix()))
					}
				}
			}
		default:
			log.Warning("unknow msg_type")
			return
		}
		count++
	}

}
