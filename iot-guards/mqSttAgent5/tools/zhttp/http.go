/************************************************************
** @Description: libs
** @Author: george hao
** @Date:   2018-08-09 13:29
** @Last Modified by:  daidehu
** @Last Modified time: 2019-12-21 15:20
*************************************************************/
package zhttp

import (
	"crypto/tls"
	"io"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"github.com/pkg/errors"
)

func HttpGet(url string, param map[string]string) (string, error) {

	if url == "" {
		return "", errors.Errorf("url %s is not exists", url)
	}
	paramStr := ""
	for k, v := range param {
		paramStr += k + "=" + v + "&"
	}
	paramStr = strings.TrimRight(paramStr, "&")

	if paramStr != "" {
		if strings.Contains(url, "?") {
			url += "&" + paramStr
		} else {
			url += "?" + paramStr
		}
	}

	resp, err := http.Get(url)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		return "", err
	}

	return string(body), nil
}

func HttpPost(url string, contentType string, body io.Reader) (string, error) {

	// https 跳过证书检测
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //如果需要测试自签名的证书 这里需要设置跳过证书检测 否则编译报错
		DisableKeepAlives: true, //短链接，不保持
	}
	//整个 zhttp 请求到完成响应的时间限制
	client := http.Client{
		Timeout:   5 * time.Second,
		Transport: tr, //
	}
	resp, err := client.Post(url, contentType, body)

	if err != nil {
		return "err", err
	}

	defer resp.Body.Close()

	resBody, err := ioutil.ReadAll(resp.Body)

	if err != nil {
		return "err", err
	}
	return string(resBody), nil
}
