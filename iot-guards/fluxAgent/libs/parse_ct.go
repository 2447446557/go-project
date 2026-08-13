package libs

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func Float2Float(num float64) float64 {
	float_num, _ := strconv.ParseFloat(fmt.Sprintf("%.6f", num), 64)
	return float_num
}

func ParseCtStringToFloat64(ct string) (float64, error) {
	ctStrArr := strings.Split(ct, "/")
	if len(ctStrArr) != 2 {
		return 1, errors.New("错误的互感比表达式")
	}
	big, err := strconv.ParseFloat(ctStrArr[0], 64)
	if err != nil {
		return 1, errors.New("非数值")
	}
	if big == 0 {
		return 1, errors.New("数值不能等于0")
	}
	little, err := strconv.ParseFloat(ctStrArr[1], 64)
	if err != nil {
		return 1, errors.New("非数值")
	}
	if little == 0 {
		return 1, errors.New("数值不能等于0")
	}
	return Float2Float(big / little), nil
}
