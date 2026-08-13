package api

import (
	"messier-server/app/custom/define"
	"messier-server/app/custom/model"
	"messier-server/app/custom/service"
	"messier-server/app/system/api"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/util/gvalid"
)

type plugInUnit struct {
	api.SystemBase
}

var PlugInUnit = new(plugInUnit)

func (c *plugInUnit) CustomAdd(r *ghttp.Request) {
	var req *model.CustomAdd
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.PlugInUnit.CustomAdd(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "自定义插件新增成功")
}

func (c *plugInUnit) Get(r *ghttp.Request) {
	var req *model.PlugId
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	res, err := service.PlugInUnit.Get(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, res)
}

func (c *plugInUnit) List(r *ghttp.Request) {
	var req *model.PlugTypeReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	res, err := service.PlugInUnit.List(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, res)
}

func (c *plugInUnit) SmallList(r *ghttp.Request) {
	var req *model.PlugTypeReq
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	res, err := service.PlugInUnit.SmallList(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, res)
}

func (c *plugInUnit) CustomEdit(r *ghttp.Request) {
	var req *model.CustomEdit
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.PlugInUnit.CustomEdit(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "自定义插件修改成功")
}

func (c *plugInUnit) Delete(r *ghttp.Request) {
	ids := r.GetInts("ids")
	if len(ids) > 0 {
		err := service.PlugInUnit.DeletePlug(r.GetCtx(), ids)
		if err != nil {
			g.Log().Error(err)
			c.FailJsonExit(r, "删除失败")
		}
	} else {
		c.FailJsonExit(r, "删除失败，参数错误")
	}

	c.SusJsonExit(r, "删除成功")
}

func (c *plugInUnit) Publish(r *ghttp.Request) {
	var req *model.PlugId
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	err := service.PlugInUnit.CustomPublish(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "插件发布成功")
}

func (c *plugInUnit) UploadImageToLocal(r *ghttp.Request) {
	files := r.GetUploadFile("file")
	if files == nil {
		c.FailJsonExit(r, "文件不存在")
	}
	if res, err := service.UploadImageToLocal(files); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}
func (c *plugInUnit) DownLoadImageToLocal(r *ghttp.Request) {
	var path define.FileName
	if err := r.Parse(&path); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if res, err := service.DownLoadLocalImage(&path); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}

func (c *plugInUnit) DownLoadPlug(r *ghttp.Request) {
	var req *model.PlugId
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}

	if res, err := service.PlugInUnit.DownloadPlug(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}

func (c *plugInUnit) MainVersion(r *ghttp.Request) {
	if res, err := service.PlugInUnit.MainVersion(); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}

func (c *plugInUnit) MainAdd(r *ghttp.Request) {
	var req *model.MainAdd
	file := r.GetUploadFile("file")
	if file == nil {
		c.FailJsonExit(r, "未上传任何文件")
	}
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	req.File = file
	err := service.PlugInUnit.MainAdd(req)
	if err != nil {
		c.FailJsonExit(r, err.Error())
	}
	c.SusJsonExit(r, "主程序包上传成功")
}

func (c *plugInUnit) DownLoadMain(r *ghttp.Request) {
	var req *model.PlugId
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}

	if res, err := service.PlugInUnit.DownloadPlug(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}

func (c *plugInUnit) HistoryVersion(r *ghttp.Request) {
	var req *define.PlugId
	if err := r.Parse(&req); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).FirstString())
	}
	if res, err := service.PlugInUnit.HistoryVersion(req); err != nil {
		c.FailJsonExit(r, err.Error())
	} else {
		c.SusJsonExit(r, res)
	}
}
