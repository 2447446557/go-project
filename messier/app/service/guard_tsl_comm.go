package service

import (
	"context"
	"encoding/json"
	"fmt"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
	"messier/app/iot/guard/device/commInterface"
	"messier/app/model"
	"messier/app/model/response"
	"messier/app/util/common"
	"sort"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

// GetCommInterface
// @Summary 获取所有通讯接口
// @Description 获取所有通讯接口
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param status query integer false "0 全部 1 启用； 2 停用；"
// @Success 200 {object} response.Response{data=define.CommunicationInterfaceManageTemplate}  "成功返回"
// @Router /api/v1/guard/device/commInterface [GET]
func GetCommInterface(data *define.Status) (*define.CommunicationInterfaceManageTemplate, error) {
	CommunicationInterfaceManage := define.CommunicationInterfaceManageTemplate{
		InterfaceCnt: 0,
		InterfaceMap: make([]define.CommunicationInterfaceTemplate, 0),
	}

	for _, v := range commInterface.CommunicationSerialMap {
		status := v.Status
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationTcpClientMap {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}
	for _, v := range commInterface.CommunicationModbusRtuMap {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationS7Map {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationIoOutMap {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationIoInMap {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationModbusTcpMap {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}
	}

	for _, v := range commInterface.CommunicationIec104Map {
		status := int(v.Status)
		if data.Status == 0 || data.Status == status {
			CommunicationInterface := define.CommunicationInterfaceTemplate{
				Id:     v.Id,
				Name:   v.Name,
				Type:   v.Type,
				Param:  v.Param,
				Status: status,
			}
			CommunicationInterfaceManage.InterfaceCnt++
			CommunicationInterfaceManage.InterfaceMap = append(CommunicationInterfaceManage.InterfaceMap,
				CommunicationInterface)
		}

	}
	return &CommunicationInterfaceManage, nil
}

// AddCommInterface
// @Summary 新增通讯接口
// @Description 新增通讯接口
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param data body define.AddCommInterface true "通讯接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/commInterface [POST]
func AddCommInterface(data *define.AddCommInterface) error {
	exist, e := dao.GuardCommunication.CheckNameExist(data.Name)
	if e != nil {
		return e
	}
	if exist {
		return gerror.New("通讯接口名称已存在")
	}
	return g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		var err error

		param, err := json.Marshal(data.Param)
		if err != nil {
			return fmt.Errorf("数据解析错误")
		}
		lastId, err := dao.GuardCommunication.CreateAndGetId(&model.GuardCommunication{
			Name:   data.Name,
			Type:   data.Type,
			Param:  param,
			Status: 1,
		}, tx)
		data.Id = uint(lastId)

		switch data.Type {
		case common.GuardCommSerial:
			err = addCommLocalSerial(data)
		case common.GuardCommTcpClient:
			err = addCommTcpClient(data)
		case common.GuardCommIoOut:
			err = addCommIoOut(data)
		case common.GuardCommIoIn:
			err = addCommIoIn(data)
		case common.GuardCommS7:
			err = addCommS7(data)
		case common.GuardModbusRtu:
			err = addCommModbusRtu(data)
		case common.GuardModbusTcp:
			err = addCommModbusTcp(data)
		case common.GuardCommIec104:
			err = addCommIec104(data)
		default:
			err = fmt.Errorf("无效的通讯类型")
		}
		if err != nil {
			return err
		}
		return nil
	})

}

func addCommModbusRtu(data *define.AddCommInterface) error {
	serial := commInterface.ModbusRtuInterfaceParam{}
	err := gconv.Scan(data.Param, &serial)
	if err != nil {
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationModbusRtuMap {
		if v.Param.Name == serial.Name {
			return fmt.Errorf("通讯接口名称重复")
		}
	}

	modbusRtuInterface := &commInterface.CommunicationModbusRtuTemplate{
		Param: serial,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	modbusRtuInterface.Open()
	commInterface.CommunicationModbusRtuMap = append(commInterface.CommunicationModbusRtuMap, modbusRtuInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, modbusRtuInterface)
	return nil
}

func addCommS7(data *define.AddCommInterface) error {
	serial := commInterface.S7InterfaceParam{}
	err := gconv.Scan(data.Param, &serial)
	if err != nil {
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationS7Map {
		if v.Param.IP == serial.IP && v.Param.Rack == serial.Rack && v.Param.Slot == serial.Slot {
			return fmt.Errorf("通讯已存在")
		}
	}

	SerialInterface := &commInterface.CommunicationS7Template{
		Param: serial,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	SerialInterface.Open()
	commInterface.CommunicationS7Map = append(commInterface.CommunicationS7Map, SerialInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, SerialInterface)
	return nil
}

func addCommLocalSerial(data *define.AddCommInterface) error {
	serial := commInterface.SerialInterfaceParam{}
	err := gconv.Scan(data.Param, &serial)
	if err != nil {
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationSerialMap {
		if v.Param.Name == serial.Name {
			return fmt.Errorf("通讯接口名称重复")
		}
	}

	SerialInterface := &commInterface.CommunicationSerialTemplate{
		Param: serial,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	SerialInterface.Open()
	commInterface.CommunicationSerialMap = append(commInterface.CommunicationSerialMap, SerialInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, SerialInterface)
	return nil
}

func addCommTcpClient(data *define.AddCommInterface) error {
	tcpClient := commInterface.TcpClientInterfaceParam{}
	err := gconv.Scan(data.Param, &tcpClient)
	if err != nil {
		glog.Errorf("CommunicationTcpClientInterface json unMarshall err,%v", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationTcpClientMap {
		if (v.Param.Port == tcpClient.Port) && (v.Param.IP == tcpClient.IP) {
			return fmt.Errorf("地址和端口已经存在")
		}
	}

	TcpClientInterface := &commInterface.CommunicationTcpClientTemplate{
		Param: tcpClient,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	TcpClientInterface.Open()
	commInterface.CommunicationTcpClientMap = append(commInterface.CommunicationTcpClientMap, TcpClientInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, TcpClientInterface)

	return nil
}

func addCommModbusTcp(data *define.AddCommInterface) error {
	tcpClient := commInterface.ModbusTcpInterfaceParam{}
	err := gconv.Scan(data.Param, &tcpClient)
	if err != nil {
		glog.Errorf("CommunicationTcpClientInterface json unMarshall err,%v", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationModbusTcpMap {
		if (v.Param.Port == tcpClient.Port) && (v.Param.IP == tcpClient.IP) {
			return fmt.Errorf("地址和端口已经存在")
		}
	}

	TcpClientInterface := &commInterface.CommunicationModbusTcpTemplate{
		Param: tcpClient,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	TcpClientInterface.Open()
	commInterface.CommunicationModbusTcpMap = append(commInterface.CommunicationModbusTcpMap, TcpClientInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, TcpClientInterface)
	return nil
}

func addCommIoOut(data *define.AddCommInterface) error {
	IoOut := commInterface.IoOutInterfaceParam{}
	err := gconv.Scan(data.Param, &IoOut)
	if err != nil {
		glog.Error("CommunicationIoOutInterface json unMarshall err", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationIoOutMap {
		if v.Param.Name == IoOut.Name {
			return fmt.Errorf("开关量输入的物理接口已存在")
		}
	}

	IoOutInterface := &commInterface.CommunicationIoOutTemplate{
		Param: IoOut,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}

	IoOutInterface.Open()
	commInterface.CommunicationIoOutMap = append(commInterface.CommunicationIoOutMap, IoOutInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, IoOutInterface)

	return nil
}

func addCommIec104(data *define.AddCommInterface) error {
	iec104 := commInterface.Iec104InterfaceParam{}
	err := gconv.Scan(data.Param, &iec104)
	if err != nil {
		glog.Error("CommunicationIec104Interface json unMarshall err: ", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	for _, v := range commInterface.CommunicationIec104Map {
		if v.Param.IP == iec104.IP && v.Param.Port == iec104.Port {
			return fmt.Errorf("IEC104接口名称已存在")
		}
	}
	iec104Interface := &commInterface.CommunicationIec104Template{
		Param: iec104,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}
	iec104Interface.Open()
	commInterface.CommunicationIec104Map = append(commInterface.CommunicationIec104Map, iec104Interface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, iec104Interface)
	return nil
}
func addCommIoIn(data *define.AddCommInterface) error {
	IoIn := commInterface.IoInInterfaceParam{}
	err := gconv.Scan(data.Param, &IoIn)
	if err != nil {
		glog.Error("CommunicationIoInInterface json unMarshall err: ", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}

	for _, v := range commInterface.CommunicationIoInMap {
		if v.Param.Name == IoIn.Name {
			return fmt.Errorf("开关量输入的名称已存在")
		}
	}

	IoInInterface := &commInterface.CommunicationIoInTemplate{
		Param: IoIn,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: 1,
		},
	}

	IoInInterface.Open()
	commInterface.CommunicationIoInMap = append(commInterface.CommunicationIoInMap, IoInInterface)
	commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap, IoInInterface)

	return nil
}

// ModifyCommInterface
// @Summary 修改通讯接口
// @Description 修改通讯接口
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param data body define.ModifyCommInterface true "通讯接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/commInterface [PUT]
func ModifyCommInterface(data *define.ModifyCommInterface) error {
	comm, err := dao.GuardCommunication.GetById(data.Id)
	if err != nil {
		return err
	}
	if comm == nil {
		return fmt.Errorf("通讯接口不存在")
	}

	exist, e := dao.GuardCommunication.CheckNameExistWhitId(data.Name, data.Id)
	if e != nil {
		return e
	}
	if exist {
		return gerror.New("通讯接口名称已存在")
	}

	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	if comm.Name != data.Name {
		index := -1
		for i, c := range commInterface.CommunicationInterfaceMap {
			if c.GetName() == comm.Name {
				count := device.UpdateCollectName(comm.Name, data.Name)
				rows, err := dao.GuardCollection.UpdateCommName(comm.Name, data.Name, tx)
				if err != nil {
					return err
				}
				if rows != count {
					tx.Rollback()
					return gerror.New("更新失败")
				}
				c.UpdateName(data.Name)
				index = i
			}
		}
		if index == -1 {
			tx.Rollback()
			return gerror.New("没有找到通讯接口")
		}
	}

	data.Status = comm.Status
	switch data.Type {
	case common.GuardCommSerial:
		err = modifyCommLocalSerial(data)
	case common.GuardCommTcpClient:
		err = modifyCommTcpClient(data)
	case common.GuardCommIoOut:
		err = modifyCommIoOut(data)
	case common.GuardCommIoIn:
		err = modifyCommIoIn(data)
	case common.GuardCommS7:
		err = modifyCommS7(data)
	case common.GuardModbusRtu:
		err = modifyCommModbusRtu(data)
	case common.GuardModbusTcp:
		err = modifyModbusTcp(data)
	case common.GuardCommIec104:
		err = modifyCommIec104(data)
	default:
		err = fmt.Errorf("无效的通讯类型")
	}
	if err != nil {
		return err
	}

	param, err := json.Marshal(data.Param)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("结构体解析错误")
	}
	err = dao.GuardCommunication.Modify(&model.GuardCommunication{
		Id:     int(data.Id),
		Name:   data.Name,
		Type:   data.Type,
		Param:  param,
		Status: data.Status,
	}, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

func modifyCommS7(data *define.ModifyCommInterface) error {
	s7 := commInterface.S7InterfaceParam{}
	err := gconv.Scan(data.Param, &s7)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}

	S7Interface := &commInterface.CommunicationS7Template{
		Param: s7,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}
	index := -1
	for k, v := range commInterface.CommunicationS7Map {
		if v.Id == data.Id {
			index = k
			v.Name = data.Name
			v.Param = S7Interface.Param
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口修改失败")
	}

	commInterface.CommunicationS7Map[index] = S7Interface
	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == S7Interface.Name {
			v.CommInterface = S7Interface
			v.CommInterfaceUpdate <- true
		}
	}

	return nil
}

func modifyCommIoIn(data *define.ModifyCommInterface) error {
	ioIn := commInterface.IoInInterfaceParam{}
	err := gconv.Scan(data.Param, &ioIn)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}

	IoInInterface := &commInterface.CommunicationIoInTemplate{
		Param: ioIn,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}
	index := -1
	for k, v := range commInterface.CommunicationIoInMap {
		if v.Id == data.Id {
			index = k
			v.Name = data.Name
			v.Param = IoInInterface.Param
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口修改失败")
	}
	commInterface.CommunicationIoInMap[index] = IoInInterface
	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == IoInInterface.Name {
			v.CommInterface = IoInInterface
			v.CommInterfaceUpdate <- true
		}
	}

	return nil
}

func modifyCommIoOut(data *define.ModifyCommInterface) error {
	ioOut := commInterface.IoOutInterfaceParam{}
	err := gconv.Scan(data.Param, &ioOut)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}
	IoOutInterface := &commInterface.CommunicationIoOutTemplate{
		Param: ioOut,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}

	index := -1
	for k, v := range commInterface.CommunicationIoOutMap {
		if v.Id == data.Id {
			index = k
			v.Param = IoOutInterface.Param
			v.Name = data.Name
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口修改失败")
	}

	commInterface.CommunicationIoOutMap[index] = IoOutInterface
	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == IoOutInterface.Name {
			v.CommInterface = IoOutInterface
			v.CommInterfaceUpdate <- true
		}
	}
	return nil
}

func modifyCommModbusRtu(data *define.ModifyCommInterface) error {
	serial := commInterface.ModbusRtuInterfaceParam{}
	err := gconv.Scan(data.Param, &serial)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}
	serialInterface := &commInterface.CommunicationModbusRtuTemplate{
		Param: serial,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}
	index := -1
	for k, v := range commInterface.CommunicationModbusRtuMap {
		if v.Id == serialInterface.Id {
			index = k
			v.Name = data.Name
			v.Param = serialInterface.Param
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口不存在")
	}
	commInterface.CommunicationModbusRtuMap[index].Close()
	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == serialInterface.Name {
			v.CommInterface = serialInterface
			v.CommInterfaceUpdate <- true
		}
	}

	return nil
}

func modifyCommLocalSerial(data *define.ModifyCommInterface) error {
	serial := commInterface.SerialInterfaceParam{}
	err := gconv.Scan(data.Param, &serial)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}
	SerialInterface := &commInterface.CommunicationSerialTemplate{
		Param: serial,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}
	index := -1
	for k, v := range commInterface.CommunicationSerialMap {
		if v.Id == SerialInterface.Id {
			index = k
			v.Name = data.Name
			v.Param = SerialInterface.Param
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口不存在")
	}
	commInterface.CommunicationSerialMap[index].Close()
	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == SerialInterface.Name {
			v.CommInterface = SerialInterface
			v.CommInterfaceUpdate <- true
		}
	}

	return nil
}

func modifyModbusTcp(data *define.ModifyCommInterface) error {
	tcpClient := commInterface.ModbusTcpInterfaceParam{}
	err := gconv.Scan(data.Param, &tcpClient)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}

	TcpClientInterface := &commInterface.CommunicationModbusTcpTemplate{
		Param: tcpClient,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}

	index := -1
	for k, v := range commInterface.CommunicationModbusTcpMap {
		if v.Id == TcpClientInterface.Id {
			index = k
			v.Param = TcpClientInterface.Param
			v.Name = data.Name
			v.Status = data.Status
			v.Close()
			break
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口不存在")
	}

	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == TcpClientInterface.Name {
			v.CommInterface = TcpClientInterface
			v.CommInterfaceUpdate <- true
		}
	}
	commInterface.CommunicationModbusTcpMap[index] = TcpClientInterface

	return nil
}

func modifyCommTcpClient(data *define.ModifyCommInterface) error {
	tcpClient := commInterface.TcpClientInterfaceParam{}
	err := gconv.Scan(data.Param, &tcpClient)
	if err != nil {
		glog.Errorf("parse struct failed,err:%v", err)
		return fmt.Errorf("结构体转换错误")
	}

	TcpClientInterface := &commInterface.CommunicationTcpClientTemplate{
		Param: tcpClient,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}

	index := -1
	for k, v := range commInterface.CommunicationTcpClientMap {
		if v.Id == TcpClientInterface.Id {
			index = k
			v.Param = TcpClientInterface.Param
			v.Name = data.Name
			v.Status = data.Status
			v.Close()
			break
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口不存在")
	}

	for _, v := range device.CollectInterfaceMap.Coll {
		if v.CommInterfaceName == TcpClientInterface.Name {
			v.CommInterface = TcpClientInterface
			v.CommInterfaceUpdate <- true
		}
	}
	commInterface.CommunicationTcpClientMap[index] = TcpClientInterface

	return nil
}
func modifyCommIec104(data *define.ModifyCommInterface) error {
	iec104 := commInterface.Iec104InterfaceParam{}
	err := gconv.Scan(data.Param, &iec104)
	if err != nil {
		glog.Error("CommunicationIec104Interface json unMarshall err: ", err)
		return fmt.Errorf("json unmarshall failed,err:%v", err)
	}
	iec104Interface := &commInterface.CommunicationIec104Template{
		Param: iec104,
		CommunicationBase: commInterface.CommunicationBase{
			Id:     data.Id,
			Name:   data.Name,
			Type:   data.Type,
			Status: data.Status,
		},
	}
	index := -1
	for k, v := range commInterface.CommunicationIec104Map {
		if v.Id == iec104Interface.Id {
			index = k
			v.Name = data.Name
			v.Param = iec104Interface.Param
			v.Status = data.Status
			v.Close()
		}
	}
	if index == -1 {
		return fmt.Errorf("通讯接口不存在")
	}
	commInterface.CommunicationIec104Map[index] = iec104Interface
	return nil
}

// DeleteCommInterface
// @Summary 删除通讯接口
// @Description 删除通讯接口
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param data body define.DeleteCommInterface true "通讯接口"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/commInterface [DELETE]
func DeleteCommInterface(data *define.DeleteCommInterface) error {
	commPort, err := dao.GuardCommunication.GetById(data.Id)
	if err != nil {
		return err
	}

	for key, v := range device.CollectInterfaceMap.Coll {
		if v == nil {
			glog.Debugf("当前的采集 coll 为空,id:%v", key)
			continue
		}
		if v.CommInterfaceName == commPort.Name {
			return fmt.Errorf("通信接口被采集接口使用，不可以删除")
		}
	}
	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}

	switch commPort.Type {
	case common.GuardCommSerial:
		err = deleteCommLocalSerial(commPort.Name)
	case common.GuardCommTcpClient:
		err = deleteCommTcpClient(commPort.Name)
	case common.GuardCommIoOut:
		err = deleteCommIoOut(commPort.Name)
	case common.GuardCommIoIn:
		err = deleteCommIoIn(commPort.Name)
	case common.GuardCommS7:
		err = deleteCommS7(commPort.Name)
	case common.GuardModbusRtu:
		err = deleteCommModbusRtu(commPort.Name)
	case common.GuardModbusTcp:
		err = deleteModbusTcp(commPort.Name)
	case common.GuardCommIec104:
		err = deleteCommIec104(commPort.Name)
	default:
		err = fmt.Errorf("无效的通讯类型")
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	err = deleteComm(uint(commPort.Id))

	err = dao.GuardCommunication.Remove(data.Id, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()

	return nil
}

func deleteComm(id uint) error {
	for i, communicationInterface := range commInterface.CommunicationInterfaceMap {
		if communicationInterface.GetId() == id {
			commInterface.CommunicationInterfaceMap = append(commInterface.CommunicationInterfaceMap[:i], commInterface.CommunicationInterfaceMap[i+1:]...)
		}
	}
	return nil
}

func deleteCommS7(name string) error {
	for k, v := range commInterface.CommunicationS7Map {
		if v.Name == name {
			v.Close()
			commInterface.CommunicationS7Map = append(commInterface.CommunicationS7Map[:k], commInterface.CommunicationS7Map[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}
func deleteCommModbusRtu(name string) error {
	for k, v := range commInterface.CommunicationModbusRtuMap {
		if v.Name == name {
			v.Close()
			commInterface.CommunicationModbusRtuMap = append(commInterface.CommunicationModbusRtuMap[:k], commInterface.CommunicationModbusRtuMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}
func deleteCommLocalSerial(cName string) error {
	for k, v := range commInterface.CommunicationSerialMap {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationSerialMap = append(commInterface.CommunicationSerialMap[:k], commInterface.CommunicationSerialMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

func deleteCommTcpClient(cName string) error {
	for k, v := range commInterface.CommunicationTcpClientMap {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationTcpClientMap = append(commInterface.CommunicationTcpClientMap[:k], commInterface.CommunicationTcpClientMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

func deleteModbusTcp(cName string) error {
	for k, v := range commInterface.CommunicationModbusTcpMap {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationModbusTcpMap = append(commInterface.CommunicationModbusTcpMap[:k], commInterface.CommunicationModbusTcpMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

func deleteCommIoOut(cName string) error {
	for k, v := range commInterface.CommunicationIoOutMap {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationIoOutMap = append(commInterface.CommunicationIoOutMap[:k], commInterface.CommunicationIoOutMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

func deleteCommIoIn(cName string) error {
	for k, v := range commInterface.CommunicationIoInMap {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationIoInMap = append(commInterface.CommunicationIoInMap[:k], commInterface.CommunicationIoInMap[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

func deleteCommIec104(cName string) error {
	for k, v := range commInterface.CommunicationIec104Map {
		if v.Name == cName {
			v.Close()
			commInterface.CommunicationIec104Map = append(commInterface.CommunicationIec104Map[:k], commInterface.CommunicationIec104Map[k+1:]...)
			return nil
		}
	}
	return fmt.Errorf("未找到通讯接口")
}

// SetCommInterfaceStatus
// @Summary 设置通讯接口启停状态
// @Description 设置通讯接口启停状态
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param id formData integer true "通讯接口ID"
// @Param status formData integer true "1 启用； 2 停用；"
// @Success 200 {object} response.Response{}  "成功返回"
// @Router /api/v1/guard/device/commInterface/status [Put]
func SetCommInterfaceStatus(data *define.SetCommInterfaceStatus) error {
	comm, err := dao.GuardCommunication.GetById(data.Id)
	if err != nil {
		return err
	}
	if comm == nil {
		return fmt.Errorf("通讯接口不存在")
	}
	if comm.Status == data.Status {
		return nil
	}
	param := map[string]interface{}{}
	err = json.Unmarshal(comm.Param, &param)
	if err != nil {
		return fmt.Errorf("数据解析错误")
	}

	tx, err := g.DB().Begin()
	if err != nil {
		glog.Errorf("数据库事务创建失败,err:%v", err)
		return gerror.New("数据库连接失败")
	}
	commP := &define.ModifyCommInterface{
		Id:     gconv.Uint(comm.Id),
		Name:   comm.Name,
		Type:   comm.Type,
		Param:  param,
		Status: data.Status,
	}
	switch comm.Type {
	case common.GuardCommSerial:
		err = modifyCommLocalSerial(commP)
	case common.GuardCommTcpClient:
		err = modifyCommTcpClient(commP)
	case common.GuardCommIoOut:
		err = modifyCommIoOut(commP)
	case common.GuardCommIoIn:
		err = modifyCommIoIn(commP)
	case common.GuardCommS7:
		err = modifyCommS7(commP)
	case common.GuardModbusRtu:
		err = modifyCommModbusRtu(commP)
	case common.GuardCommIec104:
		err = modifyCommIec104(commP)
	case common.GuardModbusTcp:
		err = modifyModbusTcp(commP)
	default:
		err = fmt.Errorf("无效的通讯类型")
	}
	if err != nil {
		tx.Rollback()
		return err
	}
	err = dao.GuardCommunication.Modify(&model.GuardCommunication{
		Id:     int(data.Id),
		Name:   comm.Name,
		Type:   comm.Type,
		Param:  comm.Param,
		Status: data.Status,
	}, tx)
	if err != nil {
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

// GetCommType
// @Summary 获取通讯接口类型
// @Description 获取通讯接口类型
// @X-module  {"name":"guard"}
// @Tags comm,20221101NEW
// @Accept json
// @Product json
// @Param data body []response.KVInterface true "通讯接口类型"
// @Success 200 {object} response.Response{data=response.KVSort}  "成功返回"
// @Router /api/v1/guard/device/commType [GET]
func GetCommType() response.KVSort {
	ret := make(response.KVSort, 0)
	for s, s2 := range common.CommType {
		ret = append(ret, response.KVInterface{
			Key:   s,
			Value: s2,
		})
	}
	sort.Sort(ret)
	return ret
}
