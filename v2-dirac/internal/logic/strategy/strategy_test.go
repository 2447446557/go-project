package strategy

import (
	"context"
	v1 "dirac/api/v1/strategy"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/google/uuid"
	"reflect"
	"testing"
)

func Test_sStrategy_StrategySet(t *testing.T) {
	type args struct {
		ctx context.Context
		req *v1.StrategySetReq
	}
	tests := []struct {
		name    string
		args    args
		wantRes *v1.StrategySetRes
		wantErr bool
	}{
		{
			name: "完整的一个",
			args: args{
				ctx: context.Background(),
				req: &v1.StrategySetReq{
					StrategyId:    uuid.NewString(),
					Name:          "micn的测试",
					ExecutionTime: "2025-11-01",
					PlanStart:     "2025-11-01",
					PlanEnd:       "2025-11-30",
					Param:         "[{\"cmd\":setFd,\"value\":\"\"}]",
					RepeatMode:    6,
					PlanFrequency: "",
					DayTimeList:   []*v1.DayTimeList{},
					Conditions: &v1.StrategyCondition{
						Preconditions: []*v1.Preconditions{
							{
								ChannelId:     "245001001",
								Param:         "st",
								ParamValLeft:  "2",
								ParamValRight: "4",
								Operator:      ">=",
							},
						},
						ExecuteFrequency: 30,
					},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &sStrategy{}
			gotRes, err := s.StrategySet(tt.args.ctx, tt.args.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("StrategySet() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotRes, tt.wantRes) {
				t.Errorf("StrategySet() gotRes = %v, want %v", gotRes, tt.wantRes)
			}
		})
	}
}
