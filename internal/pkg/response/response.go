package response

import (
	"net/http"
	"sync"

	"github.com/danielgtaylor/huma/v2"
)

const (
	CodeInternalError  = "internal_error"
	CodeInvalidRequest = "invalid_request"
	CodeRouteNotFound  = "route_not_found"
	CodeUnauthorized   = "login_required"
	CodeForbidden      = "forbidden"
	CodeRateLimited    = "rate_limited"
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
			return NewError(status, CodeRouteNotFound, "Route not found")
		case http.StatusTooManyRequests:
			return NewError(status, CodeRateLimited, msg)
		}
		if status >= 500 {
			return NewError(status, CodeInternalError, "Internal server error")
		}
		return NewError(status, CodeInvalidRequest, "Invalid request body")
	}
})
