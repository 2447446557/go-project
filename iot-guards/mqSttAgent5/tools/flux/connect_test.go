package flux

import (
	"log"
	"testing"
	"time"
)

func TestConn(t *testing.T) {
	Init()
	NewInfluxDBClient(ctx)
	time.Sleep(600 * time.Second)
}

func Test_health(t *testing.T) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	log.Printf("start")
	for {
		select {
		case <-ticker.C:
			tryReconnect()
			log.Printf("Connection try")
		}
	}
}

func tryReconnect() {
	for i := 0; i < 3; i++ {
		time.Sleep(time.Duration(i+1) * time.Second) // 指数退避
		log.Println("Reconnected failed")
	}
	return
}
