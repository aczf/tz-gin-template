package model

import (
	"fmt"
	"log/slog"
	"net"
	"template/config"
	dblog "template/logger"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func buildDSN(cfg *config.AppConfig) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("config must not be nil")
	}
	if cfg.MysqlDSN != "" {
		return cfg.MysqlDSN, nil
	}

	mysqlConfig := mysqlDriver.NewConfig()
	mysqlConfig.User = cfg.MysqlUser
	mysqlConfig.Passwd = cfg.MysqlPass
	mysqlConfig.Net = "tcp"
	mysqlConfig.Addr = net.JoinHostPort(cfg.MysqlHost, cfg.MysqlPort)
	mysqlConfig.DBName = cfg.MysqlName
	mysqlConfig.Params = map[string]string{"charset": "utf8mb4"}
	mysqlConfig.Collation = "utf8mb4_unicode_ci"
	mysqlConfig.ParseTime = true
	mysqlConfig.Loc = time.Local
	return mysqlConfig.FormatDSN(), nil
}

func buildGORMLogger(cfg *config.AppConfig) gormlogger.Interface {
	return dblog.NewGormLogger(slog.Default(), cfg.LogLevel)
}

// Open 根据显式配置打开 MySQL 数据库连接、设置连接池并返回句柄。
func Open(cfg *config.AppConfig) (*gorm.DB, error) {
	dsn, err := buildDSN(cfg)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: buildGORMLogger(cfg)})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	return db, nil
}

// Close 安全关闭底层数据库连接池。
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// AutoMigrate 执行开发阶段自动表结构迁移。
func AutoMigrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("db must not be nil")
	}
	return db.AutoMigrate(&Resource{})
}
