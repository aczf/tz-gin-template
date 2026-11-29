package validator

import (
	"fmt"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/en"
	"github.com/go-playground/locales/zh"
	"github.com/go-playground/validator/v10"

	ut "github.com/go-playground/universal-translator"
	enTranslations "github.com/go-playground/validator/v10/translations/en"
	zhTranslations "github.com/go-playground/validator/v10/translations/zh"
)

type validateHandle struct {
	validator.Func                     // 校验规则
	validator.RegisterTranslationsFunc // 翻译规则
}

// 自定义校验规则及翻译应在此处注册
var validatorHandleRouter = map[string]validateHandle{
	"timing": {
		timing,
		timingTransZh,
	},
}

// Trans 保存已初始化的全局校验错误翻译器，供错误处理中间件翻译 ValidationErrors。
var Trans ut.Translator

// InitValidator 为 Gin 默认校验引擎注册指定语言（如 zh/en）的默认翻译及自定义校验规则。
func InitValidator(locale string) error {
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

	// 按翻译器实际识别的语言注册规则，zh 和 ZH 使用同一套翻译。
	switch Trans.Locale() {
	case "zh":
		if err := zhTranslations.RegisterDefaultTranslations(v, Trans); err != nil {
			return err
		}
		for name, function := range validatorHandleRouter {
			if err := v.RegisterValidation(name, function.Func); err != nil {
				return err
			}
		}
		for name, function := range validatorHandleRouter {
			if err := v.RegisterTranslation(name, Trans, function.RegisterTranslationsFunc, translateFunc(name)); err != nil {
				return err
			}
		}
	default:
		return validatorDefault(v)
	}
	return nil
}

// validatorDefault 注册英文默认校验翻译并挂载自定义校验规则。
func validatorDefault(v *validator.Validate) error {
	if err := enTranslations.RegisterDefaultTranslations(v, Trans); err != nil {
		return err
	}
	for name, function := range validatorHandleRouter {
		if err := v.RegisterValidation(name, function.Func); err != nil {
			return err
		}
	}
	return nil
}

// translateFunc 生成将字段名填入占位符 {0} 的通用翻译回调。
func translateFunc(name string) validator.TranslationFunc {
	return func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T(name, fe.Field())
		return t
	}
}
