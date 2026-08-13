package config

import (
	"ant/comqtt/v2_5_0/cluster/log"
	"ant/comqtt/v2_5_0/config"
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"net/http"
	_ "net/http/pprof"
)

var Cfg *config.Config

func Init(ctx context.Context, confFile string) error {
	//load config file
	var (
		cfg = config.New()
		err error
	)
	if len(confFile) > 0 {
		if cfg, err = config.Load(confFile); err != nil {
			glog.Errorf(ctx, "init config:%v", err)
			return err
		}
	}
	//enable pprof
	if cfg.PprofEnable {
		pprof()
	}
	Cfg = cfg
	return nil
}

func pprof() {
	go func() {
		log.Info("listen pprof", "error", http.ListenAndServe(":6060", nil))
	}()
}
