package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestAppErrorWrapAndUnwrap(t *testing.T) {
	root := errors.New("dial tcp 127.0.0.1:3306: connection refused")
	wrapped := fmt.Errorf("service query: %w", Internal(root))

	var appErr *AppError
	if !errors.As(wrapped, &appErr) {
		t.Fatalf("expected errors.As to match *AppError")
	}
	if appErr.HTTPStatus != http.StatusInternalServerError {
		t.Fatalf("expected HTTPStatus 500, got %d", appErr.HTTPStatus)
	}
	if appErr.Code != CodeInternal {
		t.Fatalf("expected Code %d, got %d", CodeInternal, appErr.Code)
	}
	if strings.Contains(appErr.Message, "connection refused") {
		t.Fatalf("expected public Message to hide root cause, got %q", appErr.Message)
	}
	if !errors.Is(wrapped, root) {
		t.Fatalf("expected errors.Is to match root error")
	}
}

func TestAppErrorConstructors(t *testing.T) {
	cases := []struct {
		name   string
		err    *AppError
		status int
		code   int
	}{
		{"BadRequest", BadRequest("", nil), http.StatusBadRequest, CodeInvalidParam},
		{"Unauthorized", Unauthorized("", nil), http.StatusUnauthorized, CodeUnauthorized},
		{"Forbidden", Forbidden("", nil), http.StatusForbidden, CodeForbidden},
		{"NotFound", NotFound("", nil), http.StatusNotFound, CodeNotFound},
		{"Conflict", Conflict("", nil), http.StatusConflict, CodeConflict},
		{"PayloadTooLarge", PayloadTooLarge("", nil), http.StatusRequestEntityTooLarge, CodePayloadTooLarge},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.HTTPStatus != tc.status || tc.err.Code != tc.code || tc.err.Message == "" {
				t.Fatalf("unexpected AppError: %+v", tc.err)
			}
		})
	}
}

func TestResponseJSON(t *testing.T) {
	okBytes, err := json.Marshal(OK(map[string]string{"hello": "world"}, "req-1"))
	if err != nil {
		t.Fatalf("marshal OK: %v", err)
	}
	var okMap map[string]any
	if err := json.Unmarshal(okBytes, &okMap); err != nil {
		t.Fatalf("unmarshal OK: %v", err)
	}
	if okMap["code"] != float64(0) || okMap["message"] != "ok" || okMap["requestId"] != "req-1" {
		t.Fatalf("unexpected OK payload: %v", okMap)
	}

	failBytes, err := json.Marshal(Fail(CodeInvalidParam, "参数错误", "req-2"))
	if err != nil {
		t.Fatalf("marshal Fail: %v", err)
	}
	var failMap map[string]any
	if err := json.Unmarshal(failBytes, &failMap); err != nil {
		t.Fatalf("unmarshal Fail: %v", err)
	}
	if failMap["code"] != float64(CodeInvalidParam) || failMap["message"] != "参数错误" || failMap["requestId"] != "req-2" {
		t.Fatalf("unexpected Fail payload: %v", failMap)
	}
	if _, exists := failMap["data"]; exists {
		t.Fatalf("expected Fail payload to omit data")
	}
}
