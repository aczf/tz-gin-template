package validator

import (
	ut "github.com/go-playground/universal-translator"
)

// timingTransZh 注册自定义规则 timing 的中文错误提示模板。
func timingTransZh(ut ut.Translator) error {
	return ut.Add("timing", "{0}输入的时间不符合要求", true)
}
