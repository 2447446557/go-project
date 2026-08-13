package tools

import (
	"context"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
	"sync"
	"testing"
)

func TestA(t *testing.T) {
	ctx := gctx.New()
	_, err := gcron.Add(ctx, "0 */1 * * * *", func(ctx context.Context) {
		glog.Debug(ctx, "当前执行", "0 */1 * * * *")
	})

	if err != nil {
		glog.Errorf(ctx, "初始化失败%v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	wg.Wait()

	// 日出与日落
	// 如果选择的策略是日出与日落，那么出一个定时任务每天1点执行。
	// 这个主定时任务每天会自动生成两个定时任务
	// 日出策略_策略id_年月日时分秒
	// 根据项目，获取项目所在的经纬度
	// 然后创建仅执行一次的定时任务
	// 创建子任务的时候，先判断子任务是否存在。如果存在，就不再创建。
	// 系统初始化的时候，直接创建~
	// 默认直接获取项目所在的经纬度

	// 如果要把服务独立出来，就需要
	// 1. 一个地方能够维护这些设备
	// 2. 设备本身需要经纬度，如果设备的经纬度不知道的话，就用默认的经纬度
	// 3. 定时任务依赖后端系统自己的本地时间。这个需要配一个 NTP 服务器

	// 控制
	// 抽象出来。
	// 同时需要订阅反馈
	// 反馈的时候，就两个。
	// 我关注的就是 当前执行的定时任务id 设备id 任务时间
	// 任务时间需要吗？

	// 需要外部一个服务存储吗?
}
