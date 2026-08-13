// Package electx BCD 电表协议解析共享库。
// 从 usrAgent/xkjh/parse 与 zjhcAgent/parse 两份同源实现中收敛而来，
// 行为与原实现一致（BCD 解码、倍率换算、两字段校验等）。
package electx

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// 字段标识（帧 data[10:14] 的十六进制）
const (
	FlagU  = "33323435" // 电压
	FlagI  = "33323535" // 电流
	FlagP  = "33323635" // 功率
	FlagPF = "33323935" // 功率因数
	FlagF  = "3335B335" // 频率
	FlagEP = "33333333" // 电能（final）
)

// ParseElectFrame 解析一帧电表上传数据。
// 返回 (地址, 字段值表, 是否集齐电能)。地址为空表示帧长不足。
func ParseElectFrame(data []byte) (string, map[string]interface{}, bool) {
	var final bool
	res := map[string]interface{}{}
	if len(data) < 14 {
		return "", res, false
	}

	flag := GetHexString(data[10:14])
	address := GetAddress(GetHexString(data[1:7]))

	switch flag {
	case FlagU:
		// 需要 21 字节（6 数据 + 帧尾）
		if len(data) < 21 {
			return "", res, false
		}
		ua := data[14:16]
		ub := data[16:18]
		uc := data[18:20]
		res["ua"] = SaveTwoDecimal(2, GetFloatDataBCD(ua)*0.1)
		res["ub"] = SaveTwoDecimal(2, GetFloatDataBCD(ub)*0.1)
		res["uc"] = SaveTwoDecimal(2, GetFloatDataBCD(uc)*0.1)
	case FlagI:
		// 需要 24 字节（9 数据 + 帧尾）
		if len(data) < 24 {
			return "", res, false
		}
		ia := data[14:17]
		ib := data[17:20]
		ic := data[20:23]
		res["ia"] = SaveTwoDecimal(2, GetFloatDataBCD(ia)*0.001)
		res["ib"] = SaveTwoDecimal(2, GetFloatDataBCD(ib)*0.001)
		res["ic"] = SaveTwoDecimal(2, GetFloatDataBCD(ic)*0.001)
	case FlagP:
		// 需要 18 字节（3 数据 + 帧尾）
		if len(data) < 18 {
			return "", res, false
		}
		d := data[14:17]
		res["p"] = SaveTwoDecimal(2, GetFloatDataBCD(d)*0.0001)
	case FlagPF:
		// 数据段 data[14:len-2]；len>=16 时切片合法（可为空 → 0，与原行为一致）
		if len(data) < 16 {
			return "", res, false
		}
		d := data[14 : len(data)-2]
		res["pf"] = SaveTwoDecimal(2, GetFloatDataBCD(d)*0.001)
	case FlagF:
		if len(data) < 16 {
			return "", res, false
		}
		d := data[14 : len(data)-2]
		res["f"] = SaveTwoDecimal(2, GetFloatDataBCD(d)*0.01)
	case FlagEP:
		if len(data) < 16 {
			return "", res, false
		}
		d := data[14 : len(data)-2]
		res["ep"] = SaveTwoDecimal(2, GetFloatDataBCD(d)*0.01)
		final = true
	}
	return address, res, final
}

// FilterFE 剥离数据前的 0xFE 填充字节（有人透传场景）。
func FilterFE(data []byte) []byte {
	for i := 0; i < len(data); i++ {
		if data[i] != 0xFE {
			return data[i:]
		}
	}
	return data
}

// BuildQueryFrame 构建抄表查询帧。
// 帧格式：68 [地址6字节] 68 11 04 [数据标识] [CRC] 16
// usrAgent 用 0xAA 占位地址（有人透传），zjhcAgent 用真实地址。
func BuildQueryFrame(address []byte, flag []byte) []byte {
	data := []byte{0x68}
	data = append(data, address...)
	data = append(data, 0x68, 0x11, 0x04)
	data = append(data, flag...)
	data = append(data, GetCrc(data))
	data = append(data, 0x16)
	return data
}

// QueryFrames 标准五项抄表指令（u/i/p/pf/ep）。
func QueryFrames(address []byte) [][]byte {
	return [][]byte{
		BuildQueryFrame(address, []byte{0x33, 0x32, 0x34, 0x35}),
		BuildQueryFrame(address, []byte{0x33, 0x32, 0x35, 0x35}),
		BuildQueryFrame(address, []byte{0x33, 0x32, 0x36, 0x35}),
		BuildQueryFrame(address, []byte{0x33, 0x32, 0x39, 0x35}),
		BuildQueryFrame(address, []byte{0x33, 0x33, 0x33, 0x33}),
	}
}

// GetCrc 帧校验和（累加取低 8 位）。
func GetCrc(data []byte) byte {
	var sum = 0
	for i := 0; i < len(data); i++ {
		sum += int(data[i])
	}
	if sum > 0xFF {
		sum = sum % 256
	}
	return byte(sum)
}

// GetByte 十六进制字符串转字节数组。
func GetByte(address string) []byte {
	res := make([]byte, 0, len(address)/2)
	for i := 0; i < len(address)-1; i += 2 {
		res = append(res, byte(HexToInt(address[i:i+2])))
	}
	return res
}

// GetHexString 字节数组转大写十六进制字符串。
func GetHexString(data []byte) string {
	str := ""
	for i := 0; i < len(data); i++ {
		str += fmt.Sprintf("%02X", data[i])
	}
	return str
}

// GetAddress 小端序地址转正序字符串。
func GetAddress(s string) string {
	return strings.Join(ParseReverseData(s), "")
}

// ParseReverseData 按字节反转十六进制字符串（小端 → 大端）。
func ParseReverseData(s string) []string {
	var res []string
	for i := len(s) - 2; i >= 0; i -= 2 {
		res = append(res, s[i:i+2])
	}
	return res
}

// HexToInt 十六进制字符串转 int。
func HexToInt(data string) int {
	n, _ := strconv.ParseUint(data, 16, 32)
	return int(n)
}

// SaveTwoDecimal 四舍五入保留 n 位小数（字符串格式化实现，与原一致）。
func SaveTwoDecimal(n int, f float64) float64 {
	s := "%." + fmt.Sprintf("%df", n)
	v, _ := strconv.ParseFloat(fmt.Sprintf(s, f), 64)
	return v
}

// GetFloatDataBCD BCD 字节转浮点数。
func GetFloatDataBCD(b []byte) float64 {
	return float64(getIntBCDData(b))
}

func getIntBCDData(b []byte) int {
	var res string
	for i := len(b) - 1; i >= 0; i-- {
		source := []byte{b[i] - 0x33}
		res += bcd(source)
	}
	if ok, err := regexp.MatchString(".*[abcdefABCDEF]+.*", res); err == nil && ok {
		in, _ := strconv.ParseInt(res, 16, 32)
		return int(in)
	}
	in, _ := strconv.ParseInt(res, 10, 64)
	return int(in)
}

func bcd(b []byte) string {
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
