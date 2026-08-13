package api

import (
	"context"
	"fmt"
	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/text/gstr"
	"github.com/gogf/gf/util/gconv"
	"messier/app/dao"
	"messier/app/model"
)

type deviceInfoImport struct {
	SystemBase
}

var DeviceInfoImport = new(deviceInfoImport)

type ImportDeviceInfoRes struct {
	Total      int                 `json:"total"`
	Succeed    int                 `json:"succeed"`
	Failed     int                 `json:"failed"`
	FailedList []map[string]string `json:"failedList"`
}

func (c *deviceInfoImport) ImportDeviceInfo(r *ghttp.Request) {
	ctx := r.GetCtx()
	//获取参数
	rows := gstr.Split(gconv.String(r.GetMap()["text"]), "\n")
	if len(rows) < 1 {
		err := gerror.New("导入数据不可为空")
		c.FailJsonExit(r, err.Error())
	}
	res := &ImportDeviceInfoRes{
		Total:      0,
		Succeed:    0,
		Failed:     0,
		FailedList: make([]map[string]string, 0),
	}
	for _, value := range rows {
		// 判断传入的数据字段是否全
		row := gstr.Split(gstr.TrimRight(value, "\r"), "\t")
		failedData := gstr.Join(row, " ")
		if failedData == "" {
			continue
		}
		res.Total++
		if len(row) != 7 {
			res.Failed += 1
			res.FailedList = append(res.FailedList, map[string]string{
				"data":   failedData,
				"reason": "数据字段不全",
			})
			continue
		}
		_ = g.DB().Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
			// 判断采集接口（collName）是否存在
			collection, _ := dao.GuardCollection.GetByCollName(row[0])
			if collection == nil {
				res.Failed += 1
				res.FailedList = append(res.FailedList, map[string]string{
					"data":   failedData,
					"reason": "采集接口不存在",
				})
				return nil
			}

			// 判断channel是否存在
			channelIsExit, err := dao.GuardCollectionNode.CheckChannelIsExist(row[4])
			if err != nil {
				res.Failed += 1
				res.FailedList = append(res.FailedList, map[string]string{
					"data":   failedData,
					"reason": fmt.Sprintf("查询数据库，判断channel是否存在出错 err: %s", err.Error()),
				})
				return err
			}
			// 采集名称 设备名称 地址 类型 Channel 插件类型 偏移量
			data := &model.GuardCollectionNode{
				CollId:     collection.Id,
				Name:       row[1],
				Addr:       row[2],
				Type:       row[3],
				Channel:    row[4],
				PluginType: row[5],
				Offset:     row[6],
				Status:     1,
			}

			if channelIsExit == true {
				// 存在更新设备信息
				err = dao.GuardCollectionNode.Edit(data)
				if err != nil {
					res.Failed += 1
					res.FailedList = append(res.FailedList, map[string]string{
						"data":   failedData,
						"reason": fmt.Sprintf("更新设备信息出错 err: %s", err.Error()),
					})
					return err
				}

			} else {
				// 不存在新增设备信息
				err = dao.GuardCollectionNode.Create(data)
				if err != nil {
					res.Failed += 1
					res.FailedList = append(res.FailedList, map[string]string{
						"data":   failedData,
						"reason": fmt.Sprintf("新增设备信息出错 err: %s", err.Error()),
					})
					return err
				}

			}
			res.Succeed += 1
			return nil
		})
	}

	c.SusJsonExit(r, res)
}
