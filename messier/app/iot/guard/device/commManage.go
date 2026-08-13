package device

import (
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"messier/app/iot/guard/device/commInterface"
	"messier/app/iot/guard/eventBus"
	"messier/app/util/tools"
	"time"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/os/glog"
	lua "github.com/yuin/gopher-lua"
)

type CommunicationCmdTemplate struct {
	CollInterfaceName string //采集接口名称
	DeviceName        string //采集接口下设备名称
	FunName           string
	FunPara           string
	RecordId          int
}

type CommunicationDirectDataReqTemplate struct {
	CollInterfaceName string //采集接口名称
	Data              []byte
}

type CommunicationDirectDataAckTemplate struct {
	CollInterfaceName string //采集接口名称
	Status            bool
	Data              []byte
}

type CommunicationMessageTemplate struct {
	CollName  string `json:"CollInterfaceName"` //接口名称
	TimeStamp string `json:"TimeStamp"`         //时间戳
	Direction string `json:"DataDirection"`     //数据方向
	Content   string `json:"DataContent"`       //数据内容
}

type CommunicationRxTemplate struct {
	Status  bool
	Err     string
	Send    [][]byte
	Receive [][]byte
	RxBuf   []byte
}

type CommunicationManageTemplate struct {
	EmergencyRequestChan  chan CommunicationCmdTemplate
	EmergencyAckChan      chan CommunicationRxTemplate
	CommonRequestChan     chan CommunicationCmdTemplate
	DirectDataRequestChan chan CommunicationDirectDataReqTemplate
	DirectDataAckChan     chan CommunicationDirectDataAckTemplate
	PacketChan            chan []byte
	TestDataChan          chan []byte
	CommMessage           []CommunicationMessageTemplate
	QuitChan              chan bool
}

const (
	CommunicationManageMessageMaxCnt = 300
)

const (
	CommunicationState_Start int = iota
	CommunicationState_Generate
	CommunicationState_Send       //命令发送
	CommunicationState_Wait       //命令等待接收
	CommunicationState_WaitSucess //命令接收成功
	CommunicationState_WaitFail   //命令接收失败
	CommunicationState_Stop
	CommunicationState_DirectDataSend //透传数据发送
	CommunicationState_DirectDataWait //透传数据等待接收
	CommunicationState_DirectDataStop //透传数据任务停止
)

func NewCommunicationManageTemplate() *CommunicationManageTemplate {

	template := &CommunicationManageTemplate{
		EmergencyRequestChan:  make(chan CommunicationCmdTemplate, 50),
		CommonRequestChan:     make(chan CommunicationCmdTemplate, 100),
		EmergencyAckChan:      make(chan CommunicationRxTemplate, 1),
		DirectDataRequestChan: make(chan CommunicationDirectDataReqTemplate, 1),
		DirectDataAckChan:     make(chan CommunicationDirectDataAckTemplate, 1),
		PacketChan:            make(chan []byte, 512), //最多连续接收512 字节数据
		TestDataChan:          make(chan []byte, 512), //最多连续接收512 字节数据
		CommMessage:           make([]CommunicationMessageTemplate, 0),
		QuitChan:              make(chan bool, 2),
	}

	return template
}

func (c *CommunicationManageTemplate) CommunicationManageMessageAdd(coll string, dir string, buf []byte) {
	CommunicationMessage := CommunicationMessageTemplate{
		CollName:  coll,
		TimeStamp: time.Now().Format("2006-01-02 15:04:05"),
		Direction: dir,
		Content:   fmt.Sprintf("%X", buf),
	}
	if len(c.CommMessage) < CommunicationManageMessageMaxCnt {
		c.CommMessage = append(c.CommMessage, CommunicationMessage)
	} else {
		c.CommMessage = c.CommMessage[1:]
		c.CommMessage = append(c.CommMessage, CommunicationMessage)
	}
}

func (c *CommunicationManageTemplate) CommunicationManageAddCommon(cmd CommunicationCmdTemplate) {
	c.CommonRequestChan <- cmd
}

func (c *CommunicationManageTemplate) CommunicationManageAddEmergency(cmd CommunicationCmdTemplate) CommunicationRxTemplate {
	c.EmergencyRequestChan <- cmd
	return <-c.EmergencyAckChan
}

func (c *CommunicationManageTemplate) CommunicationManageAddDirectData(req CommunicationDirectDataReqTemplate) CommunicationDirectDataAckTemplate {

	c.DirectDataRequestChan <- req

	return <-c.DirectDataAckChan
}

func (c *CommunicationManageTemplate) CommunicationStateMachine(cmd CommunicationCmdTemplate,
	collId uint,
	collName string,
	commInterface commInterface.CommunicationInterface,
	node *NodeTemplate,
	eventBus *eventBus.Bus,
	lStateMap map[string]*lua.LState,
	pollPeriod int) CommunicationRxTemplate {

	start := gtime.Now()
	rxResult := CommunicationRxTemplate{
		Status: false,
	}
	commState := CommunicationState_Start
	commStep := 0
	txBuf := make([]byte, 0)
	continues := false
	node.LuaAnalysisTime = 0
	node.LuaSendTime = 0
	node.DeviceSendTime = 0
	node.DeviceResponseTime = 0
	func() {
		for {
			switch commState {
			case CommunicationState_Start:
				{
					commState = CommunicationState_Generate
				}
			case CommunicationState_Generate:
				{
					//--------------组包---------------------------
					startGen := gtime.Now()
					var result error
					if cmd.FunName == "GetDeviceRealVariables" {
						switch node.PluginType {
						case "plc":
							txBuf, result, continues = node.GenerateGetPLCRealVariables(lStateMap[node.Type], node.Addr, node.Offset, commStep)
						case "device", "electric":
							txBuf, result, continues = node.GenerateGetDeviceRealVariables(lStateMap[node.Type], node.Addr, commStep)
						case "1-n":
							txBuf, result, continues = node.GenerateGetOneToMoreRealVariables(lStateMap[node.Type], node.Addr, node.Offset, commStep)
						case "1-1":
							txBuf, result, continues = node.GenerateGetOneToOneRealVariables(lStateMap[node.Type], node.Addr, commStep)
						default:
							glog.Errorf("%v:GetRealVariables fail,not support node plugin type[%v]", collId, node.PluginType)
							result = gerror.New("插件类型不存在")
						}
						if result != nil {
							glog.Errorf("%v:GetRealVariables fail err: %v", collName, result)
							commState = CommunicationState_WaitFail
						} else {
							commState = CommunicationState_Send
							commStep++
						}
					} else {
						switch node.PluginType {
						case "1-1", "device", "electric":
							txBuf, result, continues = node.DeviceCustomCmd(lStateMap[node.Type], node.Addr,
								cmd.FunName,
								cmd.FunPara,
								commStep)
						case "plc", "1-n":
							txBuf, result, continues = node.DeviceCustomCmdWithOffset(lStateMap[node.Type], node.Addr,
								cmd.FunName,
								cmd.FunPara,
								commStep,
								node.Offset,
							)
						}

						// 自定义设备，只要发送成功，就返回成功
						var success = 1
						if result != nil {
							glog.Errorf("%v:GetRealVariables fail err: %v", collName, result)
							rxResult.Err = "获取对应的指令失败"
							commState = CommunicationState_Stop
							continues = false
							success = 2
						} else {
							commState = CommunicationState_Send
							commStep++
						}

						content := CollectInterfaceEventTemplate{
							Topic:    "updateStatus",
							CollName: collName,
							Channel:  node.ChannelId,
							NodeName: node.Name,
							Content:  fmt.Sprintf("%v:%v", cmd.RecordId, success),
							Time:     gtime.Now(),
						}
						_ = eventBus.Publish("updateStatus", content)
					}
					durStart := gtime.Now().Sub(startGen).Milliseconds()
					node.LuaSendTime += durStart
				}
			case CommunicationState_Send:
				{
					//---------------发送-------------------------
					// 获取单次通讯时间
					singleCommTime := gtime.Now()
					data, err := commInterface.WriteData(txBuf)
					if err != nil || len(data) == 0 {
						glog.Errorf("%v:WriteData fail err: %v", collName, err)
						rxResult.Err = "指令发送失败"
					}
					node.CommTotalCnt++
					c.CommunicationManageMessageAdd(collName, "send", txBuf)
					commState = CommunicationState_Wait
					if len(data) > 0 {
						c.PacketChan <- data
					}
					singleCommTimeMill := gtime.Now().Sub(singleCommTime).Milliseconds()
					node.DeviceSendTime += singleCommTimeMill
				}
			case CommunicationState_Wait:
				{
					startCommunicationStateWait := gtime.Now()
					//阻塞读
					rxBuf := make([]byte, 256)
					rxTotalBuf := make([]byte, 0)
					rxBufCnt := 0
					rxTotalBufCnt := 0
					timeout := time.Duration(commInterface.GetTimeOut()) * time.Millisecond
					timerOut := time.NewTimer(timeout)
					var luaAnalysis int64 = 0
					func() {
						for {
							select {
							//继续接收数据
							case rxBuf = <-c.PacketChan:
								{
									rxBufCnt = len(rxBuf)
									if rxBufCnt > 0 {
										rxTotalBufCnt += rxBufCnt
										//追加接收的数据到接收缓冲区
										rxTotalBuf = append(rxTotalBuf, rxBuf[:rxBufCnt]...)
										//清除本次接收数据
										rxBufCnt = 0
										rxBuf = rxBuf[0:0]
									}
									if !timerOut.Stop() {
										select {
										case <-timerOut.C:
										default:
										}
									}
									timerOut.Reset(timeout)
								}
							//是否接收超时
							case <-timerOut.C:
								{
									timerOut.Stop()
									c.CommunicationManageMessageAdd(collName, "receive", rxTotalBuf)
									node.CurCommFailCnt++
									content := CollectInterfaceEventTemplate{
										Topic:    "offLine",
										CollName: collName,
										NodeName: node.Name,
										Content:  node.Name,
										NodeId:   node.Id,
										Channel:  node.ChannelId,
										Time:     gtime.Now(),
									}
									// 所有属性 3次没有通讯上来，上报超时
									// 1 超时 2 还没有数据 0 正常
									timeOutFlag := 1
									for _, property := range node.Properties {
										if len(property.Value) > 0 {
											p := property.Value[len(property.Value)-1]
											before := gtime.Now().Add(-1 * 3 * time.Duration(pollPeriod) * time.Second)
											if gtime.NewFromStr(p.TimeStamp).Unix() >= before.Unix() {
												timeOutFlag = 0
												break
											}
										} else if timeOutFlag != 2 {
											timeOutFlag = 2
										}
									}
									if timeOutFlag == 1 {
										_ = eventBus.Publish("offLine", content)
										node.CommStatus = "offLine"
										glog.Warning(node.Name, "通讯超时")
										rxResult.Err = "通讯超时"
									}

									rxTotalBufCnt = 0
									rxTotalBuf = rxTotalBuf[0:0]

									commState = CommunicationState_WaitFail
									return
								}
							//是否正确收到数据包
							case rxStatus := <-node.AnalysisRx(lStateMap[node.Type], node.Addr, node.PluginType, node.Offset,
								node.Properties, rxTotalBuf, rxTotalBufCnt):
								{
									node.LuaAnalysisTime += rxStatus.Time.Milliseconds()
									luaAnalysis = rxStatus.Time.Milliseconds()
									resp := &RespMessage{
										CommName: commInterface.GetName(),
										CommType: commInterface.GetTypeName(),
										CollName: collName,
										NodeName: node.Name + " -- " + node.Addr,
										Send:     txBuf,
										Channel:  node.ChannelId,
									}
									rxStatus.Message = resp
									rxStatus.Check(eventBus)

									timerOut.Stop()
									rxResult.Status = rxStatus.Status
									rxResult.RxBuf = rxTotalBuf
									if rxStatus.Error != nil {
										rxResult.Err = "结果解析错误"
									}
									c.CommunicationManageMessageAdd(collName, "receive", rxTotalBuf)
									if continues == false {
										var dataStrArrangement []string
										lenColl := 0
										for _, vv := range node.Properties {
											if !vv.IsCollection {
												continue
											}

											lenColl++
											if len(vv.Value) > 0 {
												dataStrArrangement = append(dataStrArrangement,
													fmt.Sprintf("%v,%v", vv.Name, vv.Value[len(vv.Value)-1].Value))
											} else {
												glog.Warning("AnalysisRx ", resp.NodeName, "warn", "not found type", vv.Name)
											}
										}
										if len(dataStrArrangement) > 0 && lenColl == len(dataStrArrangement) {
											//设备从离线变成上线
											if node.CommStatus == "offLine" {
												content := CollectInterfaceEventTemplate{
													Topic:    "onLine",
													CollName: collName,
													NodeName: node.Name,
													Content:  node.Name,
													Channel:  node.ChannelId,
												}
												CollectInterfaceMap.Lock.Lock()
												_, ok := CollectInterfaceMap.Coll[collId]
												CollectInterfaceMap.Lock.Unlock()
												if ok {
													_ = eventBus.Publish("onLine", content)
												}
											}
											node.CommStatus = "onLine"
											content := CollectInterfaceEventTemplate{
												Topic:    "updateVariables",
												CollId:   collId,
												CollName: collName,
												Channel:  node.ChannelId,
												NodeName: node.Name,
												Content:  dataStrArrangement,
												Time:     gtime.Now(),
											}
											if ConditionDevices.Contains(fmt.Sprintf("%v-%v", collId, node.Name)) {
												ConditionCheckChan <- content
											}
											//_ = eventBus.Publish("updateVariables", content)
										}
									}

									node.CommSuccessCnt++
									node.CurCommFailCnt = 0
									node.LastCommRTC = time.Now().Format("2006-01-02 15:04:05")
									rxTotalBufCnt = 0
									rxTotalBuf = rxTotalBuf[0:0]
									commState = CommunicationState_WaitSucess
									return
								}
							default:
								time.Sleep(100 * time.Millisecond)
							}
						}
					}()
					responseAndAnalysisTime := gtime.Now().Sub(startCommunicationStateWait).Microseconds()
					node.DeviceResponseTime += tools.SaveTwoDecimal(2, float64(responseAndAnalysisTime)/1000-float64(luaAnalysis))
				}
			case CommunicationState_WaitSucess:
				{
					//通信帧延时
					time.Sleep(time.Duration(commInterface.GetInterval()) * time.Millisecond)
					commState = CommunicationState_Stop
				}
			case CommunicationState_WaitFail:
				{
					commState = CommunicationState_Stop
					continues = false
				}
			case CommunicationState_Stop:
				{
					if continues == true {
						commState = CommunicationState_Start
					} else {
						node.Duration = fmt.Sprintf("%vms", gtime.Now().Sub(start).Milliseconds())
						return
					}
				}
			}
		}
	}()

	return rxResult
}

func (c *CommunicationManageTemplate) CommunicationStateMachineIoIn(cmd CommunicationCmdTemplate, collName string,
	commInterface commInterface.CommunicationInterface, node *NodeTemplate,
	eventBus *eventBus.Bus, lStateMap map[string]*lua.LState, offLineCnt int) CommunicationRxTemplate {

	rxResult := CommunicationRxTemplate{
		Status: false,
	}

	txBuf := make([]byte, 0)
	var result error
	if cmd.FunName == "GetDeviceRealVariables" {
		txBuf, result, _ = node.GenerateGetOneToOneRealVariables(lStateMap[node.Type], node.Addr, 0)
		if result != nil {
			glog.Errorf("%v:GetRealVariables fail err: %v", collName, result)
			return rxResult
		}
	} else {
		txBuf, result, _ = node.DeviceCustomCmd(lStateMap[node.Type], node.Addr, cmd.FunName, cmd.FunPara, 0)
		if result != nil {
			glog.Errorf("%v:DeviceCustomCmd fail err: %v", collName, result)
			rxResult.Err = "获取对应的指令失败"
			return rxResult
		}
	}
	_, err := commInterface.WriteData(txBuf)
	if err != nil {
		rxResult.Err = "指令发送失败"
	}
	node.CommTotalCnt++

	//阻塞读
	rxBuf := make([]byte, 1024)
	rxBufCnt := commInterface.ReadData(rxBuf)
	if rxBufCnt == 0 {
		return rxResult
	}
	rxStatus := <-node.AnalysisRx(lStateMap[node.Type], node.Addr, node.PluginType, node.Offset, node.Properties, rxBuf[:rxBufCnt], rxBufCnt)
	rxStatus.Check(eventBus)
	if rxStatus.Status == true {
		//设备从离线变成上线
		if node.CommStatus == "offLine" {
			content := CollectInterfaceEventTemplate{
				Topic:    "onLine",
				CollName: collName,
				NodeName: node.Name,
				Content:  node.Name,
			}
			err := eventBus.Publish("onLine", content)
			if err != nil {
				glog.Debugf("采集接口[%s]发布节点[%s]上线消息", collName, node.Name)
			}
		}

		node.CommSuccessCnt++
		node.CurCommFailCnt = 0
		node.LastCommRTC = time.Now().Format("2006-01-02 15:04:05")
	} else {
		node.CurCommFailCnt++
		if node.CurCommFailCnt >= offLineCnt {
			node.CurCommFailCnt = 0
			// 单次485超时不再上报
			node.CommStatus = "offLine"
		}
	}

	rxResult.Status = rxStatus.Status
	rxResult.RxBuf = rxBuf
	if rxStatus.Error != nil {
		rxResult.Err = "结果解析错误"
	}

	return rxResult
}

func (c *CommunicationManageTemplate) CommunicationDirectDataStateMachine(req CommunicationDirectDataReqTemplate, commInterface commInterface.CommunicationInterface) CommunicationDirectDataAckTemplate {

	ack := CommunicationDirectDataAckTemplate{
		Status: false,
		Data:   make([]byte, 0),
	}

	commState := CommunicationState_DirectDataSend

	func() {
		for {
			switch commState {
			case CommunicationState_DirectDataSend:
				{
					//---------------发送-------------------------
					commInterface.WriteData(req.Data)
					commState = CommunicationState_DirectDataWait
				}
			case CommunicationState_DirectDataWait:
				{
					//阻塞读
					rxBuf := make([]byte, 256)
					rxTotalBuf := make([]byte, 0)
					rxBufCnt := 0
					rxTotalBufCnt := 0
					timerOut := time.NewTimer(time.Duration(commInterface.GetTimeOut()) * time.Millisecond)
					func() {
						for {
							select {
							//继续接收数据
							case rxBuf = <-c.PacketChan:
								{
									rxBufCnt = len(rxBuf)
									if rxBufCnt > 0 {
										rxTotalBufCnt += rxBufCnt
										//追加接收的数据到接收缓冲区
										rxTotalBuf = append(rxTotalBuf, rxBuf[:rxBufCnt]...)
										//清除本次接收数据
										rxBufCnt = 0
										rxBuf = rxBuf[0:0]
									}
								}
							//是否接收超时
							case <-timerOut.C:
								{
									timerOut.Stop()
									ack.Data = append(ack.Data, rxTotalBuf[:rxTotalBufCnt]...)
									if len(ack.Data) == 0 {
										ack.Status = false
									} else {
										ack.Status = true
									}
									rxTotalBufCnt = 0
									rxTotalBuf = rxTotalBuf[0:0]
									commState = CommunicationState_DirectDataStop
									return
								}
							default:
								time.Sleep(100 * time.Millisecond)
							}
						}
					}()
				}
			case CommunicationState_DirectDataStop:
				{
					return
				}
			}
		}
	}()

	return ack
}

func (c *CommunicationManageTemplate) CommunicationTestDataStateMachine(
	commInterface commInterface.CommunicationInterface,
	node *NodeTemplate,
	lStateMap map[string]*lua.LState) CommunicationRxTemplate {
	rxResult := CommunicationRxTemplate{
		Status:  false,
		Send:    make([][]byte, 0),
		Receive: make([][]byte, 0),
	}

	commState := CommunicationState_Start

	commStep := 0
	txBuf := make([]byte, 0)
	continues := false
	func() {
		for {
			switch commState {
			case CommunicationState_Start:
				{
					commState = CommunicationState_Generate
				}
			case CommunicationState_Generate:
				{
					//--------------组包---------------------------
					var result error
					switch node.PluginType {
					case "plc":
						txBuf, result, continues = node.GenerateGetPLCRealVariables(lStateMap[node.Type], node.Addr, node.Offset, commStep)
					case "device", "electric":
						txBuf, result, continues = node.GenerateGetDeviceRealVariables(lStateMap[node.Type], node.Addr, commStep)
					case "1-n":
						txBuf, result, continues = node.GenerateGetOneToMoreRealVariables(lStateMap[node.Type], node.Addr, node.Offset, commStep)
					case "1-1":
						txBuf, result, continues = node.GenerateGetOneToOneRealVariables(lStateMap[node.Type], node.Addr, commStep)
					default:
						glog.Errorf("GetRealVariables fail,not support node plugin type[%v]", node.PluginType)
						rxResult.Err = fmt.Sprintf("GetRealVariables fail,not support node plugin type[%v]", node.PluginType)
					}
					if result != nil {
						glog.Errorf("GetRealVariables fail err: %v", result)
						rxResult.Err = result.Error()
						commState = CommunicationState_Stop
					} else {
						commState = CommunicationState_Send
						commStep++
					}
				}
			case CommunicationState_Send:
				{
					//---------------发送-------------------------
					data, err := commInterface.WriteData(txBuf)
					rxResult.Send = append(rxResult.Send, txBuf)
					if err != nil {
						rxResult.Err = err.Error()
					}
					node.CommTotalCnt++
					commState = CommunicationState_Wait
					if len(data) > 0 {
						c.TestDataChan <- data
					}
				}
			case CommunicationState_Wait:
				{
					//阻塞读
					rxBuf := make([]byte, 256)
					rxTotalBuf := make([]byte, 0)
					rxBufCnt := 0
					rxTotalBufCnt := 0
					timerOut := time.NewTimer(time.Duration(commInterface.GetTimeOut()) * time.Millisecond)
					func() {
						for {
							select {
							//继续接收数据
							case rxBuf = <-c.TestDataChan:
								{
									rxBufCnt = len(rxBuf)
									if rxBufCnt > 0 {
										rxTotalBufCnt += rxBufCnt
										//追加接收的数据到接收缓冲区
										rxTotalBuf = append(rxTotalBuf, rxBuf[:rxBufCnt]...)
										//清除本次接收数据
										rxBufCnt = 0
										rxBuf = rxBuf[0:0]
									}
									//TODO: 超时未重置
								}
							//是否接收超时
							case <-timerOut.C:
								{
									timerOut.Stop()
									node.CurCommFailCnt++
									rxTotalBufCnt = 0
									rxTotalBuf = rxTotalBuf[0:0]

									commState = CommunicationState_WaitFail
									rxResult.Err = fmt.Sprintf("received timeOut")
									return
								}
							//是否正确收到数据包
							case rxStatus := <-node.AnalysisRx(lStateMap[node.Type], node.Addr, node.PluginType, node.Offset,
								node.Properties, rxTotalBuf, rxTotalBufCnt):
								{
									timerOut.Stop()
									rxResult.Status = rxStatus.Status
									rxResult.RxBuf = rxTotalBuf
									if rxStatus.Error != nil {
										rxResult.Err = rxStatus.Error.Error()
									}
									rxResult.Receive = append(rxResult.Receive, rxTotalBuf)
									rxTotalBufCnt = 0
									rxTotalBuf = rxTotalBuf[0:0]
									commState = CommunicationState_WaitSucess
									return
								}
							default:
								time.Sleep(100 * time.Millisecond)
							}
						}
					}()
				}
			case CommunicationState_WaitSucess:
				{
					//通信帧延时
					time.Sleep(time.Duration(commInterface.GetInterval()) * time.Millisecond)
					commState = CommunicationState_Stop
				}
			case CommunicationState_WaitFail:
				{
					commState = CommunicationState_Stop
				}
			case CommunicationState_Stop:
				{
					if continues == true {
						commState = CommunicationState_Start
					} else {
						return
					}
				}
			}
		}
	}()

	return rxResult
}
