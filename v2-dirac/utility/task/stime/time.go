package stime

import (
	"fmt"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

/**
返回指定的时间
*/

func TimingTask(second, minute, hour, day, month, week string) string {
	cronWeek := "*"
	if week != "" {
		date := make([]string, 0)
		for _, v := range gstr.Split(week, ",") {
			date = append(date, gconv.String(gconv.Int(v)-1))
		}
		cronWeek = gstr.Join(date, ",")
	}
	cronTime := fmt.Sprintf("%v %v %v %v %v %v", second, minute, hour, day, month, cronWeek)

	return cronTime
}
