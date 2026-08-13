package redb

import (
	"context"
	"github.com/go-redis/redis/v8"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	log "github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"strings"
)

var (
	ctx              = context.Background()
	rdb              *redis.Client
	KEY_redbInitTime = "ZHTK:redbInitTime"
	KEY_latestValue  = "ZHTK:latestValue"
	KEY_totalCount   = "ZHTK:totalCount"
)

// 初始化后台存储，redis
func InitRedb() error {
	_, err := g.Redis().LPush(ctx, KEY_redbInitTime, gtime.Now().String())
	if err != nil {
		log.Error(context.Background(), err)
	}
	return err
}

// 保存最新数据
func SaveLatest(channel, data, createTimeStr string) {
	//最新channel的数据，以hash结构存入redis。用来统计计算
	//key：ZHTK:latest
	//field：channel:value	value: createTimeStr:data	最新的数据
	//
	//field: channel:count	value: incr	每更新一次增加1
	//TODO: 扩展，按小时、日、月年进行分类汇总

	_, err := rdb.HSet(ctx, KEY_latestValue, channel, createTimeStr+":"+data).Result()
	if err != nil {
		log.Error(context.Background(), err)
	} else {
		// 设置成功
		cnt, err := rdb.HIncrBy(ctx, KEY_totalCount, channel, 1).Result()
		if err != nil {
			log.Error(context.Background(), err)
		} else {
			log.Debug(context.Background(), channel, "stt recordstotal :", cnt)
		}
	}
}

func SaveNetWorkData(topic string, data interface{}) {
	s := strings.Split(topic, "/")
	if len(s) != 2 {
		log.Error(context.Background(), "topic is invalid,name:", topic)
		return
	}
	_, err := rdb.HSet(ctx, s[0], s[1], data).Result()
	if err != nil {
		log.Errorf(context.Background(), "save info to redis failed.err:%v", err)
		return
	}
}
