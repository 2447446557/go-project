package flow

import (
	"fmt"
	"strings"
	"testing"
)

func TestC(t *testing.T) {
	a := []string{
		"pi_mode,支持的模式,int32,1/1",
		"pi_ln,叶片数量,int32,1/1",
		"pi_cool_down,制冷温度下限,double,1/1",
		"pi_cool_up,制冷温度上限,double,1/1",
		"pi_heart_down,制热温度上限,double,1/1",
		"pi_heart_up,制热温度下限,double,1/1",
		"conn,连接状态,int,1/1",
		"comm,通讯状态,int,1/1",
		"st,设备状态,int,1/1",
		"direction,风向,int,1/1",
		"fc,风速,int,1/1",
		"md,运行模式,int,1/1",
		"ste,设定温度,double,1/1",
		"te,实时温度,double,1/1",
		"ab_code,异常代码,string,1/1",
		"err,故障,int,1/1",
		"alm,告警,int,1/1",
		"err_temp_sensor,内机温度传感器异常,int,1/1"}

	for i, s := range a {
		q := strings.Split(s, ",")
		// fmt.Println(fmt.Sprintf(`AddVariable(%d,"%s","%s","%s","%s",true,""),`, i, q[0], q[1], q[2], q[3]))
		//if i == 0 {
		//	fmt.Printf("if (step == %d) -- %v\n", i, q[1])
		//} else {
		//	fmt.Printf("elseif (step == %d) -- %v\n", i, q[1])
		//}
		//fmt.Printf("then\n")
		fmt.Println(fmt.Sprintf(`variable[0] = AppendVariable(%v,"%v","%v",%v,data)`, i, q[0], q[1], q[2]))

	}
	fmt.Println("end")
}
