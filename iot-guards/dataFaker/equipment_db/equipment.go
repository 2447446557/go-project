package equipment_db

import (
	"context"
	"dataFaker/dao"
	"dataFaker/equipment/define"
	"dataFaker/model"
	"dataFaker/model/do"
	"dataFaker/model/entity"
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"sort"
)

var ctx = context.Background()

func GetLabel() ([]define.Label, error) {
	eq, _ := GetEquipment()
	var ret define.Labels
	for _, equipment := range eq.Equipment {
		ret = append(ret, define.Label{
			ID:              equipment.ID,
			Code:            equipment.Code,
			Name:            equipment.Name,
			Description:     equipment.Description,
			FieldNumber:     equipment.SttFieldNumber,
			Detail:          equipment.SttDetail,
			CtrlFieldNumber: equipment.CtrlFieldNumber,
			CtrlDetail:      equipment.CtrlDetail,
		})
	}

	sort.Sort(ret)
	return ret, nil
}

func GetEquipment() (res *model.GetEquipmentRes, err error) {
	res = &model.GetEquipmentRes{}
	var (
		equipments []*entity.Equipment
		sttCtrl    []*entity.SttCtrl
		enum       []*entity.EnumType
		sttCtrlMap = make(map[string]map[string]interface{})
		enumMap    = make(map[string]map[int]string)
	)

	// 查询数据库
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		err := dao.Equipment.Ctx(ctx).Scan(&equipments)
		if err != nil {
			glog.Error(ctx, "query equipment failed,err:", err)
			return gerror.New("mysql数据库查询出错")
		}

		err = dao.SttCtrl.Ctx(ctx).Scan(&sttCtrl)
		if err != nil {
			glog.Error(ctx, "query stt_ctrl failed,err:", err)
			return gerror.New("mysql数据库查询出错")
		}

		err = dao.EnumType.Ctx(ctx).Scan(&enum)
		if err != nil {
			glog.Error(ctx, "query enum_type failed,err:", err)
			return gerror.New("mysql数据库查询出错")
		}

		return nil
	})
	if err != nil {
		return
	}

	// 数据整理
	for _, v := range enum {
		key := fmt.Sprintf("%v-%v-%v", v.EquipmentId, v.FieldType, v.FieldName)
		if _, ok := enumMap[key]; !ok {
			enumMap[key] = make(map[int]string)
		}
		enumMap[key][v.EnumId] = v.EnumValue
	}

	for _, v := range sttCtrl {
		key := fmt.Sprintf("%v-%v", v.EquipmentId, v.Type)
		if _, ok := sttCtrlMap[key]; !ok {
			sttCtrlMap[key] = make(map[string]interface{})
		}
		if _, ok := enumMap[key]; !ok {
			if v.FieldType == 0 {
				sttCtrlMap[key][v.FieldName] = v.FieldDescribe
			} else {
				enumMapKey := fmt.Sprintf("%v-%v-%v", v.EquipmentId, v.Type, v.FieldName)
				value := ""
				keys := make([]int, 0, len(enumMap[enumMapKey]))
				for enumKey := range enumMap[enumMapKey] {
					keys = append(keys, enumKey)
				}
				// 对键切片进行排序
				sort.Ints(keys)
				for _, k := range keys {
					value = fmt.Sprintf("%v%v:%v, ", value, k, enumMap[enumMapKey][k])
				}
				sttCtrlMap[key][v.FieldName] = fmt.Sprintf("%v; %v", v.FieldDescribe, gstr.TrimRight(value, ","))
			}
		}
	}

	for _, equipment := range equipments {
		data := &model.EquipmentInfo{
			ID:              equipment.Id,
			Code:            equipment.Code,
			Name:            equipment.Name,
			Description:     equipment.Description,
			SttFieldNumber:  len(sttCtrlMap[fmt.Sprintf("%v-0", equipment.Id)]),
			SttDetail:       sttCtrlMap[fmt.Sprintf("%v-0", equipment.Id)],
			CtrlFieldNumber: len(sttCtrlMap[fmt.Sprintf("%v-1", equipment.Id)]),
			CtrlDetail:      sttCtrlMap[fmt.Sprintf("%v-1", equipment.Id)],
		}
		if data.CtrlFieldNumber == 0 {
			data.CtrlDetail = map[string]interface{}{}
		}
		res.Equipment = append(res.Equipment, data)
	}

	//glog.Info(ctx, res.Equipment)

	return
}

func InsertEquipment(req *model.EquipmentInsertReq) (err error) {
	var (
		equipment *do.Equipment
		sttCtrl   []*do.SttCtrl
		enum      []*do.EnumType
	)

	// 数据整理
	equipment = &do.Equipment{
		Id:          req.ID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	}

	if len(req.SttDetail) != 0 {
		sttCtrl, enum = detail(req.SttDetail, req.ID, 0)
	}

	if len(req.SttDetail) != 0 {
		ctrl, ctrlEnum := detail(req.CtrlDetail, req.ID, 1)
		sttCtrl = append(sttCtrl, ctrl...)
		enum = append(enum, ctrlEnum...)
	}

	// 设备数据写入数据库
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		isExit, err := dao.Equipment.Ctx(ctx).Where(dao.Equipment.Columns().Id, req.ID).One()
		if !isExit.IsEmpty() {
			return gerror.New("序号已存在")
		}
		_, err = dao.Equipment.Ctx(ctx).Data(equipment).Insert()
		if err != nil {
			glog.Error(ctx, "insert equipment failed,err:", err)
			return gerror.New("新增数据失败")
		}

		if len(sttCtrl) > 0 {
			_, err = dao.SttCtrl.Ctx(ctx).Data(sttCtrl).Insert()
			if err != nil {
				glog.Error(ctx, "insert stt_ctrl failed,err:", err)
				return gerror.New("新增数据失败")
			}
		}

		if len(enum) > 0 {
			_, err = dao.EnumType.Ctx(ctx).Data(enum).Insert()
			if err != nil {
				glog.Error(ctx, "insert enum failed,err:", err)
				return gerror.New("新增数据失败")
			}
		}
		return nil
	})

	return
}

// detailType 0:stt(采集字段), 1:ctrl(控制字段)
func detail(detail g.Map, equipmentId int, detailType int) (sttCtrl []*do.SttCtrl, enum []*do.EnumType) {
	sttCtrl = []*do.SttCtrl{}
	enum = []*do.EnumType{}

	for k, v := range detail {
		data := &do.SttCtrl{
			EquipmentId:   equipmentId,
			FieldName:     k,
			FieldDescribe: v,
			Type:          detailType,
		}
		if enumDetail := gstr.Split(gconv.String(v), ";"); len(enumDetail) > 1 {
			data.FieldType = 1
			data.FieldDescribe = enumDetail[0]
			value := getEnum(enumDetail[1])
			for enumId, enumValue := range value {
				enum = append(enum, &do.EnumType{
					EquipmentId: equipmentId,
					FieldName:   k,
					EnumId:      enumId,
					EnumValue:   enumValue,
				})
			}
		}

		sttCtrl = append(sttCtrl, data)
	}
	return
}

func UpdateEquipment(req *model.EquipmentInsertReq) (err error) {
	var (
		equipment *do.Equipment
		sttCtrl   []*do.SttCtrl
		enum      []*do.EnumType
	)

	// 数据整理
	equipment = &do.Equipment{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	}

	sttCtrl, enum = detail(req.SttDetail, req.ID, 0)

	if len(req.SttDetail) != 0 {
		ctrl, ctrlEnum := detail(req.CtrlDetail, req.ID, 1)
		sttCtrl = append(sttCtrl, ctrl...)
		enum = append(enum, ctrlEnum...)
	}

	// 设备数据写入数据库
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {

		_, err = dao.Equipment.Ctx(ctx).Where(dao.Equipment.Columns().Id, req.ID).Data(equipment).Update()
		if err != nil {
			glog.Error(ctx, "update equipment failed,err:", err)
			return gerror.New("更新数据失败")
		}

		_, err = dao.SttCtrl.Ctx(ctx).Where(dao.SttCtrl.Columns().EquipmentId, req.ID).Delete()
		if err != nil {
			glog.Error(ctx, "delete stt_ctrl failed,err:", err)
			return gerror.New("更新数据失败")
		}
		_, err = dao.SttCtrl.Ctx(ctx).Data(sttCtrl).Insert()
		if err != nil {
			glog.Error(ctx, "insert stt_ctrl failed,err:", err)
			return gerror.New("更新数据失败")
		}

		_, err = dao.EnumType.Ctx(ctx).Where(dao.EnumType.Columns().EquipmentId, req.ID).Delete()
		if err != nil {
			glog.Error(ctx, "delete enum failed,err:", err)
			return gerror.New("更新数据失败")
		}
		_, err = dao.EnumType.Ctx(ctx).Data(enum).Insert()
		if err != nil {
			glog.Error(ctx, "insert enum failed,err:", err)
			return gerror.New("更新数据失败")
		}
		return nil
	})

	return
}

func DeleteEquipment(req *model.DeleteEquipmentReq) (err error) {
	// 设备数据删除
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = dao.Equipment.Ctx(ctx).Where(dao.Equipment.Columns().Id, req.ID).Delete()
		if err != nil {
			glog.Error(ctx, "delete equipment failed,err:", err)
			return gerror.New("删除数据失败")
		}

		_, err = dao.SttCtrl.Ctx(ctx).Where(dao.SttCtrl.Columns().EquipmentId, req.ID).Delete()
		if err != nil {
			glog.Error(ctx, "delete stt_ctrl failed,err:", err)
			return gerror.New("删除数据失败")
		}

		_, err = dao.EnumType.Ctx(ctx).Where(dao.EnumType.Columns().EquipmentId, req.ID).Delete()
		if err != nil {
			glog.Error(ctx, "delete enum failed,err:", err)
			return gerror.New("删除数据失败")
		}
		return nil
	})

	return
}

func getEnum(data string) (res map[string]string) {
	res = make(map[string]string)
	enum := gstr.Split(data, ",")
	for _, v := range enum {
		value := gstr.Split(v, ":")
		res[value[0]] = value[1]
	}
	return
}
