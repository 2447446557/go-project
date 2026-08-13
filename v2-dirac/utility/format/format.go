package format

import (
	"fmt"
	"strconv"
)

func SaveTwoDecimal(f float64, n int) float64 {
	s := "%." + fmt.Sprintf("%df", n)
	v, _ := strconv.ParseFloat(fmt.Sprintf(s, f), 64)
	return v
}
