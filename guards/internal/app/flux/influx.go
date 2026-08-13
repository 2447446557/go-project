package flux

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/influxdata/influxdb1-client/models"
	influx "github.com/influxdata/influxdb1-client/v2"
)

// ErrChannelIsNotExisted 不存在 channel 表。
var ErrChannelIsNotExisted = errors.New("channel is not existed.")

// influxRow Influx 查询结果行（与原 models.Row 对应）。
type influxRow struct {
	Name    string
	Columns []string
	Values  [][]interface{}
}

// getChannel 查询 channel 最近 2 条小时数据。
func getChannel(qconf FluxConfig, channel string) (*influxRow, error) {
	c, err := influx.NewHTTPClient(influx.HTTPConfig{Addr: qconf.Host})
	if err != nil {
		return nil, err
	}
	defer c.Close()
	q := influx.NewQuery("SELECT * FROM \""+channel+"_hour\" ORDER BY time DESC LIMIT 2", qconf.Dbname, "")
	response, err := c.Query(q)
	if err != nil {
		return nil, err
	}
	if response.Error() != nil {
		return nil, response.Error()
	}
	if len(response.Results) == 0 || response.Results[0].Series == nil {
		return nil, ErrChannelIsNotExisted
	}
	return rowFromSeries(response.Results[0].Series[0]), nil
}

// getChannelByTime 查询指定时间前最近 2 条小时数据。
func getChannelByTime(qconf FluxConfig, channel string, t time.Time) (*influxRow, error) {
	c, err := influx.NewHTTPClient(influx.HTTPConfig{Addr: qconf.Host})
	if err != nil {
		return nil, err
	}
	defer c.Close()
	timeStr := t.Format("2006-01-02 15:04:05")
	qstr := fmt.Sprintf("SELECT * FROM \"%s_hour\" WHERE time < '%s' ORDER BY time DESC LIMIT 2", channel, timeStr)
	q := influx.NewQuery(qstr, qconf.Dbname, "")
	response, err := c.Query(q)
	if err != nil {
		return nil, err
	}
	if response.Error() != nil {
		return nil, response.Error()
	}
	if len(response.Results) == 0 || response.Results[0].Series == nil {
		return nil, ErrChannelIsNotExisted
	}
	return rowFromSeries(response.Results[0].Series[0]), nil
}

// updateChannelLast24HourByTime 对 channel 执行连续查询（CQ），补足最近 24 小时。
func updateChannelLast24HourByTime(qconf FluxConfig, channel string, t time.Time) (int64, error) {
	c, err := influx.NewHTTPClient(influx.HTTPConfig{Addr: qconf.Host})
	if err != nil {
		return -1, err
	}
	defer c.Close()
	timeStr := t.Add(-24 * time.Hour).Format("2006-01-02 15:00:00")
	qstr := fmt.Sprintf("SELECT first(ep) AS ep INTO \"%s_hour\" FROM \"%s\" WHERE time >= '%s' GROUP BY time(1h) fill(linear)", channel, channel, timeStr)
	q := influx.NewQuery(qstr, qconf.Dbname, "")
	response, err := c.Query(q)
	if err != nil {
		return -1, err
	}
	if response.Error() != nil {
		return -1, response.Error()
	}
	if len(response.Results) == 0 || response.Results[0].Series == nil {
		return -1, ErrChannelIsNotExisted
	}
	ret := response.Results[0].Series[0]
	if len(ret.Values) != 1 || len(ret.Values[0]) != 2 {
		return -1, errors.New("ret length <> 1 or value length <> 2")
	}
	return toInt64(ret.Values[0][1]), nil
}

// rowFromSeries 转换 Series 为 influxRow。
func rowFromSeries(series models.Row) *influxRow {
	return &influxRow{
		Name:    series.Name,
		Columns: series.Columns,
		Values:  series.Values,
	}
}

func toFloat(v interface{}) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	case json.Number:
		f, _ := val.Float64()
		return f
	default:
		return 0
	}
}

func toInt64(v interface{}) int64 {
	switch val := v.(type) {
	case int64:
		return val
	case float64:
		return int64(val)
	case string:
		n, _ := strconv.ParseInt(val, 10, 64)
		return n
	case json.Number:
		n, _ := val.Int64()
		return n
	default:
		return 0
	}
}

// parseTimeUnix 解析 Influx 时间值为 Unix 秒。
// 原实现用 gtime.New(...).Unix()（无需转换时区），此处等价解析 RFC3339。
func parseTimeUnix(v interface{}) int64 {
	s, ok := v.(string)
	if !ok {
		return 0
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return 0
	}
	return t.Unix()
}

func readAll(resp *http.Response) string {
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

func jsonUnmarshal(b []byte, v interface{}) error { return json.Unmarshal(b, v) }

func jsonMarshal(v interface{}) ([]byte, error) { return json.Marshal(v) }
