package parse

import (
	"context"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
)

func heart(ctx context.Context, conn *gtcp.Conn, address []byte, cron string) {
	addr := getAddress(getHexString(address))
	mu.Lock()
	defer mu.Unlock()
	p := M[addr]
	if p == nil {
		initDevice(ctx, conn, addr, cron)
	}
	glog.Debug(gctx.New(), "[zjhc_elect] heart address", addr)
}

func initDevice(ctx context.Context, conn *gtcp.Conn, address string, cron string) {
	M[address] = &ElectUpload{
		Channel: mapChannel[address],
		Value:   newElectValueTemplate(),
		Address: address,
	}
	doQuery(ctx, conn, address)
	createThreePhaseTimingDataAcquisition(ctx, address, cron, conn)
}
