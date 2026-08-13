package flow

import (
	"context"
	v1 "dirac/api/v1/flow"
	"dirac/internal/cmd"
	"github.com/gogf/gf/v2/util/gconv"
	"reflect"
	"testing"
)

func Test_sRealTimeData_ManualReadData(t *testing.T) {
	cmd.BaseInit(context.TODO())
	type args struct {
		ctx context.Context
		req *v1.ManualReadDataReq
	}
	var r *v1.ManualReadDataReq
	gconv.Scan([]byte(`{"databaseName":"dirac_79b0a888191608b5c217347676029b36_test","channel":"2520121040211042","sql":"","data":{"time":"2024-07-05 13:15:00","value":1625},"date":"2024-07-19 16:24:14","projectId":"79b0a888191608b5c217347676029b36"}
`), &r)
	tests := []struct {
		name    string
		args    args
		want    *v1.ManualReadDataRes
		wantErr bool
	}{
		{
			args: args{
				ctx: context.TODO(),
				req: r,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &sRealTimeData{}
			got, err := c.ManualReadData(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("ManualReadData() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ManualReadData() got = %v, want %v", got, tt.want)
			}
		})
	}
}
