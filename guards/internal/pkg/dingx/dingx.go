// Package dingx 钉钉机器人通知（自研 HTTP 实现，替代原 hardcode token 的 dingrobot）。
package dingx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
)

// Robot 钉钉机器人。
type Robot struct {
	webhook string
	client  *http.Client
}

// New 创建钉钉机器人。
func New(accessToken string) *Robot {
	return &Robot{
		webhook: "https://oapi.dingtalk.com/robot/send?access_token=" + accessToken,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// SendText 发送文本消息。
func (r *Robot) SendText(msg string, atMobiles []string, isAtAll bool) error {
	if len(msg) < 5 {
		return fmt.Errorf("message is too short")
	}
	payload := map[string]interface{}{
		"msgtype": "text",
		"text":    map[string]string{"content": msg},
		"at": map[string]interface{}{
			"atMobiles": atMobiles,
			"isAtAll":   isAtAll,
		},
	}
	body, _ := json.Marshal(payload)
	resp, err := r.client.Post(r.webhook, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("dingtalk http status %d", resp.StatusCode)
	}
	return nil
}

// SendDingding 便捷函数：发送钉钉文本（带时间前缀，与原行为一致）。
func SendDingding(accessToken, msg string) error {
	robot := New(accessToken)
	if len(msg) < 5 {
		return fmt.Errorf("message is too short")
	}
	msg = time.Now().Format("2006-01-02 15:04:05") + " [msg] " + msg
	if err := robot.SendText(msg, nil, false); err != nil {
		logx.S.Errorf("%v", err)
		return err
	}
	return nil
}
