package nbe0923

import (
	"encoding/hex"
	"testing"
)

func Test_crc(t *testing.T) {
	data, _ := hex.DecodeString("6836112404208868911033323735353333333333333333333333")
	ret := crc(data)
	t.Logf("crc ret:%x", ret)
}
func Test_decodeAddressBytesToString(t *testing.T) {

	addr := []byte{0x01, 0x00, 0x10, 0x11, 0x20, 0x20}
	str, err := decodeAddressBytesToString(addr)
	if err != nil {
		t.Error("err:", err)
	}
	t.Log("str:", str)
}

func Test_sBCDToValue(t *testing.T) {
	data := []byte{0x47, 0x33, 0x33, 0x33}
	v := sBCDToValue(data)
	t.Logf("%x,value:%f", data, v)
	data = []byte{0x33, 0x43, 0x33, 0x33}
	v = sBCDToValue(data)
	t.Logf("%x,value:%f", data, v)
	data = []byte{0x33, 0x43, 0x33, 0xA3}
	v = sBCDToValue(data)
	t.Logf("%x,value:%f", data, v)
}

func Test_intValueTosBCD(t *testing.T) {
	data := intValueTosBCD(1000)
	v := sBCDToValue(data)
	t.Logf("1000 :%x, %f", data, v)

	data = intValueTosBCD(1002)
	v = sBCDToValue(data)
	t.Logf("1002 :%x, %f", data, v)

	data = intValueTosBCD(10001)
	v = sBCDToValue(data)
	t.Logf("10001 :%x, %f", data, v)
}

func Test_fourBytesToValue(t *testing.T) {
	v := fourBytesToValue([]byte{0x53, 0x81, 0x33, 0x33})
	t.Logf("{0x53, 0x81, 0x33, 0x33} : %f", v)
}
func Test_uintValutToFourBytes(t *testing.T) {
	v := uintValutToFourBytes(10010)
	t.Logf("20000 : %x", v)
}

func Test_rBCDToValue(t *testing.T) {
	buf := []byte{0x80, 0x42}
	v := rBCDToValue(buf) / 10
	t.Logf("%x : %1f", buf, v)
}

func Test_uint8ValueTosBCD(t *testing.T) {
	for i := 0; i < 256; i++ {
		buf := uint8ValueTosBCD(uint8(i))
		t.Logf("i:%d = %xh, buf:%x", i, i, buf)
	}
}
