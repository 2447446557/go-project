package strategy

import "github.com/gogf/gf/v2/os/gcron"

func Register(task *Task) {
	MapStrategy.Store(task.StrategyId, task)
}

func Delete(strategyId string) {
	// 1 获取策略
	taskVal, ok := MapStrategy.Load(strategyId)
	if !ok {
		return
	}
	task := taskVal.(*Task)

	// 2 移除所有的定时任务
	for _, s := range task.CronName {
		gcron.Remove(s)
	}
	// 3 删除
	MapStrategy.Delete(strategyId)
}

func Update(task *Task) {
	// 1 删除
	Delete(task.StrategyId)
	// 2 创建新的定时任务
	Register(task)
}
