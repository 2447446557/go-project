package faker

import (
	"context"
	"dataFaker/equipment"
	"dataFaker/utils/sqlparser"
	"dataFaker/utils/sqlparser/query"
	"github.com/gogf/gf/os/gcache"
	log "github.com/gogf/gf/os/glog"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/influxdata/influxdb1-client/models"
	client "github.com/influxdata/influxdb1-client/v2"
	pool "gopkg.in/go-playground/pool.v3"
	"strconv"
	"strings"
)

// Faker 模拟数据生成

type Req struct {
	g.Meta `path:"/query" method:"post"`
	Sql    string `v:"required" dc:"Your name"`
}
type Res []*client.Result

type Faker struct {
	Channel string `json:"channel"`
}

// Process 根据请求的Influx语句返回对应的模拟数据
// 1 预处理
// 2 解析 influx 查询语句
// 3 根据解析生成模拟数据
// 4 返回
func (f *Faker) Process(ctx context.Context, req *Req) (*Res, error) {
	log.Debug(ctx, `receive say: `, req)
	res := Res{}
	//influx
	sqlStr := strings.ReplaceAll(req.Sql, "\"", "'")

	sqlList := strings.Split(sqlStr, ";")
	for _, sql := range sqlList {
		if len(sql) < 5 {
			continue
		}
		//log.Debug(ctx, q)
		cr := &client.Result{
			Messages: nil,
			Err:      "",
			Series:   []models.Row{},
		}
		// sql字符串作为缓存的key
		// 大小写，统一为大写字母
		cacheKey := strings.ToUpper(sql)
		// 空格，全部替换掉、防止手拼sql
		cacheKey = strings.ReplaceAll(cacheKey, " ", "")
		value, err := gcache.Get(cacheKey)
		if err == nil && value != nil {
			//存在缓存数据
			err1 := gconv.Struct(value, &cr)
			if err1 == nil {
				log.Debug(ctx, sql, "cached")
				res = append(res, cr)
				continue
			}
		}

		//不存在缓存，或解析错误
		q, err := sqlparser.Parse(sql)
		if err != nil {
			log.Error(ctx, err)
			continue
		}

		//多个table的情况
		// select * from t1,t2,t3,t4
		// TODO: 对于只有1个的情况，没必要、可以优化
		a := pool.NewLimited(uint(len(q.TableName)))
		defer a.Close()
		batch := a.Batch()
		go func() {
			for _, tableName := range q.TableName {
				batch.Queue(fakeChannel(f, q, tableName))
			}
			batch.QueueComplete()
		}()
		for res := range batch.Results() {
			if err := res.Error(); err != nil {
				return nil, err
			}
			if res.Value() != nil {
				cr.Series = append(cr.Series, res.Value().(models.Row))
			}
		}
		//cr 查询到的最终结果，作为缓存的内容
		//var cacheExperiedMinutes = gcfg.Instance().GetInt("cacheExperiedMinutes")
		//if cacheExperiedMinutes < 1 {
		//	cacheExperiedMinutes = 5
		//}
		//gcache.Set(cacheKey, cr, time.Minute*time.Duration(cacheExperiedMinutes))
		res = append(res, cr)
	}

	return &res, nil
}

// fakeChannel 根据query查询channel对应的实时数据类型
func fakeChannel(f *Faker, q query.Query, tableName string) pool.WorkFunc {
	return func(wu pool.WorkUnit) (interface{}, error) {
		f.Channel = tableName
		eT := equipment.GetChannelEqType(f.Channel)
		if eT == 0 {
			return nil, nil
		}
		if wu.IsCancelled() {
			return nil, nil
		}
		return equipment.FakeChannel(q, tableName, eT), nil
	}
}

// GetEqType 根据ChannelId 获取设备类型
// 12位长度、210010270001, 设备超过999个
// 11位长度、21002003009,  设备未超过999个
func (f *Faker) getEqType(ctx context.Context) int64 {
	lenChannel := len(f.Channel)
	var typeChannelStr string
	if lenChannel == len("210010270001") {
		//12位长度、210010270001，设备超过999个
		typeChannelStr = f.Channel[lenChannel-7 : lenChannel-4]
	} else if lenChannel == len("21002003009") {
		//11位长度、21002003009
		typeChannelStr = f.Channel[lenChannel-6 : lenChannel-3]
	}
	if len(typeChannelStr) == 0 {
		log.Warning(ctx, "未注册的channel格式", f.Channel)
		return 0
	}

	typeChannel, err := strconv.ParseInt(typeChannelStr, 10, 32)
	if err != nil {
		log.Error(ctx, f.Channel, err)
	}
	return typeChannel
}
