package commInterface

import (
	"messier/app/dao"
	"messier/app/util/common"
	"os"

	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

type IoOutInterfaceParam struct {
	Name string   `json:"name"`
	FD   *os.File `json:"-"`
}

type CommunicationIoOutTemplate struct {
	CommunicationBase
	Param IoOutInterfaceParam `json:"param"` //接口参数
}

var CommunicationIoOutMap = make([]*CommunicationIoOutTemplate, 0)

func (c *CommunicationIoOutTemplate) Open() bool {
	if c.Status != 1 {
		return false
	}

	fd, err := os.OpenFile(c.Param.Name, os.O_RDWR, 0666)
	if err != nil {
		glog.Errorf("通信接口[开关量输出][%s]打开失败 %v", c.Param.Name, err)
		return false
	}
	glog.Debugf("通信接口[开关量输出][%s]打开成功", c.Param.Name)
	c.Param.FD = fd

	return true
}

func (c *CommunicationIoOutTemplate) Close() bool {

	if c.Param.FD != nil {
		err := c.Param.FD.Close()
		if err != nil {
			glog.Errorf("通信接口[开关量输出][%s]关闭失败 %v", c.Param.Name, err)
			return false
		}
		glog.Debugf("通信接口[开关量输出][%s]关闭成功", c.Param.Name)
	}

	return true
}

func (c *CommunicationIoOutTemplate) WriteData(data []byte) ([]byte, error) {

	if c.Param.FD != nil {
		if len(data) > 0 {
			_, err := c.Param.FD.Write(data)
			if err != nil {
				glog.Errorf("通信接口[开关量输出][%s]写入失败 %v", c.Param.Name, err)
				return []byte{}, err
			}
		}
		return []byte{}, nil
	}
	return []byte{}, nil
}

func (c *CommunicationIoOutTemplate) ReadData(data []byte) int {

	return 0
}

func (c *CommunicationIoOutTemplate) GetName() string {
	return c.Name
}
func (c *CommunicationIoOutTemplate) GetParamName() string {
	return c.Param.Name
}
func (c *CommunicationIoOutTemplate) GetTimeOut() int {
	return 0
}

func (c *CommunicationIoOutTemplate) GetInterval() int {
	return 0
}

func (c *CommunicationIoOutTemplate) GetType() int {
	return CommTypeIoOut
}

func (c *CommunicationIoOutTemplate) GetTypeName() string {
	return "IoOut"
}

func (c *CommunicationIoOutTemplate) GetId() uint {
	return c.Id
}

func (c *CommunicationIoOutTemplate) UpdateName(name string) {
	c.Name = name
}

func (c *CommunicationIoOutTemplate) Reset() {

}

func ReadCommIoOutInterfaceListFromDB() bool {
	commIoOutInterfaceData, err := dao.GuardCommunication.GetsByType(common.GuardCommIoOut)
	if err != nil {
		glog.Errorf("通信接口[开关量输出]格式化失败 %v", err)
		return false
	}
	glog.Debugf("通信接口[开关量输出]格式化成功")

	for _, d := range commIoOutInterfaceData {
		t := CommunicationIoOutTemplate{
			CommunicationBase: CommunicationBase{
				Name:      d.Name,
				Type:      d.Type,
				Id:        uint(d.Id),
				Status:    d.Status,
				RunStatus: CommunicateOff,
			},
		}
		param := IoOutInterfaceParam{}
		err = gconv.Scan(d.Param, &param)
		if err != nil {
			glog.Errorf("通信接口[开关量输出]通信接口格式化失败 %v", err)
			return false
		}
		t.Param = param
		CommunicationIoOutMap = append(CommunicationIoOutMap, &t)
	}
	return true
}
