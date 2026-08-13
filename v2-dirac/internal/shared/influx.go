package energy

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	client "github.com/influxdata/influxdb1-client/v2"
)

/**
influx 客户端
*/

type Client struct {
	C      *client.Client
	DBName string
}

func New(url string, dbName string) *Client {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: url,
	})
	if err != nil {
		glog.Errorf(context.TODO(), "creating influxdb client failed,err:%v", err.Error())
		return nil
	}
	if c == nil {
		glog.Errorf(context.TODO(), "creating influxdb client failed.")
		return nil
	}
	return &Client{
		C:      &c,
		DBName: dbName,
	}
}

func Insert(c *Client, data []map[string]interface{}) (error, int) {
	if len(data) == 0 {
		return nil, 0
	}
	bp, _ := client.NewBatchPoints(client.BatchPointsConfig{
		Database:  gconv.String(c.DBName),
		Precision: "ns",
	})
	tags := map[string]string{}
	for i := 1; i <= len(data); i++ {
		channel := gconv.String(data[i-1]["channel"])
		fields := gconv.Map(data[i-1]["data"])
		pt, err := client.NewPoint(channel, tags, fields, gtime.New(fields["time"]).UTC().Time)
		if err != nil {
			fmt.Println("Error: ", err.Error())
		}
		bp.AddPoint(pt)
		if i%20 == 0 || i == len(data) {
			err = (*c.C).Write(bp)
			if err != nil {
				glog.Errorf(context.TODO(), "insert influx db failed,err:%v", err)
				return err, i - 20
			}
			bp, _ = client.NewBatchPoints(client.BatchPointsConfig{
				Database:  gconv.String(c.DBName),
				Precision: "ns",
			})
		}
	}

	return nil, len(data)
}
