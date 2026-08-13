package fix

import (
	"clearFluxAgent/flux"
	"fmt"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"strconv"
	"strings"
	"time"
)

// 电表数据的修复,每一种情况不一样；

// 修复的是变比型的数据
// 存在精度损失的情况。

// 1. 查询两次之间的差值
// 2. 读取原始数据
// 3. 根据规律，读取原始数据，乘上变比，写入新的数据；

func fixElectricTable(dbName string, tableName string, start *gtime.Time, end *gtime.Time, ct int) {
	// 1 查询平均差值
	diffTime := findDiff(dbName, tableName, start, end, ct)
	// 2 修复ep
	if diffTime != nil {
		fixEp(dbName, tableName, start, diffTime, 10)
	}
	// 3 线性拟合
}

func fixEp(dbName string, tableName string, start *gtime.Time, end *gtime.Time, ct int) {
	sql := "SELECT " + strings.Join(strings.Split("", " "), ",")
	sql += fmt.Sprintf(`ep*%v as ep,eq,f,ia,ib,ic,p,pa,pb,pc,pf,pfa,pfb,pfc,qa,qb,qc,qm,st,ua,uab,ub,ubc,uc,uca,value*%v as value INTO "%v"."autogen"."%v" FROM "%v"."autogen"."%v" where time >= '%v' and time < '%v' tz('Asia/Shanghai')`,
		ct, ct, dbName, tableName, dbName, tableName, start, end)
	flux.QueryExec(flux.New(), sql)
}

func findDiff(dbName string, tableName string, start *gtime.Time, end *gtime.Time, ct int) *gtime.Time {
	sql := fmt.Sprintf(`SELECT * FROM "%v"."autogen"."%v"`, dbName, tableName)
	glog.Debug(sql)
	exec, err := flux.QueryExec(flux.New(), sql)
	if err != nil {
		return nil
	}
	data := flux.GetMulColFormInfluxDb(&exec)
	var diffTime *gtime.Time
	for _, d := range data {
		for index, m := range d {
			if index == 0 {
				glog.Debug(index, m["time"], m["ep"])
			} else {
				diff1 := gconv.Float64(m["ep"]) - gconv.Float64(d[index-1]["ep"])
				diff2 := gconv.Float64(m["ep"]) - gconv.Float64(d[index-1]["ep"])*float64(ct)
				if diff2 < diff1 && (diff2 > 0) {
					diffTime = gconv.GTime(m["time"])
					glog.Debug("------------------------------------------", diffTime)
				}
				glog.Debug(index, m["time"], m["ep"], "diff", gconv.Float64(m["ep"])-gconv.Float64(d[index-1]["ep"]))

			}

		}
	}
	return diffTime
}

// 补充未接入的历史数据
var initQ = map[string]float64{
	"2024/01/01": 0.923295455,
	"2024/01/02": 0.923295455,
	"2024/01/03": 0.988764045,
	"2024/01/04": 1.020057307,
	"2024/01/05": 1.011594203,
	"2024/01/06": 1.081504702,
	"2024/01/07": 0.99068323,
	"2024/01/08": 0.912181303,
	"2024/01/09": 0.980555556,
	"2024/01/10": 1.025641026,
	"2024/01/11": 1.002857143,
	"2024/01/12": 1.014492754,
	"2024/01/13": 1.102236422,
	"2024/01/14": 0.981191223,
	"2024/01/15": 0.924637681,
	"2024/01/16": 0.982905983,
	"2024/01/17": 0.977715877,
	"2024/01/18": 1.014124294,
	"2024/01/19": 1.017241379,
	"2024/01/20": 1.115384615,
	"2024/01/21": 0.945454545,
	"2024/01/22": 0.889487871,
	"2024/01/23": 1.045070423,
	"2024/01/24": 1.066066066,
	"2024/01/25": 1.030959752,
	"2024/01/26": 1.038585209,
	"2024/01/27": 1.087412587,
	"2024/01/28": 1.017793594,
	"2024/01/29": 0.906451613,
	"2024/01/30": 1.003236246,
	"2024/01/31": 0.968652038,
	"2024/02/01": 0.960843373,
	"2024/02/02": 1.034267913,
	"2024/02/03": 1.103092784,
	"2024/02/04": 0.950980392,
	"2024/02/05": 0.971428571,
	"2024/02/06": 1.046511628,
	"2024/02/07": 1.034364261,
	"2024/02/08": 1.013937282,
	"2024/02/09": 1.103846154,
	"2024/02/10": 1.078838174,
	"2024/02/11": 1.02991453,
	"2024/02/12": 0.966942149,
	"2024/02/13": 1.008333333,
	"2024/02/14": 0.987654321,
	"2024/02/15": 0.983805668,
	"2024/02/16": 0.995967742,
	"2024/02/17": 0.984126984,
	"2024/02/18": 0.868965517,
	"2024/02/19": 0.950819672,
	"2024/02/20": 0.96214511,
}

func supplyNoData(dbName string, tableName string, first, last *gtime.Time) {
	// 1 找到最近的一条数据
	sql := fmt.Sprintf(`SELECT * FROM "%v"."autogen"."%v" WHERE time >= '%v' ORDER BY time asc LIMIT 2 tz('Asia/Shanghai')`, dbName, tableName, last)
	cli := flux.New()
	defer cli.Close()
	c, err := flux.QueryExec(cli, sql)
	if err != nil {
		glog.Error(err)
	}
	data := flux.GetMulColFormInfluxDb(&c)
	for _, d := range data {
		if len(d) > 0 {
			start := getFloatMap(d[0])
			end := getFloatMap(d[1])
			start["f"] = 50.0
			ct := gconv.Float64(gconv.Float64(start["value"]) / gconv.Float64(start["ep"]))
			// 2 根据最近的一条数据的ep和value开始递减
			startTime := gconv.GTime(start["time"]).StartOfHour()
			for startTime.Unix() > first.Unix() {
				pointEp := (gconv.Float64(end["ep"]) - gconv.Float64(start["ep"])) * initQ[startTime.Format("Y/m/d")]
				pointEq := (gconv.Float64(end["eq"]) - gconv.Float64(start["eq"])) * initQ[startTime.Format("Y/m/d")]
				glog.Debug(gconv.Float64(end["ep"])-gconv.Float64(start["ep"]), pointEq)
				if pointEq < 0 {
					break
				}
				end = copyMap(start)
				start["time"] = startTime.Add(2 * time.Second)
				start["ep"] = SaveTwoDecimal(gconv.Float64(start["ep"])-pointEp, 2)
				start["eq"] = SaveTwoDecimal(gconv.Float64(start["eq"])-pointEp, 2)
				start["value"] = pointEp * ct
				startTime = startTime.Add(-1 * time.Hour)
				glog.Debug(start["time"], start["ep"], start["value"], "pointEp", pointEp, start)
				start["p"] = 0
				flux.InsertExec(&cli, tableName, append([]map[string]interface{}{}, start))
			}
		}
	}
}

func getFloatMap(m map[string]interface{}) map[string]interface{} {
	a := map[string]interface{}{}
	for s, i := range m {
		if s == "time" {
			a[s] = i
		} else {
			a[s] = gconv.Float64(i)
		}
	}
	return a
}

func copyMap(start map[string]interface{}) map[string]interface{} {
	c := map[string]interface{}{}
	for s, i := range start {
		c[s] = i
	}
	return c
}

func SaveTwoDecimal(f float64, n int) float64 {
	s := "%." + fmt.Sprintf("%df", n)
	v, _ := strconv.ParseFloat(fmt.Sprintf(s, f), 64)
	return v
}
