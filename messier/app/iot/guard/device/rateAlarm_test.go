package device

import (
	"encoding/csv"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"os"
	"testing"
)

func TestRateAlarm(t *testing.T) {
	// 获取csv文件中的数据
	data := getData("/home/mengyt/goCode/messier/public/csv/2510340110210003.csv")
	//data := getData("/home/mengyt/goCode/messier/public/csv/2510340161150002.csv")
	//data := getData("/home/mengyt/goCode/messier/public/csv/2510340161150013.csv")
	//data := getData("/home/mengyt/goCode/messier/public/csv/2510340111300002.csv")
	for i := 3; i < len(data); i++ {
		value := DeviceTSLPropertyValueTemplate{
			Index:     1,
			Value:     data[i].Value,
			Explain:   "value",
			TimeStamp: data[i].Time.TimestampMilliStr(),
		}
		p := DeviceTSLPropertyTemplate{
			Params: DeviceTSLPropertyParamTempate{
				Rate:      1,
				RateAlarm: true,
			},
			Value: []DeviceTSLPropertyValueTemplate{
				{
					Index:     2,
					Value:     data[i-2].Value,
					TimeStamp: data[i-2].Time.TimestampMilliStr(),
				},
				{
					Index:     3,
					Value:     data[i-1].Value,
					TimeStamp: data[i-1].Time.TimestampMilliStr(),
				},
			},
		}
		if message, flag := checkAlarm(value, p); !flag {
			glog.Info("message: ", message)
		}
	}

}

type Data struct {
	Time  *gtime.Time
	Value float64
}

func getData(path string) (res []Data) {
	// 读csv文件
	file, err := os.Open(path)
	if err != nil {
		glog.Error(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		glog.Error(err)
	}

	for i, record := range records {
		if i < 1 {
			continue
		}
		timeStr := gstr.Split(record[0], ".")[0]
		newTime, _ := gtime.StrToTime(timeStr, "n/j/Y g:i:s")
		if gstr.Contains(record[0], "PM") {
			newTime = newTime.Add(12 * gtime.H)
		}

		data := Data{
			Time:  newTime,
			Value: gconv.Float64(record[1]),
		}
		res = append(res, data)
	}
	return
}
