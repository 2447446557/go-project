package device

import (
	"context"
	"errors"
	"fmt"
	"github.com/gogf/gf/os/gcron"
	"messier/app/dao"
	"messier/app/iot/guard/device/commInterface"
	"messier/app/iot/guard/eventBus"
	"messier/app/model"
	"messier/app/util/common"
	"messier/app/util/tools"
	"sort"
	"sync"
	"time"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"

	lua "github.com/yuin/gopher-lua"
)

type CollectInterfaceEventTemplate struct {
	Topic    string      `json:"topic"` //事件主题，online，offline，update updateVariables
	CollId   uint        `json:"id"`
	CollName string      `json:"collName"` //采集接口名称
	NodeName string      `json:"nodeName"` //设备节点名称
	NodeId   uint        `json:"-"`
	Channel  string      `json:"channel"` // ChannelId
	Time     *gtime.Time `json:"time"`
	Content  interface{} `json:"content"` //事件内容
}

// 采集接口模板
type CollectInterfaceTemplate struct {
	Id                  uint                                 `json:"id"`
	CollInterfaceName   string                               `json:"collInterfaceName"` //采集接口
	CommInterfaceName   string                               `json:"commInterfaceName"` //通信接口
	CommInterface       commInterface.CommunicationInterface `json:"-"`
	CommInterfaceUpdate chan bool                            `json:"-"`             //通信接口更新
	CommQueueManage     *CommunicationManageTemplate         `json:"-"`             //通信队列
	PollPeriod          int                                  `json:"pollPeriod"`    //采集周期
	OfflinePeriod       int                                  `json:"offlinePeriod"` //离线超时周期
	DeviceNodeMap       map[string]*NodeTemplate             `json:"deviceNodeMap"` //节点表
	CollEventBus        eventBus.Bus                         `json:"-"`             //事件总线
	Cron                *gcron.Cron                          `json:"-"`             //定时管理
	ContextCancelFun    context.CancelFunc                   `json:"-"`
	WG                  sync.WaitGroup                       `json:"-"`
	TSLLuaStateMap      map[string]*lua.LState               `json:"-"`
	TSLEventSub         eventBus.Sub                         `json:"-"`
	Status              int                                  `json:"status"`
}

type CollectInterfaceMapTemplate struct {
	Lock sync.RWMutex
	Coll map[uint]*CollectInterfaceTemplate
}

var CollectInterfaceMap = CollectInterfaceMapTemplate{
	Lock: sync.RWMutex{},
	Coll: make(map[uint]*CollectInterfaceTemplate),
}

type ConfigParamTemplate struct {
	Id                uint               `json:"id"`
	CollName          string             `json:"collName"`          //采集接口
	CommName          string             `json:"commName"`          //通信接口
	PollPeriod        int                `json:"pollPeriod"`        //采集周期
	OfflinePeriod     int                `json:"offlinePeriod"`     //离线超时周期
	DeviceNodeCnt     int                `json:"deviceNodeCnt"`     //设备数量
	DeviceNodeNameMap []string           `json:"deviceNodeNameMap"` //节点名称
	DeviceNodeAddrMap []string           `json:"deviceNodeAddrMap"` //节点地址
	DeviceNodeTypeMap []string           `json:"deviceNodeTypeMap"` //节点类型
	Status            int                `json:"status"`            // 状态 1 启用 2 禁用
	ContextFunc       context.CancelFunc `json:"-"`
}

type GuardBaseDevice struct {
	Online  int     `json:"online"`
	Offline int     `json:"offline"`
	Percent float64 `json:"percent"`
}

func CollectInterfaceInit() {
	//通信接口
	commInterface.Init()
	//采集接口
	b := ReadCollectInterfaceManageFromDB()
	if b {
		glog.Debugf("init collection success")
	} else {
		glog.Warning("init collection failed")
	}
}

func ReadCollectInterfaceManageFromDB() bool {
	collPorts, err := dao.GuardCollection.GetAll()
	if err != nil {
		return false
	}

	var configParamMap = make([]ConfigParamTemplate, 0)

	err = gconv.Scan(collPorts, &configParamMap)
	if err != nil {
		glog.Errorf("采集接口格式化失败 %v", err)
		return false
	}
	glog.Debugf("采集接口格式化成功")

	for _, v := range configParamMap {
		//创建接口实例
		coll := NewCollectInterface(
			v.Id,
			v.CollName,
			v.CommName,
			v.PollPeriod,
			v.OfflinePeriod,
			v.DeviceNodeCnt,
			v.Status,
		)
		if coll == nil {
			continue
		}
		CollectInterfaceMap.Coll[v.Id] = coll
		nodes, e := dao.GuardCollectionNode.GetCollectionByCollId(v.Id)
		if e != nil {
			return false
		}

		//创建设备实例
		for _, node := range nodes {
			v.DeviceNodeNameMap = append(v.DeviceNodeNameMap, node.Name)
			v.DeviceNodeTypeMap = append(v.DeviceNodeTypeMap, node.Type)
			v.DeviceNodeAddrMap = append(v.DeviceNodeAddrMap, node.Addr)
			CollectInterfaceMap.Coll[v.Id].NewDeviceNode(
				uint(node.Id),
				node.Name,
				node.Type,
				node.Addr,
				node.Channel,
				node.PluginType,
				node.Offset,
				node.Status,
			)
		}

		// 将采集迁移到这里
		ctx, cancel := context.WithCancel(context.Background())
		coll.ContextCancelFun = cancel

		str := fmt.Sprintf("@every %ds", coll.PollPeriod)
		//创建通信队列处理协程
		go coll.CommunicationManageDel(ctx)
		//创建通信接口更新协程
		go coll.CommInterfaceProcessUpdate(ctx)
		//创建物模型更新协程
		go coll.TSLProcessUpdate(ctx)
		// 先立马采集一次
		go coll.CommunicationManagePoll()
		//添加定时任务
		_, _ = coll.Cron.AddSingleton(str, coll.CommunicationManagePoll)
		coll.Cron.Start()
	}

	return true
}

func NewCollectInterface(id uint, collInterfaceName, commInterfaceName string,
	pollPeriod, offlinePeriod int, deviceNodeCnt int, status int) *CollectInterfaceTemplate {

	index := -1
	for k, v := range commInterface.CommunicationInterfaceMap {
		if v.GetName() == commInterfaceName {
			index = k
			break
		}
	}
	if index == -1 {
		glog.Warning("没有找到对应的通讯接口,采集接口:%v,通讯接口:%v", collInterfaceName, commInterfaceName)
		return nil
	}

	coll := &CollectInterfaceTemplate{
		Id:                  id,
		CollInterfaceName:   collInterfaceName,
		CommInterfaceName:   commInterfaceName,
		CommInterface:       commInterface.CommunicationInterfaceMap[index],
		CommInterfaceUpdate: make(chan bool),
		CommQueueManage:     NewCommunicationManageTemplate(),
		PollPeriod:          pollPeriod,
		OfflinePeriod:       offlinePeriod,
		DeviceNodeMap:       make(map[string]*NodeTemplate),
		CollEventBus:        eventBus.NewBus(),
		Cron:                gcron.New(),
		TSLLuaStateMap:      make(map[string]*lua.LState),
		TSLEventSub:         eventBus.NewSub(),
		Status:              status,
	}
	//将lua文件加载到虚拟机中,每个采集接口单独一组，多个采集接口就不会冲突
	for _, v := range DeviceTSLMap {
		v.Event.Subscribe("modify", coll.TSLEventSub)
		v.Event.Subscribe("delete", coll.TSLEventSub)
		err, lState := v.DeviceTSLOpenPlugin()
		if err != nil {
			glog.Errorf("open device tsl plugin failed,err:%v", err)
			continue
		}
		if lState == nil {
			glog.Error("init l state failed ", v.Name)
			continue
		}
		coll.TSLLuaStateMap[v.Plugin] = lState
	}
	coll.CollEventBus.Subscribe("control", coll.TSLEventSub)
	return coll
}

func AddCollectInterface(colId uint, coll *model.GuardCollection) error {
	CollectInterfaceMap.Lock.Lock()
	_, ok := CollectInterfaceMap.Coll[colId]
	CollectInterfaceMap.Lock.Unlock()
	if ok {
		return fmt.Errorf("采集接口已存在")
	}
	CollectInterfaceMap.Coll[colId] = NewCollectInterface(colId, coll.CollName, coll.CommName, coll.PollPeriod, coll.OfflinePeriod, 0, coll.Status)
	return nil
}

func ModifyCollectInterface(data *model.GuardCollection) error {

	coll, ok := CollectInterfaceMap.Coll[uint(data.Id)]
	if !ok {
		return errors.New("采集接口不存在")
	}

	err := dao.GuardCollection.Modify(data)
	if err != nil {
		return err
	}

	//轮询周期发生了变化
	if coll.PollPeriod != data.PollPeriod {
		//停止
		coll.Cron.Stop()
		//重启
		coll.Cron = gcron.New()
		str := fmt.Sprintf("@every %ds", data.PollPeriod)
		//添加定时任务
		_, _ = coll.Cron.AddSingleton(str, coll.CommunicationManagePoll)
		coll.Cron.Start()
	}

	//通信接口发生了变化
	if coll.CommInterfaceName != data.CommName {
		//关闭旧的通信接口
		coll.CommInterface.Close()

		//相关协程退出
		coll.ContextCancelFun()

		index := -1
		for k, v := range commInterface.CommunicationInterfaceMap {
			if v.GetName() == data.CommName {
				index = k
				break
			}
		}
		if index == -1 {
			return nil
		}
		coll.CommInterface = commInterface.CommunicationInterfaceMap[index]
		ctx, cancel := context.WithCancel(context.Background())
		coll.ContextCancelFun = cancel

		//打开通信接口
		coll.CommInterface.Open()

		//创建通信队列处理协程
		go coll.CommunicationManageDel(ctx)
		//创建通信接口更新协程
		go coll.CommInterfaceProcessUpdate(ctx)
		//创建物模型更新协程
		go coll.TSLProcessUpdate(ctx)
	}
	coll.CollInterfaceName = data.CollName
	coll.CommInterfaceName = data.CommName
	coll.PollPeriod = data.PollPeriod
	coll.OfflinePeriod = data.OfflinePeriod

	// 启停状态变化
	if coll.Status != data.Status {
		switch data.Status {
		case 1:
			coll.Cron.Stop()
			//相关协程退出
			coll.ContextCancelFun()
			coll.Status = data.Status

			index := -1
			for k, v := range commInterface.CommunicationInterfaceMap {
				if v.GetName() == data.CommName {
					index = k
					break
				}
			}
			if index == -1 {
				return nil
			}
			coll.CommInterface = commInterface.CommunicationInterfaceMap[index]
			ctx, cancel := context.WithCancel(context.Background())
			coll.ContextCancelFun = cancel
			//打开通信接口
			coll.CommInterface.Open()

			//创建通信队列处理协程
			go coll.CommunicationManageDel(ctx)
			//创建通信接口更新协程
			go coll.CommInterfaceProcessUpdate(ctx)
			//创建物模型更新协程
			go coll.TSLProcessUpdate(ctx)

			coll.Cron.Start()
			break
		case 2:
			coll.Cron.Stop()
			//相关协程退出
			coll.ContextCancelFun()
			coll.Status = data.Status
			break
		default:
		}
	}

	return nil
}

func DeleteCollectInterface(collId uint) error {

	CollectInterfaceMap.Lock.Lock()
	coll, ok := CollectInterfaceMap.Coll[collId]
	CollectInterfaceMap.Lock.Unlock()
	if !ok {
		return errors.New("采集接口不存在")
	}

	if len(coll.DeviceNodeMap) > 0 {
		return errors.New("采集接口已添加设备，请先删除设备")
	}
	coll.Cron.Stop()

	//相关协程退出
	coll.ContextCancelFun()

	delete(CollectInterfaceMap.Coll, collId)

	return nil
}

func SetCollectInterfaceStatus(collId uint, status int) error {
	if status == 1 {
		var coll *model.GuardCollection
		dao.GuardCollection.Where("id = ?", collId).Scan(coll)
		AddCollectInterface(collId, coll)
	} else {
		DeleteCollectInterface(collId)
	}
	return nil
}

func (d *CollectInterfaceTemplate) NewDeviceNode(id uint, dName string, dType string, dAddr string, channel string, pluginType string, offset string, status int) {

	node := &NodeTemplate{
		Index:          len(d.DeviceNodeMap),
		Id:             id,
		Name:           dName,
		Addr:           dAddr,
		Type:           dType,
		LastCommRTC:    "1970-01-01 00:00:00",
		CommTotalCnt:   0,
		CommSuccessCnt: 0,
		CurCommFailCnt: 0,
		CommStatus:     "offLine",
		ChannelId:      channel,
		PluginType:     pluginType,
		Offset:         offset,
		NodeSub:        eventBus.NewSub(),
		Status:         status,
	}
	properties := node.NewVariables()

	node.Properties = append(node.Properties, properties...)
	services := node.NewServices()
	node.Services = append(node.Services, services...)
	d.DeviceNodeMap[dName] = node
}

func (d *CollectInterfaceTemplate) AddDeviceNode(id uint, dName string, dType string, dAddr string, dChannel string, pluginType string, offset string) (bool, string) {

	d.NewDeviceNode(id, dName, dType, dAddr, dChannel, pluginType, offset, 1)

	return true, "新增设备节点成功"
}

func (d *CollectInterfaceTemplate) DeleteDeviceNode(dName string) {

	_, ok := d.DeviceNodeMap[dName]
	if ok {
		delete(d.DeviceNodeMap, dName)
	}
}

func (d *CollectInterfaceTemplate) GetDeviceNode(dAddr string) *NodeTemplate {

	for _, v := range d.DeviceNodeMap {
		if v.Addr == dAddr {
			return v
		}
	}

	return nil
}

func (d *CollectInterfaceTemplate) CommInterfaceProcessUpdate(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-d.CommInterfaceUpdate:
			{
				//旧采集队列接收数据协程退出
				d.CommQueueManage.QuitChan <- true
				_ = d.CommInterface.Open()
				time.Sleep(100 * time.Millisecond)
			}
		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func (d *CollectInterfaceTemplate) TSLProcessUpdate(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-d.TSLEventSub.Out():
			{
				eventMsg, ok := msg.(DeviceTSLEventTemplate)
				if !ok {
					continue
				}
				for k, v := range d.DeviceNodeMap {
					if v.Type == eventMsg.Type {
						d.processDeviceNodeModify(k, eventMsg)
					}
				}
			}
		default:
			{
				time.Sleep(100 * time.Millisecond)
			}
		}
	}
}
func (d *CollectInterfaceTemplate) processDeviceNodeModify(key string, eventMsg DeviceTSLEventTemplate) {
	switch eventMsg.Topic {
	case "modify":
		{
			for _, v := range DeviceTSLMap {
				if v.Plugin == eventMsg.Type {
					var err error
					err, d.TSLLuaStateMap[eventMsg.Type] = v.DeviceTSLOpenPlugin()
					if err != nil {
						glog.Errorf("lua init failed,er:%v", err)
					}
				}
			}
			d.DeviceNodeMap[key].Properties = d.DeviceNodeMap[key].Properties[0:0]
			properties := d.DeviceNodeMap[key].NewVariables()
			d.DeviceNodeMap[key].Properties = append(d.DeviceNodeMap[key].Properties, properties...)
			d.DeviceNodeMap[key].Services = d.DeviceNodeMap[key].Services[0:0]
			d.DeviceNodeMap[key].NewServices()
		}
	case "delete":
		{
			d.DeviceNodeMap[key].Properties = d.DeviceNodeMap[key].Properties[0:0]
			d.DeviceNodeMap[key].Services = d.DeviceNodeMap[key].Services[0:0]
		}
	}
}

func (d *CollectInterfaceTemplate) CommunicationManageDel(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case cmd := <-d.CommQueueManage.EmergencyRequestChan:
			{
				node, ok := d.DeviceNodeMap[cmd.DeviceName]
				if !ok {
					continue
				}
				rxResult := CommunicationRxTemplate{}
				if d.CommInterface.GetType() == commInterface.CommTypeIoIn {
					rxResult = d.CommQueueManage.CommunicationStateMachineIoIn(cmd,
						d.CollInterfaceName,
						d.CommInterface,
						node,
						&d.CollEventBus,
						d.TSLLuaStateMap,
						d.PollPeriod)
				} else {
					rxResult = d.CommQueueManage.CommunicationStateMachine(cmd,
						d.Id,
						d.CollInterfaceName,
						d.CommInterface,
						node,
						&d.CollEventBus,
						d.TSLLuaStateMap,
						d.PollPeriod)
				}
				d.CommQueueManage.EmergencyAckChan <- rxResult
			}
		default:
			{
				select {
				case req := <-d.CommQueueManage.DirectDataRequestChan:
					{
						ack := d.CommQueueManage.CommunicationDirectDataStateMachine(req, d.CommInterface)
						d.CommQueueManage.DirectDataAckChan <- ack
					}
				case cmd := <-d.CommQueueManage.CommonRequestChan:
					{
						node, ok := d.DeviceNodeMap[cmd.DeviceName]
						if !ok {
							continue
						}

						if d.CommInterface.GetType() == commInterface.CommTypeIoIn {
							d.CommQueueManage.CommunicationStateMachineIoIn(cmd,
								d.CollInterfaceName,
								d.CommInterface,
								node,
								&d.CollEventBus,
								d.TSLLuaStateMap,
								d.PollPeriod)
						} else {
							d.CommQueueManage.CommunicationStateMachine(cmd,
								d.Id,
								d.CollInterfaceName,
								d.CommInterface,
								node,
								&d.CollEventBus,
								d.TSLLuaStateMap,
								d.PollPeriod)
						}
					}
				default:
					time.Sleep(100 * time.Millisecond)
				}
			}
		}
	}
}

func (d *CollectInterfaceTemplate) CommunicationManagePoll() {
	cmd := CommunicationCmdTemplate{}
	// 这里变成有序的
	if d.Status != 1 {
		return
	}
	list := make([]*NodeTemplate, 0, len(d.DeviceNodeMap))
	for _, t := range d.DeviceNodeMap {
		if t.Status != 1 {
			// 采集是关闭状态的跳过
			continue
		}
		list = append(list, t)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Id < list[j].Id
	})

	for _, k := range list {
		cmd.CollInterfaceName = d.CollInterfaceName
		cmd.DeviceName = k.Name
		cmd.FunName = "GetDeviceRealVariables"
		d.CommQueueManage.CommunicationManageAddCommon(cmd)
	}
}

func (d *CollectInterfaceTemplate) CommunicationManagePollDevice(deviceName string) {
	cmd := CommunicationCmdTemplate{}
	cmd.CollInterfaceName = d.CollInterfaceName
	cmd.DeviceName = deviceName
	cmd.FunName = "GetDeviceRealVariables"
	d.CommQueueManage.CommunicationManageAddEmergency(cmd)
}

func (d *CollectInterfaceTemplate) ControlProcess(data *common.Control) (string, bool) {
	for _, dev := range d.DeviceNodeMap {
		if dev.ChannelId == data.ChannelId {
			for _, param := range data.Param {
				rx := d.SendCommand(dev.Name, param.Command, gconv.String(param.Value), data.Step)
				if !rx.Status {
					glog.Warning("device control failed")
				}
				return rx.Err, rx.Status
			}
		}
	}
	return "", false
}

func (d *CollectInterfaceTemplate) SendCommand(nodeName string, cmdName string, cmdParam string, recordId int) CommunicationRxTemplate {
	cmd := CommunicationCmdTemplate{}
	cmd.RecordId = recordId
	cmd.CollInterfaceName = d.CollInterfaceName
	cmd.DeviceName = nodeName
	cmd.FunName = cmdName
	cmd.FunPara = cmdParam
	rx := d.CommQueueManage.CommunicationManageAddEmergency(cmd)
	return rx
}

func GetDeviceCount() *GuardBaseDevice {
	ret := &GuardBaseDevice{}
	for _, t := range CollectInterfaceMap.Coll {
		if t == nil {
			continue
		}
		for _, template := range t.DeviceNodeMap {
			if template.CommStatus == "onLine" {
				ret.Online++
			} else {
				ret.Offline++
			}
		}
	}
	if ret.Offline+ret.Online == 0 {
		ret.Percent = 0
	} else {
		ret.Percent = tools.SaveTwoDecimal(2, gconv.Float64(ret.Online)/gconv.Float64(ret.Online+ret.Offline)*100)
	}
	return ret
}

func GetDevicePacketLoss() float64 {
	deviceCommTotalCnt := 0
	deviceCommLossCnt := 0
	for _, v := range CollectInterfaceMap.Coll {
		for _, d := range v.DeviceNodeMap {
			deviceCommTotalCnt += d.CommTotalCnt
			deviceCommLossCnt += d.CommTotalCnt - d.CommSuccessCnt
		}
	}
	if deviceCommLossCnt == 0 {
		return 0
	} else {
		return gconv.Float64(fmt.Sprintf("%2.1f", float32(deviceCommLossCnt*100.0/deviceCommTotalCnt)))
	}
}

func UpdateCollectName(oldName, newName string) int64 {
	CollectInterfaceMap.Lock.Lock()
	count := 0
	for _, template := range CollectInterfaceMap.Coll {
		if template.CommInterface.GetName() == oldName {
			template.CommInterfaceName = newName
			template.CommInterface.UpdateName(newName)
			count++
		}
	}
	CollectInterfaceMap.Lock.Unlock()
	return int64(count)
}

func SendCommand(channel string, cmdName string, cmdParam string) bool {
	for _, t := range CollectInterfaceMap.Coll {
		for _, n := range t.DeviceNodeMap {
			if n.ChannelId == channel {
				cmd := CommunicationCmdTemplate{}
				cmd.CollInterfaceName = t.CollInterfaceName
				cmd.DeviceName = n.Name
				cmd.FunName = cmdName
				cmd.FunPara = cmdParam
				t.CommQueueManage.CommunicationManageAddEmergency(cmd)
				return true
			}
		}
	}
	return false
}
