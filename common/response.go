package common

// Response 是统一的 HTTP JSON 响应结构。
type Response struct {
	Code      int    `json:"code"`                // 业务状态码（0 表示成功）
	Message   string `json:"message"`             // 面向调用方的提示信息
	Data      any    `json:"data,omitempty"`      // 业务返回载荷，失败或为空时省略
	RequestID string `json:"requestId,omitempty"` // 当前请求的追踪 ID，便于日志关联
}

// OK 构造成功响应，固定返回 CodeOK 与 "ok"。
func OK(data any, requestID string) Response {
	return Response{
		Code:      CodeOK,
		Message:   "ok",
		Data:      data,
		RequestID: requestID,
	}
}

// Fail 构造失败响应，不包含 Data 字段。
func Fail(code int, message, requestID string) Response {
	return Response{
		Code:      code,
		Message:   message,
		RequestID: requestID,
	}
}
