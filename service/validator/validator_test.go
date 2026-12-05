package validator

import (
	"errors"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func TestInitValidatorUsesResolvedLocale(t *testing.T) {
	if err := InitValidator("ZH"); err != nil {
		t.Fatal(err)
	}
	form := struct {
		Msg string `binding:"required"`
	}{}
	err := binding.Validator.ValidateStruct(form)
	fields, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok || len(fields) != 1 {
		t.Fatalf("expected one validation error, got %v", err)
	}
	if got := fields[0].Translate(Trans); got != "Msg为必填字段" {
		t.Fatalf("expected a Chinese validation message, got %q", got)
	}
}
