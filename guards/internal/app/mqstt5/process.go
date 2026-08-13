package mqstt5

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/baiqingenergy/guards/internal/pkg/mysqlx"
	"github.com/baiqingenergy/guards/internal/pkg/uircp"
	influx "github.com/influxdata/influxdb1-client/v2"
	"github.com/rs/xid"
)

// DeviceQueue 设备级别队列。
type DeviceQueue struct {
	mu      sync.Mutex
	items   []*QueueItem
	info    []*mysqlx.Info
	channel string
	version string
	project string
}

// QueueItem 队列项，包含数据与时间戳（UnixNano）。
type QueueItem struct {
	Data      map[string]interface{}
	Timestamp int64 // unix nano
}

// QueueManager 全局设备队列管理器，定时批量落盘。
type QueueManager struct {
	s           *Service
	deviceQueues map[string]*DeviceQueue
	globalMu     sync.RWMutex
	batchEvery  time.Duration
	stopCh      chan struct{}
	started     bool
}

// NewQueueManager 创建队列管理器。
func NewQueueManager(s *Service) *QueueManager {
	return &QueueManager{
		s:            s,
		deviceQueues: make(map[string]*DeviceQueue),
		batchEvery:   s.cfg.BatchInterval(),
		stopCh:       make(chan struct{}),
	}
}

// Start 启动定时批量落盘循环。
func (qm *QueueManager) Start(ctx context.Context) {
	if qm.started {
		return
	}
	qm.started = true
	go func() {
		ticker := time.NewTicker(qm.batchEvery)
		defer ticker.Stop()
		for {
			select {
			case <-qm.stopCh:
				return
			case <-ticker.C:
				qm.processBatch(ctx)
			}
		}
	}()
}

// Stop 停止批量落盘循环。
func (qm *QueueManager) Stop() {
	select {
	case <-qm.stopCh:
	default:
		close(qm.stopCh)
	}
}

// Enqueue 添加数据到指定设备队列。
func (qm *QueueManager) Enqueue(data map[string]interface{}, message map[string]string, info *mysqlx.Info) {
	qm.globalMu.RLock()
	queue, exists := qm.deviceQueues[message["channel"]]
	qm.globalMu.RUnlock()

	if !exists {
		queue = &DeviceQueue{
			channel: message["channel"],
			version: message["version"],
			project: message["projectId"],
			items:   make([]*QueueItem, 0),
			info:    make([]*mysqlx.Info, 0),
		}
		qm.globalMu.Lock()
		qm.deviceQueues[message["channel"]] = queue
		qm.globalMu.Unlock()
	}

	queue.mu.Lock()
	queue.items = append(queue.items, &QueueItem{
		Data:      data,
		Timestamp: parseNano(message["date"]),
	})
	queue.info = append(queue.info, info)
	queue.mu.Unlock()
}

func parseNano(s string) int64 {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return time.Now().UnixNano()
	}
	return n
}

// processBatch 定时批量处理器：按设备队列取批，写 Influx 1.x / 3.x，失败落 MySQL。
func (qm *QueueManager) processBatch(ctx context.Context) {
	s := qm.s
	start := time.Now()
	count := 0
	num := 0
	projectPoints := make(map[string][]*influx.Point)
	projectPoints3 := make(map[string][]*influxdb3.Point)
	redisData := make(map[string][]*QueueItem)
	infos := make([]*mysqlx.Info, 0)
	lastTime := time.Now().AddDate(0, 0, -1)

	qm.globalMu.RLock()
	for _, queue := range qm.deviceQueues {
		points := make([]*influx.Point, 0)
		points3 := make([]*influxdb3.Point, 0)

		queue.mu.Lock()
		batch := make([]*QueueItem, len(queue.items))
		if len(queue.items) > 0 {
			copy(batch, queue.items)
			queue.items = queue.items[:0]
		}
		if len(queue.info) > 0 {
			infos = append(infos, queue.info...)
			queue.info = queue.info[:0]
		}
		queue.mu.Unlock()

		if len(batch) > 0 {
			// 按时间戳排序
			sort.Slice(batch, func(i, j int) bool {
				return batch[i].Timestamp < batch[j].Timestamp
			})
			if last := batch[len(batch)-1]; last.Timestamp > lastTime.UnixNano() {
				lastTime = time.Unix(0, last.Timestamp)
			}

			// 批量落盘数据（供 Redis 使用）
			data := fmt.Sprintf("%v-%v-%v", queue.channel, queue.project, queue.version)
			redisData[data] = make([]*QueueItem, len(batch))

			// InfluxDB 1.x 数据点
			if s.cfg.Flux.Enable && s.flux.ClientIsExit() {
				for _, item := range batch {
					pt, err := influx.NewPoint(queue.channel, map[string]string{}, item.Data, time.Unix(0, item.Timestamp).UTC())
					if err != nil {
						logx.S.Errorf("channel: %v, data: %v, influx NewPoint err: %v", queue.channel, item.Data, err)
						continue
					}
					points = append(points, pt)
				}
			}

			// InfluxDB 3.x 数据点
			if s.flux3 != nil && s.flux3.ClientIsExit() {
				for _, item := range batch {
					pt := influxdb3.NewPoint(queue.channel, map[string]string{}, item.Data, time.Unix(0, item.Timestamp).UTC())
					points3 = append(points3, pt)
				}
			}

			copy(redisData[data], batch)
			count++
			num += len(batch)
		}
		if len(points) != 0 {
			projectPoints[queue.project] = append(projectPoints[queue.project], points...)
		}
		if len(points3) != 0 {
			projectPoints3[queue.project] = append(projectPoints3[queue.project], points3...)
		}
	}
	qm.globalMu.RUnlock()

	fluxOK := s.flux != nil && s.cfg.Flux.Enable && s.flux.ClientIsExit() && len(projectPoints) != 0
	flux3OK := s.flux3 != nil && s.flux3.ClientIsExit() && len(projectPoints3) != 0

	// 写入 InfluxDB 1.x（按项目映射数据库）
	for project, points := range projectPoints {
		if s.flux == nil {
			break
		}
		db := s.cfg.Flux.Dbname
		if s.projEnable {
			if v, ok := s.projDB[project]; ok && v != "" {
				db = v
			}
		}
		if err := s.flux.WritePoints(points, db); err != nil {
			logx.S.Errorf("flux write db %s error, err: %v", db, err)
		}
		// 备份库同步
		if s.bakFlux != nil && s.bakFlux.ClientIsExit() {
			if err := s.bakFlux.WritePoints(points, db); err != nil {
				logx.S.Errorf("flux bak write db %s error, err: %v", db, err)
			}
		}
	}

	// 写入 InfluxDB 3.x
	for project, points := range projectPoints3 {
		var err error
		if db, ok := s.projDB[project]; s.projEnable && ok && db != "" {
			err = s.flux3.WritePoints(ctx, points, db)
		} else {
			err = s.flux3.WritePoints(ctx, points)
		}
		if err != nil {
			logx.S.Errorf("influxdb3 write db error, err: %v", err)
		}
	}

	if fluxOK || flux3OK {
		logx.S.Infof("insert influx start time: %v, end time: %v, use time: %v s, count: %v, num: %v, lastTime: %v",
			start.Format("2006-01-02 15:04:05"), time.Now().Format("2006-01-02 15:04:05"),
			int(time.Since(start).Seconds()), count, num, lastTime.Format("2006-01-02 15:04:05"))
	} else if s.mysql != nil && len(infos) != 0 {
		// 落盘不可用时，失败消息留存 MySQL
		if err := s.mysql.BatchInsert(ctx, s.cfg.MySQL.Table, infos); err != nil {
			logx.S.Errorf("mysql insert error, err: %v", err)
		}
		logx.S.Infof("insert mysql start time: %v, count: %v, num: %v, lastTime: %v",
			start.Format("2006-01-02 15:04:05"), count, num, lastTime.Format("2006-01-02 15:04:05"))
	}

	if s.RedisEnabled() {
		s.saveRedis(ctx, redisData)
	}
}

// dataProcess MQTT 消息处理：按主题分发（gateWayServerStatus / offline / online / 默认 URICP）。
func (s *Service) dataProcess(ctx context.Context, topic string, payload []byte) {
	message := string(payload)
	switch strings.Split(topic, "/")[0] {
	case "gateWayServerStatus": // 网关服务状态（v2 废弃）
		ip := strings.Split(strings.Split(topic, "/")[1], ".")
		if len(ip) != 4 {
			logx.S.Warnf("ip addr invalid, ip: %v", strings.Split(topic, "/")[1])
		}
		channel := ip[2] + fmt.Sprintf("%03d", atoiSafe(ip[3])) + "000000"
		s.writePointByMap(ctx, channel, stringToMap(payload), fmt.Sprintf("%d", time.Now().UnixNano()))
	default:
		var data string
		messageInfo := make(map[string]string)
		if strings.Contains(topic, "offline") {
			// 设备离线
			msgArr := strings.Split(message, ":")
			if len(msgArr) < 4 {
				logx.S.Errorf("message %s 格式错误", message)
			}
			messageInfo["version"] = msgArr[0]
			messageInfo["projectId"] = msgArr[1]
			messageInfo["channel"] = msgArr[2]
			data = msgArr[3]

			if len(msgArr) >= 5 {
				messageInfo["date"] = msgArr[4]
			} else {
				messageInfo["date"] = fmt.Sprintf("%d", time.Now().UnixNano())
			}
		} else if strings.Contains(topic, "online") {
			// 上线只发消息不落盘
			msgArr := strings.Split(message, ":")
			if len(msgArr) < 4 {
				logx.S.Errorf("message %s 格式错误", message)
			}
			date := fmt.Sprintf("%d", time.Now().UnixNano())
			if len(msgArr) >= 5 {
				date = msgArr[4]
			}
			dataDeal := uircp.AnalysisSttDataString(msgArr[3])
			dataMap := map[string]interface{}{
				"version":   msgArr[0],
				"channel":   msgArr[2],
				"data":      dataDeal,
				"date":      formatDateTime(time.Unix(0, parseNano(date))),
				"projectId": msgArr[1],
			}
			if s.cfg.Message.DataEnable == 1 {
				s.msgClient.Pub(ctx, fmt.Sprintf("bq:%v:%v", msgArr[1], s.msgDataTopic), xid.New(), dataMap)
			}
			if s.cfg.Message.StatusEnable == 1 {
				s.statusMessageSend(ctx, dataMap)
			}
			return
		} else {
			ok, dataArray, err := uircp.DecodeSttString(message)
			if !ok {
				logx.S.Warnf("message: %v, err: %v", message, err)
				return
			}
			messageInfo["version"] = dataArray[0]
			messageInfo["channel"] = dataArray[1]
			data = dataArray[2]
			messageInfo["date"] = dataArray[3]
			if len(dataArray) > 5 {
				messageInfo["projectId"] = dataArray[1]
				messageInfo["channel"] = dataArray[2]
				data = dataArray[3]
				messageInfo["date"] = dataArray[4]
			}
		}
		if messageInfo["channel"] == "" {
			logx.S.Errorf("channel 为空, topic: %v, data: %v", topic, message)
		}
		if topic == "realTimeData" {
			messageInfo["projectId"] = "whsl"
		}
		// 校验字段都存在才写入
		fields := strings.Split(data, ";")
		for _, v := range fields {
			field := strings.Split(v, ",")
			if len(field) > 1 && field[1] == "" {
				logx.S.Warnf("flux write error, message: %v", messageInfo)
			}
		}
		dataDeal := uircp.AnalysisSttDataString(data)
		s.qm.Enqueue(dataDeal, messageInfo, &mysqlx.Info{Topic: topic, Message: message})
	}
}

// writePointByMap 单点写入 InfluxDB 1.x（含备份库），用于网关服务状态等直写场景。
func (s *Service) writePointByMap(ctx context.Context, channel string, data map[string]interface{}, createTimeStr string) {
	createTime, err := strconv.ParseInt(createTimeStr, 10, 64)
	if err != nil || createTime < 1000 {
		logx.S.Warnf("%v %v createTime < 1000", channel, data)
		return
	}
	if !s.cfg.Flux.Enable || !s.flux.ClientIsExit() {
		return
	}
	pt, err := influx.NewPoint(channel, map[string]string{}, data, time.Unix(0, createTime))
	if err != nil {
		logx.S.Errorf("flux write db error, channel: %v, err: %v", channel, err)
		return
	}
	if err = s.flux.WritePoint(pt, s.cfg.Flux.Dbname); err != nil {
		logx.S.Errorf("flux write db error, channel: %v, data: %+v, date: %v, err: %v", channel, data, createTimeStr, err)
		return
	}
	if s.bakFlux != nil && s.bakFlux.ClientIsExit() {
		if err = s.bakFlux.WritePoint(pt, s.cfg.Flux.Dbname); err != nil {
			logx.S.Errorf("flux bak write db error, channel: %v, err: %v", channel, err)
		}
	}
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func stringToMap(b []byte) map[string]interface{} {
	m := make(map[string]interface{})
	_ = m
	// 原实现使用 gconv.Map（JSON 解析）；此处按 JSON 解析
	var v map[string]interface{}
	if err := jsonUnmarshal(b, &v); err == nil {
		return v
	}
	return m
}
