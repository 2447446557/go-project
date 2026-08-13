package remote

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
)

func HTTPGet(url string, header ...g.Map) ([]byte, error) {
	c := g.Client().Timeout(3 * time.Second)
	if len(header) > 0 {
		for s, i := range header[0] {
			c.SetHeader(s, gconv.String(i))
		}
	}
	get, err := c.Get(url)
	if err != nil {
		glog.Errorf("request http get method failed.err:%v", err)
		return nil, fmt.Errorf("HTTP服务错误")
	}
	return get.ReadAll(), nil
}

func HTTPPost(url string, data g.Map, header ...g.Map) ([]byte, error) {
	b, _ := json.Marshal(data)
	c := g.Client().Timeout(3 * time.Second)
	if len(header) > 0 {
		for s, i := range header[0] {
			c.SetHeader(s, gconv.String(i))
		}
	}
	post, err := c.Post(url, b)
	if err != nil {
		return nil, err
	}
	return post.ReadAll(), nil
}

func HTTPPatch(url string, data g.Map) ([]byte, error) {
	b, _ := json.Marshal(data)
	post, err := g.Client().Timeout(3*time.Second).Patch(url, b)
	if err != nil {
		glog.Errorf("request http post method failed.err:%v", err)
		return nil, err
	}
	return post.ReadAll(), nil
}

func HTTPDelete(url string) ([]byte, error) {
	del, err := g.Client().Timeout(3 * time.Second).Delete(url)
	if err != nil {
		glog.Errorf("request http post method failed.err:%v", err)
		return nil, err
	}
	return del.ReadAll(), nil
}
