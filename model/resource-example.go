package model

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
