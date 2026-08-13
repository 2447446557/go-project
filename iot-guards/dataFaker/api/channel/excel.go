package channel

import (
	"errors"
	"fmt"
	"github.com/xuri/excelize/v2"
	"unicode/utf8"
)

var Excel = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K"}

/***
excel 导出类
*/
/**
导出的统一结构体
*/
type ExportExcelFormat struct {
	File     *excelize.File // 文件
	FileName string         // 文件名
}

type ExportExcelRequest struct {
	Data      [][]interface{}
	FirstLine []string
	Title     string
}

// 根据文件名，首行，数据，生成新的文件并返回
func GetExcelFile(data *ExportExcelRequest) (*excelize.File, error) {
	sheetName := "data"
	if len(data.FirstLine) == 0 {
		return nil, errors.New("for create new excel file, need first line")
	}
	f := excelize.NewFile()
	f.DeleteSheet(sheetName)

	f, Cell := GetHead(f, "data", len(data.FirstLine))
	// 初始化标题行
	_ = f.SetSheetRow(sheetName, "A2", &data.FirstLine)
	// 添加数据
	for k, v1 := range data.Data {
		cur := fmt.Sprintf("A%v", k+2+1)
		_ = f.SetSheetRow(sheetName, cur, &v1)
	}
	// 统一添加边框、调整格式
	// 获取行数和列数 - 添加边框 - 设置行高 - 设置列宽 - 设置居中对齐
	rows, err := f.Rows(sheetName)
	if err != nil {
		return nil, err
	}
	i := 3
	for rows.Next() {
		row, _ := rows.Columns()
		if len(row) == 1 {
			continue
		}
		_ = f.SetRowHeight(sheetName, i, 18)
		for j := 0; j < len(data.FirstLine); j++ {
			cur := fmt.Sprintf("%v%v", Excel[j], i)
			err = f.SetCellStyle(sheetName, cur, cur, Cell)
			if j < len(row) {
				length := utf8.RuneCountInString(row[j])
				curColSize, _ := f.GetColWidth(sheetName, Excel[j])
				if curColSize < float64(length+12) { // 如果小于当前的值，就设置
					_ = f.SetColWidth(sheetName, Excel[j], Excel[j], float64(length+12))
				}
			}
		}
		i++
	}
	// 设置冻结窗格
	_ = f.SetPanes(sheetName, `{"freeze":true,"split":false,"x_split":1,"y_split":2,"top_left_cell":"A1","active_pane":"topRight","panes":[{"sqref":"B2","active_cell":"B2","pane":"topRight"}]}`)
	f.SetActiveSheet(0)
	return f, nil
}

func GetHead(file *excelize.File, sheetName string, length int) (*excelize.File, int) {
	_ = file.NewSheet(sheetName)
	// 设置工作簿的默认工作表
	file.DeleteSheet("Sheet1")
	file.SetDefaultFont("宋体")
	Center, _ := file.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Vertical:   "center",
			Horizontal: "center",
		},
	})
	Cell, _ := file.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Style: 1, Color: "000000"},
			{Type: "top", Style: 1, Color: "000000"},
			{Type: "bottom", Style: 1, Color: "000000"},
			{Type: "right", Style: 1, Color: "000000"},
		},
		Font: &excelize.Font{
			Size: 12, Bold: false,
		}, Alignment: &excelize.Alignment{
			Vertical:   "center",
			Horizontal: "center",
		},
	})

	// 第一行
	_ = file.MergeCell(sheetName, "A1", fmt.Sprintf("%v1", Excel[length-1]))
	_ = file.SetCellStyle(sheetName, "A1", "A1", Center)
	_ = file.SetRowHeight(sheetName, 1, 36)
	_ = file.SetCellRichText(sheetName, "A1", []excelize.RichTextRun{
		{
			Text: "NACO-Logic 设备信息",
			Font: &excelize.Font{Size: 16, Bold: true},
		},
	})
	return file, Cell
}
