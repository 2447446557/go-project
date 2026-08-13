package server

import (
	"ant/comqtt/v2_5_0/mqtt"
	"ant/config"
	"context"
	"os/signal"
	"syscall"

	log "github.com/gogf/gf/v2/os/glog"
)

var (
	S *mqtt.Server
)

func StartUp(ctx context.Context) {
	log.Debug(ctx, "StartUp")
	var err error
	sigCtx, _ := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)

	serverV2_5_0 := mqttBroker(sigCtx, config.Cfg)

	errCh := make(chan error, 1)
	// start server

	err = serverV2_5_0.Serve()
	if err != nil {
		log.Warning(sigCtx, err, "server error")
		errCh <- err
	}
	S = serverV2_5_0

	select {
	case err := <-errCh:
		onError(err, "server error")
	case <-sigCtx.Done():
		log.Warning(sigCtx, "caught signal, stopping...")
	}
	serverV2_5_0.Close()
	log.Info(sigCtx, "main.go finished")
}
