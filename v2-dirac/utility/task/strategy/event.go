package strategy

import (
	"context"
	"dirac/internal/dao"
	"dirac/utility/eventBus"
	"dirac/utility/message"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
)

var (
	sub = eventBus.NewSub()
)

func InitEvent(ctx context.Context) {
	message.StrategyEvent.Subscribe("updateStrategy", sub)
	for {
		select {
		case msg := <-sub.Out():
			data := msg.(map[string]string)
			strategyType := data["type"]
			strategyId := data["strategyId"]
			switch strategyType {
			case "create":
				createMessageStrategy(ctx, strategyId)
			case "update":
				updateMessageStrategy(ctx, strategyId)
			case "delete":
				deleteMessageStrategy(strategyId)
			default:

			}
		default:
		}
		time.Sleep(100 * time.Millisecond)
	}

}

func deleteMessageStrategy(strategyId string) {
	Delete(strategyId)
}

func updateMessageStrategy(ctx context.Context, strategyId string) {
	task := getTask(ctx, strategyId)
	if task != nil {
		Update(task)
	}
}

func createMessageStrategy(ctx context.Context, strategyId string) {
	task := getTask(ctx, strategyId)
	if task != nil {
		Register(task)
	}
}

func getTask(ctx context.Context, strategyId string) *Task {
	entity, err := dao.ControlStrategy.Get(ctx, strategyId)
	if err != nil {
		glog.Errorf(ctx, "get dirac control:%v", err)
		return nil
	}
	if entity == nil {
		return nil
	}

	execTimeList, err := dao.ControlStrategyTime.GetTimeListByStrategyId(ctx, []string{entity.StrategyId})
	if err != nil {
		glog.Errorf(ctx, "get dirac control:%v", err)
		return nil
	}

	execTime := make([]*ExecTime, 0, len(execTimeList))
	for _, strategyTime := range execTimeList[entity.StrategyId] {
		execTime = append(execTime, &ExecTime{
			Start: strategyTime.DayStartTime,
			End:   strategyTime.DayEndTime,
			//StartType: strategyTime.StartType,
			Command:   getStrategyParam(ctx, strategyTime.Param),
			StartType: strategyTime.StartType,
		})
	}

	task := &Task{
		StrategyId:    entity.StrategyId,
		PlanTime:      entity.ExecutionTime,
		StartTime:     entity.PlanStart,
		EndTime:       entity.PlanEnd,
		UserId:        0,
		ExecTime:      execTime,
		CronName:      make([]string, 0),
		Status:        gconv.Uint(entity.Status),
		RepeatMode:    gconv.Int(entity.RepeatMode),
		PlanFrequency: entity.PlanFrequency,
	}
	//task.Command = getStrategyParam(ctx, entity.Param)

	// 初始化条件表达式
	if task.RepeatMode == reportCondition {
		task.Condition, err = getCondition(ctx, task.StrategyId)
		if err != nil {
			return nil
		}
	}

	strategyDevice, err := dao.ControlStrategy.GetDevice(ctx, task.StrategyId)
	if err != nil {
		return nil
	}
	task.Device = strategyDevice
	return task
}

func getStrategyParam(ctx context.Context, param string) []*Param {
	data := make([]map[string]interface{}, 0)
	err := gjson.Unmarshal([]byte(param), &data)
	if err != nil {
		glog.Errorf(ctx, "json unmarshal:%v", err)
	}

	res := make([]*Param, 0, len(data))

	for _, datum := range data {
		res = append(res, &Param{
			Cmd:     gconv.String(datum["cmd"]),
			Value:   gconv.String(datum["value"]),
			Chinese: gconv.String(datum["name"]),
		})
	}
	return res
}
