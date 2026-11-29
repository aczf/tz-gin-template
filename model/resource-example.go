package model

import "gorm.io/gorm"

// Resource 为示例资源模型，展示用户外键、字段长度约束及嵌入 BaseModel 的规范写法。
type Resource struct {
	UserID int64 `gorm:"not null;index;comment:用户主键" json:"userId"`

	Name string `gorm:"size:128;not null;comment:名称" json:"name"`
	URL  string `gorm:"size:255;not null;comment:资源URL" json:"url"`

	BaseModel
}

// TableName 指定该模型对应的数据库表名（禁用默认复数化）。
func (Resource) TableName() string {
	return "resource"
}

// BeforeCreate 为创建前 GORM 钩子预留扩展点。
func (e *Resource) BeforeCreate(_ *gorm.DB) error {
	return nil
}

// BeforeUpdate 为更新前 GORM 钩子预留扩展点。
func (e *Resource) BeforeUpdate(_ *gorm.DB) error {
	return nil
}

// AfterFind 为查询后 GORM 钩子预留扩展点。
func (e *Resource) AfterFind(_ *gorm.DB) error {
	return nil
}
