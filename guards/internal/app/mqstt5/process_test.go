package mqstt5

import (
	"context"
	"crypto/md5"
	"fmt"
	"testing"
)

// newTestService 构造一个全组件禁用的 Service，便于纯逻辑测试。
func newTestService(t *testing.T) *Service {
	cfg := &Config{
		Interval: 5,
		MQTT:     MQTTConfig{Enable: 0},
		MySQL:    MySQLConfig{Enable: 0},
		Flux:     FluxConfig{Enable: false},
		InfluxDB3: Influx3Config{Enable: false},
		Redis:    RedisConfig{Enable: 0},
		Message:  MessageConfig{DataEnable: 0, StatusEnable: 0},
		Ops:      OpsConfig{Enable: 0},
		Project:  ProjectConfig{Enable: 0},
	}
	s := &Service{
		cfg:        cfg,
		opsEnabled: false,
		projEnable: false,
		msgChangeT: map[string]string{"st": "", "sc": "", "sf": ""},
	}
	s.qm = NewQueueManager(s)
	return s
}

// 用线上真实样例构造完整 URICP 消息
func realSttMessage() string {
	const sample = "bq00,stt:882310230143:ia,0;ib,0;ic,0;ep,0.29;value,0.29;ub,227;uc,226.8;ua,229.1;p,0;pf,0:1721926812707874642:e7e95d79"
	return sample
}

func TestDataProcess_DefaultURICP(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	s.dataProcess(ctx, "theme/device/realTimeData/test/res", []byte(realSttMessage()))

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	if len(s.qm.deviceQueues) != 1 {
		t.Fatalf("应有 1 个设备队列, got %d", len(s.qm.deviceQueues))
	}
	q := s.qm.deviceQueues["882310230143"]
	if q == nil {
		t.Fatal("队列 channel 应为 882310230143")
	}
	if len(q.items) != 1 {
		t.Fatalf("应有 1 条数据, got %d", len(q.items))
	}
	item := q.items[0]
	if item.Data["ep"] != 0.29 {
		t.Errorf("ep = %v", item.Data["ep"])
	}
	if item.Data["ub"] != 227.0 {
		t.Errorf("ub = %v", item.Data["ub"])
	}
	// 数据中缺少 sc → 自动补齐 1
	if item.Data["sc"] != 1 {
		t.Errorf("sc 默认应为 1, got %v", item.Data["sc"])
	}
	if item.Timestamp != 1721926812707874642 {
		t.Errorf("timestamp = %d", item.Timestamp)
	}
}

func TestDataProcess_RealTimeDataTopicProjectFallback(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	// topic 为 realTimeData（无项目 id 段）→ projectId 回退为 whsl
	s.dataProcess(ctx, "realTimeData", []byte(realSttMessage()))

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	q := s.qm.deviceQueues["882310230143"]
	if q == nil {
		t.Fatal("队列不存在")
	}
	if q.project != "whsl" {
		t.Errorf("project = %s, want whsl", q.project)
	}
}

func TestDataProcess_6SegmentMessage(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	// 6 段消息：version:projectId:channel:data:tsp:crc
	msg := "HX01,stt:p1:c1:st,1:1721926812707874642:"
	msg += md5CrcForTest(msg)
	s.dataProcess(ctx, "theme/device/realTimeData/+/res", []byte(msg))

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	q := s.qm.deviceQueues["c1"]
	if q == nil {
		t.Fatal("队列 c1 不存在")
	}
	if q.project != "p1" {
		t.Errorf("project = %s, want p1", q.project)
	}
	if q.version != "HX01,stt" {
		t.Errorf("version = %s", q.version)
	}
	if len(q.items) != 1 {
		t.Fatalf("应有 1 条数据, got %d", len(q.items))
	}
	if q.items[0].Data["st"] != 1 {
		t.Errorf("st = %v", q.items[0].Data["st"])
	}
}

func TestDataProcess_OfflineMessage(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	// offline：version:projectId:channel:data[:date]
	s.dataProcess(ctx, "theme/device/offline/xxx/req", []byte("HX01,stt:p1:c1:st,0:1721926812707874642"))

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	q := s.qm.deviceQueues["c1"]
	if q == nil {
		t.Fatal("队列 c1 不存在")
	}
	if q.project != "p1" {
		t.Errorf("project = %s", q.project)
	}
	if q.items[0].Data["st"] != 0 {
		t.Errorf("st = %v", q.items[0].Data["st"])
	}
}

func TestDataProcess_BadMessageIgnored(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	// CRC 错误的消息应被丢弃
	s.dataProcess(ctx, "theme/device/realTimeData/test/res", []byte("bq00,stt:c1:st,1:1721926812707874642:00000000"))

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	if len(s.qm.deviceQueues) != 0 {
		t.Fatalf("坏消息不应入队, got %d 个队列", len(s.qm.deviceQueues))
	}
}

func TestQueueManager_BatchProcessBuildsPoints(t *testing.T) {
	s := newTestService(t)
	ctx := context.Background()

	// 关闭 influx 时 processBatch 不应 panic，且 MySQL 也不写
	s.qm.Enqueue(map[string]interface{}{"st": 1, "te": 26.5}, map[string]string{
		"channel": "c1", "projectId": "p1", "version": "v1", "date": "1721926812707874642",
	}, nil)
	s.qm.processBatch(ctx)

	s.qm.globalMu.RLock()
	defer s.qm.globalMu.RUnlock()
	q := s.qm.deviceQueues["c1"]
	if q == nil {
		t.Fatal("队列不存在")
	}
	if len(q.items) != 0 {
		t.Fatalf("批量处理后队列应清空, got %d", len(q.items))
	}
}

func md5CrcForTest(s string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(s)))[2:10]
}
