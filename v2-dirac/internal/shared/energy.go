package energy

/**
能耗查询接口
*/
import (
	"context"
	"dirac/utility/message"
	"time"

	"github.com/google/uuid"

	"baiqingenergy.com/bqComponent/bq-common/tools"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
)

// 小时表后缀
const HourSuffix = "_hour"
const TopicPost = ":meter:read"

// 插入数据
func InsertDataToInflux(ctx context.Context, channel []string, value float64, start *gtime.Time, end *gtime.Time, endValue float64, projectId string, ep float64, endEp float64) error {
	url, err := g.Cfg().Get(context.TODO(), "influxdb.default.link")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
		return err
	}

	dbName, err := g.Cfg().Get(context.TODO(), "influxdb.default.dbname")
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
		return err
	}

	c := New(url.String(), dbName.String())
	count := 0
	minutes := gconv.Int(end.Sub(start).Minutes())
	insertData := make([]map[string]interface{}, 0)

	param := equipment(value)["999"]
	if ep >= 0 {
		param = append(param, g.Map{
			"label": "读数差值",
			"name":  "ep",
			"value": ep,
		})
	}

	for _, v := range channel {
		for i := start; i.Unix() <= end.Unix(); i = i.Add(time.Minute) {
			data := map[string]interface{}{}
			data["time"] = i
			for _, field := range param {
				if start.Unix() == end.Unix() {
					data[gconv.String(field["name"])] = value
					if field["name"] == "ep" {
						data[gconv.String(field["name"])] = ep
					}
				} else {
					data[gconv.String(field["name"])] = tools.SaveTwoDecimal(4, endValue-gconv.Float64(minutes-count)*gconv.Float64(field["value"]))
					if field["name"] == "ep" {
						data[gconv.String(field["name"])] = tools.SaveTwoDecimal(4, endEp-gconv.Float64(minutes-count)*gconv.Float64(field["value"]))
					}
					data["flag"] = gconv.Float64(1)
				}
			}

			count++
			// 取消原始hour表
			//if i.Minute() == 0 {
			//	// 分钟是0为整点，插入原始小时表
			//	err = Insert(c, v+"_hour", append([]map[string]interface{}{}, data))
			//}
			insertData = append(insertData, map[string]interface{}{
				"channel": v,
				"data":    data,
			})
		}
		if ep < 0 && endEp >= 0 {
			d := insertData[len(insertData)-1]["data"].(map[string]interface{})
			d["ep"] = endEp
			insertData[len(insertData)-1]["data"] = d
		}
	}
	// 插入原始表
	err, index := Insert(c, insertData)
	if err != nil {
		glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
		return err
	} else if index != 0 {
		// 消息是否启用
		enable, _ := g.Cfg().Get(ctx, "message.enable")
		env, err := g.Cfg().Get(ctx, "env")
		if err != nil {
			glog.Errorf(ctx, "acquire info from config failed,err:%v", err)
		}
		if enable.Bool() {
			topic := "bq:" + projectId + ":" + gconv.String(env) + TopicPost
			go func() {
				for i := 0; i < index; i++ {
					dataMap := g.Map{
						"channel":   insertData[i]["channel"],
						"sql":       "",
						"data":      insertData[i]["data"],
						"date":      gtime.Now(),
						"projectId": projectId,
					}
					guuid := uuid.New()
					// 发送消息
					err = message.Pub(ctx, topic, guuid, dataMap)
					if err != nil {
						glog.Errorf(ctx, "send message failed,err:%v", err)
					}
				}
			}()
		}
	}
	return nil
}

// GetEquipmentCategoryByChannel 根据channel_id获取类型
func GetEquipmentCategoryByChannel(channel string) string {
	// 53 253 221 045 0001
	// ip后8位 + 属性3位 + 流水4位
	if len(channel) == 15 {
		return channel[8:11]
	}
	if len(channel) == 16 {
		return channel[9:12]
	}
	return ""
}

func equipment(value float64) map[string][]map[string]interface{} {
	category := make(map[string][]map[string]interface{})
	// 机组 循环泵 温度传感器 压力传感器 阀门 流量计
	category["001"] = []map[string]interface{}{
		{
			"label": "报警状态",
			"name":  "alm_",
			"value": 0,
		}, {
			"label": "冷却水下限",
			"name":  "cdll",
			"value": gconv.Float64(gconv.String(grand.N(6, 10)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷却水上限",
			"name":  "cdul",
			"value": gconv.Float64(gconv.String(grand.N(15, 23)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "压缩机状态",
			"name":  "cprst1",
			"value": 1,
		}, {
			"label": "冷凝温度",
			"name":  "crt_",
			"value": gconv.Float64(gconv.String(grand.N(2, 5)) + "." + gconv.String(grand.Intn(99))),
		},
		{
			"label": "蒸发器入口压力",
			"name":  "ecp",
			"value": gconv.Float64(gconv.String(grand.N(80, 100)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "蒸发器出口压力",
			"name":  "lcp",
			"value": gconv.Float64(gconv.String(grand.N(110, 125)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "蒸发器入口温度",
			"name":  "ecw",
			"value": gconv.Float64(gconv.String(grand.N(18, 25)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "蒸发器出口温度",
			"name":  "lcw",
			"value": gconv.Float64(gconv.String(grand.N(6, 10)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "蒸发器小温差",
			"name":  "ect",
			"value": gconv.Float64(gconv.String(grand.N(0, 1)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷凝器入口压力",
			"name":  "ecdp",
			"value": gconv.Float64(gconv.String(grand.N(95, 110)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷凝器出口压力",
			"name":  "lcdp",
			"value": gconv.Float64(gconv.String(grand.N(140, 165)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷凝器入口温度",
			"name":  "ecdw",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷凝器 出口温度",
			"name":  "lcdw",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷凝器小温差",
			"name":  "ecdt",
			"value": gconv.Float64(gconv.String(grand.N(0, 1)) + "." + gconv.String(grand.Intn(99))),
		},
		{
			"label": "冷冻入口温度",
			"name":  "ecw_",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷冻水出口温度",
			"name":  "lcw_",
			"value": gconv.Float64(gconv.String(grand.N(12, 18)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷冻水入口压力",
			"name":  "ecp_",
			"value": gconv.Float64(gconv.String(grand.N(12, 18)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷冻水出口压力",
			"name":  "lcp_",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷却水入口温度",
			"name":  "ecdw_",
			"value": gconv.Float64(gconv.String(grand.N(18, 25)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷却水出口温度",
			"name":  "lcdw_",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷却水入口压力",
			"name":  "lcdp_",
			"value": gconv.Float64(gconv.String(grand.N(95, 110)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "冷却水出口压力",
			"name":  "lcdp_",
			"value": gconv.Float64(gconv.String(grand.N(95, 110)) + "." + gconv.String(grand.Intn(99))),
		},
		{
			"label": "蒸发温度",
			"name":  "ert_",
			"value": gconv.Float64(gconv.String(grand.N(8, 12)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "负载率",
			"name":  "kw_",
			"value": gconv.Float64(gconv.String(grand.N(38, 50)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "制冷设定温度",
			"name":  "lcws_",
			"value": gconv.Float64(gconv.String(grand.N(18, 25)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "功率",
			"name":  "p",
			"value": gconv.Float64(gconv.String(grand.N(18, 25)) + "." + gconv.String(grand.Intn(99))),
		}, {
			"label": "运行时间",
			"name":  "rt",
			"value": 43800,
		}, {
			"label": "运行时间",
			"name":  "rt_duration",
			"value": grand.N(60, 600),
		}, {
			"label": "平均运行电流",
			"name":  "the",
			"value": 200,
		}, {
			"label": "能效比",
			"name":  "cop",
			"value": 100,
		}, {
			"label": "制冷量",
			"name":  "fricap",
			"value": 2000,
		}, {
			"label": "设定运行状态",
			"name":  "st_",
			"value": 1,
		}, {
			"label": "实际运行状态",
			"name":  "st",
			"value": 1,
		},
	}

	// 循环泵
	category["002"] = []map[string]interface{}{
		{
			"label": "能耗差值",
			"name":  "value",
			"value": 0,
		}, {
			"label": "报警状态",
			"name":  "alm_",
			"value": 0,
		}, {
			"label": "频率",
			"name":  "f",
			"value": 0,
		}, {
			"label": "流量",
			"name":  "fu",
			"value": 0,
		}, {
			"label": "电流",
			"name":  "i",
			"value": 0,
		}, {
			"label": "电压",
			"name":  "u",
			"value": 0,
		}, {
			"label": "功率",
			"name":  "p",
			"value": 0,
		}, {
			"label": "运行时间",
			"name":  "rt",
			"value": 0,
		}, {
			"label": "运行时间",
			"name":  "rt_duration",
			"value": 0,
		}, {
			"label": "运行状态",
			"name":  "st",
			"value": 0,
		},
	}

	// 温度传感器 压力传感器 阀门 流量计
	category["011"] = []map[string]interface{}{
		{
			"label": "温度",
			"name":  "te",
			"value": 0,
		},
	}

	// 压力传感器
	category["012"] = []map[string]interface{}{
		{
			"label": "压力",
			"name":  "ps",
			"value": 0,
		},
	}
	// 水表
	category["016"] = []map[string]interface{}{
		{
			"label": "用水量",
			"name":  "value",
			"value": value,
		},
		{
			"label": "用水量",
			"name":  "degree",
			"value": value,
		},
	}
	// 热表
	category["015"] = []map[string]interface{}{
		{
			"label": "用热量",
			"name":  "value",
			"value": value,
		},
		{
			"label": "用热量",
			"name":  "degree",
			"value": value,
		},
	}
	//  阀门
	category["017"] = []map[string]interface{}{
		{
			"label": "反馈",
			"name":  "fd",
			"value": 0,
		}, {
			"label": "开度",
			"name":  "od",
			"value": 0,
		},
	}
	// 流量计
	category["014"] = []map[string]interface{}{
		{
			"label": "瞬时流量",
			"name":  "fr",
			"value": 0,
		}, {
			"label": "瞬时流速",
			"name":  "fs",
			"value": 0,
		}, {
			"label": "累计流量",
			"name":  "fw",
			"value": 0,
		},
	}

	// 风机盘管及
	category["007"] = []map[string]interface{}{
		{
			"label": "报警状态",
			"name":  "alm_",
			"value": 0,
		}, {
			"label": "频率",
			"name":  "f",
			"value": 0,
		}, {
			"label": "电流",
			"name":  "i",
			"value": 0,
		}, {
			"label": "电压",
			"name":  "u",
			"value": 0,
		}, {
			"label": "功率",
			"name":  "p",
			"value": 0,
		}, {
			"label": "运行时间",
			"name":  "rt",
			"value": 0,
		},
	}

	// 三项多功能电表
	category["021"] = []map[string]interface{}{
		{
			"label": "能耗差值",
			"name":  "value",
			"value": value,
		}, {
			"label": "能耗差值2",
			"name":  "degree",
			"value": value,
		},
	}
	category["999"] = []map[string]interface{}{
		{
			"label": "能耗差值",
			"name":  "value",
			"value": value,
		},
	}
	return category
}
