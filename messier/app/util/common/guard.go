package common

// 通讯接口
const (
	GuardCommSerial    = "LocalSerial"
	GuardCommTcpServer = "TcpServer"
	GuardCommTcpClient = "TcpClient"
	GuardCommIoIn      = "IoIn"
	GuardCommIoOut     = "IoOut"
	GuardCommS7        = "S7"
	GuardModbusRtu     = "ModbusRtu"
	GuardModbusTcp     = "ModbusTCP"
	GuardCommIec104    = "Iec104"
)

var CommType = map[string]string{
	"本地串口":      GuardCommSerial,
	"Tcp服务":     GuardCommTcpServer,
	"Tcp客户端":    GuardCommTcpClient,
	"Io输入":      GuardCommIoIn,
	"Io输出":      GuardCommIoOut,
	"S7":        GuardCommS7,
	"ModbusRtu": GuardModbusRtu,
	"ModbusTCP": GuardModbusTcp,
	"电力IEC104":  GuardCommIec104,
}

// 适配S7
// 完成相关插件。
