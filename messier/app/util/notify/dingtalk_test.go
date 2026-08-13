package notify

import "testing"

func TestSendMessageToDingTalk(t *testing.T) {
	type args struct {
		accessToken string
		title       string
		content     string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			args: args{
				accessToken: "e68890e61179ac2caccb515a23cea3bd28a903f5685518b0945dec34722f7912",
				title:       "1",
				content:     "通知测试-111",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SendMessageToDingTalk(tt.args.accessToken, tt.args.title, tt.args.content); got != tt.want {
				t.Errorf("SendMessageToDingTalk() = %v, want %v", got, tt.want)
			}
		})
	}
}
