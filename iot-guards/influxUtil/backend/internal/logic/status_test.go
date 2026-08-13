package logic

import (
	"context"
	"influxUtil/api/iflux"
	"influxUtil/internal/cmd/base"
	"testing"
)

func TestInsert(t *testing.T) {
	base.BaseInit(context.TODO())
	type args struct {
		ctx context.Context
		req *iflux.InsertReq
	}
	data := []*iflux.InsertReq{
		{
			Channel: "2520121240010027", // 1 号机组
			Param:   getRa(1, 1),
		}, {
			Channel: "2520121240010028", // 2 号机组
			Param:   getRa(0, 1),
		}, {
			Channel: "2520121240010029", // 3 号机组
			Param:   getRa(9000, 1),
		},
		{
			Channel: "2520121240020030", // 大系统 1号冷冻泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020031", // 大系统 2号冷冻泵
			Param:   getPump(1, 1),
		}, {
			Channel: "2520121240020032", // 大系统 3号冷冻泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020035", // 大系统 1号冷却泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020036", // 大系统 2号冷却泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020037", // 大系统 3号冷却泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020033", // 小系统 1号冷冻泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020034", // 小系统 2号冷冻泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020038", // 小系统 1号冷却泵
			Param:   getPump(1, 0),
		}, {
			Channel: "2520121240020039", // 小系统 2号冷却泵
			Param:   getPump(1, 0),
		},
		{
			Channel: "2520121240030087", // 大系统 冷却塔 1号 风机
			Param:   getCT(1, 0),
		}, {
			Channel: "2520121240030088", // 大系统 冷却塔 2号 风机
			Param:   getCT(0, 0),
		}, {
			Channel: "2520121240030089", // 大系统 冷却塔 3号 风机
			Param:   getCT(1, 1),
		}, {
			Channel: "2520121240030090", // 大系统 冷却塔 4号 风机
			Param:   getCT(1, 0),
		}, {
			Channel: "2520121240030091", // 大系统 冷却塔 4号 风机
			Param:   getCT(1, 0),
		},
	}

	var tests []struct {
		name    string
		args    args
		wantErr bool
	}

	for _, v := range data {
		tests = append(tests, struct {
			name    string
			args    args
			wantErr bool
		}{args: args{
			ctx: context.TODO(),
			req: v,
		},
		})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Insert(tt.args.ctx, tt.args.req); (err != nil) != tt.wantErr {
				t.Errorf("insert() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func getCT(i int, a float64) map[string]interface{} {
	return map[string]interface{}{
		"alm_": a,
		"f":    50.0,
		"fw":   300.0,
		"i":    1.25,
		"p":    10.0,
		"rt":   100.0,
		"st":   i,     //st:0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
		"u":    220.5, //u:电压
	}
}

func getPump(i int, a float64) map[string]interface{} {
	return map[string]interface{}{
		"alm_": a,
		"f":    50.0,
		"fw":   300.0,
		"i":    1.25,
		"p":    10.0,
		"rt":   100.0,
		"st":   i,     //st:0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
		"u":    220.5, //u:电压
	}
}

func getRa(i int, md float64) map[string]interface{} {

	return map[string]interface{}{
		"alm_":   0.0, //alm_:报警状态
		"cdll":   float64(10),
		"cdul":   float64(30),
		"cop":    32.5,
		"cprst1": i,
		"cprst2": i,
		"crp_":   100.0,
		"crt_":   -12.0,
		"deml_":  1000.2,
		"ecdp":   200.0,
		"ecdw":   32.5,
		"ecdw_":  10.2,
		"ecp":    100.2,
		"ecw":    30.0, //ecw:冷冻入口温度(温度传感器)
		"ecw_":   10.0, //:冷冻入口温度(Modbus 通讯读)
		"erp_":   20.0,
		"ert_":   109.6, //ert_:蒸发温度
		"kw_":    99.9,  //kw_:电机功率百分比
		"lcdp":   1.0,   //lcdp:冷却水出口压力
		"lcdw":   2.0,   //lcdw:冷却水入口温度(温度传感器)
		"lcdw_":  3.0,   //lcdw_:冷却水出口温度
		"lcdwr_": 4.0,   //lcdwr_:制热复归温度
		"lcdws_": 5.0,   //lcdws_:制热设定温度
		"lcp":    6.0,   //lcp:冷冻水出口压力
		"lcw":    7.0,   //lcw:冷冻水出口温度(温度传感器)
		"lcw_":   8.0,   //lcw_:冷冻水出口温度(Modbus 通讯读)
		"lcwr_":  9.0,   //lcwr_:制冷复归温度
		"lcws_":  10.0,  //lcws_:制冷设定温度
		"md":     md,    //md:工作模式 0 制冷 1制热
		"md_":    md,    //md_:运行模式
		"p":      13.0,  //p:功率
		"rt":     100.0, //rt:运行时间
		"rt_":    101.0, //rt_:运行时间
		"sc":     1.0,   //sc:通讯状态
		"st":     i,     //st:0：停止；1：正常；1000运行；1010智能运行；1011智能高速；1012智能低速；1020人工运行；1021人工高速；1022人工低速；2000故障；2010智能高速热继故障；2011智能低速热继故障；2020人工高速热继故障；2021人工低速热继故障；2030变频故障；2040软启故障；2051关故障；2052开故障；9000停用
		"st_":    1.0,   //st_:运行状态
		"the":    200.0, //the:平均运行电流
	}
}
