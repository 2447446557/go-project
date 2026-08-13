package flux

import (
	"errors"
	"fmt"
	"github.com/gogf/gf/util/gconv"
	"time"

	"github.com/gogf/gf/frame/g"
	log "github.com/gogf/gf/os/glog"
	"github.com/influxdata/influxdb1-client/models"

	_ "github.com/influxdata/influxdb1-client" // this is important because of the bug in go mod
	client "github.com/influxdata/influxdb1-client/v2"
)

type QueryConfig struct {
	Addr     string
	User     string
	Password string
	DbName   string
}

var (
	ErrChannelIsNotExisted = errors.New("channel is not existed.")
)

func GetChannel(qconf QueryConfig, channel string) (models.Row, error) {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: qconf.Addr,
	})
	if err != nil {
		log.Debug("Error creating InfluxDB Client: ", err.Error())
		return models.Row{}, err
	}
	defer c.Close()
	q := client.NewQuery("SELECT * FROM \""+channel+"_hour\" ORDER BY time DESC LIMIT 2", qconf.DbName, "")
	//log.Debug("query:", q)
	if response, err := c.Query(q); err == nil && response.Error() == nil {
		//log.Debug(channel, response.Results)
		if g.IsNil(response.Results[0].Series) {
			//不存在channel表
			return models.Row{}, ErrChannelIsNotExisted
		} else {
			ret := response.Results[0].Series[0]
			//log.Debug(ret)
			return ret, nil
		}
	} else {
		if err != nil {
			//log.Debug(err)
			return models.Row{}, err
		} else {
			//log.Debug(response.Error())
			return models.Row{}, response.Error()
		}
	}
}

func GetChannelByTime(qconf QueryConfig, channel string, t time.Time) (models.Row, error) {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: qconf.Addr,
	})
	if err != nil {
		log.Debug("Error creating InfluxDB Client: ", err.Error())
		return models.Row{}, err
	}
	defer c.Close()
	timeStr := t.Format("2006-01-02 15:04:05")
	qstr := fmt.Sprintf("SELECT * FROM \"%s_hour\" WHERE time < '%s' ORDER BY time DESC LIMIT 2", channel, timeStr)
	q := client.NewQuery(qstr, qconf.DbName, "")
	//log.Debug("query:", q)
	if response, err := c.Query(q); err == nil && response.Error() == nil {
		//log.Debug(channel, response)
		if g.IsNil(response.Results[0].Series) {
			return models.Row{}, ErrChannelIsNotExisted
		} else {
			ret := response.Results[0].Series[0]
			//log.Debug(ret)
			return ret, nil
		}
	} else {
		if err != nil {
			//log.Debug(err)
			return models.Row{}, err
		} else {
			//log.Debug(response.Error())
			return models.Row{}, response.Error()
		}
	}
}

func UpdateChannelLast24HourByTime(qconf QueryConfig, channel string, t time.Time) (int64, error) {
	c, err := client.NewHTTPClient(client.HTTPConfig{
		Addr: qconf.Addr,
	})
	if err != nil {
		log.Debug("Error creating InfluxDB Client: ", err.Error())
		return -1, err
	}
	defer c.Close()
	//提前24小时
	timeStr := t.Add(-24 * time.Hour).Format("2006-01-02 15:00:00")
	qstr := fmt.Sprintf("SELECT first(ep) AS ep INTO \"%s_hour\" FROM \"%s\" WHERE time >= '%s' GROUP BY time(1h) fill(linear)", channel, channel, timeStr)
	q := client.NewQuery(qstr, qconf.DbName, "")
	//log.Debug("query:", q)
	if response, err := c.Query(q); err == nil && response.Error() == nil {
		//log.Debug(channel, response)
		if g.IsNil(response.Results[0].Series) {
			return -1, ErrChannelIsNotExisted
		} else {
			ret := response.Results[0].Series[0]
			//log.Debug(ret)
			//
			if len(ret.Values) == 1 {
				//
				if len(ret.Values[0]) == 2 {

					return gconv.Int64(ret.Values[0][1]), nil
				} else {
					return -1, errors.New("ret value length <>2")
				}
			} else {
				return -1, errors.New("ret length <> 1")
			}

		}
	} else {
		if err != nil {
			//log.Debug(err)
			return -1, err
		} else {
			//log.Debug(response.Error())
			return -1, response.Error()
		}
	}
}
