package equipment

import (
	"context"
	"dataFaker/equipment_db"
	"dataFaker/model"
	"github.com/gogf/gf/os/glog"
)

type Equipment struct {
}

func (e *Equipment) InsertEquipment(ctx context.Context, req *model.EquipmentInsertReq) (res *model.EquipmentInsertRes, err error) {
	err = equipment_db.InsertEquipment(req)
	if err != nil {
		glog.Error("insert equipment err: ", err)
	}
	return
}

func (e *Equipment) GetEquipment(ctx context.Context, req *model.GetEquipmentReq) (res *model.GetEquipmentRes, err error) {
	res, err = equipment_db.GetEquipment()
	if err != nil {
		glog.Error("get data err: ", err)
	}
	return
}
