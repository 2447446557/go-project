package device

import (
	"fmt"
	"github.com/gogf/gf/container/gmap"
	"github.com/gogf/gf/encoding/gjson"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gcron"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"messier/app/dao"
	"messier/app/model"
	"time"
)

const DefaultInterval = "@every 1h"

var ConditionCheckChan = make(chan CollectInterfaceEventTemplate, 0)
var ConditionDevices = gmap.NewStrAnyMap(true)

type Condition struct {
	ChangeFields []string
	Threshold    []string
}

// InitReport 上报任务初始化
func InitReport() {
	data, err := dao.ReportRule.Get(g.Map{})
	if err != nil {
		glog.Error("ReportRule Get err: ", err)
	}
	for _, v := range data {
		if v.Status == 0 || len(v.Devices) == 0 {
			continue
		}
		devices := gstr.Split(v.Devices, ",")

		CronReport(v.Internal, devices, v.Name)

		condition := g.Map{}
		if len(v.Variation) != 0 {
			condition["changeFields"] = gstr.Split(v.Variation, ",")
		}

		if len(v.Threshold) != 0 {
			condition["threshold"] = v.Threshold
		}

		if len(condition) != 0 {
			UpdateCondition(condition, devices)
		}
	}
	go ConditionReport()
}

func CronReport(interval int, devices []string, name string) {
	exit := gcron.Search(name)
	if exit != nil {
		gcron.Remove(name)
	}

	if interval == 0 {
		_, err := gcron.AddSingleton(DefaultInterval, func() {
			CronTask(devices)
		}, name)
		if err != nil {
			glog.Error("CronTask Create err: ", err)
		}
	} else {
		_, err := gcron.AddSingleton(fmt.Sprintf("@every %vs", interval), func() {
			CronTask(devices)
		}, name)
		if err != nil {
			glog.Error("CronTask Create err: ", err)
		}
	}
	CronTask(devices)
}

// CronTask 定时上报任务
func CronTask(devices []string) {
	reportTime := gtime.Now()
	for _, v := range devices {
		device := gstr.Split(v, ":")
		if len(device) != 2 {
			continue
		}
		coll := CollectInterfaceMap.Coll[gconv.Uint(device[0])]
		deviceNode := coll.DeviceNodeMap[device[1]]
		if deviceNode.Status != 1 {
			// 采集是关闭状态的不上报
			glog.Debugf("report CronTask %s 采集关闭", deviceNode.Name)
			continue
		}
		var dataStrArrangement []string
		for _, vv := range deviceNode.Properties {
			if !vv.IsCollection {
				continue
			}
			if len(vv.Value) > 0 {
				value := vv.Value[len(vv.Value)-1]
				dataStrArrangement = append(dataStrArrangement, fmt.Sprintf("%v,%v", vv.Name, value.Value))
			} else {
				glog.Warningf("report CronTask %s 的 %s 参数暂无采集值 ", deviceNode.Name, vv.Name)
				continue
			}
		}

		if len(dataStrArrangement) == 0 {
			continue
		}
		content := CollectInterfaceEventTemplate{
			Topic:    "updateVariables",
			CollName: coll.CollInterfaceName,
			Channel:  deviceNode.ChannelId,
			NodeName: deviceNode.Name,
			Content:  dataStrArrangement,
			Time:     reportTime,
		}
		bus := &coll.CollEventBus
		_ = bus.Publish("updateVariables", content)
	}

}

// ConditionTask 满足条件上报（变化，在阈值范围内）
func conditionTask(msg CollectInterfaceEventTemplate) {
	coll := CollectInterfaceMap.Coll[msg.CollId]
	deviceNode := coll.DeviceNodeMap[msg.NodeName]
	bus := &coll.CollEventBus
	condition := ConditionDevices.GetVar(fmt.Sprintf("%v:%v", msg.CollId, msg.NodeName)).MapStrVar()

	change, changeOk := condition["changeFields"]
	thresholdData, thresholdOk := condition["threshold"]
	var threshold map[string][]*model.Threshold
	thresholdData.Scan(&threshold)
	for _, vv := range deviceNode.Properties {
		if !vv.IsCollection || len(vv.Value) < 1 {
			continue
		}
		lastValue := gconv.Float64(vv.Value[len(vv.Value)-1].Value)
		if changeOk && gstr.InArray(change.Strings(), vv.Name) {
			if !vv.IsCollection || !gstr.InArray(change.Strings(), vv.Name) || len(vv.Value) == 0 {
				continue
			}
			if len(vv.Value) == 1 {
				_ = bus.Publish("updateVariables", msg)
				return
			} else if lastValue != gconv.Float64(vv.Value[len(vv.Value)-2].Value) {
				_ = bus.Publish("updateVariables", msg)
				return
			}
		}

		if value, ok := threshold[vv.Name]; thresholdOk && ok {
			// type 1大于、2小于 、3等于、4不等、5大于等于、6小于等于、7全闭区间、8左闭右开区间、9左开右闭区间、10全开区间
			for _, v := range value {
				switch v.Type {
				case 1:
					if lastValue > gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 2:
					if lastValue < gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 3:
					if lastValue == gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 4:
					if lastValue != gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 5:
					if lastValue >= gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 6:
					if lastValue <= gconv.Float64(v.MinValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 7:
					if lastValue >= gconv.Float64(v.MinValue) && lastValue <= gconv.Float64(v.MaxValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 8:
					if lastValue >= gconv.Float64(v.MinValue) && lastValue < gconv.Float64(v.MaxValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 9:
					if lastValue > gconv.Float64(v.MinValue) && lastValue <= gconv.Float64(v.MaxValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				case 10:
					if lastValue > gconv.Float64(v.MinValue) && lastValue < gconv.Float64(v.MaxValue) {
						_ = bus.Publish("updateVariables", msg)
						return
					}
				default:
					glog.Error("阈值范围类型错误, 类型范围1-10, Type: ", v.Type)
				}
			}
		}
	}
}

func ConditionReport() {
	for {
		select {
		case msg := <-ConditionCheckChan:
			{
				go conditionTask(msg)
			}
		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func UpdateCondition(condition g.Map, devices []string) {
	add := make(map[string]interface{}, 0)
	if value, ok := condition["threshold"]; ok {
		var threshold []*model.Threshold
		err := gjson.DecodeTo(value, &threshold)
		if err != nil {
			glog.Error("UpdateCondition threshold json decode err: ", err)
		}
		thresholdNew := make(map[string][]*model.Threshold, 0)
		for _, v := range threshold {
			thresholdNew[v.Field] = append(thresholdNew[v.Field], v)
		}
		if len(thresholdNew) != 0 {
			condition["threshold"] = thresholdNew
		}
	}
	for _, device := range devices {
		add[device] = condition
	}
	ConditionDevices.Sets(add)
}
