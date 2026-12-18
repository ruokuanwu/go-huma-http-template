package response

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

type ErrorResponse struct {
	status  int
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewError(status, code int, message string) *ErrorResponse {
	return &ErrorResponse{status: status, Code: code, Message: message}
}

func (e *ErrorResponse) Error() string  { return e.Message }
func (e *ErrorResponse) GetStatus() int { return e.status }
