package sunraise

import (
	"context"
	"github.com/gogf/gf/v2/os/gtime"
	"reflect"
	"testing"
)

func TestGetSunRiseAndSunset(t *testing.T) {
	type args struct {
		ctx  context.Context
		time *gtime.Time
	}
	tests := []struct {
		name    string
		args    args
		want    *Sun
		wantErr bool
	}{
		{
			args: args{
				ctx:  context.TODO(),
				time: gtime.Now(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := GetSunRiseAndSunset(tt.args.ctx, tt.args.time)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetSunRiseAndSunset() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetSunRiseAndSunset() got = %v, want %v", got, tt.want)
			}
		})
	}
}
