package main

import (
	"clearFluxAgent/flux"
	"clearFluxAgent/libs"
	"os"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
)

/**
清理influx中存在的错误数据
*/
var (
	timeNow      = gtime.Now().StartOfDay()
	inputChannel = ""
)

func main() {
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)
	if len(os.Args) > 1 {
		inputDate := gtime.New(os.Args[1]) //返回的是UTC时间
		log.Debug(inputDate)
		if inputDate == nil {
			log.Error("please input date")
			return
		}
		timeNow = inputDate
	}
	if len(os.Args) == 3 && len(os.Args[2]) > 0 {
		inputChannel = os.Args[2]
	}

	flux.Init()
	listUrl := gcfg.Instance().GetString("url.list")
	projects := gcfg.Instance().GetInts("projects")
	//循环遍历每一个项目
	for _, p := range projects {
		// 1 获取channel
		_, channelData, err := libs.List(listUrl, p, timeNow.Format("Y-m-d"))
		if err != nil {
			log.Error("List error:", err)
			continue
		}
		if g.IsNil(channelData) {
			log.Warning("no channel data")
			continue
		}
		log.Info("get channel id success")
		for i, datum := range channelData {
			if len(inputChannel) > 0 && datum.Channel != inputChannel {
				continue
			}
			// 2 获取influx
			log.Infof("[%d/%d] cur fix channel %s", i+1, len(channelData), datum.Channel)
			prevDate := timeNow.AddDate(0, 0, 1)
			nextDate := timeNow
			// 当天
			prev, next, err := fix(datum.Channel, timeNow, timeNow.AddDate(0, 0, 1), "SETUP 1")
			if err != nil {
				log.Error(err)
				continue
			}
			// 前一天 + 当天
			if prev != nil {
				prevDate = prev
			}
			_, _, err = fix(datum.Channel, timeNow.AddDate(0, 0, -1), prevDate, "SETUP 2")
			if err != nil {
				return
			}
			// 当天+后一天
			if next != nil {
				nextDate = next
			}
			_, _, err = fix(datum.Channel, nextDate, timeNow.AddDate(0, 0, 2), "SETUP 3")
			if err != nil {
				return
			}
		}
	}
	flux.Close()
}

func fix(channel string, start *gtime.Time, end *gtime.Time, setup string) (*gtime.Time, *gtime.Time, error) {
	log.Debug("fix", setup, channel, start, end)
	data := flux.Get(channel, start, end)

	var prevDate, nextDate *gtime.Time
	lens := 0
	for _, i := range data {
		log.Info("flux.Get, data count:", len(i))
		if len(i) == 0 {
			continue
		}
		lens = len(i)
		// 3 验证数据
		curBlank := getIntervalData(i)
		if len(curBlank) == 0 {
			log.Warning("channel %v, curBlank ==0", channel, "not found dirty-data-point")
			continue
		}
		log.Debug("fount dirty-data-point :", len(curBlank))
		// 4 修复数据
		err := fixIntervalData(curBlank, channel, setup)
		if err != nil {
			return nil, nil, err
		}
		// 5.1 保存当天起始位置
		if prevDate == nil {
			prevDate = curBlank[0].StartDate
		}
		// 5.2 保存当天结束位置
		if nextDate == nil {
			nextDate = curBlank[len(curBlank)-1].EndDate
		}
	}
	log.Infof("%s: get channel %s data success,len:%d", setup, channel, lens)
	time.Sleep(time.Duration(interval) * time.Millisecond)
	return prevDate, nextDate, nil
}
