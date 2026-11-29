package model

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// BaseModel 提供业务表通用的主键、时间戳及软删除字段。
type BaseModel struct {
	ID        int64          `gorm:"primaryKey;autoIncrement;comment:主键" json:"id"`
	CreatedAt time.Time      `gorm:"not null;comment:创建时间" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"not null;comment:更新时间" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"deletedAt,omitempty"`
}

// Fields 封装 json.RawMessage，用于在数据库中以 TEXT 列存储任意 JSON 扩展字段。
type Fields json.RawMessage

// GormDataType 指定该类型在数据库迁移时映射为 TEXT 列。
func (n Fields) GormDataType() string {
	return "TEXT"
}

// GormValue 将 Fields 序列化为 SQL 参数表达式，空值统一写入字符串 "null"。
func (n Fields) GormValue(_ context.Context, _ *gorm.DB) clause.Expr {
	if len(n) == 0 {
		return clause.Expr{SQL: "?", Vars: []any{"null"}}
	}
	return clause.Expr{SQL: "?", Vars: []any{string(n)}}
}

// Scan 从数据库驱动返回值（nil / []byte / string）反序列化 Fields，遇到不支持的类型返回错误。
func (n *Fields) Scan(value any) error {
	if value == nil {
		*n = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*n = append((*n)[0:0], v...)
		return nil
	case string:
		*n = append((*n)[0:0], v...)
		return nil
	default:
		return fmt.Errorf("failed to scan Fields from type %T", value)
	}
}

// MarshalJSON 委托 json.RawMessage 输出原始 JSON 字节；空切片按 JSON null 处理。
func (n Fields) MarshalJSON() ([]byte, error) {
	if len(n) == 0 {
		return []byte("null"), nil
	}
	return json.RawMessage(n).MarshalJSON()
}

// UnmarshalJSON 委托 json.RawMessage 校验空指针并拷贝保存输入 JSON 字节。
func (n *Fields) UnmarshalJSON(data []byte) error {
	return (*json.RawMessage)(n).UnmarshalJSON(data)
}
