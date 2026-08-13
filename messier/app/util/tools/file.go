package tools

import (
	"github.com/gogf/gf/os/glog"
	"io"
	"mime/multipart"
	"os"
)

func SaveFileToLocal(file *multipart.FileHeader, dst string) error {
	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		glog.Errorf("err:%v", err)
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, src)
	return err
}
