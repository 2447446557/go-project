// Package mysqlx MySQL 连接封装（database/sql + 健康检查 + 自动重连）。
// 从 mqSttAgent5/tools/mysql、dataRecovery/mysql 等重复实现中收敛而来。
package mysqlx

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/baiqingenergy/guards/internal/pkg/logx"
	_ "github.com/go-sql-driver/mysql"
)

// Config MySQL 连接配置。
type Config struct {
	Enable   int
	Host     string
	User     string
	Password string
	DbName   string
	Table    string
}

// DBWrapper 封装数据库连接和重试逻辑。
type DBWrapper struct {
	*sql.DB
	dsn string
}

// NewDBWrapper 创建数据库连接包装器。
func NewDBWrapper(dsn string) (*DBWrapper, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库连接失败: %v", err)
	}
	wrapper := &DBWrapper{DB: db, dsn: dsn}
	setPool(db)

	// 启动连接健康检查
	go wrapper.healthCheck()
	return wrapper, nil
}

func setPool(db *sql.DB) {
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)
}

// healthCheck 定期检查连接健康状态。
func (w *DBWrapper) healthCheck() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := w.Ping(); err != nil {
			logx.S.Errorf("数据库连接异常: %v, 尝试重连...", err)
			if err = w.reconnect(); err != nil {
				logx.S.Errorf("重连失败: %v", err)
			} else {
				logx.S.Infof("数据库重连成功")
			}
		}
	}
}

// reconnect 重新建立数据库连接。
func (w *DBWrapper) reconnect() error {
	w.Close() // 关闭旧连接

	db, err := sql.Open("mysql", w.dsn)
	if err != nil {
		return fmt.Errorf("重新打开连接失败: %v", err)
	}
	setPool(db)
	if err = db.Ping(); err != nil {
		return fmt.Errorf("测试新连接失败: %v", err)
	}
	w.DB = db
	return nil
}

// BatchInsert 批量插入 (topic, message) 两列数据到指定表。
func (w *DBWrapper) BatchInsert(ctx context.Context, table string, infos []*Info) error {
	if len(infos) == 0 {
		return nil
	}
	valueStrings := make([]string, 0, len(infos))
	valueArgs := make([]interface{}, 0, len(infos)*2)
	for _, info := range infos {
		valueStrings = append(valueStrings, "(?, ?)")
		valueArgs = append(valueArgs, info.Topic, info.Message)
	}

	query := fmt.Sprintf("INSERT INTO %s (topic, message) VALUES %s", table, strings.Join(valueStrings, ","))
	stmt, err := w.DB.Prepare(query)
	if err != nil {
		logx.S.Errorf("准备预处理语句失败: %v, sql: %v", err, query)
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(valueArgs...)
	if err != nil {
		logx.S.Errorf("mysql 执行插入失败: %v", err)
		return err
	}
	return nil
}
