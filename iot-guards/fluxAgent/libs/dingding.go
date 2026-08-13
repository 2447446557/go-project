package libs

import (
	"errors"

	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/royeo/dingrobot"
)

func SendDingding(msg string) error {
	webhook := "https://oapi.dingtalk.com/robot/send?access_token=0e33016a93c8a0edc85d553596b1c97c36f27e741736a5b1c466ac5ee795b9c7"
	robot := dingrobot.NewRobot(webhook)

	if len(msg) < 5 {
		return errors.New("messaget is to short")
	}

	isAtAll := false
	msg = gtime.Datetime() + " [msg] " + msg
	err := robot.SendText(msg, nil, isAtAll)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}
