package parse

import (
	"context"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/os/gcron"
	"github.com/gogf/gf/v2/os/glog"
	"strings"
	"time"
)

func newElectValueTemplate() map[string]*ElectValueTemplate {
	res := map[string]*ElectValueTemplate{
		"ep": {
			Name:  "正有功电能",
			Type:  "ep",
			Value: make([]*ElectValue, 0),
		},
		"ua": {
			Name:  "A相电压",
			Type:  "ua",
			Value: make([]*ElectValue, 0),
		},
		"ub": {
			Name:  "B相电压",
			Type:  "ub",
			Value: make([]*ElectValue, 0),
		},
		"uc": {
			Name:  "C相电压",
			Type:  "uc",
			Value: make([]*ElectValue, 0),
		},
		"ia": {
			Name:  "A相电流",
			Type:  "ia",
			Value: make([]*ElectValue, 0),
		},
		"ib": {
			Name:  "B相电流",
			Type:  "ib",
			Value: make([]*ElectValue, 0),
		},
		"ic": {
			Name:  "C相电流",
			Type:  "ic",
			Value: make([]*ElectValue, 0),
		},
		"p": {
			Name:  "功率",
			Type:  "p",
			Value: make([]*ElectValue, 0),
		},
		"pf": {
			Name:  "功率因数",
			Type:  "pf",
			Value: make([]*ElectValue, 0),
		},
	}
	return res
}

// 三相电表定时采集
func createThreePhaseTimingDataAcquisition(ctx context.Context, address string, cron string, conn *gtcp.Conn) {

	cr, err := gcron.Add(ctx, cron, func(ctx context.Context) {
		mu.Lock()
		p := M[address]
		mu.Unlock()
		if p == nil || len(p.Address) == 0 {
			return
		}
		doQuery(ctx, conn, address)
	})
	if err != nil {
		glog.Errorf(ctx, "createThreePhaseTimingDataAcquisition,cron:%v,err:%v", cron, err)
		return
	}
	cr.Start()
}

func doQuery(ctx context.Context, conn *gtcp.Conn, address string) {
	for _, query := range Q {
		data := []byte{0x68}
		data = append(data, getByte(strings.Join(parseReverseData(address), ""))...)
		data = append(data, 0x68, 0x11, 0x04)
		data = append(data, query.Flag...)
		data = append(data, getCrc(data))
		data = append(data, 0x16)
		_, _ = conn.Write(data)
		time.Sleep(3 * time.Second)
	}
}
