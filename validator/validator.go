package validator

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	zhTranslations "github.com/go-playground/validator/v10/translations/zh"
)

type customRule struct {
	fn    validator.Func
	msgZh string
}

// customRules 注册全局自定义校验规则及其对应的中文错误模板（{0} 为字段名占位符）。
var customRules = map[string]customRule{
	"timing": {
		fn:    timing,
		msgZh: "{0}输入的时间不符合要求",
	},
}

// Trans 保存已初始化的全局校验错误翻译器，供错误处理中间件翻译 ValidationErrors。
var Trans ut.Translator

// Init 为 Gin 默认校验引擎注册指定语言（如 zh/en）的默认翻译及自定义校验规则。
func Init(locale string) error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return nil
	}

	zhT := zh.New()
	enT := en.New()
	// 英文为回退翻译器，显式配置仍需匹配已注册的语言。
	uni := ut.New(enT, zhT, enT)

	Trans, ok = uni.GetTranslator(locale)
	if !ok {
		return fmt.Errorf("uni.GetTranslator(%s) failed", locale)
	}

	// 按翻译器实际识别的语言注册默认翻译，zh 和 ZH 使用同一套中文规则。
	isZh := Trans.Locale() == "zh"
	if isZh {
		if err := zhTranslations.RegisterDefaultTranslations(v, Trans); err != nil {
			return err
		}
	} else if err := enTranslations.RegisterDefaultTranslations(v, Trans); err != nil {
		return err
	}

	for name, rule := range customRules {
		if err := v.RegisterValidation(name, rule.fn); err != nil {
			return err
		}
		if isZh && rule.msgZh != "" {
			if err := registerTranslation(v, Trans, name, rule.msgZh); err != nil {
				return err
			}
		}
	}
	return nil
}

func registerTranslation(v *validator.Validate, trans ut.Translator, name, msg string) error {
	return v.RegisterTranslation(
		name,
		trans,
		func(ut ut.Translator) error { return ut.Add(name, msg, true) },
		func(ut ut.Translator, fe validator.FieldError) string {
			t, _ := ut.T(name, fe.Field())
			return t
		},
	)
}

// timing 校验 time.Time 字段值不得早于当前时刻。
func timing(fl validator.FieldLevel) bool {
	if date, ok := fl.Field().Interface().(time.Time); ok {
		return !time.Now().After(date)
	}
	return true
}
