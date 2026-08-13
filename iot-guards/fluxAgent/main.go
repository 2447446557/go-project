package main

import (
	"crypto/rand"
	"fluxAgent/flux"
	"fluxAgent/libs"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"github.com/influxdata/influxdb1-client/models"

	"github.com/gogf/gf/os/gcfg"
	log "github.com/gogf/gf/os/glog"
)

// 版本信息
var (
	AppName   string
	Version   string
	BuiltTime string
	CommitID  string
)

type task struct {
	id       uint32   // 订单编号
	callback chan int // 任务协程编号
	channel  string
	ct       float64
	tsp      time.Time
}

const FLUSH_ALL_HOURS = "flush"
const FIX_HOURS = "fix"
const REALTIME_CALC = "realtime"

var chTaskList = make([]chan task, taskNum) // 任务协程列表

var wg sync.WaitGroup

var arr = [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

func task_init() {
	for i := 0; i < taskNum; i++ {
		wg.Add(1)
		chTaskList[i] = make(chan task) // 任务协程登记
		go working(chTaskList[i], i)    // 任务协程开门大吉，待命中
	}
}

var qconf flux.QueryConfig
var submmitUrl string
var channels = sync.Map{}
var channelCount = 0
var taskCount = 0
var rangeDate = time.Unix(0, 0)
var mode = FLUSH_ALL_HOURS
var taskNum = gcfg.Instance().GetInt("taskNum") // 准备找16个任务协程
var taskInterval = gcfg.Instance().GetInt("taskInterval")
var taskID int
var inputChannel string

func init() {
	// log.SetLogFuncCall(true)
	// log.SetLogFuncCallDepth(3)

}

func main() {
	//日志
	log.SetFlags(log.F_TIME_DATE | log.F_TIME_MILLI | log.F_FILE_SHORT)
	//打印启动信息
	if len(AppName) == 0 {
		log.Info("fluxAgent dev")
	} else {
		log.Info(AppName, " ", Version, " ", BuiltTime, " ", CommitID)
	}

	log.Info(fmt.Sprintf("Copyright © 2015 - %d Zhonghetk Technology Ltd,.", time.Now().Year()))
	log.Info("RPG start...")

	log.SetAsync(true)
	logLevel := gcfg.Instance().GetString("logLevel")
	log.SetLevelStr(logLevel)
	interval := gcfg.Instance().GetInt64("url.interval")
	if interval == 0 {
		interval = 3600
	}
	log.Info("process interval", interval, "s")

	taskID = 0
	task_init() // 任务协程就绪
	wg.Wait()   // 等待所有任务协程就绪

	if len(os.Args) > 1 {
		inputDate, err := time.Parse("2006-01-02", os.Args[1]) //返回的是UTC时间
		if err == nil {
			rangeDate = inputDate
		}
	}
	if len(os.Args) > 2 {
		if os.Args[2] == "fix" {
			mode = os.Args[2]
		} else {
			inputChannel = os.Args[2]
		}
	}
	if len(os.Args) > 3 {
		inputChannel = os.Args[3]
	}
	//flux数据配置
	addr := gcfg.Instance().GetString("flux.host")
	user := gcfg.Instance().GetString("flux.user")
	password := gcfg.Instance().GetString("flux.password")
	dbname := gcfg.Instance().GetString("flux.dbname")
	qconf = flux.QueryConfig{
		Addr:     addr,
		User:     user,
		Password: password,
		DbName:   dbname,
	}
	listUrl := gcfg.Instance().GetString("url.list")
	submmitUrl = gcfg.Instance().GetString("url.submmit")
	projects := gcfg.Instance().GetInts("projects")
	if len(projects) == 0 {
		log.Error("no projects. quit.")
		return
	}

	for {
		for _, p := range projects {
			//循环遍历每一个项目
			//获取项目的表计channel数据
			//当天的数据不应返回未发生的小时
			_, channelData, err := libs.List(listUrl, p, rangeDate.Format("2006-01-02"))
			if err != nil {
				log.Error("List error:", err)
				continue
			}
			if g.IsNil(channelData) {
				log.Warning("no channel data")
				continue
			}
			log.Info("total channel count:", len(channelData))
			for _, ch := range channelData {
				if len(inputChannel) > 0 && ch.Channel != inputChannel {
					continue
				}
				if rangeDate.Unix() != 0 && len(ch.HoursWithoutData) == 0 {
					continue
				}
				channels.Store(ch.Channel, ch)
				channelCount++
				taskCount = taskCount + len(ch.HoursWithoutData)
			}
		}

		if channelCount != 0 {
			log.Info("channel to process:", channelCount)
			t1 := rangeDate

			channels.Range(func(key, value interface{}) bool {
				ch := value.(libs.ResponseData)
				//循环遍历每一个channel
				ct, err := libs.ParseCtStringToFloat64(ch.Ct)
				if err != nil {
					log.Warning("channel", ch.Channel, "ct error:", err)
				}
				//wg.Wait()
				if t1.Unix() == 0 {
					//无指定日期

					//如果ch.HoursWithoutData大于0，表示当天之前存在遗漏的小时数据
					//需要进行continus-query，然后补足
					if len(ch.HoursWithoutData) > 1 {
						//补算缺少的小时数据
						log.Info("channel", ch.Channel, "leak count:", len(ch.HoursWithoutData))
						//对应channel进行continus-query，然后按小时补足
						//仍然可能存在遗漏
						cnt, _ := flux.UpdateChannelLast24HourByTime(qconf, ch.Channel, time.Now())
						if cnt > 0 {
							for _, v := range ch.HoursWithoutData {
								t, err := time.Parse("2006-01-02 15:04:05", v)
								if err != nil {
									log.Error("channel", ch.Channel, err)
									continue
								}
								if t.Add(-8*time.Hour).UnixNano() > time.Now().UnixNano() {
									//超出过当前时间不处理
									continue
								} else {
									//未超出当前时间
									log.Info("[", taskID+1, "/", taskCount, "]", ch.Channel, ":", v)
									//增加任务
									wg.Add(1)
									process2(ch.Channel, ct, t, false)
									time.Sleep(time.Duration(taskInterval) * time.Millisecond)
								}
							}
						} else {
							//递增任务id，保持与总任务数量一致
							taskID = taskID + len(ch.HoursWithoutData)
							log.Warning("[", taskID, "/", taskCount, "]", ch.Channel, " 无法补上遗漏的数据")
						}

					} else {
						wg.Add(1)
						process2(ch.Channel, ct, t1, true) // 给任务协程派活
						time.Sleep(time.Duration(taskInterval) * time.Millisecond)
					}

					//补足完成之后，再进行计算当前最新小时数据

				} else {
					//指定日期处理
					// 模式判断
					if mode == FLUSH_ALL_HOURS {
						//完全重算模式
						//更新指定日期的全部小时数据
						t := t1
						for i := 1; i < 25; i++ {
							t = t.Add(time.Duration(3600+1) * time.Second)
							log.Info("channel", ch.Channel, ":", t)
							//增加任务
							wg.Add(1)
							process2(ch.Channel, ct, t, false)
							time.Sleep(time.Duration(taskInterval) * time.Millisecond)
						}
					} else if mode == FIX_HOURS {
						//补数据模式
						//补算缺少的小时数据
						log.Info("channel", ch.Channel, "fix count:", len(ch.HoursWithoutData))
						for _, v := range ch.HoursWithoutData {
							t, err := time.Parse("2006-01-02 15:04:05", v)
							if err != nil {
								log.Error("channel", ch.Channel, err)
								continue
							}
							//t
							if t.Add(-8*time.Hour).UnixNano() > time.Now().UnixNano() {
								//超出过当前时间不处理
								continue
							} else {
								//未超出当前时间
								log.Info("[", taskID+1, "/", taskCount, "]", ch.Channel, ":", v)
								//增加任务
								wg.Add(1)
								process2(ch.Channel, ct, t, false)
								time.Sleep(time.Duration(taskInterval) * time.Millisecond)
							}
						}
					}
				}
				return true
			})
		}
		if rangeDate.Unix() == 0 {
			//等待指定时间
			time.Sleep(time.Duration(interval) * time.Second)
		} else {
			return
		}

	}
}

func process2(channel string, ct float64, tsp time.Time, delete bool) {

	taskID++
	id := taskID                                                                     // 来个订单
	callack := make(chan int)                                                        // 把返程的招呼打好
	t := task{id: uint32(id), channel: channel, ct: ct, tsp: tsp, callback: callack} // 订单起草完毕
	//log.Debug("task", id%taskNum)
	chTasks := chTaskList[id%taskNum] // 随机选择一个任务协程,因为id都是随机生成的，取余数也是一个随机值
	chTasks <- t                      // 发任务

	msg := <-callack // 拿到任务协程编号
	if msg < 0 {
		//处理失败
		log.Warningf("[ %d / %d ] channel %s, task %v，worker %v, failed", id, taskCount, channel, id%taskNum, msg)

		// 实时计算
		switch msg {
		case -99999: //实时计算模式、且查询失败（非查询结果为空）时
			{
				//移除该channel
				channels.Delete(channel)
				channelCount--
				log.Infof("[ %d / %d ] channel %s removed", id, taskCount, channel)
			}
		case -99404: //实时计算模式、且不存在channel
			{
				//标记该channel为不可用channel
			}
		case -88999: //补数据fix模式、且查询失败（非查询结果为空）时
			{
				//移除该channel
				channels.Delete(channel)
				channelCount--
				log.Infof("[ %d / %d ] channel %s removed", id, taskCount, channel)
			}
		case -88404: //补数据fix模式、且不存在channel
			{
				//标记该channel，缺少数据

			}
		default:

		}

	} else {
		//处理成功
		if delete == true {
			//不是补数据模式，移除该channel
			channels.Delete(channel)
			channelCount--
		}
		log.Infof("[%d / %d] channel %s, task %v，worker %v, finished", id, taskCount, channel, id%taskNum, msg)
	}
	wg.Done()
}

// 生成订单号
func randomString(n int) uint32 {
	var b []string
	for i := 0; i < n; i++ {
		num, _ := rand.Int(rand.Reader, big.NewInt(int64(len(arr))))
		// 1.将 *big.Int 转化为 int64
		// 2.将 int 64 转化为 int
		// 3.将 int 转化为 string
		b = append(b, strconv.Itoa(arr[int(num.Int64())]))
	}

	str := strings.Join(b, "") // 拼接字符串
	a, _ := strconv.Atoi(str)  // string 转 int
	yes := uint32(a)           // int 转 uint32
	return yes
}

// 干活的，乙方
// 任务协程
// 接收、处理任务(chan)，返回任务协程编号
func working(chTasks chan task, num int) {

	log.Infof("task %v standby...", num)
	wg.Done()
	for {
		t := <-chTasks // 获取任务
		num = int(t.id)
		// （业务逻辑）
		_, ok := channels.Load(t.channel)
		if !ok {
			log.Info("[", t.id, "/", taskCount, "]", t.channel, "already removed from lists，quit")
			t.callback <- num * -1
			continue
		}
		// 获取channel的小时数据
		var data models.Row
		var err error
		if t.tsp.Unix() == 0 {
			//没有指定时间，实时计算模式
			log.Info("[", t.id, "/", taskCount, "]", t.channel, ", ct:", t.ct, " realtime:", time.Now().Format("2006-01-02 15:00:00"))
			data, err = flux.GetChannel(qconf, t.channel)
			if err != nil {
				if err == flux.ErrChannelIsNotExisted {
					//flux不存在channel
					num = -99404
				} else {
					//查询失败（非查询结果为空）
					log.Error("[", t.id, "/", taskCount, "]", t.channel, err)
					num = -99999
				}
				t.callback <- num // 返回任务协程编号
				continue
			}
		} else {
			//指定时间，fix模式
			log.Info("[", t.id, "/", taskCount, "]", t.channel, ", ct:", t.ct, " fix:", t.tsp.Format("2006-01-02 15:00:00"))
			data, err = flux.GetChannelByTime(qconf, t.channel, t.tsp.Add(-7*time.Hour).Add(1*time.Second)) //时间转换
			if err != nil {
				if err == flux.ErrChannelIsNotExisted {
					//指定时段内，不存在channel
					num = -88404
				} else {
					//查询失败（非查询结果为空）
					log.Error("[", t.id, "/", taskCount, "]", t.channel, err)
					num = -88999
				}
				t.callback <- num // 返回任务协程编号
				continue
			}
		}
		if err != nil {

		} else {
			//data
			//{"name":"21002026155_hour","columns":["time","degree","ep"],"values":[["2022-01-08T06:00:00Z",34.9,34.9],["2022-01-08T05:00:00Z",34.9,34.9]]}
			//
			ret := libs.RetData{}
			if len(data.Columns) > 1 {
				degreeIndex := 1
				isDegree := false
				for k, v := range data.Columns {
					if v == "degree" {
						degreeIndex = k
						isDegree = true
						break
					}
				}
				if len(data.Values) == 2 {
					log.Debug("[", t.id, "/", taskCount, "]", "flux ret datetime:", data.Values[1][0], data.Values[0][0])
					//channel，开始时间，开始值；结束时间，结束值；差值
					ret.Channel = t.channel
					ret.StartTime = gtime.New(data.Values[1][0]).Unix() //无需转换时区
					if t.tsp.Unix() == 0 {
						//不指定时间
						if ret.StartTime != gtime.Now().StartOfHour().Add(-1*time.Hour).Unix() {
							//返回数据的开始时间，不是上一个小时
							//1：表计当前小时已上报数据，但是continue-query还未执行
							//2：表计当前小时还未上报任何数据，continue-query已执行也无法满足
							log.Debug("[", t.id, "/", taskCount, "]", t.channel, " 实时数据缺失，上次上报时间为：", data.Values[1][0])
							num = num * -1
							t.callback <- num // 返回任务协程编号
							continue
						}
					} else {
						//fix模式
						if ret.StartTime != t.tsp.Add(-8*time.Hour).Unix() {
							//返回数据的开始时间，不是指定时间的上一个小时
							log.Error("[", t.id, "/", taskCount, "]", t.channel, " 历史数据缺失，上次上报时间为：", data.Values[1][0])
							num = num * -1
							t.callback <- num // 返回任务协程编号
							continue
						}
					}

					if isDegree {
						//degree字段，不需要乘CT
						ret.StartValue = libs.Float2Float(gconv.Float64(data.Values[1][degreeIndex]))
					} else {
						//ep，需要乘CT
						ret.StartValue = libs.Float2Float(gconv.Float64(data.Values[1][degreeIndex]) * t.ct)
					}

					ret.EndTime = gtime.New(data.Values[0][0]).Unix() //无需转换时区
					if isDegree {
						ret.EndValue = libs.Float2Float(gconv.Float64(data.Values[0][degreeIndex]))
					} else {
						ret.EndValue = libs.Float2Float(gconv.Float64(data.Values[0][degreeIndex]) * t.ct)
					}

					ret.Value = libs.Float2Float(ret.EndValue - ret.StartValue)
				}

				log.Debug("[", t.id, "/", taskCount, "]", gtime.NewFromTimeStamp(ret.StartTime), gtime.NewFromTimeStamp(ret.EndTime))

				//并发提交
				go submit(submmitUrl, ret, t.id, taskCount)

				//无论成败，均按成功返回
				t.callback <- num // 返回任务协程编号
				continue
			} else {
				num = num * -1
				//log.Warning("[", t.id, "]", "data error", data)
			}
		}
		//返回
		t.callback <- num // 返回任务协程编号
	}

}

// 提交处理结果到后端服务保存
func submit(url string, ret libs.RetData, id uint32, taskCount int) {
	// 提交
	_, rep, err := libs.Submmit(url, ret)
	if err != nil {
		log.Error("[", id, "/", taskCount, "]", "submmit error:", err)

	} else {
		//log.Debug("[", t.id, "]", rep)
		if rep.Head != 201 {
			log.Warning("[", id, "/", taskCount, "]", "submmit failed:", rep.Message)

		}
	}
}
