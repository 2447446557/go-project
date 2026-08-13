package base

import (
	"bytes"
	"context"
	v1 "dirac/api/v1/base/v1"
	"dirac/internal/consts"
	"dirac/internal/dao"
	"dirac/internal/model/entity"
	"dirac/utility/control"
	"dirac/utility/format"
	"dirac/utility/mqtt/device"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/rs/xid"
)

func init() {
	v1.RegisterIDeviceAPI(Device())
}

type sDevice struct{}

func Device() *sDevice {
	return &sDevice{}
}

func (c *sDevice) GetRegisterTemplate(ctx context.Context, req *v1.GetRegisterTemplateReq) (*v1.GetRegisterTemplateRes, error) {
	path := gfile.SelfDir() + "/resource/template/device/" + req.Manufacturer + ".csv"
	file, err := gfile.Open(path)
	if err != nil {
		glog.Errorf(ctx, "open %v fail,err:%v", path, err)
		return nil, gerror.New("未找到设备模板")
	}
	defer file.Close()

	// 返回模板文件名（避免泄露服务器本地路径）
	return &v1.GetRegisterTemplateRes{
		File: req.Manufacturer + ".csv",
	}, nil
}

func (c *sDevice) RegisterDevice(ctx context.Context, req *v1.RegisterDeviceReq) (res *v1.RegisterDeviceRes, err error) {
	reader, err := csv.NewReader(bytes.NewReader(req.File)).ReadAll()
	if err != nil {
		return nil, err
	}

	data := parseCsv(reader)
	res = &v1.RegisterDeviceRes{}
	res.MessageId, err = register(ctx, req.Gateway, data)
	return res, err
}

func parseCsv(reader [][]string) []string {
	headers := reader[0]
	body := reader[1:]
	data := []string{}
	for _, b := range body {
		var d []string
		if len(headers) != len(b) {
			continue
		}
		for i, s := range b {
			d = append(d, fmt.Sprintf("%v,%v", headers[i], s))
		}
		data = append(data, strings.Join(d, ";"))
	}
	return data
}

func register(ctx context.Context, gateway string, deviceParam []string) (string, error) {
	messageId := xid.New().String()
	return messageId, g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, p := range deviceParam {
			var (
				param    string
				deviceId uint
				status   uint
			)
			dev, err := dao.Device.Get(ctx, gateway, p)
			if err != nil {
				return err
			}
			if dev != nil {
				param = dev.Remark + fmt.Sprintf("设备已经注册过")
				deviceId = dev.Id
				status = 3
			} else {
				id, e := dao.Device.InsertAndGetIdWithTx(ctx, tx, &entity.Device{
					Gateway: gateway,
					Param:   p,
					Remark:  param,
					PrjId:   "0",
					Channel: "0",
				})
				if e != nil {
					return e
				}
				deviceId = uint(id)
			}
			err = dao.DeviceRegister.InsertWithTX(ctx, tx, &entity.DeviceRegister{
				DeviceId:   deviceId,
				RegisterId: messageId,
				Status:     status,
				Remark:     param,
			})

			if err != nil {
				return err
			}
			// 2 根据厂家发送消息 注册ID:设备属性
			r := fmt.Sprintf("%v:0:0:%v", messageId, p)
			device.Register(gateway, []byte(r))
		}
		return nil
	})

}

func (c *sDevice) GetRegisterHistory(ctx context.Context, req *v1.GetRegisterHistoryReq) (*v1.GetRegisterHistoryRes, error) {
	res := &v1.GetRegisterHistoryRes{
		List: []*v1.GetRegisterHistory{},
	}

	err := dao.DeviceRegister.Ctx(ctx).As("a").
		LeftJoin(dao.Device.Table(), "b", "a.device_id = b.id").
		Where(g.Map{"a.register_id": req.MessageId}).
		Fields("b.gateway", "a.status", "a.remark", "b.param").Scan(&res.List)
	if err != nil {
		glog.Errorf(ctx, "failed to get device register,err:%v", err)
		return nil, err
	}
	return res, nil
}

// @summary 安装设备
func (c *sDevice) InstallDevice(ctx context.Context, req *v1.InstallDeviceReq) (res *v1.InstallDeviceRes, err error) {
	messageId := xid.New().String()
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var (
			param    = fmt.Sprintf("imei,%v;port,%v", req.Imei, req.Port)
			deviceId uint
		)

		dev, e := dao.Device.Get(ctx, req.Gateway, param)
		if e != nil {
			return e
		}

		if dev == nil {
			id, e := dao.Device.InsertAndGetIdWithTx(ctx, tx, &entity.Device{
				Gateway: req.Gateway,
				Param:   param,
				PrjId:   req.PrjId,
				Channel: req.ChannelId,
			})
			if e != nil {
				return e
			}
			deviceId = uint(id)
		} else {
			err = dao.Device.Update(ctx, tx, &entity.Device{
				Id:      dev.Id,
				Gateway: req.Gateway,
				Param:   param,
				PrjId:   req.PrjId,
				Channel: req.ChannelId,
			})
			deviceId = dev.Id
		}
		if err != nil {
			return err
		}

		err = dao.DeviceRegister.InsertWithTX(ctx, tx, &entity.DeviceRegister{
			DeviceId:   deviceId,
			RegisterId: messageId,
			Status:     2,
			Remark:     "",
		})

		r := fmt.Sprintf("%v:%v:%v:%v", messageId, req.PrjId, req.ChannelId, param)
		device.Install(req.Gateway, []byte(r))
		return nil
	})
	return &v1.InstallDeviceRes{
		MessageId: messageId,
	}, err
}

// @summary 删除设备
func (c *sDevice) DeleteDevice(ctx context.Context, req *v1.DeleteDeviceReq) (res *v1.DeleteDeviceRes, err error) {
	messageId := xid.New().String()
	dev, err := dao.Device.GetByChannel(ctx, req.ChannelId)
	if dev != nil {
		r := fmt.Sprintf("%v:%v:%v", messageId, dev.PrjId, req.ChannelId)
		device.Uninstall(dev.Gateway, []byte(r))
		err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			dev.DeletedAt = gtime.Now()
			err = dao.Device.Update(ctx, tx, dev)
			if err != nil {
				return err
			}
			return dao.DeviceRegister.InsertWithTX(ctx, tx, &entity.DeviceRegister{
				DeviceId:   dev.Id,
				RegisterId: messageId,
				Status:     5,
				Remark:     "",
			})
		})
	}

	return &v1.DeleteDeviceRes{
		MessageId: messageId,
	}, nil
}

// @summary 单个设备控制
func (c *sDevice) DeviceControlOne(ctx context.Context, req *v1.DeviceControlOneReq) (*v1.DeviceControlOneRes, error) {
	if req.Command == nil {
		return nil, gerror.New("参数错误")
	}
	id := xid.New().String()
	device.Control(id, req.Gateway, req.ChannelId, req.RecordId, req.Command.Cmd, req.Command.Value)
	err := dao.DeviceControlHistory.Insert(ctx, &entity.DeviceControlHistory{
		MessageId: id,
		ChannelId: req.ChannelId,
		Command:   req.Command.Cmd,
		Value:     req.Command.Value,
		RecordId:  req.RecordId,
	})
	gcron.AddOnce(context.TODO(), consts.UnresponsiveTime, func(ctx context.Context) {
		control.ControlUnresponsiveSend(ctx, id)
	})
	return &v1.DeviceControlOneRes{
		MessageId: id,
	}, err
}

// @summary 批量设备控制
func (c *sDevice) DeviceControlBatch(ctx context.Context, req *v1.BatchDeviceControlOneReq) (*v1.DeviceControlOneRes, error) {
	if len(req.List) == 0 {
		return nil, gerror.New("命令不存在")
	}
	var (
		id   = xid.New().String()
		err  error
		data = make([]*entity.DeviceControlHistory, 0, len(req.List))
	)

	for _, oneReq := range req.List {
		if oneReq.Command == nil {
			err = gerror.New("命令参数错误")
		}
		data = append(data, &entity.DeviceControlHistory{
			MessageId: id,
			ChannelId: oneReq.ChannelId,
			Command:   oneReq.Command.Cmd,
			Value:     oneReq.Command.Value,
			RecordId:  oneReq.RecordId,
		})
	}
	err = dao.DeviceControlHistory.BatchInsert(ctx, data)

	for _, oneReq := range req.List {
		if oneReq.Command == nil {
			err = gerror.New("命令参数错误")
		}
		device.Control(id, oneReq.Gateway, oneReq.ChannelId, oneReq.RecordId, oneReq.Command.Cmd, oneReq.Command.Value)
		time.Sleep(100 * time.Millisecond)
	}

	gcron.AddOnce(context.TODO(), consts.UnresponsiveTime, func(ctx context.Context) {
		control.ControlUnresponsiveSend(ctx, id)
	})

	return &v1.DeviceControlOneRes{
		MessageId: id,
	}, err
}

func (c *sDevice) GetDeviceControlHistory(ctx context.Context, req *v1.GetDeviceControlHistoryReq) (res *v1.GetDeviceControlHistoryRes, err error) {
	res = &v1.GetDeviceControlHistoryRes{
		List: make([]*v1.GetDeviceControlHistory, 0),
	}
	err = dao.DeviceControlHistory.Ctx(ctx).
		Where(dao.DeviceControlHistory.Columns().MessageId, req.MessageId).
		Scan(&res.List)
	if err != nil {
		glog.Errorf(ctx, "get device control,err:%v", err)
		return nil, err
	}
	return res, nil
}

// UpdateFrequency 修改频率
//
//	interval 时间间隔 单位分钟  消息ID:项目ID:channelId:x:md5校验位
func (c *sDevice) UpdateFrequency(ctx context.Context, req *v1.UpdateFrequencyReq) (res *v1.UpdateFrequencyRes, err error) {
	messageId := xid.New().String()
	res = &v1.UpdateFrequencyRes{
		MessageId: messageId,
	}
	if req.Interval == 0 {
		req.Interval = 10
	}
	dev, err := dao.Device.GetByChannel(ctx, req.ChannelId)
	if dev == nil {
		return nil, gerror.New("设备找不到")
	}
	r := fmt.Sprintf("%v:%v:%v:%v", messageId, dev.PrjId, req.ChannelId, req.Interval)
	r = fmt.Sprintf("%v:%v", r, format.GetMd5(r))
	device.UpdateFrequency(dev.Gateway, []byte(r))
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		return dao.DeviceControlHistory.Insert(ctx, &entity.DeviceControlHistory{
			MessageId: messageId,
			ChannelId: req.ChannelId,
			Command:   "修改频率",
			Value:     fmt.Sprintf("%v", req.Interval),
			Status:    1,
			Result:    "",
		})
	})
	return res, nil
}
