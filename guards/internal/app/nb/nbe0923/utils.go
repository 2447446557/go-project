package nbe0923

import (
	"encoding/binary"
	"math"
	"strconv"

	// "encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"time"
)

const (
	zero = byte('0')
	one  = byte('1')
)

func crc(data []byte) (cs uint8) {

	for _, v := range data {
		cs = cs + uint8(v)
	}
	return
}

func encodeMeterDatetimeToGolangTime(realTime []byte) (tUnix int64) {
	var err error
	timeStr := ""
	if len(realTime) == 6 {
		timeStr = fmt.Sprintf("20%x", realTime)
	} else {
		timeStr = fmt.Sprintf("%x", realTime)
	}
	t, err := time.Parse("20060102150405", timeStr)
	if err != nil {
		t = time.Now()
	}
	tUnix = t.Unix()

	return
}

func decodeStatusS0(s byte) (fa, ba, me, op string) {
	a := ByteToBinaryString(s)
	fa = fmt.Sprintf("%x", a[0:2])
	ba = fmt.Sprintf("%x", a[2])
	me = fmt.Sprintf("%x", a[3:5])
	op = fmt.Sprintf("%x", a[5])
	return
}

// append bytes of string in binary format.
func appendBinaryString(bs []byte, b byte) []byte {
	var a byte
	for i := 0; i < 8; i++ {
		a = b
		b <<= 1
		b >>= 1
		switch a {
		case b:
			bs = append(bs, zero)
		default:
			bs = append(bs, one)
		}
		b <<= 1
	}
	return bs
}

// ByteToBinaryString get the string in binary format of a byte or uint8.
func ByteToBinaryString(b byte) string {
	buf := make([]byte, 0, 8)
	buf = appendBinaryString(buf, b)
	return string(buf)
}

// decodeAddressStringToBytes
func decodeAddressStringToBytes(addr string) ([]byte, error) {
	if len(addr) == 12 {
		b, err := hex.DecodeString(addr)
		if err != nil {
			return nil, err
		}
		return []byte{b[5], b[4], b[3], b[2], b[1], b[0]}, nil
	}
	return nil, errors.New("address string-length must equal 12.")
}

// decodeAddressStringToBytes
func decodeAddressBytesToString(addr []byte) (string, error) {
	if len(addr) == 6 {
		return fmt.Sprintf("%02x%02x%02x%02x%02x%02x", addr[5], addr[4], addr[3], addr[2], addr[1], addr[0]), nil
	}
	return "", errors.New("address bytes-length must euqal 6.")
}

func hexStringToUint8(he string) (uint8, error) {
	if len(he) == 2 {
		b, err := hex.DecodeString(he)
		if err != nil {
			return 0, err
		}
		return uint8(b[0]), nil
	}
	return 0, errors.New("string length must equal 2.")
}

// IsTimeout checks whether given <err> is a timeout error.
func IsTimeout(err error) bool {
	if err == nil {
		return false
	}
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}
	return false
}

func sBCDToValue(data []byte) float64 {
	var value float64
	for k, v := range data {
		b := uint8(v - 0x33)
		//TODO
		//负值的处理，最高字节最高位为0：33h 43h 33h B3H
		vStr := fmt.Sprintf("%x", b)
		val, _ := strconv.ParseInt(vStr, 10, 64)
		value = value + float64(val)*math.Pow(100.0, float64(k))
	}
	return value
}

func rBCDToValue(data []byte) float64 {
	var value float64
	for k, v := range data {
		vStr := fmt.Sprintf("%x", v)
		val, _ := strconv.ParseInt(vStr, 10, 64)
		value = value + float64(val)*math.Pow(100.0, float64(k))
	}
	return value
}

//intValueTosBCD 整数转压缩BCD
func intValueTosBCD(v int) []byte {
	strV := fmt.Sprintf("%x", v)
	//长度不为偶数时
	if (len(strV) % 2) != 0 {
		strV = "0" + strV
	}
	b, _ := hex.DecodeString(strV)
	//TODO
	//负值的处理
	for k, _ := range b {
		b[k] = b[k] + 0x33
	}
	//颠倒
	B := make([]byte, len(b))
	for k, v := range b {
		B[len(b)-1-k] = v
	}
	if len(B) == 1 {
		B = append(B, 0x33)
	}
	return B
}

//uint8ValueTosBCD 整数转压缩BCD
func uint8ValueTosBCD(v uint8) byte {
	strV := fmt.Sprintf("%d", v)
	//长度不为偶数时
	if (len(strV) % 2) != 0 {
		strV = "0" + strV
	}
	b, _ := hex.DecodeString(strV)
	B := b[0] + 0x33
	return B
}

//fourBytesToValue
//0x53 0x81 0x33 0x33 => 20000

func fourBytesToValue(buf []byte) float64 {
	b := []byte{buf[0] - 0x33, buf[1] - 0x33, buf[2] - 0x33, buf[3] - 0x33}
	v := binary.LittleEndian.Uint32(b)
	return float64(v)
}

func uintValutToFourBytes(d uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, d)
	return []byte{(b[0] + 0x33), (b[1] + 0x33), (b[2] + 0x33), (b[3] + 0x33)}
}
