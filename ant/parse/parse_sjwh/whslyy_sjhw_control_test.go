package parse_sjwh

import (
	"context"
	"testing"
)

func Test_getThingsBoardToken(t *testing.T) {
	type args struct {
		ctx context.Context
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getThingsBoardToken(tt.args.ctx, 5)
			if (err != nil) != tt.wantErr {
				t.Errorf("getThingsBoardToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("getThingsBoardToken() got = %v, want %v", got, tt.want)
			}
		})
	}
}
