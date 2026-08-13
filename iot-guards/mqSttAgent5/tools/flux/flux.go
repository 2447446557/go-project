package flux

import (
	"context"
	"strconv"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	log "github.com/gogf/gf/v2/os/glog"
	InfluxClient "github.com/influxdata/influxdb/client/v2"
)

var (
	ctx           = context.Background()
	flux          *InfluxClient.Client
	FLUXCONFIG    *fluxConfig
	FLUXbakCONFIG *fluxConfig
	FLUXbakENABLE bool
)

type fluxConfig struct {
	Enable   bool
	Addr     string
	username string
	password string
	MyDB     string
}

func Init() {
	enable, _ := g.Cfg().Get(ctx, "flux.enable")
	host, _ := g.Cfg().Get(ctx, "flux.host")
	user, _ := g.Cfg().Get(ctx, "flux.user")
	password, _ := g.Cfg().Get(ctx, "flux.password")
	dbname, _ := g.Cfg().Get(ctx, "flux.dbname")
	bakHost, _ := g.Cfg().Get(ctx, "flux.bakHost")
	bakUser, _ := g.Cfg().Get(ctx, "flux.bakUser")
	bakPassword, _ := g.Cfg().Get(ctx, "flux.bakPassword")
	bakDbname, _ := g.Cfg().Get(ctx, "flux.bakDbname")

	FLUXCONFIG = &fluxConfig{
		Enable:   enable.Bool(),
		Addr:     host.String(),
		username: user.String(),
		password: password.String(),
		MyDB:     dbname.String(),
	}
	FLUXbakCONFIG = &fluxConfig{
		Enable:   false,
		Addr:     bakHost.String(),
		username: bakUser.String(),
		password: bakPassword.String(),
		MyDB:     bakDbname.String(),
	}

	FLUXbakENABLE = false
	bakEnable, _ := g.Cfg().Get(ctx, "flux.bakEnable")
	if bakEnable.Int() == 1 {
		log.Info(ctx, "flux backup server is enabled")
		FLUXbakENABLE = true
	}
}

// create influx client
func connInflux() InfluxClient.Client {
	config := InfluxClient.HTTPConfig{
		Addr: FLUXCONFIG.Addr,
	}
	if FLUXCONFIG.username != "" {
		config.Username = FLUXCONFIG.username
		config.Password = FLUXCONFIG.password
	}
	cli, err := InfluxClient.NewHTTPClient(config)
	if err != nil {
		log.Error(ctx, err.Error())
	}
	return cli
}

// create influx bak client
func connInfluxbak() InfluxClient.Client {
	cli, err := InfluxClient.NewHTTPClient(InfluxClient.HTTPConfig{
		Addr: FLUXbakCONFIG.Addr,
		// Username: username,
		// Password: password,
	})
	if err != nil {
		log.Error(ctx, err.Error())
	}
	return cli
}

// insert to influx
func WritesPointsByMap(channelIdStr string, data map[string]interface{}, createTimeStr string) bool {

	createTime, _ := strconv.ParseInt(createTimeStr, 10, 64)
	if createTime < 1000 {
		log.Warning(ctx, channelIdStr, data, "createTime < 1000")
		return true
	}
	cli := connInflux()
	defer cli.Close()

	dbName := FLUXCONFIG.MyDB

	// 创建写入器
	bp, err := InfluxClient.NewBatchPoints(InfluxClient.BatchPointsConfig{
		Database: FLUXCONFIG.MyDB,
	})
	if err != nil {
		log.Errorf(ctx, "flux write db %s error,channel:%v,data:%+v,date:%v,err:%v", dbName, channelIdStr, data, createTimeStr, err.Error())
		return false
	}

	tags := map[string]string{}
	pt, err := InfluxClient.NewPoint(channelIdStr, tags, data, time.Unix(0, createTime))

	bp.AddPoint(pt)
	if err = cli.Write(bp); err != nil {
		log.Errorf(ctx, "flux write db %s error,channel:%v,data:%+v,date:%v,err:%v", dbName, channelIdStr, data, createTimeStr, err.Error())
		return false
	}
	if FLUXbakENABLE {
		cliBak := connInfluxbak()
		defer cliBak.Close()

		bp.SetDatabase(dbName)
		if err = cliBak.Write(bp); err != nil {
			log.Error(ctx, "flux bak write db %s error,channel:%v,data:%+v,date:%v,err:%v", dbName, channelIdStr, data, createTimeStr, err.Error())
			return false
		}
	}
	return true
}
