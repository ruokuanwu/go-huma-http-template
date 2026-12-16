package router

import (
	"net/http"
	"path/filepath"
	"strings"

	"example.com/go-http-template/internal/controller"
	"example.com/go-http-template/internal/middleware"
	"example.com/go-http-template/internal/pkg/response"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"
)

func init() {
	// Huma uses the same factory for framework errors and OpenAPI error schemas.
	huma.NewError = func(status int, msg string, _ ...error) huma.StatusError {
		if status == http.StatusUnprocessableEntity {
			status = http.StatusBadRequest
		}
		if status >= 500 {
			return response.NewError(status, response.CodeInternalError, "服务器内部错误")
		}
		return response.NewError(status, response.CodeInvalidRequest, "无效的请求内容")
	}
}

func New(auth *controller.Auth, sessions *scs.SessionManager, protection *http.CrossOriginProtection, logger *zap.Logger, webDir string, debug bool) http.Handler {
	mux := http.NewServeMux()
	config := huma.DefaultConfig("Go HTTP Template API", "1.0.0")
	config.CreateHooks = nil // Keep the response envelope free of $schema fields.
	if !debug {
		config.OpenAPIPath, config.DocsPath, config.SchemasPath = "", "", ""
	}
	config.OnAddOperation = append(config.OnAddOperation, func(_ *huma.OpenAPI, op *huma.Operation) {
		delete(op.Responses, "422") // Validation errors use HTTP 400.
	})
	api := huma.NewGroup(humago.New(mux, config), "/api")
	api.UseMiddleware(
		middleware.RequestID,
		middleware.Logging(logger),
		middleware.Session(sessions),
		middleware.CSRF(protection),
	)
	limit := huma.Middlewares{middleware.AuthRateLimit()}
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
	// Unmatched requests bypass Huma operations but still need the API middleware chain.
	notFound := api.Middlewares().Handler(func(c huma.Context) {
		r, w := humago.Unwrap(c)
		response.Fail(w, r, http.StatusNotFound, response.CodeRouteNotFound, "路由不存在")
	})
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(webDir, "assets")))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		prefix, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
		switch prefix {
		case "api":
			notFound(humago.NewContext(&huma.Operation{}, r, w))
			return
		case "swagger", "assets", "docs", "schemas", "openapi":
		default:
			if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !strings.Contains(filepath.Base(path), ".") {
				http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
				return
			}
		}
		response.Fail(w, r, http.StatusNotFound, response.CodeRouteNotFound, "路由不存在")
	})
	return mux
}
