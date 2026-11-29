package validator

import (
	"time"

	"github.com/go-playground/validator/v10"
)

// timing 校验 time.Time 字段值不得早于当前时刻。
func timing(fl validator.FieldLevel) bool {
	if date, ok := fl.Field().Interface().(time.Time); ok {
		today := time.Now()
		if today.After(date) {
			return false
		}
	}
	return true
}
