package equipment_db

import (
	"dataFaker/model"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"testing"
)

func TestDBQueryNew(t *testing.T) {
	res, err := GetEquipment()
	if err != nil {
		t.Error("err:", err)
	}
	t.Log(res.Equipment)
}

func TestDBInsertNew(t *testing.T) {
	req := &model.EquipmentReq{
		ID:          1001,
		Code:        "test",
		Name:        "测试",
		Description: "",
		SttDetail:   map[string]interface{}{"alm_": "报警状态", "st:运行状态": map[int]string{0: "停止", 1: "正常"}},
		CtrlDetail:  map[string]interface{}{"te": "设置温度", "cm:设置模式": map[int]string{1: "制冷", 2: "制热", 3: "送风"}},
	}

	err := InsertEquipment(req)

	if err != nil {
		t.Error("err:", err)
	}
}

func TestDBUpdateNew(t *testing.T) {
	req := &model.EquipmentReq{
		ID:          1001,
		Code:        "test11",
		Name:        "测试11",
		Description: "12345",
		SttDetail:   map[string]interface{}{"st:运行状态": map[int]string{0: "停止", 1: "正常"}},
		CtrlDetail:  map[string]interface{}{"heat": "设置温度", "cm:设置模式": map[int]string{1: "制冷", 2: "制热", 3: "送风"}},
	}

	err := UpdateEquipment(req)

	if err != nil {
		t.Error("err:", err)
	}
}

func TestDBDeleteNew(t *testing.T) {
	req := &model.DeleteEquipmentReq{
		ID: 1001,
	}

	err := DeleteEquipment(req)

	if err != nil {
		t.Error("err:", err)
	}
}
