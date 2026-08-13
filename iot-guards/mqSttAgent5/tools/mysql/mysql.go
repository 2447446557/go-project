package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	log "github.com/gogf/gf/v2/os/glog"
	"strings"
	"time"
)

// DBWrapper 封装数据库连接和重试逻辑
type DBWrapper struct {
	*sql.DB
	dsn string
}

// Info 定义数据结构
type Info struct {
	Topic   string
	Message string
}

type Cfg struct {
	Enable   int
	Host     string
	User     string
	Password string
	DbName   string
	Table    string
}

var (
	Config    *Cfg
	DbWrapper *DBWrapper
)

func Init(ctx context.Context) {
	// 1. 获取数据库配置
	cfg, err := g.Cfg().Get(ctx, "mysql")
	if err != nil {
		log.Error(ctx, "get mysql config err: ", err)
		return
	}
	err = cfg.Scan(&Config)
	if err != nil {
		log.Error(ctx, "mysql config scan err: ", err)
		return
	}
	if Config.Enable != 1 {
		return
	}
	// 2. 初始化数据库连接
	dbWrapper, err := NewDBWrapper(fmt.Sprintf("%s:%s@tcp(%s)/%s?loc=Local&charset=utf8mb4&parseTime=True",
		Config.User, Config.Password, Config.Host, Config.DbName))
	if err != nil {
		log.Errorf(ctx, "初始化数据库连接失败: %v", err)
		return
	}
	DbWrapper = dbWrapper
	log.Info(ctx, "初始化数据库连接成功 ", Config)
}

// NewDBWrapper 创建数据库连接包装器
func NewDBWrapper(dsn string) (*DBWrapper, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库连接失败: %v", err)
	}

	wrapper := &DBWrapper{
		DB:  db,
		dsn: dsn,
	}

	// 设置连接池参数
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 启动连接健康检查
	go wrapper.healthCheck()

	return wrapper, nil
}

// healthCheck 定期检查连接健康状态
func (w *DBWrapper) healthCheck() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := w.Ping(); err != nil {
			log.Errorf(context.Background(), "数据库连接异常: %v, 尝试重连...", err)
			if err = w.reconnect(); err != nil {
				log.Errorf(context.Background(), "重连失败: %v", err)
			} else {
				log.Errorf(context.Background(), "重连成功")
			}
		}
	}
}

// reconnect 重新建立数据库连接
func (w *DBWrapper) reconnect() error {
	w.Close() // 关闭旧连接

	db, err := sql.Open("mysql", w.dsn)
	if err != nil {
		return fmt.Errorf("重新打开连接失败: %v", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 测试新连接
	if err = db.Ping(); err != nil {
		return fmt.Errorf("测试新连接失败: %v", err)
	}

	w.DB = db
	return nil
}

// BatchInsert 实际执行批量插入
func (w *DBWrapper) BatchInsert(ctx context.Context, infos []*Info) error {
	// 构建VALUES部分
	valueStrings := make([]string, 0, len(infos))
	valueArgs := make([]interface{}, 0, len(infos)*2)

	for _, info := range infos {
		valueStrings = append(valueStrings, "(?, ?)")
		valueArgs = append(valueArgs, info.Topic)
		valueArgs = append(valueArgs, info.Message)
	}
	// 准备预处理语句
	sql := fmt.Sprintf("INSERT INTO %s (topic, message) VALUES %s", Config.Table, strings.Join(valueStrings, ","))
	stmt, err := w.DB.Prepare(sql)
	if err != nil {
		log.Errorf(ctx, "准备预处理语句失败: %v, sql: %v", err, sql)
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(valueArgs...)
	if err != nil {
		log.Errorf(ctx, "mysql %v 执行插入失败: %v", err, valueArgs)
		return err
	}
	log.Debug(ctx, "mysql 执行插入成功")
	return nil
}
