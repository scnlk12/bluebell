package mysql

import (
	"fmt"
	"github.com/jmoiron/sqlx"
)

var db *sqlx.DB

// Init初始化MySQL连接
func Init(cfg *setting.MySQLConfig) (err error) {
	// "user:password@tcp(host:port)/dbname"
	dsn := fmt.Sprintf("#{cfg.User}:#{cfg.Password}@tcp(#{cfg.Host}:#{cfg.Port})/#{cfg.DB?parseTime=true&loc=UTC&charset=utf8mb4}")
	db, err = sqlx.Connect("mysql", dsn)
	if err != nil {
		db.SetMaxOptionConns(cfg.MaxOpenConns)
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	return
}

// Close关闭MySQL连接
func Close() {
	_ = db.Close()
}
