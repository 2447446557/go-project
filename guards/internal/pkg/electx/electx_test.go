package electx

import (
	"testing"
)

// 手工推算的期望值：
// 帧: 68 29 00 19 11 23 88 68 11 04 [33 32 39 35] B6 16（16 字节）
// flag=33323935(PF)  d=data[14:len-2]=空 → 原实现解析为 0
func TestParseElectFrame_PF(t *testing.T) {
	frame := []byte{0x68, 0x29, 0x00, 0x19, 0x11, 0x23, 0x88, 0x68, 0x11, 0x04, 0x33, 0x32, 0x39, 0x35, 0xB6, 0x16}
	addr, res, final := ParseElectFrame(frame)
	if addr != "882311190029" {
		t.Errorf("address = %s", addr)
	}
	// 与原实现一致：短 PF 帧数据段为空 → 0
	if res["pf"] != 0.0 {
		t.Errorf("pf = %v", res["pf"])
	}
	if final {
		t.Error("pf 帧不应 final")
	}
}

// 多字节 PF 帧：d={0x43,0x33} → 0x43-0x33=0x10 → "10"→10 → 10*0.001=0.01
func TestParseElectFrame_PF_MultiByte(t *testing.T) {
	frame := []byte{0x68, 0x29, 0x00, 0x19, 0x11, 0x23, 0x88, 0x68, 0x11, 0x04, 0x33, 0x32, 0x39, 0x35, 0x43, 0x33, 0x16}
	_, res, _ := ParseElectFrame(frame)
	if res["pf"] != 0.01 {
		t.Errorf("pf = %v", res["pf"])
	}
}

// 电压帧：flag=33323435(U)
// ua={0x11,0x22} ub={0x33,0x44} uc={0x55,0x66}
// ua: 22-33=EF? 计算: 0x22-0x33=0xEF(负数-17)...
// 0x22-0x33 = -17 → byte(0xEF)。bcd({0xEF})：number="ef"，LastIndex F = 0 → number[1:]="f"。
// 复杂，用构造法验证：构造已知 BCD 值再解析。
func TestParseElectFrame_U(t *testing.T) {
	// 构造 BCD：0x33 对应 0（0x33-0x33=0x00 → "00"），0x34 对应 1，0x43 对应 10
	// 值 = 123.4 V？ua 字节 {0x34,0x33}：i=1: 0x33-0x33=0x00→"00"；i=0: 0x34-0x33=0x01→"01"；res="0001"？不对
	// BCD 存储：数据字节 = 0x33 + 十进制数字，字节序小端，每个字节两位数字
	// 如 23.0V：数字 "230"，字节 [0x43,0x33,0x33]（小端："30","02"？）
	// 直接用逆函数构造：GetFloatDataBCD 是解析，我们构造 {0x43,0x33}：
	// i=1: 0x33-0x33=0x00 → bcd→"00"；i=0: 0x43-0x33=0x10 → bcd({0x10})：number="10" → "10"
	// res="0010"→ParseInt(10进制)=10 → 10*0.1=1.0V
	frame := []byte{0x68, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x68, 0x11, 0x04, 0x33, 0x32, 0x34, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x16}
	addr, res, _ := ParseElectFrame(frame)
	if addr != "060504030201" {
		t.Errorf("address = %s", addr)
	}
	// ua = 10*0.1 = 1；ub = 1；uc = 1
	if res["ua"] != 1.0 || res["ub"] != 1.0 || res["uc"] != 1.0 {
		t.Errorf("ua/ub/uc = %v/%v/%v", res["ua"], res["ub"], res["uc"])
	}
}

// 电能帧：flag=33333333(EP) → final=true
func TestParseElectFrame_EP(t *testing.T) {
	// ep 数据 {0x34,0x33} → "0001"→1 → 1*0.01=0.01
	frame := []byte{0x68, 0x29, 0x00, 0x19, 0x11, 0x23, 0x88, 0x68, 0x11, 0x04, 0x33, 0x33, 0x33, 0x33, 0x34, 0x33, 0x16}
	_, res, final := ParseElectFrame(frame)
	if !final {
		t.Error("ep 帧应 final")
	}
	if res["ep"] != 0.01 {
		t.Errorf("ep = %v", res["ep"])
	}
}

func TestParseElectFrame_TooShort(t *testing.T) {
	addr, res, final := ParseElectFrame([]byte{0x68, 0x29, 0x00})
	if addr != "" || len(res) != 0 || final {
		t.Error("短帧应返回空结果")
	}
}

func TestFilterFE(t *testing.T) {
	in := []byte{0xFE, 0xFE, 0x68, 0x29}
	out := FilterFE(in)
	if len(out) != 2 || out[0] != 0x68 {
		t.Errorf("FilterFE = %v", out)
	}
}

func TestBuildQueryFrame(t *testing.T) {
	addr := []byte{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA}
	frame := BuildQueryFrame(addr, []byte{0x33, 0x32, 0x34, 0x35})
	// 68 + 6地址 + 68 11 04 + 4flag + crc + 16 = 16
	if len(frame) != 16 {
		t.Fatalf("帧长 = %d, want 16", len(frame))
	}
	if frame[0] != 0x68 || frame[7] != 0x68 || frame[8] != 0x11 || frame[9] != 0x04 {
		t.Errorf("帧头错误: %X", frame[:10])
	}
	if frame[len(frame)-1] != 0x16 {
		t.Errorf("帧尾错误: %X", frame[len(frame)-1])
	}
	// 校验和：sum(data[:14]) % 256 == frame[14]
	var sum int
	for _, b := range frame[:14] {
		sum += int(b)
	}
	if byte(sum%256) != frame[14] {
		t.Errorf("CRC 错误")
	}
}

func TestGetCrc(t *testing.T) {
	if GetCrc([]byte{0x01, 0x02, 0x03}) != 0x06 {
		t.Error("CRC 计算错误")
	}
	// 溢出取模
	if GetCrc([]byte{0xFF, 0x01}) != 0x00 {
		t.Error("CRC 取模错误")
	}
}

func TestSaveTwoDecimal(t *testing.T) {
	if SaveTwoDecimal(2, 26.666) != 26.67 {
		t.Errorf("SaveTwoDecimal = %v", SaveTwoDecimal(2, 26.666))
	}
	if SaveTwoDecimal(2, 0.083) != 0.08 {
		t.Errorf("SaveTwoDecimal = %v", SaveTwoDecimal(2, 0.083))
	}
}

func TestGetByte(t *testing.T) {
	b := GetByte("882311190029")
	if len(b) != 6 || b[0] != 0x88 || b[5] != 0x29 {
		t.Errorf("GetByte = %X", b)
	}
}

func TestQueryFrames(t *testing.T) {
	frames := QueryFrames([]byte{0xAA, 0xAA, 0xAA, 0xAA, 0xAA, 0xAA})
	if len(frames) != 5 {
		t.Fatalf("应有 5 帧, got %d", len(frames))
	}
	for i, f := range frames {
		if len(f) != 16 {
			t.Errorf("帧 %d 长度 = %d", i, len(f))
		}
	}
}

// 畸形帧防御：数据段不足的电流/电压帧不应 panic（原实现会 slice 越界崩溃）
func TestParseElectFrame_Malformed(t *testing.T) {
	// 21 字节电流帧（数据段只有 6 字节）
	iShort := []byte{0x68, 0x06, 0x05, 0x04, 0x03, 0x02, 0x01, 0x68, 0x11, 0x04, 0x33, 0x32, 0x35, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33, 0x16}
	addr, res, _ := ParseElectFrame(iShort)
	if addr != "" || len(res) != 0 {
		t.Errorf("畸形电流帧应返回空: addr=%s res=%v", addr, res)
	}
	// 20 字节电压帧（数据段只有 5 字节）
	uShort := []byte{0x68, 0x06, 0x05, 0x04, 0x03, 0x02, 0x01, 0x68, 0x11, 0x04, 0x33, 0x32, 0x34, 0x35, 0x43, 0x33, 0x43, 0x33, 0x43, 0x33}
	addr, res, _ = ParseElectFrame(uShort)
	if addr != "" || len(res) != 0 {
		t.Errorf("畸形电压帧应返回空: addr=%s res=%v", addr, res)
	}
	// 15 字节 PF 帧（len-2 < 14，原实现会 panic）
	pfShort := []byte{0x68, 0x06, 0x05, 0x04, 0x03, 0x02, 0x01, 0x68, 0x11, 0x04, 0x33, 0x32, 0x39, 0x35, 0x16}
	addr, res, _ = ParseElectFrame(pfShort)
	if addr != "" || len(res) != 0 {
		t.Errorf("畸形 PF 帧应返回空: addr=%s res=%v", addr, res)
	}
}
