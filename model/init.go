package model

import (
	"fmt"
	"log/slog"
	dblog "template/logger"

	"template/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func init() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&collation=utf8mb4_unicode_ci&&parseTime=True&loc=Local",
		config.Config.MysqlUser,
		config.Config.MysqlPass,
		config.Config.MysqlHost,
		config.Config.MysqlPort,
		config.Config.MysqlName)
	dbLogger := dblog.NewGormLogger(slog.Default(), config.Config.LogLevel)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{Logger: dbLogger})
	if err != nil {
		panic(err)
	}

	DB = db

	if !config.Config.AppProd {
		initModel()
	}

}

func initModel() {

	// example
	// begin
	DB.AutoMigrate(&Resource{})
	//end

}
