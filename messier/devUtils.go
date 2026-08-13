package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/go-openapi/loads"
	"github.com/go-openapi/spec"
	"github.com/gogf/gf-cli/library/mlog"
	"github.com/gogf/gf/os/gfile"
	"github.com/gogf/gf/os/gproc"
)

const (
	swaggoRepoPath = "github.com/swaggo/swag/cmd/swag"
)

type Module struct {
	Name string
}

type ApiDoc struct {
	Name           string `json:"name"`
	Url            string `json:"url"`
	SwaggerVersion string `json:"swaggerVersion"`
	Location       string `json:"location"`
}

// GenerateSwaggerFiles generateSwaggerFiles generates necessary swagger files.
func GenerateSwaggerFiles(output string) error {
	mlog.SetHeaderPrint(true)
	if gfile.Exists("main.go") {
		mlog.Print(`producing swagger files...`)
		// Temporary storing swagger files directory.
		tempOutputPath := gfile.Join("./tmp", "swagger")
		if gfile.Exists(tempOutputPath) {
			_ = gfile.Remove(tempOutputPath)
		}
		mlog.Print(tempOutputPath)
		_ = gfile.Mkdir(tempOutputPath)
		// Check and install swag tool.
		swagBin := gproc.SearchBinary("swag")
		if swagBin == "" {
			err := gproc.ShellRun(fmt.Sprintf(`go get -u -v %s`, swaggoRepoPath))
			if err != nil {
				return err
			}
		}
		// Generate swagger files using swag.
		command := fmt.Sprintf(`swag init  -o %s`, tempOutputPath)

		result, err := gproc.ShellExec(command)
		if err != nil {
			mlog.Fatal(result)
			mlog.Fatal("swag  init error:", err)
			return errors.New(result + err.Error())
		}
		if !gfile.Exists(gfile.Join(tempOutputPath, "swagger.json")) {
			return errors.New("make swagger files failed")
		}
		//gfile.CopyFile(gfile.Join(tempOutputPath, "swagger.json"), output+"/swagger.json")
		mlog.Print("load", gfile.Join(tempOutputPath, "swagger.json"))
		data, err := loads.JSONSpec(gfile.Join(tempOutputPath, "swagger.json"))
		if err != nil {
			mlog.Fatal("read swag json error:", err)
			return err
		}

		swspec := new(spec.Swagger)
		//解析根swagger结构体
		swspec = data.Spec()
		//分模块存储容器
		datas := make(map[string]map[string]spec.PathItem)

		//获取源码版本tag
		ret, err := gproc.ShellExec("git describe --abbrev=0 --tags")
		if err != nil {
			mlog.Fatal("get git tag error:", err)
			return errors.New(ret + err.Error())
		}

		//保存全部接口到json文件
		bb, _ := swspec.MarshalJSON()
		err = gfile.PutBytes(output+"/swagger.json", bb)
		if err != nil {
			return err
		}

		//根swagger数据转换为gob数据
		swspecBytes, _ := swspec.GobEncode()

		var apis []ApiDoc
		//
		//模块展示顺序整理
		//按模块中文名称
		var sortModuleChineseNames []string
		for k := range datas {
			sortModuleChineseNames = append(sortModuleChineseNames, moduleName[k])
		}
		sort.Strings(sortModuleChineseNames)
		for _, c := range sortModuleChineseNames {

			var k string
			//根据模块中文名称，获取英文名称
			for m, v := range moduleName {
				if v == c {
					k = m
					break
				}
			}
			if len(k) == 0 {
				mlog.Print("unknown module")
				return errors.New("unknown module")
			}
			//处理对应英文名称的模块数据

			mspec := new(spec.Swagger)
			//解析根swagger数据为新swagger对象
			err := mspec.GobDecode(swspecBytes)
			if err != nil {
				mlog.Print("module:", k, "GobDecode error:", err)
				return err
			}
			//修改路由项仅当前模块的
			mspec.Paths.Paths = datas[k]
			//更新swagger文件版本信息
			//git tag 加上当前时刻
			mspec.Info.Version = ret + "@ " + time.Now().Format("2006-01-02 15:04:05.000")
			mlog.Print("module:", k, ", total api:", len(mspec.Paths.Paths))

			//序列化保存
			mSwaggerFile := gfile.Join(output, k, "swagger.json")
			if gfile.Exists(mSwaggerFile) {
				_ = gfile.Remove(mSwaggerFile)
			}
			b, _ := mspec.MarshalJSON()
			err = gfile.PutBytes(mSwaggerFile, b)
			if err != nil {
				mlog.Print("module:", k, "save swagger json error:", err)
				continue
			}
			//获取中文名称
			name, ok := moduleName[k]
			if !ok {
				name = k
			}
			api := ApiDoc{
				Name:           name,
				Url:            "apiDoc/" + k + "/swagger.json",
				Location:       "apiDoc/" + k + "/swagger.json",
				SwaggerVersion: "2.0",
			}
			apis = append(apis, api)
		}

		//序列化保存
		aSwagger := gfile.Join(gfile.Join(output, "apis.json"))
		if gfile.Exists(aSwagger) {
			_ = gfile.Remove(aSwagger)
		}
		a, _ := json.Marshal(apis)
		err = gfile.PutBytes(aSwagger, a)
		if err != nil {
			mlog.Print("save apis.json error:", err)
			return err
		}
		mlog.Print(`api swag done!`)
	}
	return nil
}
