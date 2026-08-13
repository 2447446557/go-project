package service

import (
	"context"
	"fmt"
	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/encoding/gjson"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/gcron"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"messier/app/dao"
	node "messier/app/iot/guard/device"
	"messier/app/model"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
)

func AddRule(req *model.RuleAddReq) (err error) {
	var threshold []byte

	if len(req.Threshold) > 0 {
		threshold, err = gjson.Encode(req.Threshold)
		if err != nil {
			glog.Error("json encode err: ", err)
			return err
		}
	}

	data := model.ReportRuleAdd{
		Internal:   req.Internal,
		Threshold:  threshold,
		Variation:  req.ChangeFields,
		Devices:    "",
		Name:       req.Name,
		CreateTime: gtime.Now().String(),
		UpdateTime: gtime.Now().String(),
	}

	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 1 校验存在重复
		exist, err := dao.ReportRule.CheckNameExist(req.Name)
		if err != nil {
			return err
		}
		if !exist.IsEmpty() {
			return gerror.New("上报规则名称已经存在")
		}
		// 2 插入
		_, err = dao.ReportRule.Ctx(context.TODO()).Data(data).Insert()
		if err != nil {
			glog.Error("ReportRule insert err: ", err)
			return gerror.New("数据库错误")
		}
		return nil
	})

	return
}

func UpdateRule(req *model.RuleEditReq) (err error) {
	var changeFields []string
	condition := g.Map{}
	if len(req.ChangeFields) > 0 {
		changeFields = gstr.Split(req.ChangeFields, ",")
		condition["changeFields"] = changeFields
	}
	if len(req.Threshold) > 0 {
		condition["threshold"] = gconv.String(req.Threshold)
	}
	data := g.Map{
		dao.ReportRule.Columns.Internal:   req.Internal,
		dao.ReportRule.Columns.Threshold:  req.Threshold,
		dao.ReportRule.Columns.Variation:  req.ChangeFields,
		dao.ReportRule.Columns.Name:       req.Name,
		dao.ReportRule.Columns.UpdateTime: gtime.Now().String(),
	}
	var record *model.ReportRule
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 1 校验存在
		record, err = dao.ReportRule.GetById(req.Id)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.New("上报规则不存在")
		}
		exist, err := dao.ReportRule.CheckNameExist(req.Name)
		if err != nil {
			return err
		}
		if !exist.IsEmpty() && req.Id != exist.Int() {
			return gerror.New("上报规则名称已经存在")
		}
		// 2 更新
		_, err = dao.ReportRule.Ctx(context.TODO()).Where(dao.ReportRule.Columns.Id, req.Id).Data(data).Update()
		if err != nil {
			glog.Error("ReportRule Update err: ", err)
			return gerror.New("数据库错误")
		}
		return nil
	})

	if err != nil {
		return
	}

	// 更新上报规则map
	if record.Status == 1 && len(record.Devices) != 0 {
		device := gstr.Split(record.Devices, ",")
		if len(condition) != 0 {
			node.UpdateCondition(condition, device)
		}
		if record.Internal != req.Internal {
			node.CronReport(req.Internal, device, req.Name)
		}
	}

	return
}

func DeleteRule(req *model.RuleIdReq) (err error) {
	var record *model.ReportRule
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 1 校验存在
		record, err = dao.ReportRule.GetById(req.Id)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.New("上报规则不存在")
		}
		// 2 删除
		_, err = dao.ReportRule.Ctx(context.TODO()).Where(dao.ReportRule.Columns.Id, req.Id).Delete()
		if err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return
	}

	if len(record.Devices) != 0 {
		deleteKeys := gstr.Split(record.Devices, ",")
		node.ConditionDevices.Removes(deleteKeys)
		gcron.Remove(record.Name)
	}

	return
}

func GetRuleList() (res []*model.RuleList, err error) {
	res = make([]*model.RuleList, 0)
	data, err := dao.ReportRule.Get(g.Map{})
	if err != nil {
		glog.Error("ReportRule Get err: ", err)
		return res, gerror.New("数据库错误")
	}

	for _, v := range data {
		var threshold []*model.Threshold

		if len(v.Threshold) != 0 {
			err = gjson.DecodeTo(v.Threshold, &threshold)
			if err != nil {
				glog.Error("json decode err: ", err)
				return
			}
		}
		internal := v.Internal
		if v.Internal == 0 {
			// 默认1小时，3600秒
			internal = 3600
		}
		res = append(res, &model.RuleList{
			Id:           v.Id,
			Name:         v.Name,
			Status:       v.Status,
			Internal:     internal,
			Threshold:    threshold,
			ChangeFields: v.Variation,
		})
	}

	return
}

func IncludeDevice(req *model.IncludeDeviceReq) (err error) {
	devices := make([]string, 0)
	for _, device := range req.Devices {
		devices = append(devices, fmt.Sprintf("%v:%s", device.CollId, device.Name))
	}
	var record *model.ReportRule
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 1 校验存在
		record, err = dao.ReportRule.GetById(req.Id)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.New("上报规则不存在")
		}
		// 2 更新
		update := g.Map{
			dao.ReportRule.Columns.Devices: gstr.Join(devices, ","),
		}
		if len(devices) == 0 && record.Status == 1 {
			update[dao.ReportRule.Columns.Status] = 0
		}
		_, err = dao.ReportRule.Ctx(context.TODO()).Where(dao.ReportRule.Columns.Id, req.Id).Data(update).Update()
		if err != nil {
			glog.Error("ReportRule Update Devices err: ", err)
			return gerror.New("数据库错误")
		}
		return err
	})
	if err != nil {
		return
	}

	if record.Status != 1 {
		return
	}
	if record.Status == 1 && len(devices) == 0 {
		node.ConditionDevices.Removes(devices)
		gcron.Remove(record.Name)
		return
	}

	// 更新上报任务
	condition := g.Map{}
	if len(record.Variation) != 0 {
		condition["changeFields"] = gstr.Split(record.Variation, ",")
	}

	if len(record.Threshold) != 0 {
		condition["threshold"] = record.Threshold
	}

	node.CronReport(record.Internal, devices, record.Name)
	if len(condition) != 0 {
		deleteKeys := gstr.Split(record.Devices, ",")
		node.ConditionDevices.Removes(deleteKeys)
		node.UpdateCondition(condition, devices)
	}

	return
}

func GetDeviceList(req *model.RuleIdReq) (res *model.DeviceList, err error) {
	res = &model.DeviceList{
		Associated:   make([]*model.Device, 0),
		Unassociated: make([]*model.Device, 0),
	}
	allNode := make([]*model.GuardCollectionNode, 0)
	err = dao.GuardCollectionNode.Ctx(context.TODO()).Scan(&allNode)
	if err != nil {
		glog.Error("ReportRule Get allNode err: ", err)
		return res, gerror.New("数据库错误")
	}

	data, err := dao.ReportRule.Get(g.Map{
		fmt.Sprintf("%s != ?", dao.ReportRule.Columns.Devices): "",
	})
	if err != nil {
		glog.Error("ReportRule Get Devices err: ", err)
		return res, gerror.New("数据库错误")
	}
	// device结构 [CollId:Name,CollId:Name,CollId:Name]
	devices := make([]string, 0)
	associated := make([]string, 0)
	for _, value := range data {
		deviceArr := gstr.Split(value.Devices, ",")
		if value.Id == req.Id {
			associated = append(associated, deviceArr...)
			continue
		}
		devices = append(devices, deviceArr...)
	}

	for _, v := range allNode {
		if gstr.InArray(devices, fmt.Sprintf("%v:%s", v.CollId, v.Name)) {
			continue
		}
		if gstr.InArray(associated, fmt.Sprintf("%v:%s", v.CollId, v.Name)) {
			res.Associated = append(res.Associated, &model.Device{
				Id:     v.Id,
				CollId: v.CollId,
				Name:   v.Name,
			})
			continue
		}
		res.Unassociated = append(res.Unassociated, &model.Device{
			Id:     v.Id,
			CollId: v.CollId,
			Name:   v.Name,
		})
	}

	return
}

func RuleStatus(req *model.RuleStatusReq) (err error) {
	var record *model.ReportRule
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 1 校验存在
		record, err = dao.ReportRule.GetById(req.Id)
		if err != nil {
			return err
		}
		if record == nil {
			return gerror.New("上报规则不存在")
		}
		if len(record.Devices) == 0 && req.Status == 1 {
			return gerror.New("没有关联设备，请先关联设备再开启")
		}

		// 2 更新
		_, err = dao.ReportRule.Ctx(context.TODO()).Where(dao.ReportRule.Columns.Id, req.Id).Data(dao.ReportRule.Columns.Status, req.Status).Update()
		if err != nil {
			glog.Error("ReportRule Update Status err: ", err)
			return gerror.New("数据库错误")
		}
		return nil
	})
	if err != nil {
		return
	}
	devices := gstr.Split(record.Devices, ",")
	// 根据状态变化修改上报任务
	if req.Status == 0 {
		node.ConditionDevices.Removes(devices)
		gcron.Remove(record.Name)
	} else {
		// 更新上报任务
		condition := g.Map{}
		if len(record.Variation) != 0 {
			condition["changeFields"] = gstr.Split(record.Variation, ",")
		}
		if len(record.Threshold) != 0 {
			condition["threshold"] = record.Threshold
		}

		node.CronReport(record.Internal, devices, record.Name)
		if len(condition) != 0 {
			deleteKeys := gstr.Split(record.Devices, ",")
			node.ConditionDevices.Removes(deleteKeys)
			node.UpdateCondition(condition, devices)
		}
	}

	return
}
