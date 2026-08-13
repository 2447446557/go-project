package redis

import (
	"fmt"

	"github.com/gogf/gf/container/gvar"

	"github.com/gogf/gf/errors/gerror"

	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/os/glog"
)

// redis 的缓存。

// 队列插入，key:采集节点+设备ID 队列数

// 采集和上报是基于订阅的方式来实现的。 事件驱动的方式【将其放在最高点】
// 对于上报节点，定时查询

func PushListMQ(key string, value []byte) {
	_, err := g.Redis().DoVar("RPUSH", key, value)
	if err != nil {
		glog.Errorf("insert new data to redis failed,err:%v", err)
	}
}

func GetListMQ(key string) (*gvar.Var, error) {
	result, err := g.Redis().DoVar("LRANGE", key, 0, -1)
	if err != nil {
		glog.Errorf("err:%v", err)
		return nil, gerror.New("数据库错误")
	}
	return result, nil
}

func PopListMQ(key string) ([]byte, error) {
	result, err := g.Redis().DoVar("LPOP", key)
	if err != nil {
		glog.Errorf("acquire info from redis failed,command:%v,err:%v", fmt.Sprintf("LPOP %v", key), err)
		return nil, gerror.New("数据库错误")
	}
	return result.Bytes(), nil
}

func LenListMQ(key string) int {
	result, err := g.Redis().DoVar("LLEN", key)
	if err != nil {
		glog.Errorf("acquire info from redis failed,command:%v,err:%v", fmt.Sprintf("LLEN %v", key), err)
		return 0
	}
	return result.Int()
}

func GetPatternKey(pattern string) ([]string, error) {
	result, err := g.Redis().DoVar("KEYS", pattern)
	if err != nil {
		glog.Errorf("acquire info from redis failed,command:%v,err:%v", fmt.Sprintf("LPOP %v", pattern), err)
		return nil, gerror.New("数据库错误")
	}
	return result.Strings(), nil
}

func Push(key string, value []byte) {
	_, err := g.Redis().DoVar("SET", key, value)
	if err != nil {
		glog.Errorf("insert new data to redis failed,err:%v", err)
	}
}
