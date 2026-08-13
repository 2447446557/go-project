package main

import (
	"clearFluxAgent/flux"
	"fmt"
	"github.com/gogf/gf/os/glog"
	"time"

	"github.com/gogf/gf/frame/g"

	log "github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
)

type Blank struct {
	StartDate  *gtime.Time            `json:"start_date"`
	EndDate    *gtime.Time            `json:"end_date"`
	StartValue map[string]interface{} `json:"start_value"`
	EndValue   map[string]interface{} `json:"end_value"`
}

var (
	interval = g.Cfg().GetInt("flux.interval")
)

// 获取间隔函数和值
func getIntervalData(data []map[string]interface{}) []*Blank {
	ret := []*Blank{}
	var temp *Blank
	/*for i, datum := range data {

		// 自己不空，但下一个是空
		if temp == nil && i < len(data)-1 && !checkIsBlank(datum) && checkIsBlank(data[i+1]) {
			temp = &Blank{}
			temp.StartDate = gtime.New(datum["time"])
			temp.StartValue = datum
		}

		// 自己空，但下一个不空
		if temp != nil && i < len(data)-1 && checkIsBlank(datum) && !checkIsBlank(data[i+1]) {
			temp.EndDate = gtime.New(data[i+1]["time"])
			temp.EndValue = data[i+1]
			ret = append(ret, temp)
			temp = nil
		}
	}*/
	// 如果一个小时内没有数据，就添加到时间间隔。
	for i := 0; i < len(data)-1; i++ {
		if gtime.New(data[i+1]["time"]).Sub(gtime.New(data[i]["time"])).Hours() > 1 {
			ok := checkDataIsValid(data[i], data[i+1])
			if !ok {
				continue
			}
			temp = &Blank{
				StartValue: data[i],
				StartDate:  gtime.New(data[i]["time"]),
				EndDate:    gtime.New(data[i+1]["time"]),
				EndValue:   data[i+1],
			}
			ret = append(ret, temp)
			temp = nil
		}
	}
	return ret
}

// 校验数据的合法性，如果数据不存在是，直接返回
func checkDataIsValid(first map[string]interface{}, second map[string]interface{}) bool {
	// EP 后面数必须大于前面，且开始、结束值不能为0
	if _, ok := first["ep"]; ok {
		f := gconv.Float64(first["ep"])
		s := gconv.Float64(second["ep"])
		if f == 0 {
			log.Warningf("begin data invalid,first:%v,second:%v", first, second)
			return false
		}
		if s == 0 {
			log.Warningf("begin data invalid,first:%v,second:%v", first, second)
			return false
		}
		if f > s {
			log.Warningf("data invalid,first:%v,second:%v", first, second)
			return false
		}
	}

	// DEGREE 后面数必须大于前面，且开始、结束值不能为0
	if _, ok := first["degree"]; ok {
		f := gconv.Float64(first["degree"])
		s := gconv.Float64(second["degree"])
		if f == 0 {
			log.Warningf("begin data invalid,first:%v,second:%v", first, second)
			return false
		}
		if s == 0 {
			log.Warningf("begin data invalid,first:%v,second:%v", first, second)
			return false
		}
		if f > s {
			log.Warningf("data invalid,first:%v,second:%v", first, second)
			return false
		}
	}
	return true
}

// 校验是否是空白
func checkIsBlank(data map[string]interface{}) bool {
	flag := true
	for key, i2 := range data {
		if key == "time" || key == "sc" {
			continue
		}
		if gconv.Float64(i2) > 0 || gconv.Float64(i2) < 0 {
			flag = false
			break
		}
	}
	return flag
}

// 修复数据，时间类线性函数
// y = k * x + b; k 是从开始值到当前位置的秒数；x 是(结束值-起始值)/(秒数)；b 是起始值；
func fixIntervalData(blank []*Blank, channel string, setup string) error {
	for i, bl := range blank {
		x := map[string]float64{}
		b := map[string]float64{}
		// 1 形成时间的线性函数
		for s, i := range bl.StartValue {
			if s == "time" {
				continue
			}
			x[s] = (gconv.Float64(bl.EndValue[s]) - gconv.Float64(i)) / float64(bl.EndDate.Unix()-bl.StartDate.Unix())
			b[s] = gconv.Float64(bl.StartValue[s]) - (float64(bl.StartDate.Unix()) * x[s])
		}
		// 2 每隔一个整点的01秒补充数据
		start := bl.StartDate
		yy := []map[string]interface{}{}
		log.Infof("%s,%s", bl.StartDate, bl.EndDate)
		for start.Unix() < bl.EndDate.Unix() {
			start = start.Add(1 * time.Hour)
			// 生成 y 并插入到数据库中
			t := start.StartOfHour().Add(1 * time.Second)
			if t.Unix() > bl.EndDate.Unix() {
				continue
			}
			y := map[string]interface{}{
				"time": t,
			}
			for i := range x {
				y[i] = gconv.Float64(fmt.Sprintf("%.2f", float64(t.Unix())*x[i]+b[i]))
			}
			yy = append(yy, y)
		}
		// 删除数据
		err := flux.Delete(channel, bl.StartDate, bl.EndDate)
		if err != nil {
			return err
		}
		// 插入数据到 influx
		err = flux.InsertExec(flux.InfluxClient, channel, yy)
		if err != nil {
			return err
		}
		log.Infof("%s: [%d/%d] finish", setup, i+1, len(blank))
	}
	return nil
}

func fixInterval(channel string, start *gtime.Time, end *gtime.Time) {
	for start.Unix() <= end.Unix() {
		prevDate := start.AddDate(0, 0, -1)
		nextDate := start
		// 当天
		prev, next, err := fix(channel, nextDate, nextDate.AddDate(0, 0, 1), "SETUP 1")
		if err != nil {
			glog.Error(err)
		}
		// 前一天 + 当天
		if prev != nil {
			prevDate = prev
		}
		_, _, err = fix(channel, nextDate.AddDate(0, 0, -1), nextDate, "SETUP 2")
		if err != nil {
			glog.Error(err)
		}
		// 当天+后一天
		if next != nil {
			nextDate = next
		}
		_, _, err = fix(channel, nextDate, prevDate.AddDate(0, 0, 2), "SETUP 3")
		if err != nil {
			glog.Error(err)
		}
		start = start.AddDate(0, 0, 1)
	}
}
