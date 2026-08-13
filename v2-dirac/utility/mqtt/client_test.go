package mqtt

import "testing"

func Test_processDeviceHeart(t *testing.T) {
	type args struct {
		topic string
		s     string
	}
	tests := []struct {
		name string
		args args
	}{
		{
			args: args{
				topic: "theme/device/heart/fAgent-hltx-camera/req",
				s:     `{"name":"海联天下-AI智能抄读","time":"1720504800"}`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			processDeviceHeart(tt.args.topic, tt.args.s)
		})
	}
}
