package handler

import (
	"context"
	"fmt"
	"github.com/rs/xid"
	"mqSttAgent5/tools/flux"
	influxdb3v3 "mqSttAgent5/tools/flux/v3"
	"mqSttAgent5/tools/libs"
	msg "mqSttAgent5/tools/message"
	"mqSttAgent5/tools/mysql"
	"mqSttAgent5/tools/redis"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"github.com/eclipse/paho.golang/paho"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/os/gtimer"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	influx "github.com/influxdata/influxdb1-client/v2"
)

var qm *QueueManager

// 设备级别队列
type DeviceQueue struct {
	mu      sync.Mutex
	items   []*QueueItem
	info    []*mysql.Info
	channel string
	version string
	project string
}

// 队列项，包含时间戳
type QueueItem struct {
	Data      map[string]interface{}
	Timestamp *gtime.Time
}

// 全局管理器
type QueueManager struct {
	deviceQueues map[string]*DeviceQueue // 设备级别队列
	globalMu     sync.RWMutex
	timerEntry   *gtimer.Entry // GoFrame定时器入口
}

func NewQueueManager(ctx context.Context, batchInterval time.Duration) {
	qm = &QueueManager{
		deviceQueues: make(map[string]*DeviceQueue),
	}

	// 使用GoFrame的定时器，间隔为batchInterval
	qm.timerEntry = gtimer.AddSingleton(ctx, batchInterval, func(ctx context.Context) {
		qm.processBatch(ctx)
	})
}

// 定时批量处理器
func (qm *QueueManager) processBatch(ctx context.Context) {
	start := gtime.Now()
	count := 0
	num := 0
	projectPoints := make(map[string][]*influx.Point)
	projectPoints3 := make(map[string][]*influxdb3.Point)
	redisData := make(map[string][]*QueueItem)
	infos := make([]*mysql.Info, 0)
	lastTime := gtime.Now().AddDate(0, 0, -1)
	qm.globalMu.RLock()
	for _, queue := range qm.deviceQueues {
		points := make([]*influx.Point, 0)
		points3 := make([]*influxdb3.Point, 0)

		batch := make([]*QueueItem, len(queue.items))
		queue.mu.Lock()
		if len(queue.items) > 0 {
			copy(batch, queue.items)
			queue.items = queue.items[:0] // 清空队列
		}
		if len(queue.info) > 0 {
			infos = append(infos, queue.info...)
			queue.info = queue.info[:0] // 清空队列
		}
		queue.mu.Unlock()

		if len(batch) > 0 {
			// 按时间戳排序
			sort.Slice(batch, func(i, j int) bool {
				return batch[i].Timestamp.Before(batch[j].Timestamp)
			})
			if batch[len(batch)-1].Timestamp.After(lastTime) {
				lastTime = batch[len(batch)-1].Timestamp
			}

			// 批量落盘
			data := fmt.Sprintf("%v-%v-%v", queue.channel, queue.project, queue.version)
			redisData[data] = make([]*QueueItem, len(batch))

			// 创建 InfluxDB 1.x 数据点
			if flux.FLUXCONFIG.Enable && flux.InfluxDbClient.ClientIsExit() {
				for _, item := range batch {
					pt, err := influx.NewPoint(queue.channel, map[string]string{}, item.Data, item.Timestamp.UTC().Time)
					if err != nil {
						glog.Errorf(ctx, "channel: %v,data: %v, influx NewPoint err: %v", queue.channel, item.Data, err)
						continue
					}
					points = append(points, pt)
				}
			}

			// 创建 InfluxDB 3.0 数据点
			if influxdb3v3.Influxdb3Config.Enable && influxdb3v3.InfluxDB3ClientInstance != nil && influxdb3v3.InfluxDB3ClientInstance.ClientIsExit() {
				for _, item := range batch {
					pt := influxdb3.NewPoint(
						queue.channel,
						map[string]string{},
						item.Data,
						item.Timestamp.UTC().Time,
					)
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

	// 写入 InfluxDB 1.x
	for project, points := range projectPoints {
		db := flux.FLUXCONFIG.MyDB
		if value, ok := ProjectDB.Database[project]; ProjectDB.Enable && ok && value != "" {
			db = value
		}
		if flux.FLUXCONFIG.Enable && flux.InfluxDbClient.ClientIsExit() && len(points) != 0 {
			err := flux.InfluxDbClient.WritePoints(points, db)
			if err != nil {
				glog.Errorf(ctx, "flux write db %s error, err: %v", flux.FLUXCONFIG.MyDB, err.Error())
			}
		}
	}

	// 写入 InfluxDB 3.0
	for project, points := range projectPoints3 {
		var err error
		if influxdb3v3.Influxdb3Config.Enable && influxdb3v3.InfluxDB3ClientInstance != nil && influxdb3v3.InfluxDB3ClientInstance.ClientIsExit() && len(points) != 0 {
			if db, ok := ProjectDB.Database[project]; ProjectDB.Enable && ok && db != "" {
				err = influxdb3v3.InfluxDB3ClientInstance.WritePoints(ctx, points, db)
			} else {
				err = influxdb3v3.InfluxDB3ClientInstance.WritePoints(ctx, points)
			}
			if err != nil {
				glog.Errorf(ctx, "influxdb3 write db %s error, err: %v", influxdb3v3.Influxdb3Config.Database, err.Error())
			}
		}
	}

	if (flux.FLUXCONFIG.Enable && flux.InfluxDbClient.ClientIsExit() && len(projectPoints) != 0) || (influxdb3v3.Influxdb3Config.Enable && influxdb3v3.InfluxDB3ClientInstance != nil && influxdb3v3.InfluxDB3ClientInstance.ClientIsExit() && len(projectPoints3) != 0) {
		end := gtime.Now()
		glog.Infof(ctx, "insert influx start time: %v, end time: %v, use time: %v s, count: %v, num: %v, lastTime: %v", start, end, end.Timestamp()-start.Timestamp(), count, num, lastTime)
	} else if mysql.Config.Enable == 1 && len(infos) != 0 {
		// 批量插入mysql数据
		err := mysql.DbWrapper.BatchInsert(ctx, infos)
		if err != nil {
			glog.Error(ctx, "mysql insert error, err: ", err.Error())
		}
		end := gtime.Now()
		glog.Infof(ctx, "insert mysql start time: %v, end time: %v, use time: %v s, count: %v, num: %v, lastTime: %v", start, end, end.Timestamp()-start.Timestamp(), count, num, lastTime)
	}

	if redis.Enable {
		saveRedis(redisData)
	}
}

func saveRedis(redisData map[string][]*QueueItem) {
	//key channel-project-version
	if OpsCfg.Enable {
		for k, batch := range redisData {
			info := gstr.Split(k, "-")
			dataLastTime(ctx, batch, info[0], info[1])
		}
	}

	for k, batch := range redisData {
		info := gstr.Split(k, "-")
		channel := info[0]
		project := info[1]
		version := info[2]
		for _, data := range batch {
			err := redis.SaveRealData(ctx, channel, project, data.Data, data.Timestamp)
			if err != nil {
				continue
			}
			// 是否开启数据状态变化时发送数据
			date := gtime.New(data.Timestamp).Format("Y-m-d H:i:s")
			dataMap := g.Map{
				"version":   version,
				"channel":   channel,
				"data":      data.Data,
				"date":      date,
				"projectId": project,
			}
			if msg.StatusEnable.Bool() {
				err = redis.SaveRedis(ctx, channel, data.Data)
				if err == nil {
					msg.StatusMessageSend(ctx, dataMap)
				}
			}
			// 是否开启落盘成功后发送数据
			if msg.DataEnable.Bool() {
				msgTopic := fmt.Sprintf("bq:%v:%v", dataMap["projectId"], msg.DataTopic)
				msg.Pub(ctx, msgTopic, xid.New(), dataMap)
			}
		}
	}
}

// 添加数据到指定设备队列
func (qm *QueueManager) Enqueue(data map[string]interface{}, message map[string]string, info *mysql.Info) {
	qm.globalMu.RLock()
	queue, exists := qm.deviceQueues[message["channel"]]
	qm.globalMu.RUnlock()

	if !exists {
		queue = &DeviceQueue{
			channel: message["channel"],
			version: message["version"],
			project: message["projectId"],
			items:   make([]*QueueItem, 0),
			info:    make([]*mysql.Info, 0),
		}
		qm.globalMu.Lock()
		qm.deviceQueues[message["channel"]] = queue
		qm.globalMu.Unlock()
	}

	queue.mu.Lock()
	queue.items = append(queue.items, &QueueItem{
		Data:      data,
		Timestamp: gtime.New(message["date"]),
	})
	queue.info = append(queue.info, info)
	queue.mu.Unlock()
}

func dataProcess(ctx context.Context, received paho.PublishReceived) {
	message := string(received.Packet.Payload)
	topic := received.Packet.Topic
	switch strings.Split(topic, "/")[0] {
	case "gateWayServerStatus": //网关的服务状态 v2废弃
		// 存储在数据库中
		ip := strings.Split(strings.Split(topic, "/")[1], ".")
		if len(ip) != 4 {
			glog.Warning(ctx, "ip addr invalid,ip:%v", strings.Split(topic, "/")[1])
		}
		channel := ip[2] + fmt.Sprintf("%03d", gconv.Int(ip[3])) + "000000"
		go flux.WritesPointsByMap(channel, gconv.Map(received.Packet.Payload), gconv.String(gtime.Now().UnixNano()))
	default:
		var data string
		messageInfo := make(map[string]string)
		if strings.Contains(topic, "offline") {
			// 设备离线
			msgArr := strings.Split(message, ":")
			if len(msgArr) < 4 {
				glog.Error(ctx, "message %s 格式错误", message)
			}
			messageInfo["version"] = msgArr[0]
			messageInfo["projectId"] = msgArr[1]
			messageInfo["channel"] = msgArr[2]
			data = msgArr[3]

			if len(msgArr) >= 5 {
				messageInfo["date"] = msgArr[4]
			} else {
				messageInfo["date"] = gconv.String(gtime.Now().UnixNano())
			}
		} else if strings.Contains(topic, "online") {
			// 上线只发消息不落盘
			msgArr := strings.Split(message, ":")
			if len(msgArr) < 4 {
				glog.Error(ctx, "message %s 格式错误", message)
			}
			date := gconv.String(gtime.Now().UnixNano())
			if len(msgArr) >= 5 {
				date = msgArr[4]
			}
			dataDeal := libs.AnalysisSttDataString(msgArr[3])
			date = gtime.New(date).Format("Y-m-d H:i:s")
			dataMap := g.Map{
				"version":   msgArr[0],
				"channel":   msgArr[2],
				"data":      dataDeal,
				"date":      date,
				"projectId": msgArr[1],
			}
			// 是否开启落盘成功后发送数据
			if msg.DataEnable.Bool() {
				msgTopic := fmt.Sprintf("bq:%v:%v", msgArr[1], msg.DataTopic)
				msg.Pub(ctx, msgTopic, xid.New(), dataMap)
			}
			// 是否开启数据状态变化时发送数据
			if msg.StatusEnable.Bool() {
				msg.StatusMessageSend(ctx, dataMap)
			}
			return
		} else {
			ok, dataArray, err := libs.DecodeUircpSttString(message)
			if !ok {
				glog.Warning(ctx, "message: ", message, err)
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
			glog.Error(ctx, "channel为空 receive ", received.Packet.Topic, "data", string(received.Packet.Payload))
		}
		if topic == "realTimeData" {
			messageInfo["projectId"] = "whsl"
		}
		// 校验字段都存在才写入
		fields := strings.Split(data, ";")
		for _, v := range fields {
			field := strings.Split(v, ",")
			if field[1] == "" {
				glog.Warning(ctx, "flux write error, message: ", messageInfo)
			}
		}
		dataDeal := libs.AnalysisSttDataString(data)
		qm.Enqueue(dataDeal, messageInfo, &mysql.Info{Topic: topic, Message: message})
	}
}

func dataLastTime(ctx context.Context, batch []*QueueItem, channel string, project string) {
	conn, err := g.Redis().Conn(ctx)
	if err != nil {
		glog.Error(ctx, "err: ", err)
		return
	}
	defer conn.Close(ctx)

	code, ok := OpsCfg.Code[project]
	if !ok {
		glog.Warningf(ctx, "项目id为 %v 的设备 %v 没有对应的运维项目id", project, channel)
		return
	}
	for _, item := range batch {
		_, err = conn.Do(ctx, "MSET",
			fmt.Sprintf("lst:%v:%v_s", code, channel), item.Timestamp.TimestampMilliStr(),
			fmt.Sprintf("lst:%v:%v", code, channel), gtime.Now().TimestampMilliStr())

		if err != nil {
			glog.Errorf(ctx, "设备 %v 最新数据写入Redis出错, err:%v", channel, err.Error())
			continue
		}
	}
	glog.Debugf(ctx, "设备 %v 最新数据写入Redis成功, data:%v", channel, batch[len(batch)-1].Timestamp.TimestampMilliStr())
}
