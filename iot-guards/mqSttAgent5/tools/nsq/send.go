package nsq

import (
	"bytes"
	"github.com/gogf/gf/v2/os/glog"
	"mqSttAgent5/tools/zhttp"
)

// 发布nsq消息
func SendToNsq(message string) bool {
	glog.Debug(ctx, "send nsq", message)
	glog.Info(ctx, message, NSQCONFIG_SaveProd)
	if !NSQCONFIG_SaveProd {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_Topic
	contentType := "text/plain"
	res, err := zhttp.HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if res != "OK" {
		if res == "err" {
			glog.Error(ctx, "send to nsq error : ", err.Error())
		}

		isCacheNsq = true

	}

	return isCacheNsq
}

func SendToNsqTestData(message string) bool {
	glog.Debug(ctx, "send nsq", message)
	if !NSQCONFIG_SaveTest {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_TopicTest
	contentType := "text/plain"
	res, err := zhttp.HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if res != "OK" {
		if res == "err" {
			glog.Error(ctx, "send to nsq error : ", err.Error())
		}

		isCacheNsq = true

	}

	return isCacheNsq
}
