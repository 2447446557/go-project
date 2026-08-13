package commInterface

import (
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"messier/app/dao"
	"messier/app/util/common"
	"strconv"
	"time"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/glog"
	"github.com/tarm/serial"
)

type SerialInterfaceParam struct {
	Name     string `json:"name"`
	BaudRate string `json:"baudRate"`
	DataBits string `json:"dataBits"` //数据位: 5, 6, 7 or 8 (default 8)
	StopBits string `json:"stopBits"` //停止位: 1 or 2 (default 1)
	Parity   string `json:"parity"`   //校验: N - None, E - Even, O - Odd (default E),(The use of no parity requires 2 stop bits.)
	Timeout  int    `json:"timeout"`  //通信超时
	Interval int    `json:"interval"` //通信间隔
}

type CommunicationSerialTemplate struct {
	CommunicationBase
	Param SerialInterfaceParam `json:"param"` //接口参数
	Port  *serial.Port         `json:"-"`     //通信句柄
}

var CommunicationSerialMap = make([]*CommunicationSerialTemplate, 0)

func (c *CommunicationSerialTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	serialParam := c.Param
	serialBaud, _ := strconv.Atoi(serialParam.BaudRate)

	var serialParity serial.Parity
	switch serialParam.Parity {
	case "N":
		serialParity = serial.ParityNone
	case "O":
		serialParity = serial.ParityOdd
	case "E":
		serialParity = serial.ParityEven
	}

	var serialStop serial.StopBits
	switch serialParam.StopBits {
	case "1":
		serialStop = serial.Stop1
	case "1.5":
		serialStop = serial.Stop1Half
	case "2":
		serialStop = serial.Stop2
	}

	serialConfig := &serial.Config{
		Name:     serialParam.Name,
		Baud:     serialBaud,
		Parity:   serialParity,
		StopBits: serialStop,
		// fix: 串口超时时间配置 by daidh 2024-01-01
		// min possible timeout 1 Deciseconds (0.1s)
		// max possible timeout is 255 deciseconds (25.5s)
		// ReadTimeout: time.Millisecond * 1,
		ReadTimeout: time.Duration(c.Param.Timeout) * time.Millisecond,
	}

	var err error
	c.Port, err = serial.OpenPort(serialConfig)
	if err != nil {
		glog.Errorf("串口[%s]打开失败 %v", c.Param.Name, err)
		return false
	}
	glog.Debugf("串口[%s]打开成功", c.Param.Name)
	c.RunStatus = CommunicateOn
	return true
}

func (c *CommunicationSerialTemplate) Close() bool {

	if c.Port == nil {
		glog.Errorf("串口[%s] 文件句柄不存在", c.Param.Name)
		return false
	}
	err := c.Port.Close()
	if err != nil {
		glog.Errorf("串口[%s]关闭失败 %v", c.Param.Name, err)
		return false
	}
	glog.Debugf("串口[%s]关闭成功", c.Param.Name)
	return true
}

func (c *CommunicationSerialTemplate) WriteData(data []byte) ([]byte, error) {
	var err error
	if c.Port == nil {
		glog.Errorf("串口 [%s] 文件句柄不存在", c.Param.Name)
		err = gerror.New(fmt.Sprintf("串口 [%s] 文件句柄不存在", c.Param.Name))
		return emptyByte, err
	}

	cnt, err := c.Port.Write(data)
	if err != nil {
		glog.Errorf("串口写入错误：%s", err)
		err = gerror.New(fmt.Sprintf("串口写入错误：%s", err))
	}

	d := make([]byte, 0, 1024)
	cnt, err = c.Port.Read(d)
	if err != nil {
		glog.Errorf("串口读取错误：%s", err)
		err = gerror.New(fmt.Sprintf("串口读取错误：%s", err))
	}
	glog.Debugf("serial write ", fmt.Sprintf("%02X", data), "receive", fmt.Sprintf("%02X", d[:cnt]))
	return d[:cnt], nil

}

func (c *CommunicationSerialTemplate) ReadData(data []byte) int {
	if c.Port == nil {
		return 0
	}

	cnt, err := c.Port.Read(data)
	if err != nil {
		glog.Errorf("串口读取错误：%s", err)
	}
	glog.Debugf("serial read ", fmt.Sprintf("%02X", data), "receive", fmt.Sprintf("%02X", data[:cnt]))
	return cnt
}

func (c *CommunicationSerialTemplate) GetName() string {
	return c.Name
}
func (c *CommunicationSerialTemplate) GetParamName() string {
	return c.Param.Name
}
func (c *CommunicationSerialTemplate) GetTimeOut() int {
	return c.Param.Timeout
}

func (c *CommunicationSerialTemplate) GetInterval() int {
	return c.Param.Interval
}

func (c *CommunicationSerialTemplate) GetType() int {
	return CommTypeSerial
}

func (c *CommunicationSerialTemplate) GetTypeName() string {
	return "Serial"
}

func (c *CommunicationSerialTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationSerialTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationSerialTemplate) Reset() {

}

func ReadCommSerialInterfaceListFromDB() bool {
	commSerial, err := dao.GuardCommunication.GetsByType(common.GuardCommSerial)
	if err != nil {
		return false
	}
	for _, d := range commSerial {
		t := CommunicationSerialTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := SerialInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[CommSerial]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationSerialMap = append(CommunicationSerialMap, &t)
	}
	return true
}
