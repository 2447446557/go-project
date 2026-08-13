package redis

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

var (
	Enable        = false
	ProjectEnable = false
)

const (
	Cfg      = "message"
	ListName = "agentLatestData"
	ListSize = 10 // 列表长度固定为10
)

func Init(ctx context.Context) {
	enable, _ := g.Cfg().Get(ctx, "redis.enable")
	if enable.Int() == 1 {
		Enable = true
	}
	project, _ := g.Cfg().Get(ctx, "redis.projectEnable")
	if project.Int() == 1 {
		ProjectEnable = true
	}
}

func SaveRealData(ctx context.Context, channel string, projectId string, data map[string]interface{}, date *gtime.Time) error {
	// 每个设备最新的实时数据
	key := fmt.Sprintf("data:real:%v", channel)
	if ProjectEnable {
		key = fmt.Sprintf("data:%v:real:%v", projectId, channel)
	}
	data["time"] = date.Format("Y-m-d H:i:s")
	_, err := g.Redis().Set(ctx, key, data)
	if err != nil {
		glog.Errorf(ctx, "channel 为 %v 实时数据存入Redis错误, err: %v", channel, err.Error())
		return err
	}
	return nil
}

// 将最新落盘成功的数据存储到Redis中，只保留最新10条
func SaveRedis(ctx context.Context, channel string, data map[string]interface{}) error {
	// 存储数据判断状态变化
	keys := make([]string, 0)
	if _, st := data["st"]; st {
		keys = append(keys, fmt.Sprintf("%v:st:%v", ListName, channel))
	}
	if _, sc := data["sc"]; sc {
		keys = append(keys, fmt.Sprintf("%v:sc:%v", ListName, channel))
	}
	if _, sf := data["sf"]; sf {
		keys = append(keys, fmt.Sprintf("%v:sf:%v", ListName, channel))
	}
	// LPUSH写入Redis
	for _, key := range keys {
		_, err := g.Redis(Cfg).LPush(ctx, key, data)
		if err != nil {
			glog.Error(ctx, "最新数据存入Redis错误, err: ", err.Error())
			return err
		}
		// 保持列表长度固定10条数据
		if err = g.Redis(Cfg).LTrim(ctx, key, 0, ListSize-1); err != nil {
			glog.Error(ctx, "Redis保持列表长度固定10条数据错误")
			return err
		}
	}

	return nil
}

// 将最新落盘成功的数据和Redis中存储的上一条数据比较状态是否有改变
func CompareStatus(ctx context.Context, channel string, parma string, value string) (map[string]interface{}, bool) {
	// 取出Redis中最新的一条数据
	data := make(map[string]interface{})
	key := fmt.Sprintf("%v:%v:%v", ListName, parma, channel)
	list, err := g.Redis(Cfg).LRange(ctx, key, 0, 10)
	if err != nil {
		glog.Error(ctx, "查询Redis中存储的上一条数据错误")
		return data, false
	}
	listMap := gconv.Maps(list)

	if len(listMap) <= 1 {
		return data, true
	}
	data = listMap[1]
	if gconv.String(data[parma]) == value {
		return data, false
	}

	return data, true
}
