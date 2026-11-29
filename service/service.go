package service

import "gorm.io/gorm"

// Service 聚合各业务模块服务；新增模块时在此嵌入并在 New 中注入 db。
type Service struct {
	db *gorm.DB
	Hello
}

// New 创建聚合 Service 并显式注入数据库句柄。
func New(db *gorm.DB) *Service {
	return &Service{
		db:    db,
		Hello: Hello{db: db},
	}
}
