package flux

import (
	"errors"
	"fmt"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/frame/g"
	_ "github.com/influxdata/influxdb1-client"
	client "github.com/influxdata/influxdb1-client/v2"
)

/*
*
influx 客户端
*/
var (
	serverURL    = g.Cfg().GetString("flux.host")
	dbname       = g.Cfg().GetString("flux.dbname")
	InfluxClient *client.Client
)

func New() client.Client {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: serverURL,
		//Username: username,
		//Password: password,
	})
	if err != nil {
		glog.Errorf("Error creating InfluxDB Client:%v", err.Error())
		return nil
	}
	defer c.Close()

	return c
}

// QueryExec 执行查询 -
func QueryExec(c client.Client, command string) ([]client.Result, error) {
	q := client.NewQuery(command, dbname, "")
	if response, err := c.Query(q); err == nil && response.Error() == nil {
		return response.Results, nil
	} else if err != nil {
		return nil, err
	} else {
		return nil, errors.New(response.Err)
	}
}

// InsertExec 插入数据
func InsertExec(c *client.Client, channel string, data []map[string]interface{}) error {
	if len(data) == 0 {
		return nil
	}
	bp, _ := client.NewBatchPoints(client.BatchPointsConfig{
		Database:  dbname,
		Precision: "ns",
	})
	tags := map[string]string{}

	for i := 0; i < len(data); i++ {
		data[i]["st"] = gconv.Int(data[i]["st"])
		pt, err := client.NewPoint(channel, tags, data[i], gtime.New(data[i]["time"]).UTC().Time)
		if err != nil {
			fmt.Println("Error: ", err.Error())
		}
		bp.AddPoint(pt)
	}
	glog.Infof("insert new data,%+v", bp.Points())
	err := (*c).Write(bp)
	if err != nil {
		glog.Errorf("insert influx db failed,err:%v", err)
		return err
	}
	return nil
}

// Delete 删除数据
func Delete(channel string, start, end *gtime.Time) error {
	sql := fmt.Sprintf(`delete from "%s" where time > '%s' AND time < '%s'`, channel, start.UTC(), end.UTC())
	glog.Info(sql)
	q := client.NewQuery(sql, dbname, "")
	if response, err := (*InfluxClient).Query(q); err == nil && response.Error() == nil {
		return nil
	} else if err != nil {
		glog.Info("err1 ", err)

		return err
	} else {
		glog.Info("err2 ", response.Err)
		return errors.New(response.Err)
	}
}
