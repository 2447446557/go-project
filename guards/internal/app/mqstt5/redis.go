package mqstt5

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/rs/xid"
)

// 常量（与旧实现一致）
const (
	listName = "agentLatestData" // Redis 状态列表名
	listSize = 10                // 列表长度固定为 10
)

func jsonUnmarshal(b []byte, v interface{}) error { return json.Unmarshal(b, v) }

func formatDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// saveRedis 批量保存实时数据到 Redis，并按配置发送消息中心通知。
func (s *Service) saveRedis(ctx context.Context, redisData map[string][]*QueueItem) {
	// 运维项目：写最新数据时间戳（lst: 前缀）
	if s.opsEnabled {
		for k, batch := range redisData {
			info := strings.Split(k, "-")
			s.dataLastTime(ctx, batch, info[0], info[1])
		}
	}

	for k, batch := range redisData {
		info := strings.Split(k, "-")
		channel := info[0]
		project := info[1]
		version := info[2]
		for _, data := range batch {
			if err := s.saveRealData(ctx, channel, project, data.Data, time.Unix(0, data.Timestamp)); err != nil {
				continue
			}
			dataMap := map[string]interface{}{
				"version":   version,
				"channel":   channel,
				"data":      data.Data,
				"date":      formatDateTime(time.Unix(0, data.Timestamp)),
				"projectId": project,
			}
			// 数据状态变化时发送
			if s.cfg.Message.StatusEnable == 1 {
				if err := s.saveStatusList(ctx, channel, data.Data); err == nil {
					s.statusMessageSend(ctx, dataMap)
				}
			}
			// 落盘成功后发送数据
			if s.cfg.Message.DataEnable == 1 {
				msgTopic := fmt.Sprintf("bq:%v:%v", dataMap["projectId"], s.msgDataTopic)
				_ = s.msgClient.Pub(ctx, msgTopic, xid.New(), dataMap)
			}
		}
	}
}

// saveRealData 每个设备最新的实时数据：data:real:{channel}（可带项目前缀）。
func (s *Service) saveRealData(ctx context.Context, channel, projectId string, data map[string]interface{}, date time.Time) error {
	key := fmt.Sprintf("data:real:%v", channel)
	if s.RedisProjectEnabled() {
		key = fmt.Sprintf("data:%v:real:%v", projectId, channel)
	}
	data["time"] = date.Format("2006-01-02 15:04:05")
	if err := s.redis.Set(ctx, key, data, 0).Err(); err != nil {
		logx.S.Errorf("channel 为 %v 实时数据存入 Redis 错误, err: %v", channel, err)
		return err
	}
	return nil
}

// saveStatusList 将最新落盘成功的数据存入状态列表，只保留最新 10 条。
func (s *Service) saveStatusList(ctx context.Context, channel string, data map[string]interface{}) error {
	keys := make([]string, 0)
	if _, st := data["st"]; st {
		keys = append(keys, fmt.Sprintf("%v:st:%v", listName, channel))
	}
	if _, sc := data["sc"]; sc {
		keys = append(keys, fmt.Sprintf("%v:sc:%v", listName, channel))
	}
	if _, sf := data["sf"]; sf {
		keys = append(keys, fmt.Sprintf("%v:sf:%v", listName, channel))
	}
	for _, key := range keys {
		if err := s.redisMsg.LPush(ctx, key, data).Err(); err != nil {
			logx.S.Errorf("最新数据存入 Redis 错误, err: %v", err)
			return err
		}
		if err := s.redisMsg.LTrim(ctx, key, 0, listSize-1).Err(); err != nil {
			logx.S.Errorf("Redis 保持列表长度固定 %d 条数据错误", listSize)
			return err
		}
	}
	return nil
}

// compareStatus 将最新数据和 Redis 中上一条数据比较状态是否有改变。
// 返回 (上一条数据, 是否变化)。列表不足 2 条时视为变化。
func (s *Service) compareStatus(ctx context.Context, channel, param, value string) (map[string]interface{}, bool) {
	data := make(map[string]interface{})
	key := fmt.Sprintf("%v:%v:%v", listName, param, channel)
	list, err := s.redisMsg.LRange(ctx, key, 0, 10).Result()
	if err != nil {
		logx.S.Errorf("查询 Redis 中存储的上一条数据错误")
		return data, false
	}
	if len(list) <= 1 {
		return data, true
	}
	var prev map[string]interface{}
	if err := json.Unmarshal([]byte(list[1]), &prev); err != nil {
		return data, true
	}
	data = prev
	if fmt.Sprintf("%v", prev[param]) == value {
		return data, false
	}
	return data, true
}

// statusMessageSend 状态变化时发送消息中心通知。
func (s *Service) statusMessageSend(ctx context.Context, dataMap map[string]interface{}) bool {
	data := dataMap["data"].(map[string]interface{})
	status := make(map[string]string)
	for k, v := range data {
		if k == "st" || k == "sc" || k == "sf" {
			status[k] = fmt.Sprintf("%v", v)
		}
	}
	for k, v := range status {
		before, isChange := s.compareStatus(ctx, fmt.Sprintf("%v", dataMap["channel"]), k, v)
		if !isChange {
			continue
		}
		dataMap["beforeData"] = before
		topic := fmt.Sprintf("bq:%v:%v", dataMap["projectId"], s.msgChangeT[k])
		if err := s.msgClient.Pub(ctx, topic, xid.New(), dataMap); err != nil {
			logx.S.Errorf("发送 %v 状态变更消息失败 topic: %v, message: %v", k, topic, dataMap)
			return false
		}
		logx.S.Infof("发送 %v 状态变更消息 topic=%v, message=%v", k, topic, dataMap)
	}
	return true
}

// dataLastTime 运维项目：设备最新数据时间写入 Redis（lst: 前缀）。
func (s *Service) dataLastTime(ctx context.Context, batch []*QueueItem, channel, project string) {
	code, ok := s.opsCode[project]
	if !ok {
		logx.S.Warnf("项目id为 %v 的设备 %v 没有对应的运维项目id", project, channel)
		return
	}
	for _, item := range batch {
		ts := time.Unix(0, item.Timestamp)
		err := s.redis.MSet(ctx,
			fmt.Sprintf("lst:%v:%v_s", code, channel), ts.Format("2006-01-02 15:04:05.000"),
			fmt.Sprintf("lst:%v:%v", code, channel), time.Now().Format("2006-01-02 15:04:05.000"),
		).Err()
		if err != nil {
			logx.S.Errorf("设备 %v 最新数据写入 Redis 出错, err: %v", channel, err)
			continue
		}
	}
	logx.S.Debugf("设备 %v 最新数据写入 Redis 成功, data: %v", channel,
		time.Unix(0, batch[len(batch)-1].Timestamp).Format("2006-01-02 15:04:05.000"))
}
