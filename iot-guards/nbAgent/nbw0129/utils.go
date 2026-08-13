package nbw0129

import (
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

// doJYW 数据校验域
func doJYW(data []byte) []byte {
	// fmt.Printf("doJYW data: %x", data)
	xLow := byte(0x00)
	xHigh := byte(0x00)
	if len(data) > 4 {
		//长度必须大于4
		if (len(data) % 2) == 0 {
			//长度必须为偶数
			//前两个字节手动赋值
			xHigh = data[0]
			xLow = data[1]
			for i := 1; i < (len(data) / 2); i++ {
				//循环异或计算
				xHigh = xHigh ^ data[i*2]
				xLow = xLow ^ data[i*2+1]
			}
		}
	}
	//额外异或运算
	//0x55AA 为厂家算法规定
	xHigh = xHigh ^ 0x55
	xLow = xLow ^ 0xAA
	return []byte{xLow, xHigh}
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
	if len(addr) == 14 {
		b, err := hex.DecodeString(addr)
		if err != nil {
			return nil, err
		}
		return []byte{b[6], b[5], b[4], b[3], b[2], b[1], b[0]}, nil
	}
	return nil, errors.New("address string-length must equal 14.")
}

// decodeAddressStringToBytes
func decodeAddressBytesToString(addr []byte) (string, error) {
	if len(addr) == 7 {
		return fmt.Sprintf("%x%x%x%x%x%x%x", addr[6], addr[5], addr[4], addr[3], addr[2], addr[1], addr[0]), nil
	}
	return "", errors.New("address bytes-length must euqal 7.")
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
