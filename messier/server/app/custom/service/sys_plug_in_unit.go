package service

import (
	"archive/tar"
	"context"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"messier-server/app/custom/dao"
	"messier-server/app/custom/define"
	"messier-server/app/custom/model"
	dao2 "messier-server/app/system/dao"
	"os"
	"strings"

	"github.com/gogf/gf/text/gstr"

	"github.com/gogf/gf/util/guid"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/net/ghttp"

	"github.com/gogf/gf/crypto/gmd5"

	"github.com/klauspost/compress/gzip"

	"github.com/gogf/gf/util/gconv"

	"github.com/gogf/gf/os/gtime"

	"github.com/gogf/gf/database/gdb"
	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/os/gfile"
)

type plugInUnit struct {
}

var PlugInUnit = new(plugInUnit)

// CustomAdd 新增自定义插件
// @Summary 新增自定义插件
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param data body model.CustomAdd true "插件属性"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/customAdd [post]
func (s *plugInUnit) CustomAdd(data *model.CustomAdd) (err error) {
	nickName := gstr.SubStr(guid.S(), 24, 8)
	if data.Status == 1 {
		if len(data.Lua) == 0 || len(data.Name) == 0 || len(data.Version) == 0 || len(data.Protocol) == 0 {
			return fmt.Errorf("发布状态缺少必填参数")
		}
	}
	plug1, err := dao.SysPlugInUnit.Where(g.Map{
		"nickname": nickName,
	}).Count()
	if err != nil {
		return err
	}
	if plug1 > 0 {
		return fmt.Errorf("插件已存在")
	}
	// 检验标识符+版本号是否存在
	plug2, err := dao.SysPlugInUnit.As("a").LeftJoin("sys_plug_in_version as b", "a.id=b.plug_id and a.version = b.version").
		Where("b.version = ? and a.nickname = ? and a.type = ?", data.Version, nickName, data.Type).Count()
	if err != nil {
		return err
	}
	if plug2 > 0 {
		return fmt.Errorf("插件版本已存在")
	}

	// 入库
	// 基础信息入库
	var PlugId int
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		// 校验插件是否存在 type、nickname
		plug3 := &model.SysPlugInUnit{}
		err = dao.SysPlugInUnit.Where("nickname = ? and type = ?", nickName, data.Type).Scan(plug3)
		// 基础信息入库
		if plug3 != nil && plug3.Id > 0 {
			if data.Status == 1 {
				m := g.Map{
					"version": data.Version,
					"image":   data.Image,
				}
				_, err = dao.SysPlugInUnit.TX(tx).Where("id = ?", plug3.Id).Update(m)
				if err != nil {
					glog.Errorf("insert plug-in unit failed,data:%v,err:%v", data, err)
					return err
				}
			}
			PlugId = plug3.Id
		} else {
			m := g.Map{
				"type":     data.Type,
				"name":     data.Name,
				"nickname": nickName,
				"image":    data.Image,
			}
			if data.Status == 1 {
				m["version"] = data.Version
			}
			res, err := dao.SysPlugInUnit.TX(tx).Insert(m)
			if err != nil {
				glog.Errorf("insert plug-in unit failed,data:%v,err:%v", data, err)
				return err
			}
			id, _ := res.LastInsertId()
			PlugId = gconv.Int(id)
		}
		url, err := json.Marshal(data.Url)
		// 版本信息入库
		m2 := g.Map{
			"message":  data.Message,
			"protocol": data.Protocol,
			"status":   data.Status,
			"author":   data.Author,
			"version":  data.Version,
			"plugId":   PlugId,
			"url":      gconv.String(url),
		}
		_, err = dao.SysPlugInVersion.TX(tx).Insert(m2)
		if err != nil {
			glog.Errorf("insert plug-in version failed,data:%v,err:%v", data, err)
			return err
		}

		// 关联信息入库
		if len(data.Brand) > 0 {
			for _, v := range data.Brand {
				_, err = dao.SysPlugInBrand.TX(tx).Data(model.SysPlugInBrand{
					PlugId:  PlugId,
					BrandId: v,
					Version: data.Version,
					Model:   data.Model,
				}).Insert()
				if err != nil {
					glog.Errorf("insert plug-in brand failed,err:%v", err)
					return err
				}
			}
		}

		// lua文件生成，json文件生成 层级结构 public/type/nickName/version
		// 检查路径 校验文件夹是否存在，不存在创建
		dir := gfile.SelfDir()
		public := dir + "/public"

		path := gfile.Join(public, data.Type, nickName, data.Version)
		gfile.Mkdir(path)
		if len(data.Lua) > 0 {
			luaFile := gfile.Join(path, nickName+".lua")
			gfile.PutContents(luaFile, data.Lua)
		}
		return err
	})

	// 判断是否发布
	if data.Status == 1 {
		err = s.CustomPublish(&model.PlugId{PlugId: PlugId, Version: data.Version})
		if err != nil {
			return err
		}
	}
	return nil
}

// CustomPublish 插件发布
// @Summary 插件发布
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param data body model.PlugId true "插件id,版本号"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/publish [post]
func (s *plugInUnit) CustomPublish(data *model.PlugId) error {
	plug, err := s.Get(data)
	if err != nil {
		return gerror.New("找不到插件")
	}
	if plug == nil {
		return gerror.New("发布失败：找不到插件")
	}
	if len(plug.Nickname) == 0 || len(plug.Name) == 0 || len(plug.Version) == 0 || len(plug.Protocol) == 0 {
		return gerror.New("发布失败：缺少必要参数")
	}

	// lua文件校验是否存在 json文件写入
	dir := gfile.SelfDir()
	public := dir + "/public"
	path := gfile.Join(public, plug.Type, plug.Nickname, plug.Version)
	luaFile := gfile.Join(path, plug.Nickname+".lua")
	if isFile := gfile.IsFile(luaFile); !isFile {
		return fmt.Errorf("发布失败：lua脚本不存在")
	}
	jsonInfo := g.Map{
		"templateName":    plug.Name,
		"templateType":    plug.Nickname,
		"templateMessage": plug.Message,
		"protocol":        plug.Protocol,
		"version":         plug.Version,
		"date":            gtime.Now().Format("Y-m-d H:i:00"),
		"brand":           plug.BrandModelName,
		"author":          plug.Author,
		"type":            plug.Type,
	}
	jsonFile := gfile.Join(path, plug.Nickname+".json")
	if isFile := gfile.IsFile(jsonFile); isFile {
		gfile.Create(jsonFile)
	}
	gfile.PutContents(jsonFile, gconv.String(jsonInfo))

	// 打包
	fileName := gfile.Join(path, plug.Nickname+"-"+plug.Protocol+"-"+plug.Version+".tar.gz ")
	fileNameMap := make([]*os.File, 0)
	fileNameMap, _ = readFile(path, fileNameMap)
	err = Gzip(fileNameMap, fileName)
	if err != nil {
		glog.Error("err", err)
		return err
	}
	// 获取压缩包大小
	if ok := gfile.IsFile(fileName); ok {
		sizeInt := gfile.Size(fileName)
		size := gfile.FormatSize(sizeInt)
		md5 := gmd5.MustEncryptFile(fileName)
		_, err = dao.SysPlugInVersion.Where("plug_id = ? and version = ?", data.PlugId, data.Version).Update(g.Map{
			"size":   size,
			"md5":    md5,
			"status": 1,
		})
		_, err = dao.SysPlugInUnit.Where("id = ?", data.PlugId).Update(g.Map{
			"version": data.Version,
		})
	}

	return nil
}

// Get 获取插件详情信息
// @Summary 获取插件详情信息
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param plug_id query integer true "插件id"      example()
// @Param version query string true "版本"      example()
// @Success 0 {object} 	response.Response{data=model.SysPlugInUnitFormat} "成功返回"
// @Router /custom/plugInUnit/get [get]
func (s *plugInUnit) Get(data *model.PlugId) (*model.SysPlugInUnitFormat, error) {
	ret := &model.SysPlugInUnitFormat{}
	// 基础信息
	err := dao.SysPlugInUnit.Where("id = ?", data.PlugId).Scan(&ret)
	if err != nil {
		return ret, err
	}
	if ret == nil {
		return ret, fmt.Errorf("插件不存在")
	}

	// 版本信息
	version := &model.SysPlugInUnitFormat{}
	err = dao.SysPlugInVersion.Where("plug_id = ? and version = ?", data.PlugId, data.Version).Scan(&version)
	if err != nil {
		return ret, err
	}
	ret.Status = version.Status
	ret.Version = version.Version
	ret.Author = version.Author
	ret.Message = version.Message
	ret.Protocol = version.Protocol
	ret.CreatedAt = version.CreatedAt.FormatTo("Y-m-d")
	ret.Size = version.Size
	ret.Url = version.Url
	var url = []model.KeyValue{}
	if len(version.Url) > 0 {
		urlJson := []byte(version.Url)
		err = json.Unmarshal(urlJson, &url)
		if err != nil {
			g.Log().Error(err)
		}
		ret.UrlJson = url
	}
	// 品牌 型号信息
	pbrand := []*model.SysPlugInBrand{}
	err = dao.SysPlugInBrand.Where("plug_id = ? and version = ?", data.PlugId, data.Version).Scan(&pbrand)
	if err != nil {
		return ret, err
	}

	if len(pbrand) > 0 {
		brands := []*define.SysBrand{}
		err = dao.SysBrand.As("a").Fields("a.id,a.name,a.category,b.dict_label as category_name").
			LeftJoin(dao2.SysDictData.Table, "b", "a.category = b.dict_value").
			Where("b.dict_type = ?", "category").
			Scan(&brands)
		if err != nil {
			return ret, err
		}
		mapB := map[int]string{}
		mapC := map[int]string{}
		for _, v := range brands {
			mapB[v.Id] = v.Name
			mapC[v.Id] = v.CategoryName
		}
		for _, v := range pbrand {
			if _, ok := mapB[v.BrandId]; ok {
				ret.Brand = append(ret.Brand, v.BrandId)
				ret.BrandModelName += mapB[v.BrandId] + ":" + v.Model + ";"
			}
			if _, ok := mapC[v.BrandId]; ok {
				ret.Category = mapC[v.BrandId]
			}
		}
	}
	return ret, nil
}

// List 获取插件列表信息-简化（server端）
// @Summary 获取插件列表信息-简化（server端）
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param plug_type query string true "版本"      example()
// @Success 0 {object} 	response.Response{data=[]model.SysPlugInUnitSmallFormat} "成功返回"
// @Router /custom/plugInUnit/list [get]
func (s *plugInUnit) List(data *model.PlugTypeReq) (*[]*model.SysPlugInUnitSmallFormat, error) {
	ret := &[]*model.SysPlugInUnitSmallFormat{}
	m := dao.SysPlugInUnit.As("a").LeftJoin("sys_plug_in_version as b", "a.id=b.plug_id and a.version = b.version")
	if len(data.PlugType) > 0 {
		m = m.Where("a.type = ?", data.PlugType)
	}
	m = m.Where("b.status = 1")
	err := m.Fields("a.id,a.name,a.nickname,a.version,a.image,b.author,b.size,b.updated_at,b.protocol").Scan(ret)
	if err != nil {
		return nil, err
	}
	return ret, nil
}

// SmallList 获取插件列表信息-简化（网关使用）
// @Summary 获取插件列表信息-简化（网关使用）
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param plug_type query string true "版本"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/smallList [get]
func (s *plugInUnit) SmallList(data *model.PlugTypeReq) (*model.SysPlugInUnitSmallFormatReq, error) {
	m := dao.SysPlugInUnit.As("a").LeftJoin("sys_plug_in_version as b", "a.id=b.plug_id and a.version = b.version")
	if len(data.PlugType) > 0 {
		m = m.Where("a.type = ?", data.PlugType)
	}
	if len(data.Name) > 0 {
		m = m.Where(fmt.Sprintf("a.name like '%%%v%%'", data.Name))
	}
	if len(data.PluginInstallId) > 0 {
		plugId := gconv.Uints(strings.Split(data.PluginInstallId, ","))
		if data.Model == "installed" {
			m = m.WhereIn("a.id", plugId)
		} else if data.Model == "install" {
			m = m.WhereNotIn("a.id", plugId)
		}
	}
	m = m.Where("b.status = 1")
	count, err := m.FindCount()
	if err != nil {
		glog.Errorf("acquire info from sys plugin unit failed,err:%v", err)
		return nil, fmt.Errorf("数据库服务错误")
	}
	if count == 0 {
		return &model.SysPlugInUnitSmallFormatReq{Total: 0}, nil
	}
	limit, offset := data.Page.Paginate()
	ret := make([]*model.SysPlugInUnitSmallFormat, 0)
	err = m.Fields("a.id,a.name,a.nickname,a.version,a.image,b.author,b.size,b.updated_at,b.protocol").
		Limit(limit).Offset(offset).Scan(&ret)
	if err != nil {
		glog.Errorf("mysql error:%v", err)
		return nil, fmt.Errorf("数据库错误")
	}
	return &model.SysPlugInUnitSmallFormatReq{
		Total: count,
		Data:  ret,
	}, nil
}

// DeletePlug 删除插件
// @Summary 删除插件；删除插件包文件夹
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param ids formData array true "id数组"      example()
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/delete [delete]
func (s *plugInUnit) DeletePlug(ctx context.Context, ids []int) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx *gdb.TX) error {
		plugs, err := dao.SysPlugInUnit.ListAsIds(ids)
		if err != nil {
			return err
		}

		// 删除数据库
		_, err = dao.SysPlugInUnit.Ctx(ctx).TX(tx).Where("id in (?)", ids).Delete()
		if err != nil {
			return err
		}
		dir := gfile.SelfDir()
		public := dir + "/public"

		// 删除插件文件夹
		for _, v := range plugs {
			path := gfile.Join(public, v.Type, v.Nickname)
			gfile.Remove(path)
		}
		return nil
	})
}

// DownloadPlug 下载插件
// @Summary 删除插件；删除插件包文件夹
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param plug_id query integer true "插件id"      example()
// @Param version query string true "版本"      example()
// @Success 0 {object} 	response.Response{data=model.PlugId} "成功返回"
// @Router /custom/plugInUnit/downloadPlug [get]
func (s *plugInUnit) DownloadPlug(data *model.PlugId) (define.DownPlug, error) {
	res := define.DownPlug{}
	ret := &model.SysPlugInUnitFormat{}
	// 基础信息
	err := dao.SysPlugInUnit.Where("id = ?", data.PlugId).Scan(ret)
	if err != nil {
		return res, err
	}
	if ret == nil {
		return res, fmt.Errorf("插件不存在")
	}
	// 版本信息
	if data.Version == "" {
		data.Version = ret.Version
	}
	version := &model.SysPlugInUnitFormat{}
	err = dao.SysPlugInVersion.Where("plug_id = ? and version = ?", data.PlugId, data.Version).Scan(&version)
	if err != nil {
		return res, err
	}
	ret.Protocol = version.Protocol
	// 查看文件是否存在
	dir := gfile.SelfDir()
	public := dir + "/public"
	path, name := "", ""
	if ret.Type == "communicate" {
		path = gfile.Join(public, ret.Type, ret.Nickname, data.Version)
		name = ret.Nickname + "-" + ret.Protocol + "-" + data.Version + ".tar.gz "
	} else if ret.Type == "main" {
		path = gfile.Join(public, ret.Type, data.Version)
		name = "messier-" + data.Version + "-linux-arm.tar.gz "
	}
	fileName := gfile.Join(path, name)
	if ok := gfile.IsFile(fileName); !ok {
		return res, fmt.Errorf("版本不存在")
	}
	buff, err := ioutil.ReadFile(fileName)
	if err != nil {
		glog.Errorf("err:%v", err)
		return res, fmt.Errorf("找不到文件")
	}
	res.File = buff
	res.Name = name

	info, err := s.Get(data)
	if err != nil {
		return define.DownPlug{}, err
	}
	if info != nil {
		res.Info = *info
	}
	return res, nil
}

// CustomEdit 编辑自定义插件
// @Summary 编辑自定义插件
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param data body model.CustomEdit true "插件属性"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/customEdit [put]
func (s *plugInUnit) CustomEdit(data *model.CustomEdit) (err error) {
	if data.Status == 1 {
		if len(data.Lua) == 0 || len(data.Name) == 0 || len(data.Version) == 0 || len(data.Protocol) == 0 {
			return fmt.Errorf("发布状态缺少必填参数")
		}
	}
	plug := &model.SysPlugInUnitFormat{}
	// 基础信息
	err = dao.SysPlugInUnit.Where("id = ?", data.Id).Scan(&plug)
	if err != nil {
		return err
	}
	if plug == nil {
		return fmt.Errorf("插件不存在")
	}
	var version *model.SysPlugInVersion
	err = dao.SysPlugInVersion.Where("version = ? and plug_id = ?", data.Version, data.Id).Scan(&version)
	if err != nil {
		return err
	}

	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		param := g.Map{
			"name":  data.Name,
			"image": data.Image,
		}
		if data.Version != plug.Version && data.Status == 1 {
			param["version"] = data.Version
		}
		// 修改 基础信息入库
		_, err = dao.SysPlugInUnit.TX(tx).Where("id = ?", data.Id).Update(param)
		if err != nil {
			glog.Errorf("update plug-in unit failed,data:%v,err:%v", data, err)
			return err
		}
		url, err := json.Marshal(data.Url)
		// 版本信息入库
		if data.Version != plug.Version {
			m2 := model.SysPlugInVersionAdd{
				Message:  data.Message,
				Protocol: data.Protocol,
				Status:   data.Status,
				Author:   data.Author,
				Version:  data.Version,
				PlugId:   data.Id,
				Url:      gconv.String(url),
			}
			_, err = dao.SysPlugInVersion.TX(tx).Insert(m2)
		} else {
			_, err = dao.SysPlugInVersion.TX(tx).Where("plug_id = ? and version = ?", data.Id, data.Version).Update(g.Map{
				"message":  data.Message,
				"protocol": data.Protocol,
				"status":   data.Status,
				"author":   data.Author,
				"url":      gconv.String(url),
			})
		}
		if err != nil {
			glog.Errorf("update plug-in version failed,data:%v,err:%v", data, err)
			return err
		}

		// 关联信息入库
		if len(data.Brand) > 0 {
			_, err = dao.SysPlugInBrand.TX(tx).Where("plug_id = ? and version = ?", data.Id, data.Version).Delete()
			if err != nil {
				return err
			}
			for _, v := range data.Brand {
				_, err = dao.SysPlugInBrand.TX(tx).Data(model.SysPlugInBrand{
					PlugId:  data.Id,
					BrandId: v,
					Version: data.Version,
					Model:   data.Model,
				}).Insert()
				if err != nil {
					glog.Errorf("insert plug-in brand failed,err:%v", err)
					return err
				}
			}
		}

		// lua文件生成，json文件生成 层级结构 nickName/version
		if len(data.Lua) > 0 {
			dir := gfile.SelfDir()
			public := dir + "/public"
			path := gfile.Join(public, data.Type, plug.Nickname, data.Version)
			luaFile := gfile.Join(path, plug.Nickname+".lua")
			gfile.Create(luaFile)
			gfile.PutContents(luaFile, data.Lua)
		}
		return err
	})

	// 判断是否发布
	if data.Status == 1 {
		err = s.CustomPublish(&model.PlugId{PlugId: data.Id})
		if err != nil {
			return err
		}
	}
	return nil
}

// MainAdd 上传主程序包
// @Summary 上传主程序包
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param file formData string true "文件"
// @Param version formData string true "版本"
// @Param message formData string false "信息"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /custom/plugInUnit/MainAdd [post]
func (s *plugInUnit) MainAdd(data *model.MainAdd) (err error) {
	// 检验别名+版本号是否存在
	plug2, err := dao.SysPlugInUnit.As("a").LeftJoin("sys_plug_in_version as b", "a.id=b.plug_id and a.version = b.version").
		Where("b.version = ? and a.type = ?", data.Version, "main").Count()
	if err != nil {
		return err
	}
	if plug2 > 0 {
		return fmt.Errorf("版本已存在")
	}
	file := data.File
	f, _ := file.Open()
	dByte, err := ioutil.ReadAll(f)
	if err != nil {
		return err
	}
	f.Close()
	nameWithoutExtArr := strings.Split(file.Filename, ".")
	if len(nameWithoutExtArr) != 3 || nameWithoutExtArr[len(nameWithoutExtArr)-1] != "gz" || nameWithoutExtArr[len(nameWithoutExtArr)-2] != "tar" {
		err = gerror.New("上传文件不符合规则")
		return err
	}

	// 安装包存储
	err = uploadFileSub(dByte, data.Version, file.Filename)
	if err != nil {
		return err
	}

	// 基础信息入库
	var PlugId int
	err = g.DB().Transaction(context.TODO(), func(ctx context.Context, tx *gdb.TX) error {
		plug3 := &model.SysPlugInUnit{}
		err = dao.SysPlugInUnit.Where("nickname = ? and type = ?", "main", "main").Scan(plug3)
		// 基础信息入库
		if plug3 != nil {
			_, err = dao.SysPlugInUnit.TX(tx).Where("id = ?", plug3.Id).Update(g.Map{
				"version": data.Version,
			})
			if err != nil {
				glog.Errorf("insert plug-in unit failed,data:%v,err:%v", data, err)
				return err
			}
			PlugId = gconv.Int(plug3.Id)
		} else {
			m := g.Map{
				"type":     "main",
				"name":     "主程序",
				"nickname": "main",
				"version":  data.Version,
			}
			res, err := dao.SysPlugInUnit.TX(tx).Insert(m)
			if err != nil {
				glog.Errorf("insert plug-in unit failed,data:%v,err:%v", data, err)
				return err
			}
			id, _ := res.LastInsertId()
			PlugId = gconv.Int(id)
		}
		// 版本信息入库
		m2 := g.Map{
			"message":  data.Message,
			"protocol": "",
			"status":   1,
			"author":   "admin",
			"version":  data.Version,
			"plugId":   PlugId,
		}
		_, err = dao.SysPlugInVersion.TX(tx).Insert(m2)
		if err != nil {
			glog.Errorf("insert plug-in version failed,data:%v,err:%v", data, err)
			return err
		}
		filename := gfile.SelfDir() + "/public/main/" + data.Version + "/" + file.Filename
		// 获取压缩包大小
		if ok := gfile.IsFile(filename); ok {
			sizeInt := gfile.Size(filename)
			size := gfile.FormatSize(sizeInt)
			md5 := gmd5.MustEncryptFile(filename)
			_, err = dao.SysPlugInVersion.TX(tx).Where("plug_id = ? and version = ?", PlugId, data.Version).Update(g.Map{
				"size":   size,
				"md5":    md5,
				"status": 1,
			})
		}
		return err
	})
	return nil
}

// MainVersion 获取在线主程序版本
// @Summary 获取插件详情信息
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{data=model.MainOnline} "成功返回"
// @Router /custom/plugInUnit/mainVersion [get]
func (s *plugInUnit) MainVersion() (*model.MainOnline, error) {
	ret := &model.MainOnline{}
	// 基础信息
	err := dao.SysPlugInUnit.Where("type = ? and nickname = ?", "main", "main").Scan(&ret)
	if err != nil {
		return ret, err
	}
	if ret == nil {
		return ret, fmt.Errorf("程序不存在")
	}
	return ret, nil
}

// HistoryVersion 获取插件历史版本信息
// @Summary 获取插件历史版本信息
// @X-module  {"name": "plug"}
// @Tags 插件,20221216NEW
// @Accept json
// @Produce  json
// @Param plug_id query integer true "插件id"      example()
// @Success 0 {object} 	response.Response{data=[]define.VersionFormat} "成功返回"
// @Router /custom/plugInUnit/mainVersion [get]
func (s *plugInUnit) HistoryVersion(data *define.PlugId) ([]*define.VersionFormat, error) {
	ret := make([]*define.VersionFormat, 0)
	// 基础信息
	err := dao.SysPlugInVersion.Where("plug_id = ? and status = ?", data.PlugId, 1).
		Order("created_at", "desc").Scan(&ret)
	if err != nil {
		return ret, gerror.New("数据库错误")
	}
	for _, v := range ret {
		var url = []model.KeyValue{}
		if len(v.Url) > 0 {
			urlJson := []byte(v.Url)
			err = json.Unmarshal(urlJson, &url)
			if err != nil {
				g.Log().Error(err)
			}
			v.UrlJson = url
		}
	}

	return ret, nil
}

// Gzip 压缩
func Gzip(files []*os.File, dest string) error {
	d, _ := os.Create(dest)
	defer d.Close()
	gw := gzip.NewWriter(d)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()
	for _, file := range files {
		err := compress(file, "", tw)
		if err != nil {
			return err
		}
	}
	return nil
}

func compress(file *os.File, prefix string, tw *tar.Writer) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if info.IsDir() {
		prefix = prefix + "/" + info.Name()
		fileInfos, err := file.Readdir(-1)
		if err != nil {
			return err
		}
		for _, fi := range fileInfos {
			f, err := os.Open(file.Name() + "/" + fi.Name())
			if err != nil {
				return err
			}
			err = compress(f, prefix, tw)
			if err != nil {
				return err
			}
		}
	} else {
		header, err := tar.FileInfoHeader(info, "")
		if len(prefix) > 0 {
			header.Name = prefix + "/" + header.Name
		}
		if err != nil {
			return err
		}
		err = tw.WriteHeader(header)
		if err != nil {
			return err
		}
		_, err = io.Copy(tw, file)
		file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func readFile(path string, files []*os.File) ([]*os.File, error) {

	rd, err := ioutil.ReadDir(path)
	if err != nil {
		log.Println("readDir err,", err)
		return files, err
	}

	for _, fi := range rd {
		if fi.IsDir() {
			fullDir := path + "/" + fi.Name()
			files, _ = readFile(fullDir, files)
		} else {
			fullName := path + "/" + fi.Name()
			if strings.Contains(fi.Name(), ".json") {
				file, err := os.Open(fullName)
				if err != nil {
					return nil, err
				}
				files = append(files, file)
			} else if strings.Contains(fi.Name(), ".lua") {
				file, err := os.Open(fullName)
				if err != nil {
					return nil, err
				}
				files = append(files, file)
			}
		}
	}

	return files, nil
}

// UploadImageToLocal 上传单张图片到本地
// @Summary 上传单张图片到本地。本地的路径为 ./public/upload/images
// @X-module  {"name": "plug"}
// @Tags 本地图片,20221216NEW
// @Accept octet-stream
// @Produce text/plain
// @Param file body string true "图片的格式"
// @Success 0 {string} string  "图片的MD5"
// @Router /custom/plugInUnit/uploadImg [post]
func UploadImageToLocal(file *ghttp.UploadFile) (string, error) {
	f, _ := file.Open()
	dir := gfile.SelfDir()
	publicImage := dir + "/public/upload/image/"
	data, _ := ioutil.ReadAll(f)
	mdFive := fmt.Sprintf("%x", md5.Sum(data))
	filePath := mdFive

	// 如果文件存在就不更新
	var newFile *os.File
	subFile, err := os.Open(publicImage + filePath)
	if err == nil {
		subFile.Close()
	} else if subFile != nil {
		_ = os.Remove(publicImage + filePath)
	}
	newFile, err = gfile.Create(publicImage + filePath)
	if err != nil {
		return "", err
	}
	if newFile != nil {
		_, _ = newFile.Write(data)
		newFile.Close()
	}

	f.Close()
	return mdFive, nil
}

// DownLoadLocalImage 下载本地的图片
// @Summary 下载单张图片。本地的路径为 ./public/upload/images
// @X-module  {"name": "plug"}
// @Tags 本地图片,20221216NEW
// @Accept json
// @Produce  octet-stream
// @Param path query string true "地址"
// @Success 0 {object} 	response.Response{data=define.DownLoadImg} "成功返回"
// @Router /custom/plugInUnit/downloadImg [get]
func DownLoadLocalImage(data *define.FileName) (*define.DownLoadImg, error) {
	path := data.Path
	dir := gfile.SelfDir()
	publicImage := dir + "/public/upload/image/"
	filePath := publicImage + path
	files, err := os.Open(filePath)
	ret := &define.DownLoadImg{}
	if err != nil {
		glog.Errorf("err:%v", err)
		return ret, gerror.New("找不到文件")
	}
	defer files.Close()
	buff, err := ioutil.ReadAll(files)
	ret.Name = path
	ret.File = buff
	return ret, nil
}

func uploadFileSub(file []byte, path, filename string) error {
	dir := gfile.SelfDir()
	glog.Debug(dir)
	public := dir + "/public/main/" + path + "/"

	var newFile *os.File
	subFile, err := os.Open(public + filename)
	if err == nil {
		subFile.Close()
	} else if subFile != nil {
		_ = os.Remove(public + filename)
	}

	newFile, err = gfile.Create(public + filename)
	if err != nil {
		glog.Errorf("create new file failed,err:%v", err)
		return err
	}
	if newFile != nil {
		_, _ = newFile.Write(file)
		newFile.Close()
	}
	return err
}
