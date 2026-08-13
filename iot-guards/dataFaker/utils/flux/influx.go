package flux

import (
	"fmt"

	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	client "github.com/influxdata/influxdb1-client/v2"
)

func Get(channel string, start, end *gtime.Time) map[string][]map[string]interface{} {
	sql := fmt.Sprintf("SELECT * FROM \"%v\" WHERE time >= '%v' AND time < '%v';", channel, start.UTC(), end.UTC())
	glog.Info(sql)
	exec, err := QueryExec(New(), sql)
	if err != nil {
		glog.Errorf("influx get err:%v", err)
		return nil
	}
	return GetMulColFormInfluxDb(&exec)
}

func GetMulColFormInfluxDb(cs *[]client.Result) map[string][]map[string]interface{} {
	res := map[string][]map[string]interface{}{}
	for _, c := range *cs {
		if c.Series == nil {
			continue
		}
		name := c.Series[0].Name
		col := c.Series[0].Columns
		val := c.Series[0].Values
		for i := 0; i < len(val); i++ {
			r := map[string]interface{}{}
			vali := c.Series[0].Values[i]
			vali[0] = gtime.New(gtime.New(vali[0]).Unix())
			for j := 0; j < len(col); j++ {
				r[col[j]] = vali[j]
			}
			if _, ok := res[name]; !ok {
				res[name] = []map[string]interface{}{}
			}
			res[name] = append(res[name], r)
		}
	}
	return res
}
