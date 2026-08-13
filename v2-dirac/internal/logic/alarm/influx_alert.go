package alarm

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"time"
)

// 借助 influx 实现报警

type Tasks struct {
	Id     string `json:"id"`
	Status string `json:"status"`
}

var template = `
var db = '%v'

var rp = 'autogen'

var measurement = '%v'

var groupBy = []

var whereFilter = lambda:isPresent("%v")

var name = '%v'

var idVar = name

var message = '%v'

var idTag = 'alertID'

var levelTag = 'level'

var durationField = 'duration'

var outputDB = 'chronograf'

var outputRP = 'autogen'

var outputMeasurement = 'alerts'

var triggerType = 'threshold'

var data = stream
    |from()
        .database(db)
        .retentionPolicy(rp)
        .measurement(measurement)
        .groupBy(groupBy)
        .where(whereFilter)
    |eval(lambda: "%v")
        .as('value')

var trigger = data
    |alert()
        %v
        .message(message)
        .id(idVar)
        .idTag(idTag)
        .levelTag(levelTag)
        .messageField(message)
        .durationField(durationField)
		.post('%v')

trigger
    |eval(lambda: float("value"))
        .as('value')
        .keep()
    |influxDBOut()
        .create()
        .database(outputDB)
        .retentionPolicy(outputRP)
        .measurement(outputMeasurement)
        .tag('alertName', name)
        .tag('triggerType', triggerType)

trigger
    |httpOut('output')
`

// 创建新的模版
func insertInfluxAlert(ctx context.Context, name string, temp string) error {
	data := g.Map{"id": name, "script": temp,
		"type":   "stream",
		"status": "enabled", "dbrps": []map[string]string{
			{
				"db": cfg.DbName,
				"rp": "autogen",
			},
		},
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		glog.Error(ctx, "json Marshal err: ", err)
		return err
	}
	_, err = g.Client().Timeout(3*time.Second).Post(ctx, cfg.InfluxURL+"/tasks", jsonData)
	if err != nil {
		glog.Error(ctx, "http post: ", err)
		return err
	}
	return nil
}

func updateInfluxAlert(ctx context.Context, name string, temp string) error {
	oldInfluxAlert, err := getOldInfluxAlert(ctx, name)
	if err != nil {
		return err
	}
	if len(oldInfluxAlert) > 0 {
		err = deleteInfluxAlert(ctx, name)
		if err != nil {
			return err
		}
	}
	err = insertInfluxAlert(ctx, name, temp)
	return nil
}

// 删除已存在的任务
func deleteInfluxAlert(ctx context.Context, name string) error {
	url := fmt.Sprintf("%s/tasks/%s", cfg.InfluxURL, name)
	_, err := g.Client().Timeout(3*time.Second).Delete(ctx, url)
	if err != nil {
		glog.Error(ctx, "request http delete method failed err: ", err)
		return err
	}
	return nil
}

// 获取存在的任务
func getOldInfluxAlert(ctx context.Context, s string) ([]*Tasks, error) {
	tasks := make([]*Tasks, 0)
	url := fmt.Sprintf("%s/tasks?pattern=%s*&fields=status&fields=id", cfg.InfluxURL, s)
	data, err := g.Client().Timeout(3*time.Second).Get(ctx, url)
	if err != nil {
		glog.Error(gctx.New(), "getOldInfluxAlert http get err: ", err)
		return tasks, err
	}
	defer data.Close()
	dataJson, err := gjson.DecodeToJson(data.ReadAll())
	if err != nil {
		glog.Errorf(gctx.New(), "binary data parse struct failed,err:%v", err)
		return tasks, err
	}
	taskArr := dataJson.GetJsons("tasks")
	if len(taskArr) == 0 {
		return tasks, nil
	}
	for _, task := range taskArr {
		tasks = append(tasks, &Tasks{
			Id:     task.Get("id").String(),
			Status: task.Get("status").String(),
		})
	}

	return tasks, nil
}
