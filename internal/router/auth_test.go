package router_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/go-http-template/internal/controller"
	"example.com/go-http-template/internal/db"
	"example.com/go-http-template/internal/middleware"
	"example.com/go-http-template/internal/repository"
	"example.com/go-http-template/internal/router"
	"example.com/go-http-template/internal/service"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"
)

func checkError(t *testing.T, w *httptest.ResponseRecorder, code string) {
	t.Helper()
	var body map[string]string
	if w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		len(body) != 2 || body["code"] != code || body["message"] == "" {
		t.Fatalf("expected JSON error %s, got %s: %s", code, w.Header().Get("Content-Type"), w.Body.String())
	}
}

func TestAuthenticationLifecycle(t *testing.T) {
	database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	if database.Migrator().HasTable("todos") {
		t.Fatal("removed todo table must not be created")
	}
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	auth, err := service.NewAuth(repository.NewUser(database))
	if err != nil {
		t.Fatal(err)
	}
	newManager := func() *scs.SessionManager {
		sm := scs.New()
		sm.Cookie.Secure = true
		sm.Cookie.Persist = true
		sm.Store = sqlite3store.NewWithCleanupInterval(connection, 0)
		return sm
	}
	manager := newManager()
	newHandler := func(sm *scs.SessionManager) http.Handler {
		r := http.NewServeMux()
		r.Handle("/", router.New(controller.NewAuth(auth, sm), sm, http.NewCrossOriginProtection(), zap.NewNop(), t.TempDir(), false))
		private := http.NewServeMux()
		api := humago.New(private, huma.DefaultConfig("Private", "1"))
		api.UseMiddleware(middleware.RequireAuth(api, sm, auth))
		huma.Get(api, "/api/private", func(context.Context, *struct{}) (*struct{ Body struct{} }, error) {
			return &struct{ Body struct{} }{}, nil
		})
		r.Handle("GET /api/private", sm.LoadAndSave(private))
		return r
	}
	handler := newHandler(manager)
	request := func(method, path, body string, cookie *http.Cookie, origin string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "https://example.com"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w
	}
	check := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("status %d, want %d: %s", w.Code, status, w.Body.String())
		}
		if strings.Contains(w.Body.String(), "PasswordHash") || strings.Contains(w.Body.String(), "$argon2") {
			t.Fatal("password hash leaked")
		}
	}
	check(request("GET", "/api/private", "", nil, ""), 401)
	for _, route := range []struct{ method, path string }{
		{"GET", "/api/docs"},
		{"GET", "/api/openapi.json"},
		{"GET", "/api/schemas/ErrorResponse.json"},
		{"GET", "/api/todos"},
		{"POST", "/api/todos"},
		{"PATCH", "/api/todos/1"},
		{"DELETE", "/api/todos/1"},
	} {
		w := request(route.method, route.path, "", nil, "")
		check(w, http.StatusNotFound)
		checkError(t, w, "route_not_found")
	}
	invalid := request("POST", "/api/auth/register", `{}`, nil, "")
	check(invalid, http.StatusUnprocessableEntity)
	checkError(t, invalid, "invalid_request")
	registration := request("POST", "/api/auth/register", `{"name":"Alex","email":"long@example.com","password":"`+strings.Repeat("😀", 65)+`"}`, nil, "")
	check(registration, 400)
	checkError(t, registration, "invalid_registration")
	forbidden := request("POST", "/api/auth/login", `{}`, nil, "https://evil.example")
	check(forbidden, 403)
	checkError(t, forbidden, "forbidden")
	registered := request("POST", "/api/auth/register", `{"name":"Alex","email":" Alex@Example.com ","password":"password123"}`, nil, "")
	check(registered, 201)
	cookies := registered.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected session cookie: %v", cookies)
	}
	cookie := cookies[0]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("unsafe cookie attributes")
	}
	check(request("GET", "/api/private", "", cookie, ""), 200)
	check(request("POST", "/api/auth/register", `{"name":"Alex","email":"alex@example.com","password":"password123"}`, nil, ""), 409)
	for _, email := range []string{"alex@example.com", "missing@example.com"} {
		w := request("POST", "/api/auth/login", `{"email":"`+email+`","password":"wrong-password"}`, nil, "")
		check(w, 401)
		checkError(t, w, "invalid_credentials")
	}
	// A new manager with the same SQLite store simulates process restart.
	manager = newManager()
	handler = newHandler(manager)
	w := request("GET", "/api/auth/session", "", cookie, "")
	check(w, 200)
	if !strings.Contains(w.Body.String(), "alex@example.com") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(w.Body.String())
	}
	login := request("POST", "/api/auth/login", `{"email":"alex@example.com","password":"password123"}`, cookie, "")
	check(login, 200)
	newCookie := login.Result().Cookies()[0]
	if newCookie.Value == cookie.Value {
		t.Fatal("session token not rotated")
	}
	check(request("GET", "/api/private", "", cookie, ""), 401)
	check(request("POST", "/api/auth/logout", "", newCookie, ""), 200)
	check(request("GET", "/api/private", "", newCookie, ""), 401)
	w = request("GET", "/api/auth/session", "", newCookie, "")
	var anonymous struct {
		Data any    `json:"data"`
		Code string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &anonymous); err != nil || anonymous.Data != nil || anonymous.Code != "success" {
		t.Fatal(w.Body.String())
	}
	// Expired records must not authenticate.
	login = request("POST", "/api/auth/login", `{"email":"alex@example.com","password":"password123"}`, nil, "")
	check(login, 200)
	if err := database.Exec("UPDATE sessions SET expiry = julianday('now', '-1 hour')").Error; err != nil {
		t.Fatal(err)
	}
	check(request("GET", "/api/private", "", login.Result().Cookies()[0], ""), 401)
	// Database failures must remain errors, not anonymous successes.
	if err := connection.Close(); err != nil {
		t.Fatal(err)
	}
	check(request("GET", "/api/auth/session", "", login.Result().Cookies()[0], ""), 500)
}

func TestAPIMiddlewareScope(t *testing.T) {
	sm := scs.New()
	handler := router.New(controller.NewAuth(nil, sm), sm, http.NewCrossOriginProtection(), zap.NewNop(), t.TempDir(), true)
	for _, path := range []string{"/api", "/api/missing", "/api/auth/session", "/", "/apiary", "/assets/missing.js", "/missing.js", "/docs", "/openapi.json", "/api/docs", "/api/openapi.json"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		api := path == "/api" || strings.HasPrefix(path, "/api/")
		switch path {
		case "/api", "/api/missing":
			checkError(t, w, "route_not_found")
		case "/api/openapi.json":
			if w.Code != 200 || !strings.Contains(w.Body.String(), `"/api/auth/login"`) || !strings.Contains(w.Body.String(), `"422"`) {
				t.Fatal("missing API operations or validation responses in OpenAPI document")
			}
		case "/api/docs":
			if w.Code != 200 || !strings.Contains(w.Body.String(), "/api/openapi") {
				t.Fatal("docs must load the API specification under /api")
			}
		case "/", "/apiary", "/assets/missing.js", "/missing.js", "/docs", "/openapi.json":
			if w.Code != http.StatusNotFound || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
				t.Errorf("%s: expected plain-text 404, got %d %s", path, w.Code, w.Body.String())
			}
		}
		operation := api && path != "/api/docs" && path != "/api/openapi.json"
		if (w.Header().Get("X-Request-ID") != "") != operation || (w.Header().Get("Vary") == "Cookie") != api {
			t.Errorf("%s: unexpected middleware headers: %v", path, w.Header())
		}
	}
}

func TestAuthRateLimit(t *testing.T) {
	sm := scs.New()
	handler := router.New(controller.NewAuth(nil, sm), sm, http.NewCrossOriginProtection(), zap.NewNop(), t.TempDir(), false)
	paths := []string{"/api/auth/login", "/api/auth/register"}
	for i := 0; i < 11; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", paths[i%2], strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(w, req)
		want := http.StatusUnprocessableEntity
		if i == 10 {
			want = http.StatusTooManyRequests
			checkError(t, w, "rate_limited")
		}
		if w.Code != want {
			t.Fatalf("attempt %d: got %d", i+1, w.Code)
		}
	}
}

type failedStore struct{}

func (failedStore) Find(string) ([]byte, bool, error)      { return nil, false, nil }
func (failedStore) Commit(string, []byte, time.Time) error { return errors.New("database unavailable") }
func (failedStore) Delete(string) error                    { return nil }

func TestSessionCommitFailureDoesNotPublishSuccess(t *testing.T) {
	sm := scs.New()
	sm.Store = failedStore{}
	database, err := db.Open(filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	conn, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	auth, err := service.NewAuth(repository.NewUser(database))
	if err != nil {
		t.Fatal(err)
	}
	handler := router.New(controller.NewAuth(auth, sm), sm, http.NewCrossOriginProtection(), zap.NewNop(), t.TempDir(), false)
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(`{"name":"Alex","email":"alex@example.com","password":"password123"}`))
	r.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(w, r)
	checkError(t, w, "internal_error")
	if w.Code != 500 || len(w.Result().Cookies()) != 0 {
		t.Fatalf("commit failure leaked success: %d %s", w.Code, w.Body.String())
	}
}
