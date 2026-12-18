package response

import (
	"net/http"
	"sync"

	"github.com/danielgtaylor/huma/v2"
)

const (
	CodeInternalError  = "10000"
	CodeInvalidRequest = "10001"
	CodeRouteNotFound  = "10004"
	CodeUnauthorized   = "30001"
	CodeForbidden      = "30004"
	CodeRateLimited    = "30005"
)

type ErrorResponse struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewError(status int, code, message string) *ErrorResponse {
	return &ErrorResponse{status: status, Code: code, Message: message}
}

func (e *ErrorResponse) Error() string  { return e.Message }
func (e *ErrorResponse) GetStatus() int { return e.status }

// Huma uses one process-wide factory for errors and their OpenAPI schema.
var ConfigureHuma = sync.OnceFunc(func() {
	huma.NewError = func(status int, msg string, _ ...error) huma.StatusError {
		switch status {
		case http.StatusUnauthorized:
			return NewError(status, CodeUnauthorized, msg)
		case http.StatusForbidden:
			return NewError(status, CodeForbidden, msg)
		case http.StatusNotFound:
			return NewError(status, CodeRouteNotFound, "路由不存在")
		case http.StatusTooManyRequests:
			return NewError(status, CodeRateLimited, msg)
		}
		if status >= 500 {
			return NewError(status, CodeInternalError, "服务器内部错误")
		}
		return NewError(status, CodeInvalidRequest, "无效的请求内容")
	}
})
