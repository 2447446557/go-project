package api

import (
	"bufio"
	"fmt"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/os/gtime"
	"io"
	"os"
	"strings"
)

// UpdateOpenAPIDoc 解析api文档并重新更新
func UpdateOpenAPIDoc() {
	// 1 打开文件
	fileDir := gfile.SelfDir()
	filePath := fileDir + "/resource/docs/openapi.yaml"
	f, err := os.OpenFile(filePath, os.O_RDWR, 0666)
	defer f.Close()
	if err != nil {
		return
	}
	buf := bufio.NewReader(f)
	newBuf := []byte{}
	pos := int64(0)
	for {
		line, e := buf.ReadString('\n')
		if e != nil {
			//读到末尾
			if e == io.EOF {
				fmt.Println("File read ok!")
				break
			} else {
				fmt.Println("Read file error!", err)
				return
			}
		}

		if strings.Contains(line, "@summary") {
			str := line
			str = strings.Replace(str, "@summary ", "", -1)
			str = strings.Replace(str, "description", "summary", -1)
			line = str
		}
		newBuf = append(newBuf, []byte(line)...)
		pos += int64(len(line))
		gtime.New()
	}
	_ = os.Remove(f.Name())
	f, _ = os.Create(f.Name())
	_, _ = f.Write(newBuf)
}
