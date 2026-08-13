package message

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"testing"
)

func TestSaveRedis(t *testing.T) {
	// LPUSH写入Redis
	//channel := grand.Digits(16)
	key := fmt.Sprintf("%v:%v", RedisListName, "8243471842713711")
	t.Log("key:", key)

	data := g.Map{"st": 1, "te": 25.25}
	_, err := g.Redis("message").LPush(ctx, key, data)
	if err != nil {
		t.Error("最新数据存入Redis错误")
	}
	// 保持列表长度固定10条数据
	if err = g.Redis("message").LTrim(ctx, key, 0, ListSize-1); err != nil {
		t.Error("最新数据存入Redis错误")
	}
}

func TestSaveRedisMap(t *testing.T) {
	// Set写入Redis
	//channel := "2024123100000006"
	channel := "testele0107"

	//data := g.Map{"st": 1, "sc": 1, "sf": 0, "fa_co": 0, "te": 22.1, "humidity": 123, "ps": 234.1, "time": gtime.Now().String()}
	data := g.Map{"st": 1, "sc": 1, "sf": 0, "fa_co": 0, "ep": 2000, "value": 2000, "ua": 234.1, "ub": 234.2, "uc": 234.3, "time": gtime.Now().String()}
	_, err := g.Redis().Set(ctx, fmt.Sprintf("data:real:%v", channel), data)
	if err != nil {
		t.Error("最新实时数据存入Redis错误")
	}
}

func TestCompareStatus(t *testing.T) {
	// 取出Redis中最新的一条数据
	key := RedisListName + ":8243471842713711"
	list, err := g.Redis(RedisCfg).LRange(ctx, key, 0, 0)
	if err != nil {
		glog.Error(ctx, "查询Redis最新数据错误")
	}
	data := gconv.Maps(list)
	glog.Info(ctx, "data:", data)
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
