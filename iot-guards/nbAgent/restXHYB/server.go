package restXHYB

import (
	"bytes"
	"encoding/json"
	"nbiot-guard/libs"
	"strings"
	"time"

	log "github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/util/gconv"
)

var (
	arrConfig  = g.Cfg().GetArray("rests.xhyb")
	userName   = gconv.String(arrConfig[0])
	passWord   = gconv.String(arrConfig[1])
	urlPre     = gconv.String(arrConfig[2])
	interval   = gconv.Int(arrConfig[3])
	category   = gconv.String(arrConfig[4])
	partsId    = gconv.String(arrConfig[5])
	checkinUrl = gconv.String(g.Cfg().GetArray("urls.nbe")[0])
)

type User struct {
	UserName string `json:"username"`
	PassWord string `json:"password"`
}
type XHYB struct {
	Token string `json:"token"`
}

func Server() {
	log.Print("rest hxyb start")
	for {
		//发送心跳请求，获取要抄拉取的动作数组【｛｝，｛｝】
		// 1 登录对方平台，获取token

		xHYB := &XHYB{}
		// 1 登录并获取TOKEN
		t, err := GetXHYBUserToken()
		if err != nil {
			return
		}
		xHYB.Token = t
		// 2 获取指令
		ins, err := GetPlatformInstruction()
		if err != nil {
			return
		}
		for _, v := range ins {
			// 解析指令
			for _, c := range v.Commands {
				// 3 执行指令、返回结果
				var da interface{}
				switch strings.Split(c, ":")[0] {
				case "getReadMeter": // 单次抄表
					rm, err := GetReadMeter(xHYB.Token, v.DeviceId)
					if err != nil {
						log.Printf("xhyb get read meter failed,device:%v,err:%v", v.DeviceId, err)
						continue
					}
					if err != nil {
						libs.ErrorResp(checkinUrl, v.DeviceId, err.Error())
						continue
					}
					da = rm
				case "setValveControl": // 控阀
					// 发送命令
					r, err := SetValveControl(xHYB.Token, v.DeviceId, gconv.Int(strings.Split(c, ":")[1]))
					if err != nil {
						log.Printf("xhyb get read meter failed,device:%v,err:%v", v.DeviceId, err)
						continue
					}
					// 查询执行结果
					rm, err := GetValveControl(xHYB.Token, v.DeviceId, r.TaskId)
					if err != nil {
						libs.ErrorResp(checkinUrl, v.DeviceId, err.Error())
						continue
					}
					da = rm
				case "getDayFreezeData":
					r, err := GetFreezeHourData(xHYB.Token, v.DeviceId, 2)
					if err != nil {
						libs.ErrorResp(checkinUrl, v.DeviceId, err.Error())
						continue
					}
					da = r
				case "getMonthFreezeData":
					r, err := GetFreezeHourData(xHYB.Token, v.DeviceId, 3)
					if err != nil {
						libs.ErrorResp(checkinUrl, v.DeviceId, err.Error())
						continue
					}
					da = r
				}
				SendResult(v.DeviceId, strings.Split(c, ":")[0], da)
				da = nil
			}

		}
		time.Sleep(gconv.Duration(interval) * time.Second)
	}
}

// 将获取到的结果发送到平台
func SendResult(deviceId string, command string, da interface{}) {
	var results []*libs.CommandResult
	ret := &libs.CommandResult{
		Command:   command,
		TimeStamp: time.Now().UnixNano(),
		Send:      "",
		Data:      da,
	}
	results = append(results, ret)
	_, _, err := libs.Checkin(checkinUrl, deviceId, "re_"+category, "", results)
	if err != nil {
		log.Printf("err to send response to platform.err:%v", err)
		return
	}
}

// 获取该型号的表计类型数据
func GetPlatformInstruction() ([]*libs.ResponseData, error) {
	//封装心跳包数据
	var results []*libs.CommandResult
	ret := &libs.CommandResult{
		Command:   category,
		TimeStamp: time.Now().UnixNano(),
		Send:      "",
		Data:      nil,
	}
	results = append(results, ret)
	hasCmd, res, err := libs.Checkin(checkinUrl, "", category+"#"+partsId, "", results)
	if err != nil {
		//请求出错
		msg := checkinUrl + ", " + category + "  failed: " + err.Error()
		_ = libs.SendDingding(msg)
		return nil, err
	}
	if hasCmd == false {
		log.Info("no commands, disconnect")
		return nil, err

	}
	if res == nil {
		//返回为空
		msg := checkinUrl + ", " + category + "  response nil"
		_ = libs.SendDingding(msg)
		return nil, err

	}
	return res, nil
}

func GetXHYBUserToken() (string, error) {
	user := &User{
		UserName: userName,
		PassWord: passWord,
	}
	data, _ := json.Marshal(user)
	res, err := libs.HttpPost(urlPre+"/api/auth/user/login", "application/json",
		bytes.NewReader(gconv.Bytes(data)))
	if err != nil {
		return "", err
	}
	var r *Response
	err = json.Unmarshal([]byte(res), &r)
	if err != nil {
		return "", err
	}

	return gconv.String(r.Data.(map[string]interface{})["token"]), nil
}
