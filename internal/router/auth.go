package router

import (
	"net/http"

	"example.com/go-http-template/internal/controller"
	"example.com/go-http-template/internal/middleware"
	"github.com/danielgtaylor/huma/v2"
)

func registerAuth(api huma.API, auth *controller.Auth) {
	limit := huma.Middlewares{middleware.AuthRateLimit(api)}
	const bodyLimit = 16*1024 + 1 // Huma rejects a body at the limit itself.
	huma.Register(api, huma.Operation{
		OperationID: "register", Method: http.MethodPost, Path: "/auth/register", Summary: "注册并登录", Tags: []string{"auth"},
		DefaultStatus: http.StatusCreated, MaxBodyBytes: bodyLimit, Middlewares: limit, Errors: []int{400, 403, 408, 409, 413, 415, 429},
	}, auth.Register)
	huma.Register(api, huma.Operation{
		OperationID: "login", Method: http.MethodPost, Path: "/auth/login", Summary: "登录", Tags: []string{"auth"},
		MaxBodyBytes: bodyLimit, Middlewares: limit, Errors: []int{400, 401, 403, 408, 413, 415, 429},
	}, auth.Login)
	huma.Register(api, huma.Operation{
		OperationID: "session", Method: http.MethodGet, Path: "/auth/session", Summary: "当前会话，未登录时 data 为 null", Tags: []string{"auth"}, Errors: []int{500},
	}, auth.Session)
	huma.Register(api, huma.Operation{
		OperationID: "logout", Method: http.MethodPost, Path: "/auth/logout", Summary: "退出并撤销当前会话", Tags: []string{"auth"}, Errors: []int{403},
	}, auth.Logout)
}
