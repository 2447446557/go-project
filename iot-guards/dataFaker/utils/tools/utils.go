package tools

import (
	"math"
	"math/rand"
	"time"
)

//ToFixed 四舍五入 取精度
func ToFixed(f float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	fv := 0.0000000001 + f //对浮点数产生.xxx999999999 计算不准进行处理
	return math.Floor(fv*shift+.5) / shift
}
func ToFixedFloat32(f float64, places int) float32 {
	shift := math.Pow(10, float64(places))
	fv := 0.0000000001 + f //对浮点数产生.xxx999999999 计算不准进行处理
	return float32(math.Floor(fv*shift+.5) / shift)
}

// GetRandFloat64 GetRandFloat64 随机获取开始和结束之间的值
func GetRandFloat32(start, end float64) float32 {
	rand.Seed(time.Now().UnixNano())
	c := rand.Float64() * (end - start)
	return ToFixedFloat32(start+c, 2)
}

// GetToFixedRandFloat32 GetToFixedRandFloat32 随机获取开始和结束之间的值，小数位数指定
func GetToFixedRandFloat32(start, end float64, places int) float32 {
	rand.Seed(time.Now().UnixNano())
	c := rand.Float64() * (end - start)
	return ToFixedFloat32(start+c, places)
}

// GetRandInt 获取范围内的随机整数
func GetRandInt(start, end int) int {
	rand.Seed(time.Now().UnixNano())
	randNum := rand.Intn(end + 1 - start)
	return randNum + start
}
