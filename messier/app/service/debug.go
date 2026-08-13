package service

import (
	"messier/app/define"
	"messier/app/iot/guard/device"
)

func DebugControl(data *define.ControlReq) error {
	device.SendCommand(data.ChannelId, data.Cmd, data.CmdParam)
	return nil
}
