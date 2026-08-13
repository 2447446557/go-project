package commInterface

const (
	CommTypeIoIn      int = 0
	CommTypeIoOut     int = 1
	CommTypeSerial    int = 2
	CommTypeTcpClient int = 3
	CommTypeTcpServer int = 4
	CommTypeS7        int = 5
	CommTypeModbusRtu int = 6
	CommTypeModbusTcp int = 7
	CommTypeIec104    int = 8
)

type CommunicateStatus int

const (
	CommunicateOff   CommunicateStatus = iota + 1 // 未连接
	CommunicateOn                                 // 已连接
	CommunicateRetry                              // 等待重连
)

var (
	emptyByte = []byte{}
)

type CommunicationBase struct {
	Id        uint   `json:"id"`
	Name      string `json:"name"` //接口名称
	Type      string `json:"type"` //接口类型,比如serial,IoIn,udp,http
	Status    int    `json:"status"`
	RunStatus CommunicateStatus
}

type CommunicationInterface interface {
	Open() bool
	Close() bool
	WriteData(data []byte) ([]byte, error)
	ReadData(data []byte) int
	GetName() string
	GetParamName() string
	GetId() uint
	GetTimeOut() int
	GetInterval() int
	GetType() int
	GetTypeName() string
	UpdateName(name string)
	Reset()
}

// 通信接口Map
var CommunicationInterfaceMap = make([]CommunicationInterface, 0)

func Init() {
	//获取串口通信接口参数
	if ReadCommSerialInterfaceListFromDB() == true {
		for _, v := range CommunicationSerialMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取TcpClient通信接口参数
	if ReadCommTcpClientInterfaceListFromDB() == true {
		for _, v := range CommunicationTcpClientMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}
	//获取ModbusRtu通信接口参数
	if ReadCommModbusRtuInterfaceListFromDB() == true {
		for _, v := range CommunicationModbusRtuMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取S7通信接口参数
	if ReadCommS7InterfaceListFromDB() == true {
		for _, v := range CommunicationS7Map {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取开关量输出通信接口参数
	if ReadCommIoOutInterfaceListFromDB() == true {
		for _, v := range CommunicationIoOutMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取开关量输入通信接口参数
	if ReadCommIoInInterfaceListFromDB() == true {
		for _, v := range CommunicationIoInMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取ModbusTcp通信接口参数
	if ReadCommModbusTcpInterfaceListFromDB() == true {
		for _, v := range CommunicationModbusTcpMap {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	//获取IEC104通信接口参数
	if ReadCommIec104InterfaceListFromDB() == true {
		for _, v := range CommunicationIec104Map {
			CommunicationInterfaceMap = append(CommunicationInterfaceMap, v)
		}
	}

	for _, v := range CommunicationInterfaceMap {
		if !v.Open() {
			go v.Open()
		}
	}
}

func CheckCommunicationNameExist(communicationName string) bool {
	for _, c := range CommunicationInterfaceMap {
		if communicationName == c.GetName() {
			return true
		}
	}
	return false
}
