package local

import (
	mqtt31 "baiqingenergy.com/bqComponent/bq-mq/mqtt3.1"
	"github.com/gogf/gf/v2/errors/gerror"
)

var (
	Client *mqtt31.Client
)

// 业务逻辑

func Pub(sendTopic string, message []byte, respTopic ...string) (err error) {
	if Client != nil {
		err = Client.Pub(sendTopic, message)
	} else {
		return gerror.New("mqtt not enable.")
	}
	return nil
}
