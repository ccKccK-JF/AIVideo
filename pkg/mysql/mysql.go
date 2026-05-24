package mysql

import (
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config MySQL 连接配置结构
type Config struct {
	MasterDSN string // 主库连接串 (DSN)
	SlaveDSN  string // 从库连接串 (预留，用于读写分离)
	MaxIdle   int    // 最大空闲连接数
	MaxOpen   int    // 最大打开连接数
}

var db *gorm.DB

// Init 初始化全局 MySQL 连接池
func Init(cfg *Config) error {
	var err error
	// 使用 GORM 打开连接，并开启 Info 级别的日志输出（打印 SQL 语句）
	db, err = gorm.Open(mysql.Open(cfg.MasterDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return fmt.Errorf("gorm open master failed: %w", err)
	}

	// 获取底层的 sql.DB 对象以配置连接池参数
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxIdleConns(cfg.MaxIdle)
	sqlDB.SetMaxOpenConns(cfg.MaxOpen)
	sqlDB.SetConnMaxLifetime(time.Hour) // 连接最大生命周期设置为 1 小时

	return nil
}

// Get 获取全局数据库连接实例
func Get() *gorm.DB {
	return db
}

// Close 安全关闭数据库连接
func Close() error {
	if db != nil {
		sqlDB, err := db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}
