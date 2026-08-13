package influxutil

import (
	"time"

	influx "github.com/influxdata/influxdb1-client/v2"
)

// parseSeries 从查询响应中提取所有行的 map 列表。
func parseSeries(response *influx.Response) []map[string]interface{} {
	if response == nil || len(response.Results) == 0 {
		return nil
	}
	rows := make([]map[string]interface{}, 0)
	for _, result := range response.Results {
		if result.Series == nil {
			continue
		}
		for _, series := range result.Series {
			for _, values := range series.Values {
				row := map[string]interface{}{}
				for j, col := range series.Columns {
					if j < len(values) {
						row[col] = values[j]
					}
				}
				rows = append(rows, row)
			}
		}
	}
	return rows
}

// parseTimeValue 解析 Influx 时间值。
func parseTimeValue(v interface{}) (time.Time, bool) {
	switch val := v.(type) {
	case string:
		for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05"} {
			if t, err := time.Parse(layout, val); err == nil {
				return t, true
			}
		}
	case time.Time:
		return val, true
	case float64:
		return time.Unix(0, int64(val)), true
	case jsonNumber:
		n, err := val.Int64()
		if err != nil {
			return time.Time{}, false
		}
		return time.Unix(0, n), true
	}
	return time.Time{}, false
}

// jsonNumber 兼容 json.Number 的轻量包装。
type jsonNumber interface {
	Int64() (int64, error)
}

// newPoint 构造 Influx 数据点。
func newPoint(channel string, param map[string]interface{}, t time.Time) (*influx.Point, error) {
	fields := make(map[string]interface{}, len(param))
	for k, v := range param {
		if k == "time" {
			continue
		}
		fields[k] = v
	}
	return influx.NewPoint(channel, map[string]string{}, fields, t)
}

