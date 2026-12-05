package model

import (
	"fmt"
	"log/slog"
	"net"
	"strings"
	"template/config"
	dblog "template/logger"
	"time"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// buildDSN 根据配置构建 MySQL 连接串。
// 若显式提供 APP_MYSQL_DSN 则校验格式并确保启用 parseTime=true；否则通过驱动 Config 安全拼接并转义密码特殊字符。
func buildDSN(cfg *config.AppConfig) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("config must not be nil")
	}
	if cfg.MysqlDSN != "" {
		dsn := cfg.MysqlDSN
		if _, err := mysqlDriver.ParseDSN(dsn); err != nil {
			return "", fmt.Errorf("invalid APP_MYSQL_DSN")
		}
		// 仅在最后一个 `/` 后的查询串部分查找分隔符，避免误判账号密码中的 `?` 或 `&`
		_, params, hasQuery := strings.Cut(dsn[strings.LastIndexByte(dsn, '/')+1:], "?")
		for param := range strings.SplitSeq(params, "&") {
			if key, _, hasValue := strings.Cut(param, "="); hasValue && key == "parseTime" {
				return dsn, nil
			}
		}
		separator := "?"
		if hasQuery {
			separator = ""
			if params != "" {
				separator = "&"
			}
		}
		return dsn + separator + "parseTime=true", nil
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

// buildGORMLogger 创建关联应用日志级别的 GORM 日志适配器。
func buildGORMLogger(cfg *config.AppConfig) gormlogger.Interface {
	return dblog.NewGormLogger(slog.Default(), cfg.LogLevel)
}

// Open 根据显式配置打开 MySQL 数据库连接、设置连接池参数并返回句柄。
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

	// 配置连接池上限与生命周期，防止连接泄漏或长连接失效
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
