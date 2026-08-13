package message

import (
	"context"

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
			//Sub(tt.args.ctx)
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
