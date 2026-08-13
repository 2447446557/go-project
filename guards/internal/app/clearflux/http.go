package clearflux

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// httpGet 发起 GET 请求（与原 libs.HttpGet 等价，含重试）。
func httpGet(url string) (string, error) {
	if url == "" {
		return "", errURLNotExists
	}
	client := &http.Client{Timeout: 5 * time.Second}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		resp, err := client.Get(url)
		if err != nil {
			lastErr = err
			time.Sleep(time.Second)
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			lastErr = &httpError{code: resp.StatusCode, body: string(body)}
			break
		}
		return string(body), nil
	}
	return "", lastErr
}

func jsonUnmarshal(b []byte, v interface{}) error { return json.Unmarshal(b, v) }

var errURLNotExists = &httpError{body: "url is not exists"}

type httpError struct {
	code int
	body string
}

func (e *httpError) Error() string {
	if e.code != 0 {
		return e.body
	}
	return e.body
}
