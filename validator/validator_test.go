package validator

import (
	"errors"
	"testing"
	"time"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func TestInitUsesResolvedLocaleAndCustomRules(t *testing.T) {
	if err := Init("ZH"); err != nil {
		t.Fatal(err)
	}

	form := struct {
		Msg  string    `binding:"required"`
		Date time.Time `binding:"timing"`
	}{
		Date: time.Now().Add(-time.Hour),
	}
	err := binding.Validator.ValidateStruct(form)
	fields, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok || len(fields) != 2 {
		t.Fatalf("expected 2 validation errors, got %v", err)
	}
	if got := fields[0].Translate(Trans); got != "Msg为必填字段" {
		t.Fatalf("expected a Chinese validation message, got %q", got)
	}
	if got := fields[1].Translate(Trans); got != "Date输入的时间不符合要求" {
		t.Fatalf("expected custom timing message, got %q", got)
	}
}
