package libs

import (
	"errors"
	"fmt"
	"time"

	"github.com/gogf/gf/frame/g"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

const (
	NOCOMMAND = 11001
)

type ResponseDefine struct {
	Head    int            `json:"head"`
	Message string         `json:"message"`
	Data    []ResponseData `json:"data"`
}

type ResponseData struct {
	Channel          string   `json:"channel"`
	Ct               string   `json:"ct"`
	HoursWithoutData []string `json:"hours_without_data"`
}

type CommandResult struct {
	Command   string      `json:"command"`
	TimeStamp int64       `json:"time_stamp"`
	Send      string      `json:"send"`
	Data      interface{} `json:"data"`
}

func List(url string, project int, date string) (bool, []ResponseData, error) {

	urlWithQuery := ""
	if date == "1970-01-01" {
		//日期未指定，系统默认值时
		//不请求
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d", url, project)
	} else {
		urlWithQuery = fmt.Sprintf("%s&prj_id=%d&date=%s", url, project, date)
	}
	log.Info(urlWithQuery)
	//发送List请求，获取项目表计
	r, err := g.Client().Timeout(3*time.Second).Retry(2, 1).Get(urlWithQuery)
	if err != nil {
		log.Error(err)
		return false, nil, err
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
		if res.Head != 200 {
			return false, nil, errors.New(fmt.Sprintf("%d: %s", res.Head, res.Message))
		}
		return true, res.Data, nil
	}
}

type RetData struct {
	Channel    string  `json:"channel"`
	StartTime  int64   `json:"start_time"`
	StartValue float64 `json:"start_value"`
	EndTime    int64   `json:"end_time"`
	EndValue   float64 `json:"end_value"`
	Value      float64 `json:"value"`
}

func Submmit(url string, data RetData) (bool, *ResponseDefine, error) {
	retryCount := 2
	var err error
	for {
		if retryCount == 0 {
			break
		}
		r, e := g.Client().Timeout(3*time.Second).ContentJson().Post(url, data)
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
				r.Close()
				return false, nil, errors.New(ret)
			}
			var res *ResponseDefine
			if err := gconv.Scan(ret, &res); err != nil {
				//响应无法解析
				log.Error(err)
				r.Close()
				return false, nil, err
			}
			//
			if res.Head != 201 {
				r.Close()
				return false, nil, errors.New(fmt.Sprintf("%d: %s", res.Head, res.Message))
			}
			r.Close()
			return true, res, nil
		}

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

}
