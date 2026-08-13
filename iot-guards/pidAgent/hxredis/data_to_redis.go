/************************************************************
** @Description: keeping
** @Author: daidh
** @Date:   2019-07-02 15:59
** @Last Modified by:  daidh
** @Last Modified time: 2019-07-02 19:59
*************************************************************/
package hxredis

import (
	"fmt"
	"strings"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
)

func SaveOutToRedis(channelId string, out interface{}) error {

	if _, err := g.Redis().DoVar("SET", channelId, out); err != nil {
		glog.Errorf("save info to redis failed,err:%v", err)
		return fmt.Errorf("redis server failed")
	}
	return nil
}
func SaveToRedis(channelId string, data map[string]interface{}) error {
	str := ""
	for k, v := range data {
		str += fmt.Sprintf("%v,%v;", k, v)
	}
	if _, err := g.Redis().DoVar("SET", channelId, str); err != nil {
		glog.Errorf("save info to redis failed,err:%v", err)
		return fmt.Errorf("redis server failed")
	}
	return nil
}

func GetByChannel(channelId string) (map[string]interface{}, error) {
	if res, err := g.Redis().DoVar("GET", channelId); err != nil {
		glog.Errorf("acquire info from redis failed,channel_id:%v,err:%v", channelId, err)
		return nil, fmt.Errorf("redis server failed")
	} else {
		if res.Val() == nil {
			return nil, nil
		}
		strs := strings.Split(res.String(), ";")
		res := map[string]interface{}{}
		for _, s := range strs {
			if s == "" {
				continue
			}
			res[strings.Split(s, ",")[0]] = strings.Split(s, ",")[1]
		}
		return res, nil
	}
}

func SaveSimpleToRedis(channelId string, data interface{}) error {
	if _, err := g.Redis().DoVar("SET", channelId, data); err != nil {
		glog.Errorf("save info to redis failed,err:%v", err)
		return fmt.Errorf("redis server failed")
	}
	return nil
}

func GetSimpleInfo(channelId string) (interface{}, error) {
	if res, err := g.Redis().DoVar("GET", channelId); err != nil {
		glog.Errorf("acquire info from redis failed,channel_id:%v,err:%v", channelId, err)
		return nil, fmt.Errorf("redis server failed")
	} else {
		if res.Val() == nil {
			return nil, nil
		}

		return res.Val(), nil
	}
}
