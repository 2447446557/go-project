package flux

import (
	"testing"
	"time"
)

func newTestService() *Service {
	return &Service{cfg: &Config{TaskNum: 4, TaskInterval: 10}}
}

func TestParseCtStringToFloat64(t *testing.T) {
	v, err := ParseCtStringToFloat64("100/5")
	if err != nil || v != 20 {
		t.Errorf("100/5 = %v, %v", v, err)
	}
	if _, err := ParseCtStringToFloat64("100"); err == nil {
		t.Error("缺少 / 应报错")
	}
	if _, err := ParseCtStringToFloat64("0/5"); err == nil {
		t.Error("大数为 0 应报错")
	}
	if _, err := ParseCtStringToFloat64("5/0"); err == nil {
		t.Error("小数为 0 应报错")
	}
}

func TestFloat2Float(t *testing.T) {
	if Float2Float(1.23456789) != 1.234568 {
		t.Errorf("Float2Float = %v", Float2Float(1.23456789))
	}
}

func TestCalcRet_Degree(t *testing.T) {
	s := newTestService()
	// degree 字段：不需乘 CT
	// 实时模式：最新值=当前整点，旧值=上一个整点
	now := time.Now().Truncate(time.Hour)
	row := &influxRow{
		Columns: []string{"time", "degree", "ep"},
		Values: [][]interface{}{
			{now.Format(time.RFC3339), 120.0, 120.0},
			{now.Add(-time.Hour).Format(time.RFC3339), 100.0, 100.0},
		},
	}
	task := task{channel: "c1", ct: 100, tsp: time.Unix(0, 0), id: 1}
	ret := s.calcRet(task, row)
	if ret.Value != 20.0 {
		t.Errorf("degree 差值 = %v, want 20", ret.Value)
	}
	if ret.Channel != "c1" {
		t.Errorf("channel = %v", ret.Channel)
	}
	// 开始时间必须是上一个整点
	if ret.StartTime != now.Add(-time.Hour).Unix() {
		t.Errorf("start_time = %v, want %v", ret.StartTime, now.Add(-time.Hour).Unix())
	}
}

func TestCalcRet_EPMultipliedByCT(t *testing.T) {
	s := newTestService()
	// 无 degree 字段：ep×CT
	now := time.Now().Truncate(time.Hour)
	row := &influxRow{
		Columns: []string{"time", "ep"},
		Values: [][]interface{}{
			{now.Format(time.RFC3339), 2.5},
			{now.Add(-time.Hour).Format(time.RFC3339), 1.5},
		},
	}
	task := task{channel: "c1", ct: 100, tsp: time.Unix(0, 0), id: 1}
	ret := s.calcRet(task, row)
	// (2.5-1.5)*100 = 100
	if ret.Value != 100.0 {
		t.Errorf("ep×CT 差值 = %v, want 100", ret.Value)
	}
}

func TestCalcRet_TimeWindowMismatch(t *testing.T) {
	s := newTestService()
	// 返回数据的开始时间不是上一个整点 → 空结果（实时缺失）
	now := time.Now().Truncate(time.Hour)
	row := &influxRow{
		Columns: []string{"time", "degree"},
		Values: [][]interface{}{
			{now.Add(2 * time.Hour).Format(time.RFC3339), 120.0},
			{now.Add(time.Hour).Format(time.RFC3339), 100.0},
		},
	}
	task := task{channel: "c1", ct: 1, tsp: time.Unix(0, 0), id: 1}
	ret := s.calcRet(task, row)
	if ret.Value != 0 {
		t.Errorf("时间窗不匹配应返回空, value = %v", ret.Value)
	}
}

func TestCalcRet_FixMode(t *testing.T) {
	s := newTestService()
	// fix 模式：开始时间必须 = tsp-8h
	tsp := time.Now().Truncate(time.Hour).Add(8 * time.Hour)
	start := tsp.Add(-8 * time.Hour)
	row := &influxRow{
		Columns: []string{"time", "degree"},
		Values: [][]interface{}{
			{start.Add(time.Hour).Format(time.RFC3339), 220.0},
			{start.Format(time.RFC3339), 200.0},
		},
	}
	task := task{channel: "c1", ct: 1, tsp: tsp, id: 1}
	ret := s.calcRet(task, row)
	if ret.Value != 20.0 {
		t.Errorf("fix 模式差值 = %v, want 20", ret.Value)
	}
}
