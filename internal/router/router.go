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

func New(auth *controller.Auth, sessions *scs.SessionManager, protection *http.CrossOriginProtection, logger *zap.Logger, webDir string, debug bool) http.Handler {
	response.ConfigureHuma()
	mux := http.NewServeMux()
	registerWeb(mux, webDir)

	config := huma.DefaultConfig("Go HTTP Template API", "1.0.0")
	config.CreateHooks = nil // Keep $schema out of response bodies.
	if debug {
		config.OpenAPIPath = "/api/openapi"
		config.DocsPath = "/api/docs"
		config.SchemasPath = "/api/schemas"
	} else {
		config.OpenAPIPath, config.DocsPath, config.SchemasPath = "", "", ""
	}

	apiMux := http.NewServeMux()
	api := huma.NewGroup(humago.New(apiMux, config), "/api")
	api.UseMiddleware(
		middleware.RequestID,
		middleware.Logging(api, logger),
		middleware.CSRF(api, protection),
	)
	registerAuth(api, auth)

	// Unmatched requests do not enter Huma's operation middleware.
	notFound := api.Middlewares().Handler(func(c huma.Context) {
		huma.WriteErr(api, c, http.StatusNotFound, "Route not found")
	})
	apiMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		notFound(humago.NewContext(&huma.Operation{}, r, w))
	})

	sessions.ErrorFunc = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("session persistence failed", zap.Error(err))
		huma.WriteErr(api, humago.NewContext(&huma.Operation{}, r, w), http.StatusInternalServerError, "Internal server error")
		// SCS would otherwise resume writing the original response after a failed commit.
		panic(http.ErrAbortHandler)
	}
	withSession := sessions.LoadAndSave(apiMux)
	apiHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil && v != http.ErrAbortHandler {
				panic(v)
			}
		}()
		w.Header().Set("Cache-Control", "no-store")
		withSession.ServeHTTP(w, r)
	})
	mux.Handle("/api", apiHandler)
	mux.Handle("/api/", apiHandler)
	return mux
}

func registerWeb(mux *http.ServeMux, webDir string) {
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir(filepath.Join(webDir, "assets")))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		prefix, _, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
		switch prefix {
		case "swagger", "assets", "docs", "schemas", "openapi":
			http.NotFound(w, r)
			return
		}
		if (r.Method != http.MethodGet && r.Method != http.MethodHead) || strings.Contains(filepath.Base(path), ".") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(webDir, "index.html"))
	})
}
