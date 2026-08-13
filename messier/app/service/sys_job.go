package service

import (
	"messier/app/dao"
	"messier/app/define"
	"messier/app/model"
	comModel "messier/app/model/request"
	"strings"

	"github.com/gogf/gf/container/gset"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/gcron"
	"github.com/gogf/gf/util/gconv"
)

type sysJob struct {
}

var SysJob = new(sysJob)

// JobList 获取任务列表
// @Summary 获取任务列表
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param jobName query string false "任务名" example(test1)
// @Param status query string false "状态 0 停用 1 正常"      example(1)
// @Param jobGroup query string false "任务组"      example(demo)
// @Param beginTime query string false "开始时间" example(2022-10-01)
// @Param endTime query string false "结束时间" example(2022-11-01)
// @Param pageNum query integer false "页数" example(1)
// @Param pageNum query integer false "每页数量" example(10)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/job/list [get]
func (s *sysJob) JobList(req *dao.SysJobSearchReq) (ret define.JobList, err error) {
	JobModel := dao.SysJob.M
	if req != nil {
		if req.Status != "" {
			JobModel = JobModel.Where("status", gconv.Int(req.Status))
		}
		if req.JobGroup != "" {
			JobModel = JobModel.Where("job_group", req.JobGroup)
		}
		if req.JobName != "" {
			JobModel = JobModel.Where("job_name like ?", "%"+req.JobName+"%")
		}
	}
	total, err := JobModel.Count()
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取总行数失败")
		return
	}
	if req.PageNum == 0 {
		req.PageNum = 1
	}
	page := req.PageNum
	if req.PageSize == 0 {
		req.PageSize = comModel.PageSize
	}
	list := []*model.SysJob{}
	err = JobModel.Page(page, req.PageSize).Order("job_id asc").Scan(&list)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("获取数据失败")
	}
	ret = define.JobList{
		Total: total,
		Page:  page,
		List:  list,
	}
	return
}

// GetJobs 获取已开启执行的任务
func (s *sysJob) GetJobs() (jobs []*model.SysJob, err error) {
	err = dao.SysJob.Where(dao.SysJob.C.Status, 0).Scan(&jobs)
	return
}

// AddJob 新增定时任务
// @Summary 新增定时任务
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param jobName formData string true "任务名"      example(demo999)
// @Param jobParams formData string false "参数 格式param1|param2"  example()
// @Param jobGroup formData string true "任务组"      example(default)
// @Param invokeTarget formData string true "执行方法名称"
// @Param cronExpression formData string true "表达式"  example(* * * * *)
// @Param misfirePolicy formData string true "执行频率1 多次 2 一次" example(18666662005)
// @Param status formData integer true "状态 0 停用 1启用"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/job/add [post]
func (s *sysJob) AddJob(req *dao.SysJobAddReq) (err error) {
	_, err = dao.SysJob.Insert(req)
	return
}

// GetJobInfoById 获取任务详情
// @Summary 获取任务详情
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param id query integer true "id" example(10)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/job/get [get]
func (s *sysJob) GetJobInfoById(id int64) (job *model.SysJob, err error) {
	if id == 0 {
		err = gerror.New("参数错误")
		return
	}
	err = dao.SysJob.Where("job_id", id).Scan(&job)
	if err != nil {
		g.Log().Error(err)
	}
	if job == nil || err != nil {
		err = gerror.New("获取任务信息失败")
	}
	return
}

// EditJob 编辑定时任务
// @Summary 编辑定时任务
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param job_id query integer true "id" example(10)
// @Param jobName formData string true "任务名"      example(demo999)
// @Param jobParams formData string false "参数 格式param1|param2"  example()
// @Param jobGroup formData string true "任务组"      example(default)
// @Param invokeTarget formData string true "执行方法" example(get)
// @Param cronExpression formData string true "表达式"  example(* * * * *)
// @Param misfirePolicy formData string true "执行频率1 多次 2 一次" example(18666662005)
// @Param status formData integer true "状态 0 停用 1启用"      example(1)
// @Param remark formData string false "备注" example(“”)
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/job/edit [put]
func (s *sysJob) EditJob(req *dao.SysJobEditReq) error {
	_, err := dao.SysJob.FieldsEx(dao.SysJob.C.JobId, dao.SysJob.C.CreateBy).Where(dao.SysJob.C.JobId, req.JobId).
		Update(req)
	return err
}

// JobStart 启动任务
func (s *sysJob) JobStart(job *model.SysJob) error {
	//获取task目录下是否绑定对应的方法
	f := TimeTaskList.GetByName(job.InvokeTarget)
	if f == nil {
		return gerror.New("没有绑定对应的方法")
	}
	//传参
	paramArr := strings.Split(job.JobParams, "|")
	TimeTaskList.EditParams(f.FuncName, paramArr)
	rs := gcron.Search(job.InvokeTarget)
	if rs == nil {
		if job.MisfirePolicy == 1 {
			t, err := gcron.AddSingleton(job.CronExpression, f.Run, job.InvokeTarget)
			if err != nil {
				return err
			}
			if t == nil {
				return gerror.New("启动任务失败")
			}
		} else {
			t, err := gcron.AddOnce(job.CronExpression, f.Run, job.InvokeTarget)
			if err != nil {
				return err
			}
			if t == nil {
				return gerror.New("启动任务失败")
			}
		}
	}
	gcron.Start(job.InvokeTarget)
	if job.MisfirePolicy == 1 {
		job.Status = 0
		_, err := dao.SysJob.Where(dao.SysJob.C.JobId, job.JobId).Unscoped().Update(g.Map{
			dao.SysJob.C.Status: job.Status,
		})
		return err
	}
	return nil
}

// JobStop 停止任务
func (s *sysJob) JobStop(job *model.SysJob) error {
	//获取task目录下是否绑定对应的方法
	f := TimeTaskList.GetByName(job.InvokeTarget)
	if f == nil {
		return gerror.New("没有绑定对应的方法")
	}
	rs := gcron.Search(job.InvokeTarget)
	if rs != nil {
		gcron.Remove(job.InvokeTarget)
	}
	job.Status = 1
	_, err := dao.SysJob.Where(dao.SysJob.C.JobId, job.JobId).Unscoped().Update(g.Map{
		dao.SysJob.C.Status: job.Status,
	})
	return err
}

//执行任务
func (s *sysJob) JobRun(job *model.SysJob) error {
	//可以task目录下是否绑定对应的方法
	f := TimeTaskList.GetByName(job.InvokeTarget)
	if f == nil {
		return gerror.New("当前task目录下没有绑定这个方法")
	}
	//传参
	paramArr := strings.Split(job.JobParams, "|")
	TimeTaskList.EditParams(f.FuncName, paramArr)
	task, err := gcron.AddOnce("@every 1s", f.Run)
	if err != nil || task == nil {
		return gerror.New("启动执行失败")
	}
	return nil
}

// DeleteJobByIds 删除任务
// @Summary 删除任务
// @X-module  {"name": "system"}
// @Tags 定时任务,20221102NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "id数组"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/job/delete [delete]
func (s *sysJob) DeleteJobByIds(ids []int) (err error) {
	if len(ids) == 0 {
		err = gerror.New("参数错误")
		return
	}
	gst := gset.NewFrom(ids)
	var jobs []*model.SysJob
	jobs, err = s.GetJobs()
	if err != nil {
		return
	}
	for _, job := range jobs {
		if gst.Contains(int(job.JobId)) {
			err = gerror.New("运行中的任务不能删除")
			return
		}
	}
	_, err = dao.SysJob.Delete(dao.SysJob.C.JobId+" in (?)", ids)
	if err != nil {
		g.Log().Error(err)
		err = gerror.New("删除失败")
	}
	return
}
