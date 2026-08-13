package handler

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/guid"
	"math/rand"
	"testing"
)

func Test_getCfg(t *testing.T) {
	//var connections []MqttConfig
	cfg, err := g.Cfg().Get(ctx, "mqtt.connections")
	if err != nil {
		t.Error(err)
	}
	t.Log(cfg)
}
func Test_rand(t *testing.T) {
	source := rand.NewSource(gtime.Now().UnixNano())
	randNum := rand.New(source)

	t.Log(randNum.Int63())
	t.Log(randNum.Int())
	t.Log(randNum.Int31())
	t.Log(guid.S())
}
