//go:build linux || darwin || windows
// +build linux darwin windows

package notify

import (
	"github.com/CatchZeng/dingtalk/pkg/dingtalk"
	"github.com/gogf/gf/os/glog"
)

var (
	dingSecret = "SECa95c8e7d1080bb0de21926d81bc1e63e2364e6d45051c359644b36b2b900cfc5"
)

func SendMessageToDingTalk(accessToken string, title string, content string) bool {
	Client := dingtalk.NewClient(accessToken, dingSecret)
	msg := dingtalk.NewMarkdownMessage()
	msg.SetMarkdown(title, content)
	_, _, err := Client.Send(msg)
	if err != nil {
		glog.Errorf("err:%v", err)
		return false
	}
	return true
}
