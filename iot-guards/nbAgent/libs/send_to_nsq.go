package libs

import (
	"bytes"
	"fmt"

	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

var (
	NSQCONFIG_Addr        string
	NSQCONFIG_Topic       string
	NSQCONFIG_SaveProd    bool
	NSQCONFIG_SaveProject bool

	NSQCONFIG_TestTopic string
	NSQCONFIG_SaveTest  bool
	NSQCONFIG_TopicTest string
)

func init() {
	NSQCONFIG_Addr = gcfg.Instance().GetString("nsq.addr")

	NSQCONFIG_SaveProd = gcfg.Instance().GetBool("nsq.saveProd")

	NSQCONFIG_SaveProject = gcfg.Instance().GetBool("nsq.saveProject")

	NSQCONFIG_Topic = gcfg.Instance().GetString("nsq.topic")

	NSQCONFIG_SaveTest = gcfg.Instance().GetBool("nsq.saveTest")

	NSQCONFIG_TopicTest = gcfg.Instance().GetString("nsq.testTopic")

}

//发布nsq消息
func SendToNsq(message string) bool {
	log.Debug("SendToNsq nsq", message)
	if !NSQCONFIG_SaveProd {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_Topic
	contentType := "text/plain"
	_, err := HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if err == nil {

		isCacheNsq = true

	} else {
		log.Error(NSQCONFIG_Topic, "SendToNsq error:", err)
	}

	return isCacheNsq
}

//发布nsq消息
func SendToNsqPrjData(message string, prjId int) bool {
	log.Debug("SendToNsqPrjData nsq", message)
	if !NSQCONFIG_SaveProject {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + fmt.Sprintf("project%d", prjId)
	contentType := "text/plain"
	_, err := HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if err == nil {

		isCacheNsq = true

	} else {
		log.Error(fmt.Sprintf("project%d", prjId), "SendToNsqPrjData error:", err)
	}

	return isCacheNsq
}
func SendToNsqTestData(message string) bool {
	log.Debug("SendToNsqTestData nsq", message)
	if !NSQCONFIG_SaveTest {
		return false
	}
	isCacheNsq := false
	httpUrl := NSQCONFIG_Addr + "/pub?topic=" + NSQCONFIG_TopicTest
	contentType := "text/plain"
	_, err := HttpPost(httpUrl, contentType, bytes.NewBuffer([]byte(message)))
	if err == nil {

		isCacheNsq = true

	} else {
		log.Error(NSQCONFIG_TopicTest, "SendToNsqTestData error:", err)
	}

	return isCacheNsq
}
