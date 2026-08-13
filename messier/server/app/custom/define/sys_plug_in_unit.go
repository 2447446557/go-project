package define

import (
	"messier-server/app/custom/model"

	"github.com/gogf/gf/os/gtime"
)

type DownPlug struct {
	File []byte                    `json:"file"`
	Name string                    `json:"name"`
	Info model.SysPlugInUnitFormat `json:"info"`
}

type FileName struct {
	Path string `json:"path"`
}

type DownLoadImg struct {
	File []byte `json:"file"`
	Name string `json:"name"`
}

type SysBrand struct {
	Id           int    `json:"id"`            //
	Name         string `json:"name"`          // 品牌名称
	CategoryName string `json:"category_name"` // 设备类型名称
}

type VersionFormat struct {
	Message   string           `json:"message"`   // 备注
	Protocol  string           `json:"protocol"`  // 通讯
	Version   string           `json:"version"`   // 版本
	Url       string           `json:"-"`         // 链接
	UrlJson   []model.KeyValue `json:"url_json"`  // 链接
	Size      string           `json:"size"`      // 大小
	CreatedAt *gtime.Time      `json:"createdAt"` // 发布时间
	Author    string           `json:"author"`    // 作者
}

type PlugId struct {
	PlugId int `json:"plug_id" v:"required|min:1#插件id必传|插件id最小为1"` //
}
