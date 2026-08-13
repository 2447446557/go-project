package flux

import (
	"fmt"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/os/gtime"
	"sync"
	"testing"
)

func TestDelete(t *testing.T) {
	type args struct {
		channel string
		start   *gtime.Time
		end     *gtime.Time
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			args: args{
				channel: "test",
				start:   gtime.Now().StartOfDay(),
				end:     gtime.Now(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Delete(tt.args.channel, tt.args.start, tt.args.end); (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestC(t *testing.T) {
	channel := "micn_test"
	log.Info("create new influx client")
	var wg sync.WaitGroup
	for i := 1; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := QueryExec(New(), fmt.Sprintf("SELECT * FROM \"%v%d\" order BY time LIMIT 1", channel, i))
			if err != nil {
				log.Errorf("err:%v", err)
				return
			}

		}()
	}
	wg.Wait()
}
