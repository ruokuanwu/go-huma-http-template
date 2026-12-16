package response

import (
	"encoding/json"
	"net/http"

	"example.com/go-http-template/internal/pkg/logger"
	"go.uber.org/zap"
)

const (
	CodeInternalError  = 10000
	CodeInvalidRequest = 10001
	CodeRouteNotFound  = 10004
	CodeUnauthorized   = 30001
	CodeCredentials    = 30002
	CodeEmailTaken     = 30003
	CodeForbidden      = 30004
	CodeRateLimited    = 30005
)

type Response[T any] struct {
	Data    T      `json:"data"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	status  int
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Output[T any] struct{ Body Response[T] }

func Success[T any](data T) *Output[T] {
	return &Output[T]{Body: Response[T]{Data: data}}
}

func NewError(status, code int, message string) *ErrorResponse {
	return &ErrorResponse{status: status, Code: code, Message: message}
}

func (e *ErrorResponse) Error() string  { return e.Message }
func (e *ErrorResponse) GetStatus() int { return e.status }

func Fail(w http.ResponseWriter, r *http.Request, status, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(NewError(status, code, message)); err != nil {
		logger.FromContext(r.Context()).Error("write error response", zap.Error(err))
	}
}
