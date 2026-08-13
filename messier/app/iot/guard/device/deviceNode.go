package device

import (
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/gtime"
	"math"
	"messier/app/dao"
	"messier/app/iot/guard/eventBus"
	"messier/app/util/tools"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"

	"github.com/yuin/gluamapper"
	lua "github.com/yuin/gopher-lua"
	luar "layeh.com/gopher-luar"
)

// NodeTemplate 设备模板
type NodeTemplate struct {
	Id                 uint                        `json:"Id" :"Id" :"Id" :"Id"`
	Index              int                         `json:"Index" :"Index" :"Index" :"Index"`             //设备偏移量
	Name               string                      `json:"Name" :"Name" :"Name" :"Name"`                 //设备名称
	Addr               string                      `json:"Addr" :"Addr" :"Addr" :"Addr"`                 //设备地址
	Type               string                      `json:"Type" :"Type" :"Type" :"Type"`                 //设备类型
	TypeName           string                      `json:"TypeName" :"TypeName" :"TypeName" :"TypeName"` //设备模板名称
	ChannelId          string                      `json:"channel" :"ChannelId" :"ChannelId" :"ChannelId"`
	LastCommRTC        string                      `json:"LastCommRTC" :"LastCommRTC" :"LastCommRTC" :"LastCommRTC"`             //最后一次通信时间戳
	CommTotalCnt       int                         `json:"CommTotalCnt" :"CommTotalCnt" :"CommTotalCnt" :"CommTotalCnt"`         //通信总次数
	CommSuccessCnt     int                         `json:"CommSuccessCnt" :"CommSuccessCnt" :"CommSuccessCnt" :"CommSuccessCnt"` //通信成功次数
	CurCommFailCnt     int                         `json:"-" :"CurCommFailCnt" :"CurCommFailCnt" :"CurCommFailCnt"`              //当前通信失败次数
	CommStatus         string                      `json:"CommStatus" :"CommStatus" :"CommStatus" :"CommStatus"`                 //通信状态
	PluginType         string                      `json:"PluginType" :"PluginType" :"PluginType" :"PluginType"`                 // 通讯插件类型
	Offset             string                      `json:"Offset" :"Offset" :"Offset" :"Offset"`                                 // 偏移量
	NodeSub            eventBus.Sub                `json:"-" :"NodeSub" :"NodeSub" :"NodeSub"`
	Properties         []DeviceTSLPropertyTemplate `json:"Properties" :"Properties" :"Properties" :"Properties"` //属性列表
	Services           []DeviceTSLServiceTempalte  `json:"Services" :"Services" :"Services" :"Services"`         //服务
	Duration           string                      `json:"Duration" :"Duration" :"Duration" :"Duration"`         // 采集周期
	LuaSendTime        int64                       `json:"LuaSendTime" :"LuaSendTime"`                           // 解析脚本，组装数据时间
	DeviceSendTime     int64                       `json:"DeviceSendTime" :"DeviceSendTime"`                     // 数据发送设备时间
	DeviceResponseTime float64                     `json:"DeviceResponseTime" :"DeviceResponseTime"`             // 设备响应时间
	LuaAnalysisTime    int64                       `json:"LuaAnalysisTime"`                                      // 脚本解析数据时间
	Status             int                         `json:"Status"`                                               // 是否采集
}

func (d *NodeTemplate) NewVariables() []DeviceTSLPropertyTemplate {

	properties := make([]DeviceTSLPropertyTemplate, 0)
	for _, v := range DeviceTSLMap {
		if v.Plugin == d.Type {
			for _, p := range v.Properties {
				if p.Ct == "" {
					p.Ct = "1/1"
				}
			}
			for _, property := range v.Properties {
				pro := property
				pro.VerifyParams = getVerifyParams(d.Id, property.Name)
				properties = append(properties, pro)
			}
		}
	}
	return properties
}

func getVerifyParams(devId uint, name string) []*VerifyParams {
	m, err := dao.GuardCollectionNodeVerify.GetByIdAndName(devId, name)
	if err != nil {
		return nil
	}
	q := make([]*VerifyParams, 0, len(m))
	for _, verify := range m {
		q = append(q, &VerifyParams{
			Type:   verify.Type,
			Params: gconv.Map(verify.Params),
		})
	}
	return q
}

func (d *NodeTemplate) NewServices() []DeviceTSLServiceTempalte {

	services := make([]DeviceTSLServiceTempalte, 0)

	for _, v := range DeviceTSLMap {
		if v.Name == d.Type {
			services = append(services, v.Services...)
		}
	}

	return services
}

type LuaVariableMapTemplate struct {
	Status   string `json:"Status"`
	Error    string `json:"Error"`
	Variable []*byte
}

func (d *NodeTemplate) GenerateGetOneToOneRealVariables(lState *lua.LState, sAddr string, step int) ([]byte, error, bool) {
	return d.generateGetRealVariables(lState, sAddr, step)
}

func (d *NodeTemplate) GenerateGetDeviceRealVariables(lState *lua.LState, sAddr string, step int) ([]byte, error, bool) {
	return d.generateGetRealVariables(lState, sAddr, step)
}

func (d *NodeTemplate) GenerateGetOneToMoreRealVariables(lState *lua.LState, sAddr string, offset string, step int) ([]byte, error, bool) {
	if lState == nil {
		glog.Errorf("lua 文件格式化失败")
		return nil, gerror.New("lua 文件格式化失败"), false
	}

	//调用GenerateGetOneToMoreRealVariables
	err := lState.CallByParam(lua.P{
		Fn:      lState.GetGlobal("GenerateGetOneToMoreRealVariables"),
		NRet:    1,
		Protect: true,
	}, lua.LString(sAddr), lua.LString(offset), lua.LNumber(step))
	if err != nil {
		glog.Warningf("GenerateGetRealVariables 调用函数错误 %v", err)
		return nil, gerror.New(fmt.Sprintf("GenerateGetRealVariables 调用函数错误, err: %v", err)), false
	}
	//获取返回结果
	return generateGetRealVariables(lState)
}

func (d *NodeTemplate) GenerateGetPLCRealVariables(lState *lua.LState, sAddr string, offset string, step int) ([]byte, error, bool) {
	if lState == nil {
		glog.Errorf("lua 文件格式化失败")
		return nil, gerror.New("lua 文件格式化失败"), false
	}

	//调用GenerateGetOneToMoreRealVariables
	err := lState.CallByParam(lua.P{
		Fn:      lState.GetGlobal("GenerateGetPLCRealVariables"),
		NRet:    1,
		Protect: true,
	}, lua.LString(sAddr), lua.LString(offset), lua.LNumber(step))
	if err != nil {
		glog.Warningf("GenerateGetRealVariables 调用函数错误 %v", err)
		return nil, gerror.New(fmt.Sprintf("GenerateGetRealVariables 调用函数错误, err: %v", err)), false
	}
	//获取返回结果
	return generateGetRealVariables(lState)
}

func (d *NodeTemplate) generateGetRealVariables(lState *lua.LState, sAddr string, step int) ([]byte, error, bool) {
	if lState == nil {
		glog.Errorf("lua 文件格式化失败")
		return nil, gerror.New("lua 文件格式化失败"), false
	}

	//调用GenerateGetRealVariables
	err := lState.CallByParam(lua.P{
		Fn:      lState.GetGlobal("GenerateGetRealVariables"),
		NRet:    1,
		Protect: true,
	}, lua.LString(sAddr), lua.LNumber(step))
	if err != nil {
		glog.Warningf("GenerateGetRealVariables 调用函数错误 %v", err)
		return nil, gerror.New(fmt.Sprintf("GenerateGetRealVariables 调用函数错误, err: %v", err)), false
	}
	//获取返回结果
	return generateGetRealVariables(lState)
}

func generateGetRealVariables(lState *lua.LState) ([]byte, error, bool) {
	ret := lState.Get(-1)
	_, ok := ret.(*lua.LTable)
	if ok == false {
		glog.Warningf("GenerateGetRealVariables 解析失败")
		return nil, gerror.New("GenerateGetRealVariables 解析失败"), false
	}
	lState.Pop(1)

	LuaVariableMap := LuaVariableMapTemplate{}
	if err := gluamapper.Map(ret.(*lua.LTable), &LuaVariableMap); err != nil {
		glog.Warningf("GenerateGetRealVariables 返回结果格式化错误 %v", err)
		return nil, gerror.New(fmt.Sprintf("GenerateGetRealVariables 返回结果格式化错误, err: %v", err)), false
	}

	var result error
	continuous := false //后续是否有报文
	nBytes := make([]byte, 0)
	if len(LuaVariableMap.Variable) > 0 {
		for _, v := range LuaVariableMap.Variable {
			nBytes = append(nBytes, *v)
		}

	} else {
		result = gerror.New("GenerateGetRealVariables 返回结果长度为0")
		glog.Debug("GenerateGetRealVariables 返回结果长度为0")
	}
	if LuaVariableMap.Status == "0" {
		continuous = false
	} else {
		continuous = true
	}
	return nBytes, result, continuous
}

func (d *NodeTemplate) DeviceCustomCmdWithOffset(lState *lua.LState, sAddr string, cmdName string, cmdParam string, step int, offset string) ([]byte, error, bool) {
	if lState == nil {
		return nil, gerror.New("lua 文件格式化失败"), false
	}

	err := lState.CallByParam(lua.P{
		Fn:      lState.GetGlobal("DeviceCustomCmdWithOffset"),
		NRet:    1,
		Protect: true,
	}, lua.LString(sAddr),
		lua.LString(cmdName),
		lua.LString(cmdParam),
		lua.LNumber(step),
		lua.LString(offset),
	)
	if err != nil {
		glog.Warningf("DeviceCustomCmd err %v", err)
		return nil, gerror.New(fmt.Sprintf("DeviceCustomCmd err %v", err)), false
	}
	return deviceCustomCmd(lState)
}

func (d *NodeTemplate) DeviceCustomCmd(lState *lua.LState, sAddr string, cmdName string, cmdParam string, step int) ([]byte, error, bool) {
	if lState == nil {
		return nil, gerror.New("lua 文件格式化失败"), false
	}

	err := lState.CallByParam(lua.P{
		Fn:      lState.GetGlobal("DeviceCustomCmd"),
		NRet:    1,
		Protect: true,
	}, lua.LString(sAddr),
		lua.LString(cmdName),
		lua.LString(cmdParam),
		lua.LNumber(step))
	if err != nil {
		glog.Warningf("DeviceCustomCmd err %v", err)
		return nil, gerror.New(fmt.Sprintf("DeviceCustomCmd err %v", err)), false
	}
	return deviceCustomCmd(lState)
}

func deviceCustomCmd(lState *lua.LState) ([]byte, error, bool) {
	var err error
	var ret lua.LValue

	//获取返回结果
	ret = lState.Get(-1)
	_, ok := ret.(*lua.LTable)
	if ok == false {
		glog.Warningf("DeviceCustomCmd 返回结果错误 %v", err)
		return nil, gerror.New(fmt.Sprintf("DeviceCustomCmd  返回结果错误 err %v", err)), false
	}
	lState.Pop(1)

	LuaVariableMap := LuaVariableMapTemplate{}
	if err = gluamapper.Map(ret.(*lua.LTable), &LuaVariableMap); err != nil {
		glog.Warningf("DeviceCustomCmd gluamapper.Map err %v", err)
		return nil, gerror.New(fmt.Sprintf("DeviceCustomCmd  gluamapper.Map err %v", err)), false
	}
	if LuaVariableMap.Error != "" {
		return nil, gerror.New(LuaVariableMap.Error), false
	}
	var result error
	continuous := false //后续是否有报文
	if LuaVariableMap.Status == "0" {
		continuous = false
	} else {
		continuous = true
	}
	nBytes := make([]byte, 0)
	if len(LuaVariableMap.Variable) > 0 {
		for _, v := range LuaVariableMap.Variable {
			nBytes = append(nBytes, *v)
		}
	}
	return nBytes, result, continuous
}

// AnalysisRx 传入插件类型
// 根据插件类型来判断地址和偏移量
func (d *NodeTemplate) AnalysisRx(lState *lua.LState, sAddr string, pluginType string, offset string, variables []DeviceTSLPropertyTemplate, rxBuf []byte, rxBufCnt int) chan RespStatus {
	start := gtime.Now()
	status := make(chan RespStatus, 1)
	r := RespStatus{}
	if rxBufCnt == 0 {
		r.Error = fmt.Errorf("数据为空")
		r.Status = false
		return status
	}
	if lState == nil {
		r.Status = false
		r.Error = fmt.Errorf("LUA 初始化失败")
		status <- r
		return status
	}

	type LuaVariableTemplate struct {
		Index   int
		Name    string
		Label   string
		Type    string
		Value   interface{}
		Explain string
	}

	type LuaVariableMapTemplate struct {
		Status   string `json:"Status"`
		Error    string `json:"error"`
		Variable []*LuaVariableTemplate
	}

	tbl := lua.LTable{}
	for _, v := range rxBuf {
		tbl.Append(lua.LNumber(v))
	}
	lState.SetGlobal("rxBuf", luar.New(lState, &tbl))

	//AnalysisRx
	var err error
	switch pluginType {
	case "device", "1-1":
		err = lState.CallByParam(lua.P{
			Fn:      lState.GetGlobal("AnalysisRx"),
			NRet:    1,
			Protect: true,
		}, lua.LString(sAddr), lua.LNumber(rxBufCnt))
	case "plc", "1-n":
		err = lState.CallByParam(lua.P{
			Fn:      lState.GetGlobal("AnalysisRxWithOffset"),
			NRet:    1,
			Protect: true,
		}, lua.LString(sAddr), lua.LString(offset), lua.LNumber(rxBufCnt))
	case "electric": // 电表类型，将 offset 当做 电表的变比
		err = lState.CallByParam(lua.P{
			Fn:      lState.GetGlobal("AnalysisRxElectric"),
			NRet:    1,
			Protect: true,
		}, lua.LString(sAddr), lua.LString(offset), lua.LNumber(rxBufCnt))
	}

	if err != nil {
		r.Status = false
		r.Error = fmt.Errorf("AnalysisRx 执行接收解析错误 %v", err)
		status <- r
		return status
	}

	//获取返回结果
	ret := lState.Get(-1)
	_, ok := ret.(*lua.LTable)
	if ok == false {
		r.Status = false
		r.Error = fmt.Errorf("AnalysisRx 返回结果错误 %v", err)
		status <- r
		glog.Errorf("AnalysisRx 返回结果错误 %v", err)
		return status
	}
	lState.Pop(1)

	LuaVariableMap := LuaVariableMapTemplate{}

	if err = gluamapper.Map(ret.(*lua.LTable), &LuaVariableMap); err != nil {
		r.Status = false
		r.Error = fmt.Errorf("AnalysisRx gluamapper.Map err %v", err)
		status <- r
		glog.Errorf("AnalysisRx gluamapper.Map err %v", err)

		return status
	}

	if len(LuaVariableMap.Error) > 0 {
		r.Status = false
		r.Error = fmt.Errorf("call AnalysisRx err: %v", LuaVariableMap.Error)
		glog.Errorf("call AnalysisRx err %v", LuaVariableMap.Error)
		status <- r
		return status
	}

	timeNowStr := time.Now().Format("2006-01-02 15:04:05")
	value := DeviceTSLPropertyValueTemplate{}

	for _, lv := range LuaVariableMap.Variable {
		if lv == nil {
			continue
		}
		for k, p := range variables {
			if lv.Name == p.Name {
				ct := strings.Split(p.Ct, "/")
				if len(ct) != 2 {
					ct = []string{"1", "1"}
				}
				value.Index = lv.Index
				value.Explain = lv.Name
				ctVal := gconv.Float64(ct[0]) / gconv.Float64(ct[1])
				switch p.Type {
				case PropertyTypeInt32:
					value.Value = gconv.Int32(gconv.Float64(lv.Value) * ctVal)
				case PropertyTypeUInt32:
					value.Value = gconv.Uint32(gconv.Float64(lv.Value) * ctVal)
				case PropertyTypeDouble:
					decimals, _ := strconv.Atoi(p.Params.Decimals)
					if ctVal == 1 {
						value.Value = gconv.Float64(lv.Value)
					} else {
						value.Value = tools.SaveTwoDecimal(2, gconv.Float64(lv.Value)/math.Pow10(decimals)*ctVal)
					}
				case PropertyTypeString:
					value.Value = lv.Value.(string)
				}
				value.Explain = lv.Explain
				value.TimeStamp = timeNowStr

				// 校验报警
				msg, exist := checkAlarm(value, p)
				if !exist {
					// 发送报警信息
					r.Alarm = append(r.Alarm, msg)
					continue
				}

				msg, verify := checkVerify(value, p)
				if !verify {
					r.Alarm = append(r.Alarm, msg)
					continue
				}

				if len(variables[k].Value) < 3 {
					variables[k].Value = append(variables[k].Value, value)
				} else {
					variables[k].Value = variables[k].Value[1:]
					variables[k].Value = append(variables[k].Value, value)
				}
			}
		}
	}
	r.Status = true
	r.Time = gtime.Now().Sub(start)
	status <- r

	return status
}

// 校验数据的合法性，如果不合法，就不写入数据并报警
func checkAlarm(value DeviceTSLPropertyValueTemplate, p DeviceTSLPropertyTemplate) (message string, flag bool) {
	// 最值
	if p.Params.MinMaxAlarm == true {
		if gconv.Float64(value.Value) < gconv.Float64(p.Params.Min) {
			message = fmt.Sprintf("最值报警，字段:%v 最小值报警 实际值：%v.最小值:%v",
				value.Explain, gconv.Float64(value.Value), gconv.Float64(p.Params.Min))
			flag = false
			return
		}

		if gconv.Float64(value.Value) > gconv.Float64(p.Params.Max) {
			message = fmt.Sprintf("最值报警，字段:%v 最大值报警 实际值：%v.最大值:%v",
				value.Explain, gconv.Float64(value.Value), gconv.Float64(p.Params.Max))
			flag = false
			return
		}

	}

	// 越阶报警
	if p.Params.StepAlarm == true {
		if len(p.Value) > 0 {
			before := gconv.Float64(p.Value[len(p.Value)-1].Value)
			next := gconv.Float64(value.Value)
			if math.Abs(before-next) > math.Abs(gconv.Float64(p.Params.Step)) {
				message = fmt.Sprintf("越阶报警，字段:%v  实际值：%v.上次值:%v,步伐：%v",
					value.Explain, next, before, p.Params.Step)
				flag = false
				return
			}
		}
	}

	// 字符串长度报警
	if p.Params.DataLengthAlarm == true {
		if len(gconv.String(value.Value)) > gconv.Int(p.Params.DataLength) {
			message = fmt.Sprintf("字符串长度报警，字段:%v  实际值：%v.长度：%v",
				value.Explain, gconv.String(value.Value), gconv.Int(p.Params.DataLength))
			flag = false
			return
		}
	}

	// 趋势报警
	if p.Params.TrendAlarm == true {
		if len(p.Value) > 0 {
			before := gconv.Float64(p.Value[len(p.Value)-1].Value)
			next := gconv.Float64(value.Value)
			switch p.Params.Trend {
			case 0:
				if math.Dim(before, next) > 0.0001 {
					message = fmt.Sprintf("趋势报警，字段:%v 希望不变 之前值：%v,当前值：%v",
						value.Explain, gconv.String(value.Value), gconv.Int(p.Params.DataLength))
					flag = false
					return
				}
			case 1:
				if before > next {
					message = fmt.Sprintf("趋势报警，字段:%v 希望增长 之前值：%v,当前值：%v",
						value.Explain, before, next)
					flag = false
					return
				}
			case -1:
				if before < next {
					message = fmt.Sprintf("趋势报警，字段:%v 希望减小 之前值：%v,当前值：%v",
						value.Explain, before, next)
					flag = false
					return
				}
			}
		}
	}

	// 变化率报警
	if p.Params.RateAlarm == true {
		if len(p.Value) > 1 {
			lastTimeDiff := gtime.New(p.Value[len(p.Value)-1].TimeStamp).Timestamp() - gtime.New(p.Value[0].TimeStamp).Timestamp()
			lastValueDiff := gconv.Float64(p.Value[len(p.Value)-1].Value) - gconv.Float64(p.Value[0].Value)
			if lastTimeDiff == 0 {
				glog.Warning(p.Value[len(p.Value)-1].TimeStamp, p.Value[len(p.Value)-2].TimeStamp)
				glog.Warning(gtime.New(p.Value[len(p.Value)-1].TimeStamp).Timestamp(), gtime.New(p.Value[0].TimeStamp).Timestamp())
				lastTimeDiff = 1
			}
			lastRate := lastValueDiff / gconv.Float64(lastTimeDiff)

			timeDiff := gtime.Now().Timestamp() - gtime.New(p.Value[len(p.Value)-1].TimeStamp).Timestamp()
			valueDiff := gconv.Float64(value.Value) - gconv.Float64(p.Value[len(p.Value)-1].Value)
			if timeDiff == 0 {
				glog.Warning(p.Value[len(p.Value)-1].TimeStamp, p.Value[len(p.Value)-2].TimeStamp)
				glog.Warning(gtime.New(p.Value[len(p.Value)-1].TimeStamp).Timestamp(), gtime.New(p.Value[len(p.Value)-2].TimeStamp).Timestamp())
				timeDiff = 1
			}
			rate := valueDiff / gconv.Float64(timeDiff)
			subRate := math.Abs(rate - lastRate)
			if subRate > p.Params.Rate {
				glog.Warning("Rate Alarm lastTimeDiff", lastTimeDiff, "lastValueDiff", lastValueDiff, "lastRate", lastRate)
				glog.Warning("Rate Alarm timeDiff", timeDiff, "valueDiff", valueDiff, "rate", rate)
				glog.Warning("Rate Alarm data", value.Value, p.Value)
				message = fmt.Sprintf("变化率报警, 字段:%v 变化过大 之前变化率：%v, 当前变化率：%v", value.Explain, lastRate, rate)
				flag = false
				return
			}
		}
	}
	return message, true
}

// 校验其他
func checkVerify(value DeviceTSLPropertyValueTemplate, p DeviceTSLPropertyTemplate) (message string, flag bool) {
	if len(p.VerifyParams) == 0 {
		flag = true
		return
	}
	for _, v := range p.VerifyParams {
		switch v.Type {
		case "1ht":
			msg, ok := checkVerify1ht(value, p, v.Params)
			if !ok {
				return msg, ok
			}
		}
	}

	return "", true
}

func checkVerify1ht(value DeviceTSLPropertyValueTemplate, p DeviceTSLPropertyTemplate, params interface{}) (message string, flag bool) {
	if len(p.Value) == 0 {
		return "", true
	}
	bv := gconv.Float64(p.Value[len(p.Value)-1].Value)
	bt := gconv.GTime(p.Value[len(p.Value)-1].TimeStamp)
	cv := gconv.Float64(value.Value)
	sec := gconv.GTime(value.TimeStamp).Sub(bt).Seconds()

	q := gconv.Int(((cv - bv) / sec) * 3600)
	param := gconv.Map(params)
	if m, ok := param["min"]; ok {
		if q < gconv.Int(m) {
			message = fmt.Sprintf("1ht报警，字段:%v  实际值：%v.期望:%v",
				value.Explain, q, param)
			glog.Warning("checkVerify1ht", p.Name, bv, bt, cv, value.TimeStamp, q, param)
			return message, false
		}
	}
	if m, ok := param["max"]; ok {
		if q > gconv.Int(m) {
			message = fmt.Sprintf("1ht报警，字段:%v  实际值：%v.期望:%v",
				value.Explain, q, param)
			glog.Warning("checkVerify1ht", p.Name, bv, bt, cv, value.TimeStamp, q, param)
			return message, false
		}
	}
	return "", true
}
