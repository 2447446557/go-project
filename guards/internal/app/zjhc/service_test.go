package zjhc

import (
	"testing"
	"time"
)

func newTestService() *Service {
	return &Service{
		devices:    make(map[string]*ElectUpload),
		chanMap:    make(map[string]string),
		cronTimers: make(map[string]*time.Ticker),
	}
}

// 设备地址 "010203040506"（帧内以反序字节存放）
const devAddr = "010203040506"

// 电压帧（flag=33323435）
func uFrame() []byte {
	return []byte{0x68, 0x06, 0x05, 0x04, 0x03, 0x02, 0x01, 0x68, 0x11, 0x04, 0x33, 0x32, 0x34, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x16}
}

// 电能帧（flag=33333333）：ep=0.01
func epFrame() []byte {
	return []byte{0x68, 0x06, 0x05, 0x04, 0x03, 0x02, 0x01, 0x68, 0x11, 0x04, 0x33, 0x33, 0x33, 0x33, 0x34, 0x33, 0x16}
}

// 心跳帧（6 字节，反序地址）
func heartFrame() []byte {
	return []byte{0x06, 0x05, 0x04, 0x03, 0x02, 0x01}
}

func TestParseCustomUpload(t *testing.T) {
	s := newTestService()
	s.devices[devAddr] = &ElectUpload{
		Channel: "c_test",
		Value:   newElectValueTemplate(),
		Address: devAddr,
	}

	addr, finish := s.parseCustomUpload(uFrame())
	if addr != devAddr {
		t.Errorf("address = %s", addr)
	}
	if finish {
		t.Error("电压帧不应 final")
	}

	s.devicesMu.Lock()
	p := s.devices[devAddr]
	s.devicesMu.Unlock()
	if len(p.Value["ua"].Value) != 1 {
		t.Fatalf("ua 应有 1 个值")
	}
	if p.Value["ua"].Value[0].Value != 1.0 {
		t.Errorf("ua = %v", p.Value["ua"].Value[0].Value)
	}

	addr, finish = s.parseCustomUpload(epFrame())
	if !finish {
		t.Error("电能帧应 final")
	}
	if addr != devAddr {
		t.Errorf("address = %s", addr)
	}
}

func TestHeartAddress(t *testing.T) {
	s := newTestService()
	s.chanMap[devAddr] = "c_123"

	addr := s.heartAddress(heartFrame())
	if addr != devAddr {
		t.Errorf("心跳地址 = %s, want %s", addr, devAddr)
	}
}

func TestLatestData_NotComplete(t *testing.T) {
	s := newTestService()
	p := &ElectUpload{Value: newElectValueTemplate(), Address: "a1"}
	now := time.Now()
	p.Value["ua"].Value = append(p.Value["ua"].Value, &ElectValue{Value: 220.0, LastUpdateTime: now})

	items, _, ok := s.latestData(p)
	if ok {
		t.Errorf("字段不齐不应上报, items=%v", items)
	}
}

func TestLatestData_Complete(t *testing.T) {
	s := newTestService()
	p := &ElectUpload{Value: newElectValueTemplate(), Address: "a1", Channel: "c1"}
	now := time.Now()
	for _, typ := range []string{"ep", "ua", "ub", "uc", "ia", "ib", "ic", "p", "pf"} {
		p.Value[typ].Value = append(p.Value[typ].Value, &ElectValue{Value: 1.0, LastUpdateTime: now})
	}

	items, last, ok := s.latestData(p)
	if !ok {
		t.Fatal("字段齐备应上报")
	}
	// 9 字段 + ep 附加 value = 10 项
	if len(items) != 10 {
		t.Errorf("items = %v", items)
	}
	if !last.Equal(now) {
		t.Errorf("lastUpdate = %v", last)
	}
}

func TestCronToInterval(t *testing.T) {
	if cronToInterval("0 */1 * * * *") != time.Minute {
		t.Error("*/1 应为 1 分钟")
	}
	if cronToInterval("0 */5 * * * *") != 5*time.Minute {
		t.Error("*/5 应为 5 分钟")
	}
	if cronToInterval("0 0 * * * *") != time.Minute {
		t.Error("无 */N 应回退 1 分钟")
	}
}

func hexString(data []byte) string {
	const hexDigits = "0123456789ABCDEF"
	out := make([]byte, 0, len(data)*2)
	for _, b := range data {
		out = append(out, hexDigits[b>>4], hexDigits[b&0xF])
	}
	return string(out)
}
