// Package platform 平台 HTTP API 客户端（原 nbAgent/libs）。
// Checkin 上报心跳/指令结果并获取平台指令；NSQ 转发走 HTTP API。
package platform

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	"github.com/baiqingenergy/guards/internal/pkg/uircp"
)

const (
	// NOCOMMAND 平台无指令
	NOCOMMAND = 11001
)

// ResponseDefine 平台统一响应。
type ResponseDefine struct {
	Head    int             `json:"head"`
	Message string          `json:"message"`
	Data    []*ResponseData `json:"data"`
}

// ResponseData 平台返回的设备指令。
type ResponseData struct {
	DeviceId string   `json:"device_id"`
	PrjId    int      `json:"prjId"`
	Channel  string   `json:"channel"`
	Type     string   `json:"type"`
	Commands []string `json:"commands"`
}

// CommandResult 指令执行结果。
type CommandResult struct {
	Command   string      `json:"command"`
	TimeStamp int64       `json:"time_stamp"`
	Send      string      `json:"send"`
	Data      interface{} `json:"data"`
}

// Client 平台 API 客户端。
type Client struct {
	httpCli *http.Client
}

// New 创建平台客户端。
func New() *Client {
	return &Client{httpCli: &http.Client{Timeout: 10 * time.Second}}
}

// Checkin 上报心跳/指令结果并获取平台指令（重试 2 次）。
func (c *Client) Checkin(url, meterAddr, deviceType, remote string, data []*CommandResult) (bool, []*ResponseData, error) {
	result := map[string]interface{}{
		"device_id":  meterAddr,
		"type":       deviceType,
		"data":       data,
		"remote":     remote,
		"time_stamp": time.Now().UnixNano(),
	}
	retryCount := 2
	var err error
	for {
		if retryCount == 0 {
			break
		}
		body, _ := json.Marshal(result)
		resp, e := c.httpCli.Post(url, "application/json", bytes.NewReader(body))
		if e != nil {
			logx.S.Errorf("%v", e)
			err = e
			retryCount--
			time.Sleep(1 * time.Second)
			continue
		}
		ret := readAll(resp)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			logx.S.Errorf("%v", ret)
			return false, nil, fmt.Errorf("%s", ret)
		}
		var res *ResponseDefine
		if e := json.Unmarshal([]byte(ret), &res); e != nil {
			logx.S.Errorf("%v", e)
			return false, nil, e
		}
		if res.Head == NOCOMMAND {
			return false, nil, nil
		}
		if res.Head != 202 {
			return false, nil, fmt.Errorf("%d: %s", res.Head, res.Message)
		}
		return true, res.Data, nil
	}
	return false, nil, err
}

// ErrorResp 上报错误到平台。
func (c *Client) ErrorResp(checkinUrl, deviceId, reason string) {
	results := []*CommandResult{{
		Command:   "error",
		TimeStamp: time.Now().UnixNano(),
		Send:      "",
		Data:      "error:" + reason,
	}}
	if _, _, err := c.Checkin(checkinUrl, deviceId, "error", "", results); err != nil {
		logx.S.Errorf("err to send response to platform, err: %v", err)
	}
}

// SendToNsqTestData 通过 NSQ HTTP API 发送测试数据。
func (c *Client) SendToNsqTestData(nsqAddr, topic, message string) bool {
	return sendToNsq(nsqAddr, topic, message)
}

// sendToNsq 通过 NSQ HTTP API 发布消息。
func sendToNsq(addr, topic, message string) bool {
	if addr == "" {
		return false
	}
	url := addr + "/pub?topic=" + topic
	resp, err := http.Post(url, "text/plain", bytes.NewReader([]byte(message)))
	if err != nil {
		logx.S.Errorf("nsq pub error: %v", err)
		return false
	}
	defer resp.Body.Close()
	_ = resp.Body
	return resp.StatusCode == 200
}

// EncodeSttString 组 STT 上报消息（复用共享 uircp 库）。
func EncodeSttString(channel string, dataArr map[string]interface{}, createTime time.Time) string {
	return uircp.EncodeSttString(channel, dataArr, createTime.UnixNano())
}

func readAll(resp *http.Response) string {
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}
