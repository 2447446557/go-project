package flux

import (
	"dataFaker/equipment"
	"dataFaker/utils/tools"
	"fmt"
	"github.com/gogf/gf/os/gtime"
	"math/rand"
	"testing"
	"time"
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

// channel_id	id	parent_id	degree	cost	output
// "v0100112001",	10	2
//
//	10	2
//
// ,	10	2
//
//	10	2
//	10	2
func TestInsertExec(t *testing.T) {
	c := New()
	defer c.Close()
	// 自定义一个
	typeList := []uint{
		//13, // 温度、湿度
		//52, // 风速
		//66, // 气压
		//67, // 雨量
		//68, // 雪量
		//41, // 二氧化碳
		//54, // 二氧化硫
		//46, // 一氧化碳
		//61, // 臭氧
		//60, // 氨气
		//47, // 甲烷
		//59, // 硫化氢
		//62, // 氢气
		//63, // 甲醛
		//42, // PM2.5
		//58, // PM10
		//56, // 噪音
		//64, // 辐射
		// 70, // 净化机组
		27,
	}
	for _, u := range typeList {
		prev := fmt.Sprintf("53253248%03d", u)
		for i := 1; i <= 2000; i++ {
			channel := fmt.Sprintf("%v%04d", prev, i)
			fields, _ := equipment.FakeValue(channel)
			InsertExec(c, channel, []map[string]interface{}{fields})
			rand.Seed(gtime.Now().UnixNano())
		}
	}

}

func TestInsertVirtualData(t *testing.T) {
	c := New()
	defer c.Close()

	// channelId := []string{"v0100112001", "v0100212001", "v0100122001", "v0100222001", "v0100262001"}
	channelId := []string{"v0100262001"}
	for start := gtime.Now().StartOfYear().AddDate(-2, 0, 0); start.Unix() <= gtime.Now().Unix(); {
		for _, ch := range channelId {
			s := rand.NewSource(time.Now().UnixNano())
			r := rand.New(s)
			degree := r.Float64() * 1000
			fields := map[string]interface{}{
				"degree": tools.ToFixed(degree, 2),
				"cost":   tools.ToFixed(degree*0.85, 2),
				"output": tools.ToFixed(degree*0.9, 2),
				"time":   start,
			}
			InsertExec(c, "realTimeData", []map[string]interface{}{fields}, map[string]string{"channel": ch, "id": "10", "parent_id": "2"})
		}
		start = start.AddDate(0, 0, 1).StartOfDay()
		time.Sleep(10 * time.Nanosecond)
	}
}

func TestInsertVirtualData2(t *testing.T) {
	c := New()
	defer c.Close()

	channelId := []string{"v0100112001", "v0100212001", "v0100122001", "v0100222001", "v0100262001"}

	for _, ch := range channelId {
		s := rand.NewSource(time.Now().UnixNano())
		r := rand.New(s)
		degree := r.Float64() * 1000
		fields := map[string]interface{}{
			"degree": tools.ToFixed(degree, 2),
			"cost":   tools.ToFixed(degree*0.85, 2),
			"output": tools.ToFixed(degree*0.9, 2),
			"time":   gtime.New("2019-01-01 00:00:00"),
		}
		InsertExec(c, "realTimeData", []map[string]interface{}{fields}, map[string]string{"channel": ch, "id": "10", "parent_id": "2"})
	}

}
