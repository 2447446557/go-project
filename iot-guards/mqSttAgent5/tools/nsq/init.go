package nsq

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	NSQCONFIG_Addr      string
	NSQCONFIG_Topic     string
	NSQCONFIG_SaveProd  bool
	NSQCONFIG_TestTopic string
	NSQCONFIG_SaveTest  bool
	NSQCONFIG_TopicTest string

	ctx = context.Background()
)

func init() {

	addr, _ := g.Cfg().Get(ctx, "nsq.addr")
	NSQCONFIG_Addr = addr.String()

	saveProd, _ := g.Cfg().Get(ctx, "nsq.saveProd")
	NSQCONFIG_SaveProd = saveProd.Bool()

	topic, _ := g.Cfg().Get(ctx, "nsq.topic")
	NSQCONFIG_Topic = topic.String()

	saveTest, _ := g.Cfg().Get(ctx, "nsq.saveTest")
	NSQCONFIG_SaveTest = saveTest.Bool()

	testTopic, _ := g.Cfg().Get(ctx, "nsq.testTopic")
	NSQCONFIG_TopicTest = testTopic.String()

}
