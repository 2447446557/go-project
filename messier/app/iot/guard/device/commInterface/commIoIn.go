package commInterface

import (
	"io"
	"messier/app/dao"
	"messier/app/util/common"
	"os"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/glog"
)

type IoInInterfaceParam struct {
	Name string   `json:"name"`
	FD   *os.File `json:"-"`
}

type CommunicationIoInTemplate struct {
	CommunicationBase
	Param IoInInterfaceParam `json:"param"` //接口参数
}

var CommunicationIoInMap = make([]*CommunicationIoInTemplate, 0)

func (c *CommunicationIoInTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	fd, err := os.OpenFile(c.Param.Name, os.O_RDWR, 0777)
	if err != nil {
		glog.Errorf("开关量输入通信接口[%s]打开失败 %v", c.Param.Name, err)
		return false
	}
	glog.Debugf("开关量输入通信接口[%s]打开成功", c.Param.Name)
	c.Param.FD = fd

	return true
}

func (c *CommunicationIoInTemplate) Close() bool {

	if c.Param.FD != nil {
		err := c.Param.FD.Close()
		if err != nil {
			glog.Errorf("开关量输入通信接口[%s]关闭失败 %v", c.Param.Name, err)
			return false
		}
		glog.Debugf("开关量输入通信接口[%s]关闭成功", c.Param.Name)
	}

	return true
}

func (c *CommunicationIoInTemplate) WriteData(data []byte) ([]byte, error) {

	return []byte{}, nil
}

func (c *CommunicationIoInTemplate) ReadData(data []byte) int {

	glog.Debugf("开关量输入通信接口名称[%s]", c.Param.Name)
	fd, err := os.OpenFile(c.Param.Name, os.O_RDWR, 0777)
	if err != nil {
		glog.Errorf("开关量输入通信接口[%s]打开失败 %v", c.Param.Name, err)
		return 0
	}
	defer fd.Close()

	rCnt, err := fd.Read(data)
	if err != nil {
		if err != io.EOF {
			glog.Errorf("开关量输入通信接口[%s]读取失败 %v", c.Param.Name, err)
		} else {
			//glog.Debugf("开关量输入通信接口[%s]读取完成 %v", c.Param.Name, data[:cnt])
		}
	}
	//glog.Debugf("开关量输入通信接口[%s]读取完成 %v", c.Param.Name, data[:rCnt])

	return rCnt
}

func (c *CommunicationIoInTemplate) GetName() string {
	return c.Name
}
func (c *CommunicationIoInTemplate) GetParamName() string {
	return c.Param.Name
}
func (c *CommunicationIoInTemplate) GetTimeOut() int {
	return 0
}

func (c *CommunicationIoInTemplate) GetInterval() int {
	return 0
}

func (c *CommunicationIoInTemplate) GetType() int {
	return CommTypeIoIn
}

func (c *CommunicationIoInTemplate) GetTypeName() string {
	return "IoIn"
}

func (c *CommunicationIoInTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationIoInTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationIoInTemplate) Reset() {

}

func ReadCommIoInInterfaceListFromDB() bool {
	commIoInterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardCommIoIn)

	glog.Debugf("通信接口[开关量输入]格式化成功")
	for _, d := range commIoInterfaceData {
		t := CommunicationIoInTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := IoInInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[开关量输出]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationIoInMap = append(CommunicationIoInMap, &t)
	}

	return true
}
