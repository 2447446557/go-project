package bussiness

import (
	"encoding/json"
	"messier/app/dao"
	"messier/app/util/notify"

	_ "github.com/logoove/sqlite"
)

// 通知上报

func Report(commName, commType, collName, nodeName, msg string) {
	sysNotify, err := dao.SysNotify.GetByType(3)
	if err != nil {
		return
	}
	if sysNotify != nil {
		for _, s := range sysNotify {
			if s.Status == 1 {
				message := ""
				message += " **通讯名称:** " + commName + "  \n  "
				message += " **通讯类型:** " + commType + "  \n  "
				message += " **采集名称:** " + collName + "  \n  "
				message += " **节点名称:** " + nodeName + "  \n  "
				message += " **报警信息:** " + msg + "  \n  "
				type data struct {
					Token string
				}
				token := data{}
				err = json.Unmarshal(s.Param, &token)
				notify.SendMessageToDingTalk(token.Token, "网关报警", message)
			}
		}
	}
}
