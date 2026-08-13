package parse_gzyh

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"strconv"
)

type Data struct {
	Mac     string `json:"mac"`
	Payload string `json:"payload"`
	Oper    string `json:"oper"`
	Batch   string `json:"batch"`
	Channel string `json:"-"`
	Version string `json:"-"`
	Operate string `json:"-"`
}

type PropertyValue struct {
	Value          interface{}
	LastUpdateTime *gtime.Time
}

type Property struct {
	Value []*PropertyValue
	Name  string
	Flag  string
}

// Process 接收广州亚禾的数据并做相关处理
func Process(ctx context.Context, payload []byte) (bool, string, []byte) {
	// 1 解析数据
	data := getPayloadData(ctx, payload)
	if data == nil {
		return false, "", payload
	}

	if data.Payload == "" {
		return false, data.Operate, payload
	}

	if data.Operate == "write" {
		payload = gconv.Bytes(fmt.Sprintf(`{"channelId":"%v","recordId":"%v"}`, data.Channel, data.Batch))
		return true, data.Operate, payload
	} else if data.Operate != "read" {
		return false, data.Operate, payload
	}

	// 2 保存数据
	responsePayload, finish := processPayload(ctx, data)
	return finish, data.Operate, responsePayload
}

func processPayload(ctx context.Context, data *Data) ([]byte, bool) {
	var (
		finish  bool
		payload []byte
	)
	switch data.Version {
	case "AC360-220V", "AC360S", "AC360-380V":
		payload, finish = doProcessAC360(ctx, data)
	case "ACLINK":
		payload, finish = doProcessACLINK(ctx, data)
	case "ACSmartSocket":
		payload, finish = doProcessACSmartSocket(ctx, data)
	case "SS360":
		payload, finish = doProcessACSS360(ctx, data)
	}
	return payload, finish
}

func getDec(d string) int {
	n, _ := strconv.ParseUint(d, 16, 32)
	return int(n)
}

func getBytes(s string) []byte {
	res := make([]byte, 0, len(s)/2)
	for i := 0; i < len(s)-1; i = i + 2 {
		n, _ := strconv.ParseUint(fmt.Sprintf("%v", s[i:i+2]), 16, 32)
		res = append(res, byte(n))
	}
	return res
}

func SaveTwoDecimal(n int, f float64) float64 {
	s := "%." + fmt.Sprintf("%df", n)
	v, _ := strconv.ParseFloat(fmt.Sprintf(s, f), 64)
	return v
}
