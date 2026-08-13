package pid

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/redis/go-redis/v9"
)

// CurrentTemp 当前温度与时间。
type CurrentTemp struct {
	Temp float64
	Time time.Time
}

// Valve 阀门控制器：InputChannel 读过程量，OutputChannel 写控制输出。
type Valve struct {
	InputChannel  string
	OutputChannel string
	redisCli      *redis.Client
}

// NewValve 创建阀门控制器。
func NewValve(input, output string, cli *redis.Client) *Valve {
	return &Valve{InputChannel: input, OutputChannel: output, redisCli: cli}
}

// GetByChannel 读取 Redis 中的 "k,v;k,v" 数据。
func (v *Valve) GetByChannel(channelID string) (map[string]interface{}, error) {
	res, err := v.redisCli.Get(context.Background(), channelID).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		logx.S.Errorf("acquire info from redis failed, channel_id: %v, err: %v", channelID, err)
		return nil, fmt.Errorf("redis server failed")
	}
	strs := strings.Split(res, ";")
	out := map[string]interface{}{}
	for _, s := range strs {
		if s == "" {
			continue
		}
		kv := strings.Split(s, ",")
		if len(kv) >= 2 {
			out[kv[0]] = kv[1]
		}
	}
	return out, nil
}

// SaveSimpleToRedis 保存简单值。
func (v *Valve) SaveSimpleToRedis(channelID string, data interface{}) error {
	if err := v.redisCli.Set(context.Background(), channelID, data, 0).Err(); err != nil {
		logx.S.Errorf("save info to redis failed, err: %v", err)
		return fmt.Errorf("redis server failed")
	}
	return nil
}

// Get 获取最新温度和时间。
func (v *Valve) Get() (*CurrentTemp, error) {
	data, err := v.GetByChannel(v.InputChannel)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("not found any redis data, channel: %v", v.InputChannel)
	}
	if data["te"] == nil {
		return nil, fmt.Errorf("get redis info failed, data te not found, channel: %v", v.InputChannel)
	}
	if data["time"] == nil {
		_ = rand.Intn(10)
		return nil, fmt.Errorf("get redis info failed, data time not found, channel: %v", v.InputChannel)
	}
	temp, _ := strconv.ParseFloat(fmt.Sprintf("%v", data["te"]), 64)
	tm, err := time.Parse("2006-01-02 15:04:05", fmt.Sprintf("%v", data["time"]))
	if err != nil {
		tm = time.Now()
	}
	return &CurrentTemp{Temp: temp, Time: tm}, nil
}

// Put 控制输出处理：在输出 channel 的 od 值上累加，限幅后保存。
func (v *Valve) Put(value float64) error {
	logx.S.Infof("control scale: %v", value)
	channel := v.OutputChannel

	data, err := v.GetByChannel(channel)
	if err != nil {
		return err
	}

	// 在上次的基础上累加
	var curValue float64
	if data != nil && data["od"] != nil {
		curValue, _ = strconv.ParseFloat(fmt.Sprintf("%v", data["od"]), 64)
	} else {
		return fmt.Errorf("get redis info failed, data od not found")
	}
	curValue += value
	if curValue > maxOutput {
		curValue = maxOutput
	}
	if curValue < minOutput {
		curValue = minOutput
	}
	logx.S.Infof("control new value: %v", curValue)
	return v.SaveSimpleToRedis("pid_out_"+channel, curValue)
}
