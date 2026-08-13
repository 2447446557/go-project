package setting

import (
	"io"
	"log"
	"messier/app/util/common"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/gogf/gf/os/gfile"
	"github.com/gogf/gf/os/glog"
)

func Update(name string) bool {

	exeCurDir, _ := filepath.Abs(filepath.Dir(os.Args[0]))

	fileName := exeCurDir + "/config/" + name
	fileAbsoluteDir := exeCurDir + "/"
	glog.Debugf("fileName %v\n", fileName)
	if err := UnZipFiles(fileName, fileAbsoluteDir); err != nil {
		log.Println(err)
		return false
	}
	err := os.Remove(fileName)
	if err != nil {
		glog.Errorf("removeFile err,%s\n", fileName)
	}
	return true
}

func UploadFileSub(file []byte, path, filename string) error {
	dir := gfile.SelfDir()
	glog.Debug(dir)
	public := dir + "/public/upload/" + path + "/"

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

func FileDownload(w http.ResponseWriter, r *http.Request) {
	filename := "rosa-dev"

	file, _ := os.Open(filename)
	defer file.Close()

	fileHeader := make([]byte, 512)
	file.Read(fileHeader)

	fileStat, _ := file.Stat()

	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.Header().Set("Content-Type", http.DetectContentType(fileHeader))
	w.Header().Set("Content-Length", strconv.FormatInt(fileStat.Size(), 10))

	file.Seek(0, 0)
	io.Copy(w, file)

	return
}

func GetCommandLinuxCon(commandLinux string) ([]byte, error) {
	if common.SystemType == "linux" {
		//需要执行命令： commandLinux
		cmd := exec.Command("/bin/bash", "-c", commandLinux)
		// 获取输入
		_, err := cmd.StdoutPipe()
		if err != nil {
			glog.Error("无法获取命令的标准输出管道", err.Error())
			return nil, err
		}
		// 执行Linux命令
		if err = cmd.Run(); err != nil {
			glog.Error("Linux命令执行失败，请检查命令输入是否有误", err.Error())
			return nil, err
		}
	}
	// 读取输出
	//bytes, err := ioutil.ReadAll(output)
	//if err != nil {
	//	glog.Errorf("打印异常，请检查")
	//	return nil, err
	//}
	//if err := cmd.Wait(); err != nil {
	//	glog.Errorf("Wait", err.Error())
	//	return nil, err
	//}
	return []byte{}, nil
}
