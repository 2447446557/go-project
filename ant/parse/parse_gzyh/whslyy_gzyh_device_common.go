package parse_gzyh

import (
	"context"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"strings"
)

type Device struct {
	Channel string `json:"channel"`
	Value   interface{}
}

func getPayloadData(ctx context.Context, payload []byte) *Data {
	var data *Data
	err := gconv.Scan(payload, &data)
	if err != nil {
		glog.Errorf(ctx, "get payload error:%v", err)
		return nil
	}
	if data == nil {
		return nil
	}

	s := strings.Split(data.Oper, ":")
	if len(s) != 3 {
		return nil
	}

	data.Version = s[0]
	data.Channel = s[1]
	data.Operate = s[2]
	return data
}
