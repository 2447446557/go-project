package parse

import (
	"fmt"
	"github.com/gogf/gf/v2/util/gconv"
	"regexp"
	"strconv"
	"strings"
)

func getCrc(data []byte) byte {
	var sum = 0
	for i := 0; i < len(data); i++ {
		sum += int(data[i])
	}

	if sum > 0xFF {
		sum = sum % 256
	}
	return byte(sum)
}

func getByte(address string) []byte {
	// 将地址切换并转换成十六进制，再转换成字节
	res := make([]byte, 0, len(address)/2)
	for i := 0; i < len(address)-1; i = i + 2 {
		res = append(res, gconv.Byte(HexToInt(address[i:i+2])))
	}

	return res
}

func getHexString(data []byte) string {
	str := ""
	for i := 0; i < len(data); i++ {
		str += fmt.Sprintf("%02X", data[i])
	}
	return str
}

func getAddress(s string) string {
	return strings.Join(parseReverseData(s), "")
}

// 0D 33323535 33333333 32323232 32 9216
func getIntData(s string) int {
	var (
		data = parseReverseData(s)
		res  = ""
		i    int64
	)
	for _, datum := range data {
		res += fmt.Sprintf("%02X", HexToInt(datum)-0x33)
	}
	i, _ = strconv.ParseInt(res, 16, 32)
	if ok, err := regexp.MatchString(".*[abcdefABCDEF]+.*", res); err == nil && ok {
		i, _ = strconv.ParseInt(res, 16, 32)
	} else {
		i = gconv.Int64(res)
	}

	return int(i)
}

// 解析需要翻转的数字
func parseReverseData(s string) []string {
	var res []string
	for i := len(s) - 2; i >= 0; i = i - 2 {
		res = append(res, s[i:i+2])
	}
	return res
}

func HexToInt(data string) int {
	n, _ := strconv.ParseUint(data, 16, 32)
	return int(n)
}

func SaveTwoDecimal(n int, f float64) float64 {
	s := "%." + fmt.Sprintf("%df", n)
	v, _ := strconv.ParseFloat(fmt.Sprintf(s, f), 64)
	return v
}

func getFloatDataBCD(b []byte) float64 {
	return gconv.Float64(getIntBCDData(b))
}

func getIntBCDData(b []byte) int {
	var (
		res = ""
		in  int64
	)
	for i := len(b) - 1; i >= 0; i-- {
		source := []byte{b[i] - 0x33}
		before := Bcd(source)
		res += before
	}
	if ok, err := regexp.MatchString(".*[abcdefABCDEF]+.*", res); err == nil && ok {
		in, _ = strconv.ParseInt(res, 16, 32)
	} else {
		in = gconv.Int64(res)
	}

	return int(in)
}

func Bcd(b []byte) string {
	var number string
	for _, i := range b {
		number += fmt.Sprintf("%02x", i)
	}

	pos := strings.LastIndex(number, "F")
	if pos == 8 {
		return "0"
	}

	return number[pos+1:]

}
