package communication

import (
	"context"
	"messier/app/dao"
	"time"

	"github.com/gogf/gf/text/gstr"

	"github.com/gogf/gf/frame/g"

	"github.com/gogf/gf/os/gtimer"
)

var (
	URI           = g.Cfg().GetString("center.uri")
	Interval      = g.Cfg().GetInt64("center.circle")
	IntervalLocal = g.Cfg().GetInt64("localCenter.circle")
	Project, _    = dao.Project.Get(g.Map{})
)

// Init 初始化
func Init(ctx context.Context) {
	interval := time.Duration(Interval) * time.Second
	gtimer.SetInterval(interval, func() {
		Heart(URI, "cloud")
	})
	if Project != nil && len(Project.Ip) > 0 {
		localURI := Project.Ip
		if !gstr.Contains(localURI, "http") {
			localURI = "http://" + localURI
		}
		if len(Project.Port) > 0 {
			localURI = localURI + ":" + Project.Port
		}
		intervalLocal := time.Duration(IntervalLocal) * time.Minute
		gtimer.SetInterval(intervalLocal, func() {
			Heart(localURI, "local")
		})
	}

}
