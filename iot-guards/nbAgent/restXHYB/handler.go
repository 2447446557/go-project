package restXHYB

import (
	"bytes"
	"encoding/json"
	"fmt"
	"nbiot-guard/libs"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/os/glog"
)

type Token struct {
	Token string `json:"token"`
}
type Response struct {
	Code int         `json:"code"`
	Info string      `json:"info"`
	Data interface{} `json:"data"`
}

// 抄表发送数据
type ReadMeterSend struct {
	MeterAddr string `json:"meterAddr"` //  表编号
	ReadType  int    `json:"readType"`  // 抄表类型 1 当前数据
}

// 抄表接收数据
type ReadMeterData struct {
	AttackState    string  `json:"AttackState"`    // 攻击状态
	BatteryVoltage string  `json:"BatteryVoltage"` //电池状态
	CSQ            int     `json:"CSQ"`            // 信号强度
	FreezeDate     string  `json:"FreezeDate"`     // 冻结日期
	IMEI           string  `json:"IMEI"`           //IMEI
	MeterAddr      string  `json:"MeterAddr"`      //表地址
	MeterNumber    float64 `json:"MeterNumber"`    // (number): 表读数
	ReadDate       string  `json:"ReadDate"`       // 抄表时间
	ValveStatus    int     `json:"ValveStatus"`    // 阀门状态
	Voltage        float64 `json:"Voltage"`        // 电池电压
}

// 控阀命令发送
type ValveControlSend struct {
	MeterAddr   string `json:"meterAddr"`   //  表编号
	ValveStatus int    `json:"valveStatus"` // 1 开阀；2 关阀
}

// 控阀命令接收
type ValveControlResponse struct {
	Result string `json:"Result"`
	Msg    string `json:"Msg"`
	TaskId int    `json:"TaskId"`
}

// 查看命令执行情况发送
type ValveControlExcSec struct {
	MeterAddr string `json:"meterAddr"` //  表编号
	TaskId    int    `json:"TaskId"`
}

// 查看命令执行情况响应
type ValveControlExcRes struct {
	Result  string `json:"Result"`
	Msg     string `json:"Msg"`
	ExeMark int    `json:"ExeMark"` //  命令已下发，1 未执行，2 执行成功，3 执行失败
}

// 获取冻结数据
type FreezeData struct {
	BeginDate  string   `json:"BeginDate"`
	EndDate    string   `json:"EndDate"`
	MeterAddrs []string `json:"MeterAddrs"`
}
type FreezeDataResultD struct {
	MeterAddr  string  `json:"MeterAddr"`
	ReadNumber float64 `json:"ReadNumber"`
	FreezeTime string  `json:"FreezeTime"`
}

type FreezeDataResult struct {
	Total int                  `json:"Total"`
	Data  []*FreezeDataResultD `json:"Data"`
}
type FreezeDataFormat struct {
	Success  bool              `json:"success"`
	ErrorMsg string            `json:"ErrorMsg"`
	Result   *FreezeDataResult `json:"result"`
}

// 获取抄表记录
func GetReadMeter(token string, meterAddr string) (*ReadMeterData, error) {
	rs := &ReadMeterSend{
		MeterAddr: meterAddr,
		ReadType:  1,
	}
	rss, _ := json.Marshal(rs)
	res, err := libs.HttpPost(urlPre+"/api/data/ReadMeter?token="+token, "application/json",
		bytes.NewReader(rss))
	if err != nil {
		return nil, err
	}
	glog.Info(res)
	var r *Response
	err = json.Unmarshal([]byte(res), &r)
	if err != nil {
		return nil, err
	}
	var data *ReadMeterData
	s, _ := json.Marshal(r.Data)
	err = json.Unmarshal(s, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
	//
}

// 发送控制信号
func SetValveControl(token string, meterAddr string, value int) (*ValveControlResponse, error) {
	rs := &ValveControlSend{
		MeterAddr:   meterAddr,
		ValveStatus: value,
	}
	rss, _ := json.Marshal(rs)
	res, err := libs.HttpPost(urlPre+"/api/data/ValveControl?token="+token, "application/json",
		bytes.NewReader(rss))
	if err != nil {
		return nil, err
	}
	glog.Info(res)
	var r *Response
	err = json.Unmarshal([]byte(res), &r)
	if err != nil {
		return nil, err
	}
	var data *ValveControlResponse
	s, _ := json.Marshal(r.Data)
	err = json.Unmarshal(s, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// 将获取指令的执行结果
func GetValveControl(token string, deviceId string, taskId int) (*ValveControlExcRes, error) {
	rs := &ValveControlExcSec{
		MeterAddr: deviceId,
		TaskId:    taskId,
	}
	rss, _ := json.Marshal(rs)
	res, err := libs.HttpPost(urlPre+"/api/data/QueryValveControlResult?token="+token, "application/json",
		bytes.NewReader(rss))
	if err != nil {
		return nil, err
	}
	glog.Info(res)
	var r *Response
	err = json.Unmarshal([]byte(res), &r)
	if err != nil {
		return nil, err
	}
	if r.Code != 200 {
		return nil, fmt.Errorf("%v", r.Info)
	}
	var data *ValveControlExcRes
	s, _ := json.Marshal(r.Data)
	err = json.Unmarshal(s, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// 获取冻结数据
func GetFreezeHourData(token, deviceId string, i int) (*FreezeDataResult, error) {
	rs := &FreezeData{
		MeterAddrs: []string{deviceId},
		EndDate:    gtime.Now().Format("Y-m-d"),
	}
	if i == 2 {
		rs.BeginDate = gtime.Now().Format("Y-m-d")
	} else if i == 3 {
		rs.BeginDate = gtime.Now().StartOfMonth().Format("Y-m-d")
	}

	rss, _ := json.Marshal(rs)
	res, err := libs.HttpPost(urlPre+"/api/data/GetFreezeHourData?token="+token, "application/json",
		bytes.NewReader(rss))
	if err != nil {
		return nil, err
	}
	glog.Info(res)
	var r *FreezeDataFormat
	err = json.Unmarshal([]byte(res), &r)
	if err != nil {
		return nil, err
	}
	if !r.Success {
		return nil, fmt.Errorf("%v", r.ErrorMsg)
	}
	var data *FreezeDataResult
	s, _ := json.Marshal(r.Result)
	err = json.Unmarshal(s, &data)
	if err != nil {
		return nil, err
	}
	return data, nil
}
