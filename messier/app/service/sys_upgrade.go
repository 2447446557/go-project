package service

import (
	"io"
	"io/ioutil"
	"messier/app/define"
	"messier/app/iot/setting"
	"net/http"
	"os"
	"strings"

	"github.com/gogf/gf/errors/gerror"
	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/os/gfile"
	"github.com/gogf/gf/os/glog"

	"github.com/gogf/gf/net/ghttp"
)

type sysUpgrade struct{}

var SysUpgrade = new(sysUpgrade)

// LocalUpdate 本地更新
// @Summary 本地更新
// @X-module  {"name": "system"}
// @Tags upgrade,20221102NEW
// @Accept octet-stream
// @Produce text/plain
// @Param file body string true "文件字节流"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/upgrade/local [post]
func (s *sysUpgrade) LocalUpdate(file *ghttp.UploadFile) error {
	f, _ := file.Open()
	dByte, err := ioutil.ReadAll(f)
	if err != nil {
		return err
	}
	f.Close()
	err = setting.UploadFileSub(dByte, "files", file.Filename)
	if err != nil {
		return err
	}
	dir := gfile.SelfDir()
	public := dir + "/public/upload/files/"
	nameWithoutExtArr := strings.Split(file.Filename, ".")
	if len(nameWithoutExtArr) != 3 || nameWithoutExtArr[len(nameWithoutExtArr)-1] != "gz" || nameWithoutExtArr[len(nameWithoutExtArr)-2] != "tar" {
		err = gerror.New("上传文件不符合规则")
		return err
	}
	// 解压更新
	err = UnzipUpdate(public, file.Filename, nameWithoutExtArr[0])
	if err != nil {
		return err
	}
	// 服务重启  todo 测试使用 正式删除
	//err = Reboot()
	//if err != nil {
	//	return err
	//}
	return err
}

// OnlineUpdate 在线升级
// @Summary 在线升级
// @X-module  {"name": "system"}
// @Tags upgrade,20221102NEW
// @Accept json
// @Produce  json
// @Param path formData string true "线上文件路径"
// @Param name formData string true "解压文件夹名"
// @Param online formData string true "线上版本"
// @Param local formData string true "本地版本"
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/upgrade/online [post]
func (s *sysUpgrade) OnlineUpdate(data *define.OnlineData) error {
	if data.Local == data.Online {
		err := gerror.New("本地已经是最新版本")
		return err
	}
	strURL := g.Cfg().GetString("file.online")
	if len(data.Path) > 0 {
		strURL = data.Path
	}
	fileName := strings.Split(strURL, "/")
	name := strings.Split(fileName[len(fileName)-1], ".")[0]
	if len(data.Name) > 0 {
		name = data.Name
	}
	dir := gfile.SelfDir()
	public := dir + "/public/upload/files/"
	path := public + fileName[len(fileName)-1]
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()

	res, err := http.Get(strURL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	_, err = io.Copy(out, res.Body)
	if err != nil {
		return err
	}
	// 解压更新
	err = UnzipUpdate(public, fileName[len(fileName)-1], name)
	if err != nil {
		return err
	}
	// 服务重启  todo 测试使用 正式删除
	err = Reboot()
	if err != nil {
		return err
	}
	return nil
}

// SystemReboot 网关服务重启
// @Summary 网关服务重启
// @X-module  {"name": "system"}
// @Tags upgrade,20221102NEW
// @Accept json
// @Produce  json
// @Success 0 {object} 	response.Response{} "成功返回"
// @Router /system/monitor/upgrade/reboot [get]
func (s *sysUpgrade) SystemReboot() error {
	err := Reboot()
	if err != nil {
		return err
	}
	return nil
}

// SystemRestore 配置文件还原
// @Summary 配置文件还原
// @X-module  {"name": "system"}
// @Tags 文件,20221102NEW
// @Accept json
// @Produce  octet-stream
// @Success 200 {object} response.Response{} "成功返回"
// @Router /system/monitor/upgrade/restore [post]
func (s *sysUpgrade) SystemRestore(file *ghttp.UploadFile) error {
	f, _ := file.Open()
	dByte, err := ioutil.ReadAll(f)
	if err != nil {
		return err
	}
	f.Close()
	err = setting.UploadFileSub(dByte, "files", file.Filename)
	if err != nil {
		return err
	}
	dir := gfile.SelfDir()
	public := dir + "/public/upload/files/"
	_, err = setting.GetCommandLinuxCon("cp " + public + "config.toml " + dir + "/config/")
	glog.Debugf("cp " + public + "config.toml " + dir + "/config/")
	if err != nil {
		return err
	}
	return nil
}

func UnzipUpdate(public string, fileName string, dirName string) error {
	dir := gfile.SelfDir()
	_, err := setting.GetCommandLinuxCon("tar -xvf " + public + fileName + " -C " + public)
	if err != nil {
		return err
	}
	_, err = setting.GetCommandLinuxCon("rm " + dir + "/messier")
	if err != nil {
		return err
	}
	_, err = setting.GetCommandLinuxCon("cp " + public + "/" + dirName + "/messier " + dir)
	if err != nil {
		return err
	}
	return nil
}

func Reboot() error {
	_, _ = setting.GetCommandLinuxCon("systemctl restart messier.service")
	return nil
}

func (s *sysUpgrade) Restart() error {
	_, err := setting.GetCommandLinuxCon("systemctl restart messier.service")
	return err
}
