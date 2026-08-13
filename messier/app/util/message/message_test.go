package message

import (
	"context"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"testing"
)

func TestSub(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				ctx: context.TODO(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			Sub(tt.args.ctx)
		})
	}
	select {}
}

func TestPub(t *testing.T) {
	type args struct {
		ctx         context.Context
		channel     string
		messageData interface{}
		messageId   string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{
				ctx:         context.TODO(),
				messageId:   "123",
				channel:     "bq:updNetwork:987654",
				messageData: `{"ip":"10.253.253.2","mask":"255.255.255.0","gateway":"10.253.253.1"}`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Pub(tt.args.ctx, tt.args.channel, tt.args.messageId, tt.args.messageId); (err != nil) != tt.wantErr {
				t.Errorf("Pub() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSubDataTest(t *testing.T) {
	//iot.Init(context.Background())
	data := &SubData{
		Timestamp:    1718343907009,
		Crc:          "db79d6",
		MessageId:    "1801491032966246401",
		MessageTopic: "bq:dataTest:qwertyuiop",
		Data: map[string]interface{}{
			"addressIp":        "2",
			"baud":             "9600",
			"collectParam":     "",
			"dataBit":          "8",
			"offset":           0,
			"parityBit":        "O",
			"pluginId":         "5124c9be4b5d25a1f88973f94c88aec3",
			"pluginType":       "ters_js_t8600",
			"devicePluginType": "1-1",
			"projectCode":      "",
			"serialPorts":      "/dev/ttyAMA2",
			"sn":               "qwertyuiop",
			"stopBit":          "1",
		},
	}

	// 查找对应脚本进行一次采集
	resData := g.Map{
		"collectResult": "",
		"message":       data.Data,
		"messageId":     data.MessageId,
		"status":        0,
	}
	collectRes, err := CollectionDeal(data)
	if err != nil {
		resData["status"] = 1
		glog.Error("err:", err)
	} else {
		resData["collectResult"] = collectRes
	}
	// 采集结果通过api回传
	//header := g.Map{
	//	"apiKey":       ApiKey,
	//	"apiSecret":    ApiSecret,
	//	"Content-Type": "application/json",
	//}
	//_, err = remote.HTTPPost(URI+ApiTestData, resData, header)
	//if err != nil {
	//	glog.Error(err)
	//}
}
