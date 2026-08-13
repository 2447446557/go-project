package message

import (
	"context"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/frame/g"
)

var (
	NetworkTopic       string
	DataTestTopic      string
	PluginInstallTopic string
)

func initTopic(ctx context.Context) {
	network := g.Cfg().Get("message.topic.network")
	NetworkTopic = gconv.String(network) + ClientId

	dataTest := g.Cfg().Get("message.topic.dataTest")
	DataTestTopic = gconv.String(dataTest) + ClientId

	pluginInstall := g.Cfg().Get("message.topic.pluginInstall")
	PluginInstallTopic = gconv.String(pluginInstall) + ClientId
}
