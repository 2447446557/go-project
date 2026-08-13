package libs

import (
	"bytes"

	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

var (
	NSQCONFIG_Addr      string
	NSQCONFIG_Topic     string
	NSQCONFIG_SaveProd  bool
	NSQCONFIG_TestTopic string
	NSQCONFIG_SaveTest  bool
	NSQCONFIG_TopicTest string
)

func init() {
	NSQCONFIG_Addr = gcfg.Instance().GetString("nsq.addr")

	NSQCONFIG_SaveProd = gcfg.Instance().GetBool("nsq.saveProd")

	NSQCONFIG_Topic = gcfg.Instance().GetString("nsq.topic")

	NSQCONFIG_SaveTest = gcfg.Instance().GetBool("nsq.saveTest")

	NSQCONFIG_TopicTest = gcfg.Instance().GetString("nsq.testTopic")

}

//发布nsq消息
func SendToNsq(message string) bool {
	log.Debug("send nsq", message)
	if !NSQCONFIG_SaveProd {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_Topic
	contentType := "text/plain"
	res, err := HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if res != "OK" {
		if res == "err" {
			log.Error("send to nsq error : ", err.Error())
		}

		isCacheNsq = true

	}

	return isCacheNsq
}

func SendToNsqTestData(message string) bool {
	log.Debug("send nsq", message)
	if !NSQCONFIG_SaveTest {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_TopicTest
	contentType := "text/plain"
	res, err := HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if res != "OK" {
		if res == "err" {
			log.Error("send to nsq error : ", err.Error())
		}

		isCacheNsq = true

	}

	return isCacheNsq
}
