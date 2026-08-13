package cron

import (
	"context"
	"fmt"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/os/gtime"
	"messier/app/dao"
	"messier/app/model"
	"messier/app/util/report/mqttV5"
	"time"

	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/os/gcron"
	"github.com/gogf/gf/os/glog"
)

// 定时清理日志

func ClearLog(ctx context.Context) {
	// 清理网关本身的日志。
	clearDBLog(ctx)
	add, err := gcron.Add("@every 20m", func() {
		clearDBLog(ctx)
	})
	if err != nil {
		glog.Error(err)
		return
	}
	add.Start()
}

func clearDBLog(ctx context.Context) {
	var guardFailLog []*model.GuardMessageFailLog
	err := dao.GuardMessageFailLog.OrderDesc(dao.GuardMessageFailLog.C.CreatedAt).Limit(100).Scan(&guardFailLog)
	if err != nil {
		glog.Error(err)
	}

	data := make([]string, 0, len(guardFailLog))
	for _, log := range guardFailLog {
		data = append(data, log.CreatedAt.String())
	}
	_, err = dao.GuardMessageFailLog.WhereNotIn(dao.GuardMessageFailLog.C.CreatedAt, data).Delete()
	if err != nil {
		glog.Error(err)
	}
	_, err = g.DB().Exec("VACUUM")
	if err != nil {
		glog.Error(err)
	}
}

func LostDataCron(ctx context.Context) {
	DataDelCron(ctx)

	_, err := gcron.AddSingleton("@every 2h", func() {
		DataReport(ctx)
	}, "DataReportCronJob")
	if err != nil {
		glog.Error("DataReportCronJob create failed err: ", err)
	}

}

// DataDelCron 定时清理已上报数据
func DataDelCron(ctx context.Context) {
	// 定时删除已上报，且时间超过三天的数据
	_, err := gcron.Add(fmt.Sprintf("@every 1h"), func() {
		date := gtime.Now().AddDate(0, 0, -3).String()
		where := map[string]interface{}{
			"status":       1,
			"send_time < ": date,
		}
		_, err := dao.DataLost.Ctx(ctx).Where(where).Delete()
		if err != nil {
			glog.Error("Cron delete data failed err: ", err)
		}
	}, "DataDelCronCronJob")
	if err != nil {
		glog.Error("DataDelCronCronJob create failed err: ", err)
	}
}

// DataReport 每天定时检测上报留存的上报失败数据
func DataReport(ctx context.Context) {
	list := make([]*model.DataLost, 0)
	err := dao.DataLost.Ctx(ctx).Where(dao.DataLost.Columns.Status, 0).Scan(&list)
	if err != nil {
		glog.Error("Cron report data select failed err: ", err)
		return
	}
	if len(list) == 0 {
		return
	}
	if err = SendData(ctx, list); err != nil {
		glog.Error("Cron report data send failed err: ", err)
		return
	}
}

func SendData(ctx context.Context, list []*model.DataLost) (err error) {
	var gw *mqttV5.ReportServiceGW
	// 获取mqtt客户端连接
	for _, gw = range mqttV5.ReportServiceGWList {
		if gw.Status == 1 && gw.Enable && gw.Client != nil {
			break
		}
	}
	if gw.Status != 1 || !gw.Enable || gw.Client == nil {
		err = gerror.New("mqtt客户端连接异常")
	}

	ids := make([]int, 0, len(list))
	for _, data := range list {
		err = gw.Client.Pub(ctx, data.Topic, []byte(data.Message))
		if err != nil {
			glog.Errorf("send message topic=%s, data=%s failed err: %v", data.Topic, data.Message, err)
			continue
		}
		ids = append(ids, data.Id)
		time.Sleep(100 * time.Millisecond)
	}

	// 更新数据库
	if len(ids) == 0 {
		return gerror.New("上传数据失败")
	}
	update := map[string]interface{}{
		"status":    1,
		"send_time": gtime.Now().String(),
	}
	_, err = dao.DataLost.Ctx(ctx).WhereIn("id", ids).Data(update).Update()
	if err != nil {
		glog.Error("update send data info failed err: ", err)
		return gerror.New("数据库更新数据状态失败")
	}
	return
}
