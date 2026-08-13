package channel

import (
	"context"
	"dataFaker/equipment"
	"dataFaker/equipment/define"
	"fmt"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/xuri/excelize/v2"
	"reflect"
	"strconv"
)

type RegisterReq struct {
	Type string `json:"type"`
}
type RegisterRes struct {
	Head    int            `json:"head"`
	Message string         `json:"message"`
	Data    []define.Label `json:"data"`
}

func GetLabel(r *ghttp.Request) {
	var state *RegisterReq
	if err := r.Parse(&state); err != nil {
		r.Response.WriteJsonExit(RegisterRes{
			Head:    404,
			Message: "数据有误！",
		})
	}
	if state.Type == "excel" {
		GetLabelExcel(r)
	} else {
		res, err := equipment.GetLabel()
		if err != nil {
			r.Response.WriteJsonExit(RegisterRes{
				Head:    404,
				Message: "数据有误！",
			})
		} else {
			r.Response.WriteJsonExit(RegisterRes{
				Head:    200,
				Message: "获取相册成功",
				Data:    res,
			})
		}
	}
}

func GetLabelExcel(r *ghttp.Request) {
	var excelBodyData [][]interface{}
	res, err := equipment.GetLabel()
	if err != nil {
		r.Response.WriteJsonExit(RegisterRes{
			Head:    404,
			Message: "数据有误！",
		})
	}
	for _, v := range res {
		var exceldata []interface{}
		exceldata = append(exceldata, v.ID)
		exceldata = append(exceldata, v.Code)
		exceldata = append(exceldata, v.Name)
		exceldata = append(exceldata, v.FieldNumber)
		exceldata = append(exceldata, v.Description)
		exceldata = append(exceldata, v.Detail)
		excelBodyData = append(excelBodyData, exceldata)
	}
	f, err := GetExcelFile(&ExportExcelRequest{
		Data:      excelBodyData,
		FirstLine: []string{"序号", "代号", "名称", "字段数量", "描述说明", "详情"},
	})
	if err != nil {
		r.Response.Write(context.TODO(), "获取文件失败")
	}
	// 下载请求
	filename := "equipment" + ".xlsx"

	r.Response.Header().Set("Content-Type", "application/octet-stream")
	r.Response.Header().Set("Content-Disposition", "attachment; filename="+filename)
	r.Response.Header().Set("Content-Transfer-Encoding", "binary")

	_ = f.Write(r.Response.ResponseWriter)
	r.Response.Write(context.TODO(), "正在下载excel文件。")
}

func WriteXlsx(sheet string, records interface{}) *excelize.File {
	xlsx := excelize.NewFile()     // new file
	index := xlsx.NewSheet("设备信息") // new sheet
	xlsx.SetActiveSheet(index)     // set active (default) sheet
	firstCharacter := 65           // start from 'A' line
	t := reflect.TypeOf(records)
	// log.Info(t)
	if t.Kind() != reflect.Slice {
		return xlsx
	}
	s := reflect.ValueOf(records)
	// log.Info(s)
	for i := 0; i < s.Len(); i++ {
		elem := s.Index(i).Interface()
		elemType := reflect.TypeOf(elem)
		elemValue := reflect.ValueOf(elem)
		// log.Info(elemValue)
		for j := 0; j < elemType.NumField(); j++ {
			field := elemType.Field(j)
			//获取ａｔｒｕｃｔ的ｔａｇ
			tag := field.Tag.Get("xlsx")
			// log.Info(tag)
			name := tag
			column := string(firstCharacter + j)
			if tag == "" {
				// log.Info(tag)
				continue
			}
			// 把读到的ｔａｇ写入表头
			if i == 0 {
				xlsx.SetCellValue(sheet, fmt.Sprintf("%s%d", column, i+1), name)
			}
			// 写入ｓｔｒｕｃｔ值
			if j == 8 {
				//需要转一下格式
				tmp := elemValue.FieldByName("Duration").String()
				duration, _ := strconv.Atoi(tmp)
				glog.Info(context.TODO(), duration)
				xlsx.SetCellValue(sheet, fmt.Sprintf("%s%d", column, i+2), duration)

			} else {
				xlsx.SetCellValue(sheet, fmt.Sprintf("%s%d", column, i+2), elemValue.Field(j).Interface())
			}
		}
	}
	return xlsx
}
