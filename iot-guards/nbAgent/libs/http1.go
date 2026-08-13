package libs

import (
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/frame/g"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

const (
	NOCOMMAND = 11001
)

type ResponseDefine struct {
	Head    int             `json:"head"`
	Message string          `json:"message"`
	Data    []*ResponseData `json:"data"`
}

type ResponseData struct {
	DeviceId string   `json:"device_id"`
	PrjId    int      `json:"prjId"`
	Channel  string   `json:"channel"`
	Type     string   `json:"type"`
	Commands []string `json:"commands"`
}

type CommandResult struct {
	Command   string      `json:"command"`
	TimeStamp int64       `json:"time_stamp"`
	Send      string      `json:"send"`
	Data      interface{} `json:"data"`
}

func Checkin(url, meterAddr, deviceType, remote string, data []*CommandResult) (bool, []*ResponseData, error) {
	//发送checkin请求，获取表计指令
	result := g.Map{
		"device_id":  meterAddr,  //设备序列号，单个设备时填写、批量时留空
		"type":       deviceType, //设备类型，单个设备时留空、批量时填写
		"data":       data,
		"remote":     remote,
		"time_stamp": time.Now().UnixNano(),
	}
	//log.Info(result)
	retryCount := 2
	var err error
	for {
		if retryCount == 0 {
			break
		}
		start := gtime.Now()
		r, e := g.Client().Timeout(5*time.Second).ContentJson().Post(url, result)
		if e != nil {
			log.Error(e)
			err = e
			retryCount--
			time.Sleep(1 * time.Second)
		} else {
			defer r.Close()

			ret := r.ReadAllString()
			//log.Debug("ret", ret)
			if r.StatusCode != 200 {
				//响应码不等于200，出错
				log.Error(ret)
				return false, nil, errors.New(ret)
			}
			var res *ResponseDefine
			if err := gconv.Scan(ret, &res); err != nil {
				//响应无法解析
				log.Error(err)
				return false, nil, err
			}
			//
			if res.Head == NOCOMMAND {
				return false, nil, nil
			}
			if res.Head != 202 {
				return false, nil, errors.New(fmt.Sprintf("%d: %s", res.Head, res.Message))
			}
			return true, res.Data, nil
		}
		log.Debug("[%v] http request url: %v", gtime.Now().Sub(start), url)

	}
	return false, nil, err
}

func ErrorResp(checkinUrl string, deviceId string, reason string) {
	var results []*CommandResult
	ret := &CommandResult{
		Command:   "error",
		TimeStamp: time.Now().UnixNano(),
		Send:      "",
		Data:      "error:" + reason,
	}
	results = append(results, ret)
	_, _, err := Checkin(checkinUrl, deviceId, "error", "", results)
	if err != nil {
		log.Printf("err to send response to platform.err:%v", err)
		return
	}
}

func SaveBase64Image(url, channel, base64Data, remote string, timeStamp int64) (bool, error) {

	result := g.Map{
		"channel": channel, //设备序列号，单个设备时填写、批量时留空
		"type":    1,       //设备类型，单个设备时留空、批量时填写
		"data":    base64Data,
		"remote":  remote,
		"time":    time.Unix(timeStamp, 0).Unix(),
	}

	retryCount := 2
	var err error
	for {
		if retryCount == 0 {
			break
		}
		r, e := g.Client().Timeout(10*time.Second).ContentJson().Post(url, result)
		if e != nil {
			log.Error(e)
			err = e
			retryCount--
			time.Sleep(1 * time.Second)
		} else {
			defer r.Close()

			ret := r.ReadAllString()
			log.Debug("ret", ret)
			if r.StatusCode != 200 {
				//响应码不等于200，出错
				log.Error(ret)
				return false, errors.New(ret)
			}
			var res *ResponseDefine
			if err := gconv.Scan(ret, &res); err != nil {
				//响应无法解析
				log.Error(err)
				return false, err
			}

			if res.Head != 201 {
				return false, errors.New(fmt.Sprintf("%d: %s", res.Head, res.Message))
			}
			return true, nil
		}

	}
	return false, err
}
