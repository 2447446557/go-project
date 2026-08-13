package parse_sjwh

import (
	"ant/config"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"io"
	"strings"
	"time"
)

// 1 什锦文化。接收后，能够进行rpc的请求
// rpc 的请求，需要一个列表保存三元组和设备id对应的值
type p struct {
	Id       string `json:"id"`
	Address  string `json:"address"`
	Cmd      string `json:"cmd"`
	Value    string `json:"value"`
	Version  string `json:"version"`
	RecordId uint   `json:"recordId"`
}

func Control(ctx context.Context, payload []byte) g.Map {
	// 1 获取token
	t, err := getThingsBoardToken(ctx, 5)
	// 2 发送rpc请求
	status := 1
	if err != nil || len(t) == 0 {
		status = 2
	} else {
		err = doRPCOneWay(ctx, t, 5, payload)
		if err != nil {
			status = 2
		}
	}
	data := getPayload(payload)
	if data == nil {
		return g.Map{
			"id":       0,
			"recordId": 0,
			"status":   -1,
		}
	}

	return g.Map{
		"id":       data.Id,
		"recordId": data.RecordId,
		"status":   status,
	}
}

func getPayload(payload []byte) *p {
	var req *p
	_ = gconv.Scan(payload, &req)
	return req
}

// doRPCOneWay 发送控制指令,会重新发送控制，如果控制失败, 做五次重试控制，如果失败
func doRPCOneWay(ctx context.Context, token string, count int, payload []byte) error {
	if count == 0 {
		return gerror.New("多次尝试控制依旧失败")
	}

	id, data := parsePayload(payload)
	if len(id) == 0 || len(data) == 0 {
		return gerror.New("数据解析失败")
	}
	url := fmt.Sprintf(`%v/api/plugins/rpc/oneway/%v`, config.Cfg.ThingsBoard.URL, id)
	c := g.Client()
	defer c.CloseIdleConnections()
	j, _ := json.Marshal(data)
	r, err := c.
		SetHeader("accept", "application/json").
		SetHeader("Content-Type", "application/json").
		SetHeader("X-Authorization", fmt.Sprintf(`Bearer %v`, token)).
		Post(ctx, url, j)
	defer r.Close()
	if err != nil && err != io.EOF {
		glog.Errorf(ctx, "error:%v", err)
		time.Sleep(1 * time.Second)
		return doRPCOneWay(ctx, token, count-1, payload)
	}

	if err == io.EOF {
		glog.Warning(ctx, "其实我也是EOF呀")
	}

	if gconv.Int(strings.ReplaceAll(r.Response.Status, " ", "")) != 200 {
		time.Sleep(1 * time.Second)
		return doRPCOneWay(ctx, token, count-1, payload)
	}
	return nil
}

func parsePayload(payload []byte) (string, map[string]interface{}) {

	req := getPayload(payload)
	if req == nil {
		return "", map[string]interface{}{}
	}
	var (
		resp = map[string]interface{}{}
	)

	switch req.Cmd {
	case "setDeviceOpen":
		resp["method"] = "setRelay"
		resp["params"] = true
	case "setDeviceClose":
		resp["method"] = "setRelay"
		resp["params"] = false
	case "setInterval":
		resp["method"] = "setMRI"
		resp["params"] = gconv.Int(req.Value)
	}

	return req.Id, resp
}

type token struct {
	Token string `json:"token"`
}

// getThingsBoardToken 获取 Thingsboard 的Token，默认重试五次如果获取Token失败
func getThingsBoardToken(ctx context.Context, count int) (string, error) {
	if count == 0 {
		return "", gerror.New("多次重试，控制失败")
	}

	defer func() {
		if err := recover(); err != nil {
			glog.Debug(ctx, "recover panic", err)
		}
	}()
	url := fmt.Sprintf(`%v/api/auth/login`, config.Cfg.ThingsBoard.URL)
	r, err := g.Client().
		Post(ctx, url, fmt.Sprintf(`{"username":"%v","password":"%v"}`,
			config.Cfg.ThingsBoard.UserName, config.Cfg.ThingsBoard.Password))
	if err != nil {
		glog.Errorf(ctx, "没有数据呀 ", err, errors.Is(err, io.EOF))
		return getThingsBoardToken(ctx, count-1)
	}

	data := r.ReadAll()
	var t *token
	err = gconv.Scan(data, &t)
	if err != nil {
		glog.Debug(ctx, "parse data failed", t, string(data))
		return getThingsBoardToken(ctx, count-1)
	}
	return t.Token, nil
}
