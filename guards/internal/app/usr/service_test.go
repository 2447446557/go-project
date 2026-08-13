package usr

import (
	"testing"
	"time"
)

func newTestService() *Service {
	return &Service{
		eqList:   make([]*Equipment, 0),
		response: make(chan *Response, 16),
	}
}

// 电压帧（flag=33323435）：ua=1.0, ub=1.0, uc=1.0
func uFrame() []byte {
	return []byte{0x68, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x68, 0x11, 0x04, 0x33, 0x32, 0x34, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x16}
}

// 电流帧（flag=33323535）：ia=1, ib=1, ic=1（9 字节数据段）
func iFrame() []byte {
	return []byte{0x68, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x68, 0x11, 0x04, 0x33, 0x32, 0x35, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x16}
}

// 电能帧（flag=33333333）：ep=0.01
func epFrame() []byte {
	return []byte{0x68, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x68, 0x11, 0x04, 0x33, 0x33, 0x33, 0x33, 0x34, 0x33, 0x16}
}

func TestParseAndUpdate(t *testing.T) {
	s := newTestService()
	s.eqList = append(s.eqList, &Equipment{
		ChannelId: "532532530210001",
		UsrFlag:   "usr_gk_01",
		Value:     newValueTemplate(),
	})

	// 电压帧 → final=false（未集齐 ep）
	_, final := s.parse("usr_gk_01", uFrame())
	if final {
		t.Error("电压帧不应 final")
	}
	s.eqMu.Lock()
	e := s.eqList[0]
	s.eqMu.Unlock()
	if len(e.Value["ua"].Value) != 1 {
		t.Fatalf("ua 应有 1 个值, got %d", len(e.Value["ua"].Value))
	}
	if e.Value["ua"].Value[0].Value != 1.0 {
		t.Errorf("ua 值 = %v", e.Value["ua"].Value[0].Value)
	}

	// 电流帧
	_, _ = s.parse("usr_gk_01", iFrame())
	// 电能帧 → final=true
	_, final = s.parse("usr_gk_01", epFrame())
	if !final {
		t.Error("电能帧应 final")
	}
}

func TestLatestData_NotComplete(t *testing.T) {
	s := newTestService()
	s.eqList = append(s.eqList, &Equipment{
		ChannelId: "c1",
		UsrFlag:   "u1",
		Value:     newValueTemplate(),
	})
	s.eqMu.Lock()
	e := s.eqList[0]
	s.eqMu.Unlock()

	// 只有 2 个字段有值 → 不齐
	now := time.Now()
	e.Value["ua"].Value = append(e.Value["ua"].Value, &ElectValue{Value: 220.0, LastUpdateTime: now})
	e.Value["ep"].Value = append(e.Value["ep"].Value, &ElectValue{Value: 0.5, LastUpdateTime: now})

	items, _, ok := s.latestData(e)
	if ok {
		t.Errorf("字段不齐不应上报, items=%v", items)
	}
}

func TestLatestData_Complete(t *testing.T) {
	s := newTestService()
	s.eqList = append(s.eqList, &Equipment{
		ChannelId: "c1",
		UsrFlag:   "u1",
		Value:     newValueTemplate(),
	})
	s.eqMu.Lock()
	e := s.eqList[0]
	s.eqMu.Unlock()

	now := time.Now()
	for _, typ := range []string{"ep", "ua", "ub", "uc", "ia", "ib", "ic", "p", "pf"} {
		e.Value[typ].Value = append(e.Value[typ].Value, &ElectValue{Value: 1.0, LastUpdateTime: now})
	}

	items, last, ok := s.latestData(e)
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

func TestParse_UnknownFlag(t *testing.T) {
	s := newTestService()
	s.eqList = append(s.eqList, &Equipment{UsrFlag: "u1", Value: newValueTemplate()})

	// 未知 flag 帧：不 panic，不更新
	frame := []byte{0x68, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x68, 0x11, 0x04, 0x11, 0x22, 0x33, 0x44, 0x43, 0x33, 0x16}
	_, _ = s.parse("u1", frame)
	s.eqMu.Lock()
	defer s.eqMu.Unlock()
	total := 0
	for _, tpl := range s.eqList[0].Value {
		total += len(tpl.Value)
	}
	if total != 0 {
		t.Errorf("未知 flag 不应更新任何字段, total=%d", total)
	}
}
