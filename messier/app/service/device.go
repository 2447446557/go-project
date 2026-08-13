package service

import (
	"github.com/gogf/gf/errors/gerror"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/util/common"
)

// 设备控制
func DeviceControl(input *define.Control) error {
	var err error
	data := &common.Control{
		GateWayFlag: "http",
		Version:     "v1.5",
		Step:        1,
		UserId:      0,
		System:      "",
		ChannelId:   input.ChannelId,
		Param: []*common.Param{
			{
				Command: input.Cmd,
				Value:   input.Value,
			},
		},
	}
	device.CollectInterfaceMap.Lock.Lock()
outer:
	for _, template := range device.CollectInterfaceMap.Coll {
		for _, nodeTemplate := range template.DeviceNodeMap {
			if nodeTemplate.ChannelId == data.ChannelId {
				result, _ := template.ControlProcess(data)
				if len(result) != 0 {
					err = gerror.New(result)
				}
				break outer
			}
		}
	}
	device.CollectInterfaceMap.Lock.Unlock()
	return err
}
