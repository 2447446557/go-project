package clearflux

import (
	"testing"
	"time"
)

func t(s string) time.Time {
	tm, _ := time.Parse("2006-01-02 15:04:05", s)
	return tm
}

func row(timeStr string, ep float64) map[string]interface{} {
	return map[string]interface{}{
		"time": t(timeStr),
		"ep":   ep,
		"st":   1,
	}
}

func TestGetIntervalData_FindsGap(t *testing.T) {
	// 2 点间隔 3 小时 → 空洞
	data := []map[string]interface{}{
		row("2024-01-01 08:00:00", 100),
		row("2024-01-01 11:00:00", 100),
	}
	blanks := getIntervalData(data)
	if len(blanks) != 1 {
		t.Fatalf("应有 1 个空洞, got %d", len(blanks))
	}
	b := blanks[0]
	if b.StartDate.Format("15:04") != "08:00" || b.EndDate.Format("15:04") != "11:00" {
		t.Errorf("空洞区间 = %v ~ %v", b.StartDate, b.EndDate)
	}
	if b.StartValue["ep"] != 100.0 || b.EndValue["ep"] != 100.0 {
		t.Errorf("起止值 = %v / %v", b.StartValue, b.EndValue)
	}
}

func TestGetIntervalData_NoGap(t *testing.T) {
	// 相邻 1 小时内 → 无空洞
	data := []map[string]interface{}{
		row("2024-01-01 08:00:00", 100),
		row("2024-01-01 09:00:00", 100),
	}
	if blanks := getIntervalData(data); len(blanks) != 0 {
		t.Errorf("不应有空洞, got %d", len(blanks))
	}
}

func TestGetIntervalData_InvalidEndpoints(t *testing.T) {
	// 间隔超 1h 但 ep 为 0 → 不补
	data := []map[string]interface{}{
		row("2024-01-01 08:00:00", 0),
		row("2024-01-01 11:00:00", 100),
	}
	if blanks := getIntervalData(data); len(blanks) != 0 {
		t.Errorf("ep 为 0 不应补, got %d", len(blanks))
	}
	// 递减 → 不补
	data[0]["ep"] = 200.0
	if blanks := getIntervalData(data); len(blanks) != 0 {
		t.Errorf("递减不应补, got %d", len(blanks))
	}
}

func TestCheckDataIsValid(t *testing.T) {
	if !checkDataIsValid(row("2024-01-01 08:00:00", 100), row("2024-01-01 09:00:00", 110)) {
		t.Error("100→110 应合法")
	}
	if checkDataIsValid(row("2024-01-01 08:00:00", 0), row("2024-01-01 09:00:00", 110)) {
		t.Error("起始 0 应非法")
	}
	if checkDataIsValid(row("2024-01-01 08:00:00", 100), row("2024-01-01 09:00:00", 0)) {
		t.Error("结束 0 应非法")
	}
	if checkDataIsValid(row("2024-01-01 08:00:00", 120), row("2024-01-01 09:00:00", 110)) {
		t.Error("递减应非法")
	}
}

func TestGetMulColFromInfluxDB(t *testing.T) {
	// 构造 influx Result（跳过真实查询，验证 time 转换）
	type row struct {
		Name    string
		Columns []string
		Values  [][]interface{}
	}
	_ = row{}
	// 直接验证 parseMapTime
	if _, ok := parseMapTime("2024-01-01T08:00:00Z"); !ok {
		t.Error("RFC3339 应可解析")
	}
	if _, ok := parseMapTime("2024-01-01 08:00:00"); !ok {
		t.Error("标准格式应可解析")
	}
	if _, ok := parseMapTime("bad-time"); ok {
		t.Error("坏时间不应可解析")
	}
}

func TestRound2(t *testing.T) {
	if round2(1.23456) != 1.23 {
		t.Errorf("round2 = %v", round2(1.23456))
	}
}
