package response

import "time"

// Response 泛型响应结构
type Response[T any] struct {
	Success   bool          `json:"success"`
	Code      int           `json:"code"`
	Message   string        `json:"message"`
	Data      T             `json:"data,omitempty"`
	Errors    []Error `json:"errors,omitempty"`
	Timestamp time.Time     `json:"timestamp"`
}

// Success 创建成功响应
func SuccessWithData[T any](data T, message string) *Response[T] {
	return &Response[T]{
		Success:   true,
		Code:      StatusOK,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
}

// Error 创建错误响应
func ErrorWithMessage[T any](message, code string) *Response[T] {
	return &Response[T]{
		Success:   false,
		Code:      StatusBadRequest,
		Message:   message,
		Errors: []Error{
			{
				Code:      code,
				Message:   message,
				Timestamp: time.Now(),
			},
		},
		Timestamp: time.Now(),
	}
}