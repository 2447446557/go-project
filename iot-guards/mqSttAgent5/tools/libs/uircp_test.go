package libs

import (
	"reflect"
	"testing"
	"time"
)

func TestEndcodeUircpSttString(t *testing.T) {
	type args struct {
		channel    string
		dataArr    map[string]interface{}
		createTime time.Time
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		// TODO: Add test cases.
		{
			name: "21002011001",
			args: args{
				channel: "21002011001",
				dataArr: map[string]interface{}{
					"st": 1,
					"te": 26.5,
				},
				createTime: time.Now(),
			},
		},
		{
			name: "21002011002",
			args: args{
				channel: "21002011002",
				dataArr: map[string]interface{}{
					"st": 1,
					"te": 26.2,
				},
				createTime: time.Now(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EndcodeUircpSttString(tt.args.channel, tt.args.dataArr, tt.args.createTime); got != tt.want {
				t.Errorf("EndcodeUircpSttString() = %s, want %v", got, tt.want)
			}
		})
	}
}

func TestDecodeUircpSttString(t *testing.T) {
	type args struct {
		dataSting string
	}
	tests := []struct {
		name  string
		args  args
		want  bool
		want1 []string
		want2 string
	}{
		{
			// e7e95d79
			args: args{
				dataSting: "bq00,stt:882310230143:ia,0;ib,0;ic,0;ep,0.29;value,0.29;ub,227;uc,226.8;ua,229.1;p,0;pf,0:1721926812707874642:e7e95d79",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1, got2 := DecodeUircpSttString(tt.args.dataSting)
			if got != tt.want {
				t.Errorf("DecodeUircpSttString() got = %v, want %v", got, tt.want)
			}
			if !reflect.DeepEqual(got1, tt.want1) {
				t.Errorf("DecodeUircpSttString() got1 = %v, want %v", got1, tt.want1)
			}
			if got2 != tt.want2 {
				t.Errorf("DecodeUircpSttString() got2 = %v, want %v", got2, tt.want2)
			}
		})
	}
}
