package service

import (
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/util/gconv"
	"messier/app/dao"
	"messier/app/define"
	"messier/app/iot/guard/device"
)

// GetNodeVerify
// 获取节点的验证信息
// @Summary 获取节点的验证信息
// @Description 获取节点的验证信息
// @Tags 验证信息
// @Param id query string true "设备ID"
// @Param name query string true "节点名称"
// @Param type query string true "节点类型"
// @Success 200 {object} model.GuardCollectionNodeVerify "验证信息"
// @Router /api/v1/guard/device/node/verify [get]
func GetNodeVerify(data *define.GetNodeVerify) (*define.GetNodeVerifyRes, error) {
	verify, err := dao.GuardCollectionNodeVerify.Get(data.Id, data.Name, data.Type)
	if err != nil && err.Error() != "验证信息不存在" {
		return nil, err
	}
	if err != nil && err.Error() == "验证信息不存在" {
		return &define.GetNodeVerifyRes{}, nil
	}
	var params map[string]interface{}
	err = json.Unmarshal([]byte(verify.Params), &params)
	if err != nil {
		return nil, err
	}
	res := &define.GetNodeVerifyRes{
		Id:     verify.DeviceId,
		Name:   verify.Name,
		Type:   verify.Type,
		Params: params,
	}
	return res, nil
}

// CreateNodeVerify
// 创建节点的验证信息
// @Summary 创建节点的验证信息
// @Description 创建节点的验证信息
// @Tags 验证信息
// @Param params body define.UpdateNodeVerify true "验证信息"
// @Router /api/v1/guard/device/node/verify [put]
func CreateNodeVerify(data *define.UpdateNodeVerify) error {
	err := checkTypeAndParam(data.Type, data.Params)
	if err != nil {
		return err
	}

	node, err := dao.GuardCollectionNode.GetNodeById(data.Id)
	if err != nil {
		return err
	}
	if node == nil {
		return fmt.Errorf("设备节点不存在")
	}
	ok := checkNodeName(node.CollId, node.Name, data.Name)
	if !ok {
		return fmt.Errorf("节点名称[%s]不存在", data.Name)
	}
	_, err = dao.GuardCollectionNodeVerify.Get(data.Id, data.Name, data.Type)
	if err != nil && err.Error() != "验证信息不存在" {
		return err
	}
	// TODO 可优化
	device.CollectInterfaceMap.Lock.Lock()
	coll, ok := device.CollectInterfaceMap.Coll[uint(node.CollId)]
	device.CollectInterfaceMap.Lock.Unlock()
	d := coll.DeviceNodeMap[node.Name]
	for index, property := range d.Properties {
		if property.Name == data.Name {
			if err != nil && err.Error() == "验证信息不存在" {
				d.Properties[index].VerifyParams = append(d.Properties[index].VerifyParams, &device.VerifyParams{
					Type:   data.Type,
					Params: d.Properties[index].VerifyParams,
				})
				return dao.GuardCollectionNodeVerify.Create(data.Id, data.Name, data.Type, data.Params)
			} else {
				for _, p := range property.VerifyParams {
					if p.Type == data.Type {
						p.Params = gconv.Map(data.Params)
					}
				}
				return dao.GuardCollectionNodeVerify.Modify(data.Id, data.Name, data.Type, data.Params)
			}
		}
	}
	return nil
}

func checkNodeName(collId int, nodeName string, name string) bool {
	collectInterface, ok := device.CollectInterfaceMap.Coll[uint(collId)]
	if !ok {
		return false
	}
	for _, v := range collectInterface.DeviceNodeMap[nodeName].Properties {
		if v.Name == name {
			return true
		}
	}
	return false
}

func checkTypeAndParam(t string, p interface{}) error {
	switch t {
	case "1ht":
		v := gconv.Map(p)
		mi := -1
		ma := -1
		if _, ok := v["min"]; ok {
			mi = gconv.Int(v["min"])
		}
		if _, ok := v["max"]; ok {
			ma = gconv.Int(v["max"])
		}
		if mi == -1 || ma == -1 || mi > ma {
			return gerror.New(fmt.Sprintf("参数[%v]不合法", p))
		}
	default:
		return gerror.New(fmt.Sprintf("验证类型[%s]不存在", t))
	}

	return nil
}
