package controlParam

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
)

func GetCmd(cmd string, value float64) (string, string) {
	switch cmd {
	case "setDeviceOpen":
		return "开启", "setDeviceOpen"
	case "setDeviceClose":
		return "关闭", "setDeviceClose"
	case "setModeCooling":
		return "制冷", "setModeCooling"
	case "setModeHeating":
		return "制热", "setModeHeating"
	case "setModeWinding":
		return "送风", "setModeWinding"
	case "setTe":
		return "设定温度", "setTe"
	case "setWsHigh":
		return "风速高", "setWsHigh"
	case "setWsMiddle":
		return "风速中", "setWsMiddle"
	case "setWsLower":
		return "风速低", "setWsLower"
	case "setWsAuto":
		return "风速自动", "setWsAuto"
	case "setKeyLockOpen":
		return "键盘锁定", "setKeyLockOpen"
	case "setKeyLockClose":
		return "键盘解锁", "setKeyLockClose"
	case "st":
		switch value {
		case 1:
			return "开启", "setDeviceOpen"
		default:
			return "关闭", "setDeviceClose"
		}
	case "md":
		switch value {
		case 1:
			return "制冷", "setModeCooling"
		case 2:
			return "制热", "setModeHeating"
		case 3:
			return "送风", "setModeWinding"
		default:
		}
	case "ste":
		return "设定温度", "setTe"
	case "fs", "fc":
		switch value {
		case 0:
			return "风速高", "setWsHigh"
		case 1:
			return "风速中", "setWsMiddle"
		case 2:
			return "风速低", "setWsLower"
		case 3:
			return "风速自动", "setWsAuto"
		default:
		}
	case "ls":
		switch value {
		case 1:
			return "键盘锁定", "setKeyLockOpen"
		case 0:
			return "键盘解锁", "setKeyLockClose"
		default:
		}
	default:
		glog.Debug(context.Background(), "cmd: ", cmd, "value: ", value)
	}
	return cmd, cmd
}
