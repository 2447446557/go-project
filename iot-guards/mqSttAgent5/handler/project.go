package handler

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
)

var ProjectDB ProjectDb

type ProjectDb struct {
	Enable   bool              `json:"enable"`
	Database map[string]string `json:"database"`
}

func InitProject(ctx context.Context) {
	cfg, err := g.Cfg().Get(ctx, "project")
	if err != nil {
		glog.Error(ctx)
	}
	enable := false

	project := cfg.MapStrVar()

	if project["enable"].Int() == 1 {
		enable = true
	}

	ProjectDB = ProjectDb{
		Enable:   enable,
		Database: project["database"].MapStrStr(),
	}
}
