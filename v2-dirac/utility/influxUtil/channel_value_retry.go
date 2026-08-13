package influxUtil

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
)

const (
	defaultChannelValueRetryMaxAttempts = 5
	defaultChannelValueRetryIntervalSec = 60
	defaultChannelValueRetryCron        = "@every 1m"
)

// ChannelValueRetryTask 抄表月表汇聚失败后的重试任务。
type ChannelValueRetryTask struct {
	Channel   string
	Start     *gtime.Time
	End       *gtime.Time
	ProjectId string
	Attempts  int
	NextRun   time.Time
	LastError string
}

type channelValueRetryConfig struct {
	Enable          bool
	Cron            string
	MaxAttempts     int
	IntervalSeconds int
}

var (
	channelValueRetryMu    sync.Mutex
	channelValueRetryQueue = make(map[string]*ChannelValueRetryTask)
	channelValueRetryCfg   = channelValueRetryConfig{
		Enable:          true,
		Cron:            defaultChannelValueRetryCron,
		MaxAttempts:     defaultChannelValueRetryMaxAttempts,
		IntervalSeconds: defaultChannelValueRetryIntervalSec,
	}
	channelValueRetryCfgOnce sync.Once
)

func loadChannelValueRetryConfig(ctx context.Context) {
	channelValueRetryCfgOnce.Do(func() {
		cfgVar, err := g.Cfg().Get(ctx, "channelValueRetry")
		if err != nil || cfgVar == nil || cfgVar.IsNil() {
			return
		}
		var cfg channelValueRetryConfig
		if err = cfgVar.Scan(&cfg); err != nil {
			glog.Errorf(ctx, "channel_value retry config scan failed: %v", err)
			return
		}
		if cfg.Cron == "" {
			cfg.Cron = defaultChannelValueRetryCron
		}
		if cfg.MaxAttempts <= 0 {
			cfg.MaxAttempts = defaultChannelValueRetryMaxAttempts
		}
		if cfg.IntervalSeconds <= 0 {
			cfg.IntervalSeconds = defaultChannelValueRetryIntervalSec
		}
		channelValueRetryCfg.Enable = true
		if m := cfgVar.Map(); m != nil {
			if _, ok := m["enable"]; ok {
				channelValueRetryCfg.Enable = cfg.Enable
			}
		}
		channelValueRetryCfg.Cron = cfg.Cron
		channelValueRetryCfg.MaxAttempts = cfg.MaxAttempts
		channelValueRetryCfg.IntervalSeconds = cfg.IntervalSeconds
	})
}

// ChannelValueRetryCron 返回重试定时表达式。
func ChannelValueRetryCron(ctx context.Context) string {
	loadChannelValueRetryConfig(ctx)
	return channelValueRetryCfg.Cron
}

// ChannelValueRetryEnabled 是否开启月表汇聚重试。
func ChannelValueRetryEnabled(ctx context.Context) bool {
	loadChannelValueRetryConfig(ctx)
	return channelValueRetryCfg.Enable
}

func channelValueRetryKey(channel string, start, end *gtime.Time) string {
	return fmt.Sprintf("%s|%s|%s", channel, start.Format("Y-m-d H:i:s"), end.Format("Y-m-d H:i:s"))
}

func cloneGTime(t *gtime.Time) *gtime.Time {
	if t == nil {
		return nil
	}
	return gtime.New(t.Time)
}

// EnqueueChannelValueRetry 将失败的月表汇聚任务放入重试队列（同 channel+时间段去重）。
func EnqueueChannelValueRetry(ctx context.Context, channel string, start, end *gtime.Time, projectId, lastErr string) {
	if !ChannelValueRetryEnabled(ctx) || start == nil || end == nil || channel == "" {
		return
	}
	key := channelValueRetryKey(channel, start, end)
	now := time.Now()
	interval := time.Duration(channelValueRetryCfg.IntervalSeconds) * time.Second

	channelValueRetryMu.Lock()
	defer channelValueRetryMu.Unlock()
	if task, ok := channelValueRetryQueue[key]; ok {
		task.LastError = lastErr
		task.ProjectId = projectId
		if task.NextRun.Before(now) {
			task.NextRun = now.Add(interval)
		}
		glog.Warningf(ctx, "channel_value retry already queued, key=%s attempts=%d/%d lastErr=%s", key, task.Attempts, channelValueRetryCfg.MaxAttempts, lastErr)
		return
	}
	channelValueRetryQueue[key] = &ChannelValueRetryTask{
		Channel:   channel,
		Start:     cloneGTime(start),
		End:       cloneGTime(end),
		ProjectId: projectId,
		Attempts:  0,
		NextRun:   now.Add(interval),
		LastError: lastErr,
	}
	glog.Warningf(ctx, "channel_value retry enqueued, channel=%s start=%v end=%v projectId=%s err=%s", channel, start, end, projectId, lastErr)
}

// AsyncCreateChannelValue 异步执行月表汇聚，失败则入重试队列。
func AsyncCreateChannelValue(ctx context.Context, channel string, start, end *gtime.Time, projectId string) {
	if channel == "" || start == nil || end == nil {
		glog.Errorf(ctx, "channel_value async skipped, invalid args, channel=%s startNil=%v endNil=%v projectId=%s", channel, start == nil, end == nil, projectId)
		return
	}
	// 拷贝时间，避免调用方后续修改 start/end 影响异步任务
	startCopy := cloneGTime(start)
	endCopy := cloneGTime(end)
	go func() {
		bg := context.Background()
		if err := CreateChannelValue(bg, channel, startCopy, endCopy, projectId); err != nil {
			glog.Errorf(bg, "channel_value async failed, will retry, channel=%s start=%v end=%v projectId=%s err=%v", channel, startCopy, endCopy, projectId, err)
			EnqueueChannelValueRetry(bg, channel, startCopy, endCopy, projectId, err.Error())
		}
	}()
}

// ProcessChannelValueRetries 定时处理到期的月表汇聚重试任务。
func ProcessChannelValueRetries(ctx context.Context) {
	if !ChannelValueRetryEnabled(ctx) {
		return
	}
	now := time.Now()
	interval := time.Duration(channelValueRetryCfg.IntervalSeconds) * time.Second
	maxAttempts := channelValueRetryCfg.MaxAttempts

	type dueItem struct {
		key  string
		task ChannelValueRetryTask
	}

	channelValueRetryMu.Lock()
	due := make([]dueItem, 0)
	for k, task := range channelValueRetryQueue {
		if !task.NextRun.After(now) {
			// 先移出队列，避免并发重复执行同一任务
			item := dueItem{key: k, task: *task}
			item.task.Start = cloneGTime(task.Start)
			item.task.End = cloneGTime(task.End)
			due = append(due, item)
			delete(channelValueRetryQueue, k)
		}
	}
	channelValueRetryMu.Unlock()

	for _, item := range due {
		task := item.task
		err := CreateChannelValue(ctx, task.Channel, task.Start, task.End, task.ProjectId)
		if err == nil {
			glog.Infof(ctx, "channel_value retry success, channel=%s start=%v end=%v attempts=%d", task.Channel, task.Start, task.End, task.Attempts+1)
			continue
		}
		task.Attempts++
		task.LastError = err.Error()
		if task.Attempts >= maxAttempts {
			glog.Errorf(ctx, "channel_value retry exhausted, need manual check, channel=%s start=%v end=%v projectId=%s attempts=%d lastErr=%s",
				task.Channel, task.Start, task.End, task.ProjectId, task.Attempts, err.Error())
			continue
		}
		task.NextRun = time.Now().Add(interval * time.Duration(task.Attempts))
		channelValueRetryMu.Lock()
		// 若期间又有相同 key 入队，保留已有队列项并刷新错误信息
		if exist, ok := channelValueRetryQueue[item.key]; ok {
			exist.LastError = task.LastError
			if exist.Attempts < task.Attempts {
				exist.Attempts = task.Attempts
				exist.NextRun = task.NextRun
			}
		} else {
			copied := task
			copied.Start = cloneGTime(task.Start)
			copied.End = cloneGTime(task.End)
			channelValueRetryQueue[item.key] = &copied
		}
		channelValueRetryMu.Unlock()
		glog.Warningf(ctx, "channel_value retry failed, will retry later, channel=%s start=%v end=%v attempts=%d/%d nextRun=%v err=%v",
			task.Channel, task.Start, task.End, task.Attempts, maxAttempts, task.NextRun, err)
	}
}
