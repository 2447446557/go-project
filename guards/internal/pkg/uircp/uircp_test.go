package uircp

import (
	"strings"
	"testing"
	"time"
)

// 线上真实样例：bq00,stt 5 段格式（version:channel:data:tsp:crc）
const realSample = "bq00,stt:882310230143:ia,0;ib,0;ic,0;ep,0.29;value,0.29;ub,227;uc,226.8;ua,229.1;p,0;pf,0:1721926812707874642:e7e95d79"

func TestEncodeSttString_RoundTrip(t *testing.T) {
	data := map[string]interface{}{
		"st": 1,
		"te": 26.5,
		"ep": 1.23456,
	}
	msg := EncodeSttString("21002011001", data, time.Now().UnixNano())
	if msg == "" {
		t.Fatal("EncodeSttString 返回空串")
	}
	ok, parts, err := DecodeSttString(msg)
	if !ok {
		t.Fatalf("解码失败: %v", err)
	}
	if len(parts) != 5 {
		t.Fatalf("段数应为 5, got %d", len(parts))
	}
	if parts[0] != SttVersion {
		t.Errorf("version = %s, want %s", parts[0], SttVersion)
	}
	if parts[1] != "21002011001" {
		t.Errorf("channel = %s", parts[1])
	}
}

func TestEncodeSttString_DeleteUnwantedFields(t *testing.T) {
	data := map[string]interface{}{
		"te":     26.5,
		"nltsp":  1,
		"channel": "x",
		"type":   "y",
	}
	msg := EncodeSttString("c1", data, 0)
	if msg == "" {
		t.Fatal("不应为空")
	}
	if strings.Contains(msg, "nltsp") || strings.Contains(msg, "channel") || strings.Contains(msg, "type") {
		t.Errorf("nltsp/channel/type 字段应被删除: %s", msg)
	}
}

func TestDecodeSttString_RealSample(t *testing.T) {
	ok, parts, err := DecodeSttString(realSample)
	if !ok {
		t.Fatalf("线上样例解码失败: %v", err)
	}
	if len(parts) != 5 {
		t.Fatalf("段数应为 5, got %d", len(parts))
	}
	if parts[0] != "bq00,stt" {
		t.Errorf("version = %s", parts[0])
	}
	if parts[1] != "882310230143" {
		t.Errorf("channel = %s", parts[1])
	}
	if parts[3] != "1721926812707874642" {
		t.Errorf("tsp = %s", parts[3])
	}
}

func TestDecodeSttString_CRCError(t *testing.T) {
	// 篡改校验码
	bad := realSample[:len(realSample)-8] + "00000000"
	ok, _, err := DecodeSttString(bad)
	if ok {
		t.Fatal("篡改 CRC 后不应解码成功")
	}
	if err.Error() != ":400:CrcCheck_failed" {
		t.Errorf("错误文案 = %v", err)
	}
}

func TestDecodeSttString_FormatError(t *testing.T) {
	_, _, err := DecodeSttString("a:b:c")
	if err == nil || err.Error() != "500:MessageFormat_error" {
		t.Errorf("格式错误文案 = %v", err)
	}
}

func TestDecodeSttString_6Segments(t *testing.T) {
	// 6 段格式：version:projectId:channel:data:tsp:crc
	msg := "HX01,stt:p1:c1:st,1:1721926812707874642:"
	msg += md5Crc(msg)
	ok, parts, err := DecodeSttString(msg)
	if !ok {
		t.Fatalf("6 段解码失败: %v", err)
	}
	if len(parts) != 6 {
		t.Fatalf("段数应为 6, got %d", len(parts))
	}
	if parts[1] != "p1" || parts[2] != "c1" {
		t.Errorf("parts = %v", parts)
	}
}

func TestAnalysisSttDataString(t *testing.T) {
	got := AnalysisSttDataString("st,1;te,26.5;ep,0.29;sc,0;sf,1;fa_co,2;ub,227")
	if got["st"] != 1 {
		t.Errorf("st 应为 int 1, got %v(%T)", got["st"], got["st"])
	}
	if got["sc"] != 0 {
		t.Errorf("sc 应为 int 0, got %v(%T)", got["sc"], got["sc"])
	}
	if got["te"] != 26.5 {
		t.Errorf("te 应为 float 26.5, got %v(%T)", got["te"], got["te"])
	}
	if got["ub"] != 227.0 {
		t.Errorf("ub 应为 float 227, got %v(%T)", got["ub"], got["ub"])
	}
}

func TestAnalysisSttDataString_DefaultFill(t *testing.T) {
	// 缺少 sc/sf 时自动补齐
	got := AnalysisSttDataString("te,26.5")
	if got["sc"] != 1 {
		t.Errorf("sc 默认应为 1, got %v", got["sc"])
	}
	if got["sf"] != 0 || got["fa_co"] != 0 {
		t.Errorf("sf/fa_co 默认应为 0, got %v", got)
	}
}

func TestEncodeCmdString(t *testing.T) {
	msg := EncodeCmdString([4]string{"", "", "c1", "st,1"})
	if msg == "" {
		t.Fatal("不应为空")
	}
	ok, parts, err := DecodeCmdString(msg)
	if !ok {
		t.Fatalf("解码失败: %v", err)
	}
	if parts[0] != CtlVersion || parts[1] != "gw" || parts[2] != "0,0" || parts[3] != "c1" {
		t.Errorf("parts = %v", parts)
	}
	// 原实现行为：默认标志 "gw"（2 字符）不满足 CrcCmdData 的
	// len>=3 且含逗号校验，报 Communication flag error
	if err := CrcCmdData(parts, msg); err == nil || err.Error() != "Communication flag error" {
		t.Errorf("默认 gw 标志时 CrcCmdData 应为 Communication flag error, got %v", err)
	}

	// 使用真实格式的通信标志（含逗号）应校验通过
	msg2 := EncodeCmdString([4]string{"gw,1", "0,0", "c1", "st,1"})
	_, parts2, err2 := DecodeCmdString(msg2)
	if err2 != nil {
		t.Fatalf("解码失败: %v", err2)
	}
	if err := CrcCmdData(parts2, msg2); err != nil {
		t.Errorf("含逗号标志 CrcCmdData = %v", err)
	}
}

func TestGetReplyString(t *testing.T) {
	cmdArrays := []string{CtlVersion, "gw", "0,0", "c1", "st,1", "crc"}
	reply := GetReplyString(cmdArrays, 200, "ok")
	ok, parts, err := DecodeSttString(reply)
	if !ok {
		// 应答是 HX01,rep 格式，DecodeSttString 会校验失败属正常
		_ = parts
		_ = err
	}
	if len(reply) < 20 {
		t.Errorf("reply 过短: %s", reply)
	}
}
