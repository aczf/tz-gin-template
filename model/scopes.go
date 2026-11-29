package model

import (
	"math"
	"template/common"

	"gorm.io/gorm"
)

// Paginate 返回 GORM 分页查询 Scope：默认第 1 页、单页条数限制在 1~20，并防止 offset 整数溢出。
func Paginate(pager common.PagerForm) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if pager.Page <= 0 {
			pager.Page = 1
		}

		switch {
		case pager.Limit > 20:
			pager.Limit = 20
		case pager.Limit <= 0:
			pager.Limit = 10
		}

		// 若页码过大导致 offset 超过 int 上限，直接返回永假条件以返回空结果集
		if pager.Page-1 > math.MaxInt/pager.Limit {
			return db.Where("1 = 0")
		}
		offset := (pager.Page - 1) * pager.Limit
		return db.Offset(offset).Limit(pager.Limit)
	}
}
