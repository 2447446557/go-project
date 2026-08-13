package equipment

import (
	"context"
	"dataFaker/equipment/define"
	"dataFaker/equipment/network"
	"dataFaker/equipment/tr_achp"
	"dataFaker/equipment/tr_atom_press"
	"dataFaker/equipment/tr_aural_visual_leakage"
	"dataFaker/equipment/tr_camera"
	"dataFaker/equipment/tr_ch4"
	"dataFaker/equipment/tr_co"
	"dataFaker/equipment/tr_co2"
	"dataFaker/equipment/tr_ct"
	"dataFaker/equipment/tr_dds"
	"dataFaker/equipment/tr_dts"
	"dataFaker/equipment/tr_dwbs"
	"dataFaker/equipment/tr_ev"
	"dataFaker/equipment/tr_fcc"
	"dataFaker/equipment/tr_formaldehyde"
	"dataFaker/equipment/tr_fw"
	"dataFaker/equipment/tr_gas"
	"dataFaker/equipment/tr_gj"
	"dataFaker/equipment/tr_gzyh_ac360"
	"dataFaker/equipment/tr_gzyh_fcc"
	"dataFaker/equipment/tr_gzyh_smartsocket"
	"dataFaker/equipment/tr_gzyh_ss360"
	"dataFaker/equipment/tr_h2"
	"dataFaker/equipment/tr_h2s"
	"dataFaker/equipment/tr_inv"
	"dataFaker/equipment/tr_inver"
	"dataFaker/equipment/tr_irr"
	"dataFaker/equipment/tr_is"
	"dataFaker/equipment/tr_lds"
	"dataFaker/equipment/tr_leach"
	"dataFaker/equipment/tr_light"
	"dataFaker/equipment/tr_nh3"
	"dataFaker/equipment/tr_no2"
	"dataFaker/equipment/tr_noise"
	"dataFaker/equipment/tr_o2"
	"dataFaker/equipment/tr_o3"
	"dataFaker/equipment/tr_pa"
	"dataFaker/equipment/tr_pa3"
	"dataFaker/equipment/tr_pd"
	"dataFaker/equipment/tr_pm10"
	"dataFaker/equipment/tr_pm2e"
	"dataFaker/equipment/tr_ps"
	"dataFaker/equipment/tr_pu"
	"dataFaker/equipment/tr_pu3"
	"dataFaker/equipment/tr_pump"
	"dataFaker/equipment/tr_purs"
	"dataFaker/equipment/tr_ra"
	"dataFaker/equipment/tr_radiation"
	"dataFaker/equipment/tr_rainfall"
	"dataFaker/equipment/tr_sac86a"
	"dataFaker/equipment/tr_sd"
	"dataFaker/equipment/tr_sjwh_skq"
	"dataFaker/equipment/tr_snow"
	"dataFaker/equipment/tr_so2"
	"dataFaker/equipment/tr_soft"
	"dataFaker/equipment/tr_sp_slmb51"
	"dataFaker/equipment/tr_sp_tfsskr840ai"
	"dataFaker/equipment/tr_sp_yspa"
	"dataFaker/equipment/tr_te"
	"dataFaker/equipment/tr_ter"
	"dataFaker/equipment/tr_th"
	"dataFaker/equipment/tr_water_leakage"
	"dataFaker/equipment/tr_wm"
	"dataFaker/equipment/tr_ws"
	"dataFaker/equipment/tr_x1d"
	"dataFaker/utils/sqlparser/query"
	"dataFaker/utils/tools"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"time"

	log "github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/influxdata/influxdb1-client/models"
)

// FakeChannel 根据解析的Influx Query 和 设备类型 生成模拟数据
// 1. 获取时间点
// 2. 根据设备类型获取设备信息
// 3. 根据设备信息返回数据
func FakeChannel(query query.Query, tableName string, typeChannel int64) models.Row {
	seriesDate, err := query.GetSeriesDate()
	if err != nil {
		return errResp(tableName, err)
	}
	equipment, err := getEquipment(typeChannel, tableName)
	if err != nil {
		return errResp(tableName, err)
	}
	return generateRow(query, tableName, equipment, seriesDate)
}

func FakeValue(channel string) (map[string]interface{}, error) {
	eT := GetChannelEqType(channel)
	if eT == 0 {
		return nil, errors.New("未注册的channel格式: " + channel)
	}
	equipment, err := getEquipment(eT, channel)
	if err != nil {
		return nil, err
	}
	val := equipment.OneFakeMap(0, time.Now())
	log.Debug(context.TODO(), val)
	return val, nil
}

// GetChannelEqType 根据ChannelId 获取设备类型
// 12位长度、210010270001, 设备超过999个
// 11位长度、21002003009,  设备未超过999个
func GetChannelEqType(channel string) int64 {
	lenChannel := len(channel)
	var typeChannelStr string
	if lenChannel == len("210010270001") {
		//12位长度、210010270001，设备超过999个
		typeChannelStr = channel[lenChannel-7 : lenChannel-4]
	} else if lenChannel == len("21002003009") {
		//11位长度、21002003009
		typeChannelStr = channel[lenChannel-6 : lenChannel-3]
	} else if lenChannel == len("532532220450001") {
		typeChannelStr = channel[8:11]
	} else {
		typeChannelStr = ""
	}
	if len(typeChannelStr) == 0 {
		log.Warning(context.TODO(), "未注册的channel格式", channel)
		return 0
	}

	typeChannel, err := strconv.ParseInt(typeChannelStr, 10, 32)
	if err != nil {
		log.Error(context.TODO(), channel, err)
	}
	return typeChannel
}

func GetEquipment() []define.Equipment {
	var ret []define.Equipment
	ret = append(ret, &tr_achp.Stt{}, &tr_atom_press.Stt{}, &tr_aural_visual_leakage.Stt{}, &tr_camera.Stt{},
		&tr_ch4.Stt{}, &tr_co.Stt{}, &tr_co2.Stt{}, &tr_ct.Stt{}, &tr_dds.Stt{}, &tr_dts.Stt{}, &tr_dwbs.Stt{},
		&tr_ev.Stt{}, &tr_fcc.Stt{}, &tr_formaldehyde.Stt{}, &tr_fw.Stt{}, &tr_gas.Stt{}, &tr_gj.Stt{},
		&tr_gzyh_ac360.Stt{}, &tr_gzyh_fcc.Stt{}, &tr_gzyh_smartsocket.Stt{}, &tr_gzyh_ss360.Stt{}, &tr_h2.Stt{},
		&tr_h2s.Stt{}, &tr_inv.Stt{}, &tr_inver.Stt{}, &tr_irr.Stt{}, &tr_is.Stt{}, &tr_lds.Stt{}, &tr_leach.Stt{},
		&tr_light.Stt{}, &tr_nh3.Stt{}, &tr_no2.Stt{}, &tr_noise.Stt{}, &tr_o2.Stt{}, &tr_o3.Stt{}, &tr_pa.Stt{},
		&tr_pa3.Stt{}, &tr_pd.Stt{}, &tr_pm10.Stt{}, &tr_pm2e.Stt{}, &tr_ps.Stt{}, &tr_pu.Stt{}, &tr_pu3.Stt{},
		&tr_pump.Stt{}, &tr_purs.Stt{}, &tr_ra.Stt{}, &tr_radiation.Stt{}, &tr_rainfall.Stt{}, &tr_sac86a.Stt{},
		&tr_sd.Stt{}, &tr_snow.Stt{}, &tr_so2.Stt{}, &tr_soft.Stt{}, &tr_sp_slmb51.Stt{}, &tr_sp_tfsskr840ai.Stt{},
		&tr_sp_yspa.Stt{}, &tr_te.Stt{}, &tr_ter.Stt{}, &tr_th.Stt{}, &tr_water_leakage.Stt{}, &tr_wm.Stt{},
		&tr_ws.Stt{}, &tr_x1d.Stt{})
	return ret
}

// GetLabel 返回表单数据信息
func GetLabel() ([]define.Label, error) {
	eq := GetEquipment()
	var ret define.Labels
	for _, equipment := range eq {
		ret = append(ret, *equipment.Info())
	}

	sort.Sort(ret)
	return ret, nil
}

// getEquipment 根据设备类型和channel 获取设备
func getEquipment(typeChannel int64, channel string) (define.Equipment, error) {
	//根据请求设备类型，返回不同字段
	var equipment define.Equipment
	switch typeChannel {
	case 0:
		equipment = network.NewChannel(channel, 1, 200, 10, time.Now())
	case 1: // tr_ra、制冷机组
		equipment = tr_ra.NewChannel(channel, 1, 200, 10, time.Now())
	case 2: //tr_pump、循环泵
		equipment = tr_pump.NewChannel(channel, 1, 200, 10, time.Now())
	case 3: // tr_ct、风机/冷却塔风机
		equipment = tr_ct.NewChannel(channel, 1, 200, 10, time.Now())
	case 5: // tr_ter、新风空调机组
		equipment = tr_ter.NewChannel(channel, 1, 200, 10, time.Now())
	case 11: //tr_te、温度传感器
		//生成数据
		equipment = tr_te.NewChannel(channel, 20, 30, 2, time.Now())
	case 12: //tr_ps、压力传感器
		//生成数据
		equipment = tr_ps.NewChannel(channel, 100, 200, 10, time.Now())
	case 13: //tr_th、温湿度传感器
		//生成数据
		equipment = tr_th.NewChannel(channel, 20, 30, 2, time.Now())
	case 14: //tr_fw、流量计
		//生成数据
		equipment = tr_fw.NewChannel(channel, 20, 30, 2, time.Now())
	case 15: //tr_gj、冷热量计
		//生成数据
		equipment = tr_gj.NewChannel(channel, 20, 30, 2, time.Now())
	case 16: //tr_wm、水表
		//生成数据
		equipment = tr_wm.NewChannel(channel, 20, 30, 2, time.Now())
	case 17: //tr_ev、电动阀（调节型）
		//生成数据
		equipment = tr_ev.NewChannel(channel, 20, 30, 2, time.Now())
	case 18: //tr_inv、变频器
		//生成数据
		equipment = tr_inv.NewChannel(channel, 20, 30, 2, time.Now())
	case 19: //tr_is、光照度传感器
		//生成数据
		equipment = tr_is.NewChannel(channel, 20, 30, 2, time.Now())
	case 20: //tr_sd、烟雾报警器
		//生成数据
		equipment = tr_sd.NewChannel(channel, 20, 30, 2, time.Now())
	case 21: //tr_pd、三相多功能电表
		//生成数据
		equipment = tr_pd.NewChannel(channel, 20, 30, 2, time.Now())
	case 22: //tr_pa3、三相数显电流表
		//生成数据
		equipment = tr_pa3.NewChannel(channel, 20, 30, 2, time.Now())
	case 23: //tr_pa、单相数显电流表
		//生成数据
		equipment = tr_pa.NewChannel(channel, 20, 30, 2, time.Now())
	case 24: //tr_pu3、三相数显电压表
		//生成数据
		equipment = tr_pu3.NewChannel(channel, 20, 30, 2, time.Now())
	case 25: //tr_pu、单相数显电流表
		//生成数据
		equipment = tr_pu.NewChannel(channel, 20, 30, 2, time.Now())
	case 26: //tr_dts、三相电能表
		//生成数据
		equipment = tr_dts.NewChannel(channel, 20, 30, 2, time.Now())
	case 27: //TrFCC、风机盘管温控器
		//生成数据
		equipment = tr_fcc.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 28: //tr_opts
	case 29: //tr_ysj
	case 30: //tr_cp
	case 31: //tr_sp_tfsskr840ai、空气源热泵热水机(特定品牌：清华同方，tfsSKR840AI）
		//生成数据
		equipment = tr_sp_tfsskr840ai.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 32: //tr_x1d、通用型设备X1
		//生成数据
		equipment = tr_x1d.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 33: //tr_sac86a、分体空调智能控制器（调温）
		//生成数据
		equipment = tr_sac86a.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 34: //tr_imcbc、智能微断
		return nil, fmt.Errorf("未实现的设备类型:%+v、tr_imcbc、智能微断", typeChannel)
	case 35: //tr_lds、液位传感器（比例型）
		equipment = tr_lds.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 36:
		return nil, fmt.Errorf("未实现的设备类型:%+v", typeChannel)
	case 39:
		equipment = tr_gas.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 40:
		equipment = tr_irr.NewChannel(channel, 1, 200, 10, gtime.Now().Time)
	case 41: //tr_co2、二氧化碳传感器
		//生成数据
		equipment = tr_co2.NewChannel(channel, 20, 30, 2, time.Now())
	case 42: //tr_pm2e、PM2.5颗粒物传感器
		//生成数据
		equipment = tr_pm2e.NewChannel(channel, 20, 30, 2, time.Now())
	case 43: //tr_ra_yspa、约克螺杆热泵机组（特定品牌：约克）
		//生成数据
		equipment = tr_sp_yspa.NewChannel(channel, 20, 30, 2, time.Now())
	case 44: //tr_sp_slmb51、恒压供水机组（特定品牌：青岛三利）
		equipment = tr_sp_slmb51.NewChannel(channel, 20, 30, 2, time.Now())
	case 45:
		equipment = tr_dds.NewChannel(channel, 20, 30, 2, time.Now())
	case 46: //tr_co、一氧化碳传感器
		//生成数据
		equipment = tr_co.NewChannel(channel, 20, 30, 2, time.Now())
	case 47: //tr_ch4、甲烷传感器
		//生成数据
		equipment = tr_ch4.NewChannel(channel, 20, 30, 2, time.Now())
	case 48: //tr_o2、氧气传感器
		//生成数据
		equipment = tr_o2.NewChannel(channel, 20, 30, 2, time.Now())
	case 49: //tr_inver、逆变器
		//生成数据
		equipment = tr_inver.NewChannel(channel, 20, 30, 2, time.Now())
	case 50: //tr_light、照明
		//生成数据
		equipment = tr_light.NewChannel(channel, 20, 30, 2, time.Now())
	case 51: // tr_dwbs 、饮用开水器
		equipment = tr_dwbs.NewChannel(channel, 20, 30, 2, time.Now())
	case 52: // tr_ws 风速
		equipment = tr_ws.NewChannel(channel, 20, 40, 2, time.Now())
	case 53: //tr_soft 软启动器
		equipment = tr_soft.NewChannel(channel, 20, 30, 2, time.Now())
	case 54: // tr_so2 二氧化硫
		equipment = tr_so2.NewChannel(channel, 20, 30, 2, time.Now())
	case 55: // tr_no2 二氧化氮
		equipment = tr_no2.NewChannel(channel, 20, 30, 2, time.Now())
	case 56: // tr_noise 噪音
		equipment = tr_noise.NewChannel(channel, 20, 30, 2, time.Now())
	case 57: // tr_leach 水浸
		equipment = tr_leach.NewChannel(channel, 20, 30, 2, time.Now())
	case 58: // tr_pm10 PM10
		equipment = tr_pm10.NewChannel(channel, 20, 30, 2, time.Now())
	case 59: // tr_h2s 硫化氢
		equipment = tr_h2s.NewChannel(channel, 20, 30, 2, time.Now())
	case 60: // tr_nh3 氨气
		equipment = tr_nh3.NewChannel(channel, 20, 30, 2, time.Now())
	case 61: // tr_o3 臭氧
		equipment = tr_o3.NewChannel(channel, 20, 30, 2, time.Now())
	case 62: // tr_h2 氢气
		equipment = tr_h2.NewChannel(channel, 20, 30, 2, time.Now())
	case 63: // tr_formaldehyde 甲醛
		equipment = tr_formaldehyde.NewChannel(channel, 20, 30, 2, time.Now())
	case 64: // tr_radiation 辐射
		equipment = tr_radiation.NewChannel(channel, 20, 30, 2, time.Now())
	case 66: // tr_atom_press 大气压
		equipment = tr_atom_press.NewChannel(channel, 20, 30, 2, time.Now())
	case 67: // tr_rainfall 雨量
		equipment = tr_rainfall.NewChannel(channel, 20, 30, 2, time.Now())
	case 68: // tr_snow 雪量
		equipment = tr_snow.NewChannel(channel, 20, 30, 2, time.Now())
	case 69: // tr_achp 风冷热泵
		equipment = tr_achp.NewChannel(channel, 20, 30, 2, time.Now())
	case 70: // tr_purs
		equipment = tr_purs.NewChannel(channel, 20, 30, 2, time.Now())
	case 80: // tr_camera 摄像头
		equipment = tr_camera.NewChannel(channel, 20, 30, 2, time.Now())
	case 81: // tr_water_leakage 漏水探测器
		equipment = tr_water_leakage.NewChannel(channel, 20, 30, 2, time.Now())
	case 82: // 声光报警器
		equipment = tr_aural_visual_leakage.NewChannel(channel, 20, 30, 2, time.Now())
	case 83: // 广州亚禾-温控器
		equipment = tr_gzyh_fcc.NewChannel(channel, 20, 30, 2, time.Now())
	case 84: // tr_ac360 广州亚禾分体空调
		equipment = tr_gzyh_ac360.NewChannel(channel, 20, 30, 2, time.Now())
	case 85: // 广州亚禾智能插座
		equipment = tr_gzyh_smartsocket.NewChannel(channel, 20, 30, 2, time.Now())
	case 86: // 4G时控器
		equipment = tr_sjwh_skq.NewChannel(channel, 20, 30, 2, time.Now())
	case 87: // 广州亚禾-开水控制器
		equipment = tr_gzyh_smartsocket.NewChannel(channel, 20, 30, 2, time.Now())
	default:
		return nil, fmt.Errorf("未注册的channel设备类型:%+v", typeChannel)
	}

	return equipment, nil
}

// generateRow 根据设备情况返回一行数据
// TODO 当前的聚合查询直接返回，如果一起查询最大、最小、平均值时，返回的数值是相同的
func generateRow(q query.Query, tableName string, equipment define.Equipment, seriesDate []*gtime.Time) models.Row {
	col := []string{"time"}
	var value [][]interface{}

	series := []*gtime.Time{}
	// 判断是否存在聚合查询
	for _, s := range q.Function {
		if len(s) == 0 {
			continue
		}
		series = append(series, gtime.Now())
		break
	}

	// 如果是聚合查询
	if len(series) == 1 {
		// 如果存在时间类型分组，将返回多条数据
		// TODO 当前 GroupBy 仅支持 time
		if len(q.GroupByName) > 0 {
			series = seriesDate
		}
		for sk, sv := range series {
			m := equipment.OneFakeMap(0, sv.Time)
			v := []interface{}{sv.Time}
			for i, f := range q.Fields {
				switch q.Function[i] {
				case "count":
					if f == "*" {
						for _, e := range equipment.Fields() {
							if sk == 0 {
								col = append(col, fmt.Sprintf("count_%v", e))
							}
							v = append(v, tools.GetRandFloat32(0, float64(len(seriesDate))))
						}
					} else {
						if sk == 0 {
							c, ok := q.Aliases[f]
							if ok {
								col = append(col, c)
							} else {
								col = append(col, fmt.Sprintf("count_%v", f))
							}
						}
						v = append(v, tools.GetRandFloat32(0, float64(len(seriesDate))))
					}
				case "":
					if f == "*" {
						for _, e := range equipment.Fields() {
							if sk == 0 {
								col = append(col, e)
							}
							v = append(v, m[e])
						}
					} else {
						if sk == 0 {
							c, ok := q.Aliases[f]
							if ok {
								col = append(col, c)
							} else {
								col = append(col, f)
							}
						}
						v = append(v, m[f])
					}
				default:
					if f == "*" {
						for _, e := range equipment.Fields() {
							if sk == 0 {
								col = append(col, fmt.Sprintf("%v_%v", q.Function[i], e))
							}
							v = append(v, m[e])
						}
					} else {
						if sk == 0 {
							c, ok := q.Aliases[f]
							if ok {
								col = append(col, c)
							} else {
								col = append(col, fmt.Sprintf("%v_%v", q.Function[i], f))
							}
						}
						v = append(v, m[f])
					}
				}
			}
			value = append(value, v)

		}
	} else {
		for i, d := range seriesDate {
			if len(q.Fields) == 1 && q.Fields[0] == "*" {
				if i == 0 {
					for _, ef := range equipment.Fields() {
						c, ok := q.Aliases[ef]
						if ok {
							col = append(col, c)
						} else {
							col = append(col, ef)
						}
					}
				}
				value = append(value, equipment.OneFake(0, d.Time))
			} else {
				vt := []interface{}{d.Time}
				a := equipment.OneFakeMap(0, d.Time)
				for _, f := range q.Fields {
					if i == 0 {
						c, ok := q.Aliases[f]
						if ok {
							col = append(col, c)
						} else {
							col = append(col, f)
						}
					}
					if _, ok := a[f]; ok {
						vt = append(vt, a[f])
					} else {
						vt = append(vt, 0)
					}
				}
				value = append(value, vt)
			}
		}
	}

	return models.Row{
		Name:    tableName,
		Columns: col,
		Values:  value,
	}
}

// 返回错误
func errResp(name string, t interface{}) models.Row {
	log.Errorf(context.TODO(), "err:%+v", t)
	return models.Row{
		Name: name,
	}
}
