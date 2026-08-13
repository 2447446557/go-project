package device

import (
	"testing"
)

func TestRespMessage_sendToMqtt(t *testing.T) {
	type fields struct {
		CommName string
		CommType string
		CollName string
		NodeName string
		Channel  string
		Send     []byte
	}
	type args struct {
		msg string
	}
	tests := []struct {
		name   string
		fields fields
		args   args
	}{
		{
			args: args{
				msg: "这是错误信息",
			},
			fields: fields{
				CommName: "通讯名称",
				CollName: "采集名称",
				CommType: "通讯类型",
				Channel:  "channel_id",
				Send:     []byte(`10010101010101010`),
				NodeName: "设备节点--01",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &RespMessage{
				CommName: tt.fields.CommName,
				CommType: tt.fields.CommType,
				CollName: tt.fields.CollName,
				NodeName: tt.fields.NodeName,
				Channel:  tt.fields.Channel,
				Send:     tt.fields.Send,
			}
			r.sendToMqtt(nil, tt.args.msg)
		})
	}
}
