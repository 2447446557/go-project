package nbe0923

import (
	"fmt"
	"nbiot-guard/libs"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/net/gtcp"
	log "github.com/gogf/gf/os/glog"
)

var (
	IPCHANGELIST   string
	TIMECHANGELIST string
	FREEZELIST     string
)

func Init() {

}

//表计配置
//读取加设置IP端口，最后dingding通知
func InitProcess(conn *gtcp.Conn) {
	//首先，表计主动上报（心跳包，内容为表号）
	ok, channel, mt, err := WaitAndProcessHearbeat(conn, 305*time.Second)
	if !ok {
		//返回，结束协程
		return
	} else {
		time.Sleep(100 * time.Millisecond)
	}
	if channel == "ffffffffffff" {
		return
	}
	t := time.Now()

	var excludeMemerLists = "992102280286,882103130006"
	if strings.Contains(excludeMemerLists, channel) {
		log.Info(channel, "is for test only.")
		if t.Hour()%2 != 0 {
			conn.Close()
			return
		} else {
			if t.Minute() > 26 {
				conn.Close()
				return
			}
		}
	}

	i := 1
	//设置心跳
	//du 心跳时间间隔（分钟）
	du := 10
	val, err := SetHeartbeat(channel, conn, uint8(du), nil)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("channel:%s, set heartbeat %dmin ret: %0.0f", channel, du, val)
		time.Sleep(100 * time.Millisecond)
	}
	// val, err = SetMeterPower(channel, conn, "on")
	// if err != nil {
	// 	if IsTimeout(err) {
	// 		//读取超时

	// 	} else {
	// 		log.Warning(err)
	// 	}
	// }
	// log.Debug("%d, channel:%s, set meter power on. ret %0.0f", i, channel, val)

	//循环执行
	//requst/responese
	val, err = GetYyMmDdWw(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("channel:%s, getYyMmDdWw %f", channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetHhMmSs(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("channel:%s, getHhMmSs %f", channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = SetDateTime(channel, conn, t, nil, nil)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, set date and time:%s ret: %0.0f", i, channel, t.Format("2006-01-02 15:04:05"), val)
		time.Sleep(100 * time.Millisecond)
	}

	if channel == "992103120354" {
		_, err := SetIpAndPort(channel, conn, "43.226.153.223,8001", nil)
		if err != nil {
			log.Warning(err)
			return
		}
		err = libs.SendDingding(time.Now().Format("15:04:05.000") + ": " + channel + " OK")
		if err != nil {
			log.Warning("send dingding error: ", err)
			return
		}
		log.Debug("%d, channel:%s, set ip and port 43.226.152.181,6001 ret: %f", i, channel, val)
		return
	}

	for {

		// 上 d 日日冻结数据
		vals, err := GetDayFreeze(channel, conn, uint8(i))
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
				break
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, get %d DayFreeze: ", i, channel, i, vals)
			time.Sleep(200 * time.Millisecond)
		}

		val, err := GetMeterEp(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, ep value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEps(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, eps value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpa(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epa value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpb(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epb value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetMeterEpc(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epc value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpp(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epp value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpps(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epps value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEppa(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, eppa value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEppb(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, eppb value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetMeterEppc(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, eppc value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpn(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epn value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpns(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epns value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpna(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epna value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		val, err = GetMeterEpnb(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epnb value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetMeterEpnc(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, epnc value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetMeterBalance(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, balance value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}

		//单相表
		if mt == 1 {
			val, err = GetSingleMeterUu(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, U value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetSingleMeterIi(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, I value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetSingleMeterPp(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, P value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetSingleMeterFf(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Frq value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetSingleMeterPf(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Pf value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
		}
		if mt == 3 {
			a, b, c, err := GetThreeMeterU(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, U value: %0.2f/%0.2f/%0.2f", i, channel, a, b, c)
				time.Sleep(100 * time.Millisecond)
			}
			ia, ib, ic, err := GetThreeMeterI(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, I value: %0.2f/%0.2f/%0.2f", i, channel, ia, ib, ic)
				time.Sleep(100 * time.Millisecond)
			}
			p, pa, pb, pc, err := GetThreeMeterP(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, P value: %0.2f/%0.2f/%0.2f/%0.2f", i, channel, p, pa, pb, pc)
				time.Sleep(100 * time.Millisecond)
			}
			q, qa, qb, qc, err := GetThreeMeterQ(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Q value: %0.2f/%0.2f/%0.2f/%0.2f", i, channel, q, qa, qb, qc)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetThreeMeterPf(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Pf value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetThreeMeterPfa(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Pfa value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetThreeMeterPfb(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Pfb value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetThreeMeterPfc(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, Pfc value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
			val, err = GetThreeMeterKVarh(channel, conn)
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, KVarh value: %0.2f", i, channel, val)
				time.Sleep(100 * time.Millisecond)
			}
		}

		// m := float64(2.8)
		// val, err = AddMeterBalance(channel, conn, m, nil)
		// if err != nil {
		// 	if IsTimeout(err) {
		// 		//读取超时
		// 		log.Warning(conn.RemoteAddr(), " timeout")
		// 	} else {
		// 		log.Warning(err)
		// 	}
		// 	return
		// } else {
		// 	log.Debug("%d, channel:%s, set Balance  %0.2f ret: %0.0f", i, channel, m, val)
		// 	time.Sleep(100 * time.Millisecond)

		// }

		// var memerLists = "992102280497,992102280112,992102280011,882102280136,882102280028,992102280285"
		// if strings.Contains(memerLists, channel) {
		// 	log.Debug("%d, channel:%s, start set ip and port", i, channel)
		// 	val, err = SetIpAndPort(channel, conn, "39.101.211.113,8322", nil)
		// 	if err != nil {
		// 		if IsTimeout(err) {
		// 			//读取超时
		// 			log.Warning(conn.RemoteAddr(), " timeout")
		// 		} else {
		// 			log.Warning(err)
		// 		}
		// 	}
		// 	log.Debug("%d, channel:%s, set ip and port 39.101.211.113,8322 ret: %f", i, channel, val)
		// } else {

		if strings.Contains(excludeMemerLists, channel) {
			return
		}
		val, err = SetIpAndPort(channel, conn, "180.201.224.11,6001", nil)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		}

		err = libs.SendDingding(time.Now().Format("15:04:05.000") + ": " + channel + " OK")
		if err != nil {
			log.Warning("send dingding error: ", err)
			return
		}
		log.Debug("%d, channel:%s, set ip and port 180.201.224.11,6001 ret: %f", i, channel, val)
		// }

		return
	}

}

//表计读取
//仅读取
func ReadProcess(conn *gtcp.Conn) {
	//首先，表计主动上报（心跳包，内容为表号）
	ok, channel, mt, err := WaitAndProcessHearbeat(conn, 305*time.Second)
	if !ok {
		//返回，结束协程
		return
	} else {
		time.Sleep(100 * time.Millisecond)
	}
	if channel == "ffffffffffff" {
		return
	}

	i := 1

	//循环执行
	//requst/responese
	val, err := GetYyMmDdWw(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("channel:%s, getYyMmDdWw %g", channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetHhMmSs(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("channel:%s, getHhMmSs %g", channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	if strings.Contains(TIMECHANGELIST, channel) {
		t := time.Now()
		val, err = SetDateTime(channel, conn, t, nil, nil)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, set date and time:%s ret: %0.0f", i, channel, t.Format("2006-01-02 15:04:05"), val)
			time.Sleep(100 * time.Millisecond)
		}
	}

	if strings.Contains(FREEZELIST, channel) {
		f := 1
		for {

			// 上 f 日日冻结数据
			vals, err := GetDayFreeze(channel, conn, uint8(f))
			if err != nil {
				if IsTimeout(err) {
					//读取超时
					log.Warning(conn.RemoteAddr(), " timeout")
				} else {
					log.Warning(err)
				}
				return
			} else {
				log.Debug("%d, channel:%s, get %d DayFreeze：%v", f, channel, f, vals)

				if f > 31 {
					//读取成功后
					FREEZELIST = strings.ReplaceAll(FREEZELIST, channel, "")
					return
				}
				f++
				time.Sleep(100 * time.Millisecond)
			}
		}
	}

	val, err = GetMeterEp(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, ep value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEps(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, eps value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpa(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epa value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpb(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epb value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetMeterEpc(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epc value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpp(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epp value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpps(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epps value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEppa(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, eppa value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEppb(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, eppb value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetMeterEppc(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, eppc value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpn(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epn value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpns(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epns value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpna(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epna value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	val, err = GetMeterEpnb(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epnb value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetMeterEpnc(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, epnc value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}
	val, err = GetMeterBalance(channel, conn)
	if err != nil {
		if IsTimeout(err) {
			//读取超时
			log.Warning(conn.RemoteAddr(), " timeout")
		} else {
			log.Warning(err)
		}
		return
	} else {
		log.Debug("%d, channel:%s, balance value: %0.2f", i, channel, val)
		time.Sleep(100 * time.Millisecond)
	}

	// if i%23 == 0 {
	// 	val, err = ClearMeter(channel, conn)
	// 	if err != nil {
	// 		if IsTimeout(err) {
	// 			//读取超时
	// 			continue
	// 		} else {
	// 			log.Warning(err)
	// 		}
	// 	}
	// 	log.Debug("%d, channel:%s, clear value: %0.2f", i, channel, val)

	// }

	// val, err = SetMeterRate(channel, conn, 2.2, 4.4, 6.6, 8.8, nil)
	// if err != nil {
	// 	if IsTimeout(err) {
	// 		//读取超时
	// 		continue
	// 	} else {
	// 		log.Warning(err)
	// 	}
	// }
	// log.Debug("%d, channel:%s, rate[2.2, 4.4, 6.6, 8.8]  value ret: %0.0f", i, channel, val)
	// time.Sleep(100 * time.Millisecond)

	//
	// maxBalance 允许囤积金额 8000
	// alarmAmount 报警金额 1000
	// credits 透支金额 5.1
	// maxUu 过压 380.5
	// maxIi 过流 62.3
	// factor 倍率 15
	// val, err = SetMeterLimit(channel, conn, 8000, 1000, 5.1, 380.5, 62.3, 15, nil)
	// if err != nil {
	// 	if IsTimeout(err) {
	// 		//读取超时
	// 		continue
	// 	} else {
	// 		log.Warning(err)
	// 	}
	// }
	// log.Debug("%d, channel:%s, limit cmd ret: %0.0f", i, channel, val)
	// time.Sleep(100 * time.Millisecond)

	// t 日期时间

	//单相表
	if mt == 1 {
		val, err = GetSingleMeterUu(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, U value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetSingleMeterIi(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, I value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetSingleMeterPp(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, P value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetSingleMeterFf(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Frq value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetSingleMeterPf(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Pf value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
	}
	if mt == 3 {
		a, b, c, err := GetThreeMeterU(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, U value: %0.2f/%0.2f/%0.2f", i, channel, a, b, c)
			time.Sleep(100 * time.Millisecond)
		}
		ia, ib, ic, err := GetThreeMeterI(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, I value: %0.2f/%0.2f/%0.2f", i, channel, ia, ib, ic)
			time.Sleep(100 * time.Millisecond)
		}
		p, pa, pb, pc, err := GetThreeMeterP(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, P value: %0.2f/%0.2f/%0.2f/%0.2f", i, channel, p, pa, pb, pc)
			time.Sleep(100 * time.Millisecond)
		}
		q, qa, qb, qc, err := GetThreeMeterQ(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Q value: %0.2f/%0.2f/%0.2f/%0.2f", i, channel, q, qa, qb, qc)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetThreeMeterPf(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Pf value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetThreeMeterPfa(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Pfa value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetThreeMeterPfb(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Pfb value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetThreeMeterPfc(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, Pfc value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
		val, err = GetThreeMeterKVarh(channel, conn)
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
			} else {
				log.Warning(err)
			}
			return
		} else {
			log.Debug("%d, channel:%s, KVarh value: %0.2f", i, channel, val)
			time.Sleep(100 * time.Millisecond)
		}
	}
	// if strings.Contains(IPCHANGELIST, channel) {
	// 	log.Debug("%d, channel:%s, start set ip and port", i, channel)
	// 	ipStr := config.DefaultString("nbRead.serverIp", "")
	// 	if len(ipStr) > 8 {
	// 		if strings.Contains(ipStr, ",") {
	// 			val, err = SetIpAndPort(channel, conn, ipStr, nil)
	// 			if err != nil {
	// 				if IsTimeout(err) {
	// 					//读取超时
	// 					log.Warning(conn.RemoteAddr(), " timeout")
	// 				} else {
	// 					log.Warning(err)
	// 				}
	// 				return
	// 			}
	// 			err = sendDingding(time.Now().Format("15:04:05.000") + ": " + channel + " OK")
	// 			if err != nil {
	// 				log.Warning("send dingding error: ", err)
	// 				return
	// 			}
	// 			log.Debug("%d, channel:%s, set ip and port %s ret: %f", i, channel, ipStr, val)
	// 		} else {
	// 			log.Error("conf ip and port wrong format:", ipStr)
	// 		}
	// 	}
	// }
	for {

		// 上 d 日日冻结数据
		vals, err := GetDayFreeze(channel, conn, uint8(i))
		if err != nil {
			if IsTimeout(err) {
				//读取超时
				log.Warning(conn.RemoteAddr(), " timeout")
				break
			} else {
				log.Warning(err)
			}
			break
		} else {
			log.Debug("%d, channel:%s, get %d DayFreeze：%v", i, channel, i, vals)

			if i > 1 {
				break
			}
			i++
			time.Sleep(100 * time.Millisecond)
		}

	}

}

func GuardProcess(conn *gtcp.Conn, liveData LiveData, checkinUrl string) {
	//首先，表计主动上报（心跳包，内容为表号）
	ok, deviceId, mt, data, err := WaitAndProcessHearbeat2(conn, 305*time.Second)
	if !ok {
		//返回，结束协程
		log.Error(err)
		return
	} else {
		time.Sleep(100 * time.Millisecond)
	}
	if deviceId == "ffffffffffff" {
		return
	}

	var results []*libs.CommandResult

	//封装心跳包数据
	ret := &libs.CommandResult{
		Command:   "heartBeat",
		TimeStamp: time.Now().UnixNano(),
		Send:      "",
		Data:      data,
	}
	results = append(results, ret)
	//发送心跳包数据，请求指令
	_, res, err := libs.Checkin(checkinUrl, deviceId, "nbe", conn.RemoteAddr().String(), results)
	if err != nil {
		//心跳请求出错，发钉钉通知
		msg := deviceId + " heartBeat failed: " + err.Error()
		libs.SendDingding(msg)

		//保存上报数据到 nsq测试topic
		msg = libs.EncodeUircpSttString(deviceId, data)
		libs.SendToNsqTestData(msg)
		return
	}
	// 与err重复判断，实际无效
	// if hasCmd == false {
	// 	//无命令，不用发钉钉通知
	// 	log.Info("no commands, disconnect")
	// 	return
	// }

	if res == nil {
		//未出错、但返回为空，需发钉钉通知
		msg := deviceId + " heartBeat resopnse nil"
		libs.SendDingding(msg)

		//保存上报数据到 nsq测试topic
		msg = libs.EncodeUircpSttString(deviceId, data)
		libs.SendToNsqTestData(msg)
		return
	}

	log.Debug(res)
	// 实时数据发送消息队列
	channel := res[0].Channel
	go func() {

		if len(channel) > 0 && channel != "0" {
			//channel 有效
			msg := libs.EncodeUircpSttString(channel, data)
			if res[0].PrjId != 0 {
				// 缓存channel的最新上报时间
				liveData.Add(channel)

				//检查所有曾经连接过的（程序运行以来、曾经上报过的所有）
				nowTimeStamp := time.Now().Unix()
				for hc, lastTimeStamp := range liveData.data {
					sec := nowTimeStamp - lastTimeStamp

					if sec > liveData.timeOut {
						//超过设定的时间未上线，发钉钉通知
						if !liveData.sendOrnot[hc] {
							msg := fmt.Sprintf("%s 已经超过 %d 秒未上报数据！", liveData.devices[hc], sec)
							log.Warning(msg)

							libs.SendDingding(msg)
							liveData.sendOrnot[hc] = true
						}
					}
				}

				sendNsqOK := libs.SendToNsqPrjData(msg, res[0].PrjId)
				if sendNsqOK {

				} else {
					//项目数据发送出错，发钉钉通知
					msg := channel + fmt.Sprintf(" of project %d send nsq failed", res[0].PrjId)
					libs.SendDingding(msg)

					//保存上报数据到 nsq测试topic
					libs.SendToNsqTestData(msg)
				}
			} else {
				sendNsqOK := libs.SendToNsq(msg)
				if sendNsqOK {

				} else {

					//保存上报数据到 nsq测试topic
					libs.SendToNsqTestData(msg)
				}
			}

		} else {
			if res[0].PrjId != 0 {
				//有项目
				//没有分配channel，发钉钉通知
				msg := deviceId + " not set channel-id "
				libs.SendDingding(msg)
			}
			//保存上报数据到 nsq测试topic
			msg := libs.EncodeUircpSttString(deviceId, data)
			libs.SendToNsqTestData(msg)
		}
	}()

	if res[0].DeviceId != deviceId {
		//表号不匹配，发钉钉通知
		msg := deviceId + " device id not match " + res[0].DeviceId
		libs.SendDingding(msg)
		return
	}
	if len(res[0].Commands) == 0 {
		//命令空，无须发钉钉通知
		msg := deviceId + " no commands"
		log.Info(msg)
		return
	}

	var resultsCommands []*libs.CommandResult
	log.Info(deviceId, " commands: ", res[0].Commands)
	for _, c := range res[0].Commands {
		res := &libs.CommandResult{}
		cmdArr := strings.Split(c, ":")
		if len(cmdArr) != 2 {
			res.Command = c
			res.Data = nil
			res.TimeStamp = time.Now().UnixNano()
			resultsCommands = append(resultsCommands, res)
			continue
		} else {

			var sendBytes string

			data := make(map[string]interface{})
			switch cmdArr[0] {
			case "getVolatge": //getVolatge:null#获取电压
				//需要区分单相、三相表
				if mt == 1 {
					val, err, send, recv := GetSingleMeterUu2(deviceId, conn)
					if err != nil {
						log.Error(err)

					} else {
						data["u"] = val

						data["recv"] = fmt.Sprintf("%x", recv)
					}
					sendBytes = fmt.Sprintf("%x", send)
				} else if mt == 3 {
					ua, ub, uc, err, send, recv := GetThreeMeterU2(deviceId, conn)
					if err != nil {
						log.Error(err)

					} else {
						data["ua"] = ua
						data["ub"] = ub
						data["uc"] = uc

						data["recv"] = fmt.Sprintf("%x", recv)
					}
					sendBytes = fmt.Sprintf("%x", send)
				}
			case "getCurrent": //getCurrent:null# 获取电流
				//需要区分单相、三相表
				if mt == 1 {
					val, err, send, recv := GetSingleMeterIi2(deviceId, conn)
					if err != nil {
						log.Error(err)

					} else {
						data["i"] = val

						data["recv"] = fmt.Sprintf("%x", recv)
					}
					sendBytes = fmt.Sprintf("%x", send)

				} else if mt == 3 {
					ia, ib, ic, err, send, recv := GetThreeMeterI2(deviceId, conn)
					if err != nil {
						log.Error(err)

					} else {
						data["ia"] = ia
						data["ib"] = ib
						data["ic"] = ic
						data["recv"] = fmt.Sprintf("%x", recv)
					}
					sendBytes = fmt.Sprintf("%x", send)

				}
			case "getPowerRate": //getPowerRate:null#获取功率
				//需要区分单相、三相表

			case "getBalance": //getBalance:null#读取余额
				//不用区分单相、三相表

			case "getDate": //getDate:null#获取日期
				//不用区分单相、三相表

			case "getTime": //getTime:null#获取时间
				//不用区分单相、三相表

			case "setDateTime": //setDateTime:int64#设置日期时间(unix时间戳）
				//不用区分单相、三相表
				tsp, err := strconv.ParseInt(cmdArr[1], 10, 64)
				if err != nil {
					log.Error(err)

				} else {
					t := time.Unix(tsp, 0)
					val, err, send, recv := SetDateTime2(deviceId, conn, t, nil, nil)
					if err != nil {
						log.Error(err)

					} else {
						data["ret"] = val
						data["date_time"] = t
						data["recv"] = fmt.Sprintf("%x", recv)
					}
					sendBytes = fmt.Sprintf("%x", send)
				}
			case "syncDateTime": //syncDateTime:null#同步日期时间
				//不用区分单相、三相表
				t := time.Now()
				val, err, send, recv := SetDateTime2(deviceId, conn, t, nil, nil)
				if err != nil {
					log.Error(err)

				} else {
					data["ret"] = val
					data["date_time"] = t
					data["recv"] = fmt.Sprintf("%x", recv)
				}
				sendBytes = fmt.Sprintf("%x", send)
			case "setHeartbeatInterval": //setHeartbeatInterval:int#设置上报周期（分钟）
				//不用区分单相、三相表

			case "setPowerOff": //setPowerOff:null#拉闸
				//不用区分单相、三相表

			case "setPowerOn": //setPowerOn:null#合闸
				//不用区分单相、三相表

			case "setMeterDefault": //setMeterDefault:null#表计清零
				//不用区分单相、三相表

			case "setBalance": //setBalance:float#设置余额
				//不用区分单相、三相表
			case "setServerIpAndPort": //setServerIpAndPort:ip,int#设置服务器IP端口
				//不用区分单相、三相表
				if len(cmdArr[1]) > 8 {
					if strings.Contains(cmdArr[1], ",") {
						val, err, send, recv := SetIpAndPort2(deviceId, conn, cmdArr[1], nil)
						if err != nil {
							log.Error(err)

						} else {
							data["ret"] = val
							data["serverIpPort"] = cmdArr[1]
							data["recv"] = fmt.Sprintf("%x", recv)
						}

						sendBytes = fmt.Sprintf("%x", send)
					} else {
						log.Error("wrong IpAndPort :", cmdArr[1])

					}
				} else {
					log.Error("wrong IpAndPort :", cmdArr[1])

				}

			default:
				//未知命令，发钉钉通知
				msg := deviceId + " unknown command " + cmdArr[0]
				_ = libs.SendDingding(msg)
			}
			res.Command = cmdArr[0]
			res.Send = sendBytes
			res.Data = data
			res.TimeStamp = time.Now().UnixNano()
			resultsCommands = append(resultsCommands, res)

		}
	}
	//发指令处理结果
	_, _, err = libs.Checkin(checkinUrl, deviceId, res[0].Type, conn.RemoteAddr().String(), resultsCommands)
	if err != nil {
		//处理结果上报出错，须发钉钉通知
		msg := deviceId + " " + res[0].Type + " failed: " + err.Error()
		log.Error(msg)
		err := libs.SendDingding(msg)
		if err != nil {
			log.Error(err)
		}
	}
	//顺序结束（每次心跳仅请求执行一轮）
	//不考虑再次checkin后是否有新的指令
}
