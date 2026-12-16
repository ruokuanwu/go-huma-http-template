package middleware

import (
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/pkg/response"
	"example.com/go-http-template/internal/service"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func RequireAuth(sessions *scs.SessionManager, auth *service.Auth) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		r, w := humago.Unwrap(c)
		id, ok := sessions.Get(c.Context(), "userID").(uint)
		if !ok {
			response.Fail(w, r, http.StatusUnauthorized, response.CodeUnauthorized, "请先登录")
			return
		}
		user, err := auth.User(c.Context(), id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(w, r, http.StatusUnauthorized, response.CodeUnauthorized, "请先登录")
			return
		}
		if err != nil {
			logger.FromContext(c.Context()).Error("load authenticated user", zap.Error(err))
			response.Fail(w, r, http.StatusInternalServerError, response.CodeInternalError, "服务器内部错误")
			return
		}
		c = huma.WithValue(c, "user", user)
		next(c)
	}
}

func CSRF(protection *http.CrossOriginProtection) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		r, w := humago.Unwrap(c)
		if err := protection.Check(r); err != nil {
			response.Fail(w, r, http.StatusForbidden, response.CodeForbidden, "请求来源不允许")
			return
		}
		next(c)
	}
}

// Bound both per-address attempts and concurrent password hashing work.
func AuthRateLimit() func(huma.Context, func(huma.Context)) {
	type bucket struct {
		count int
		reset time.Time
	}
	var mu sync.Mutex
	entries := make(map[string]bucket)
	active := make(chan struct{}, 2)
	return func(c huma.Context, next func(huma.Context)) {
		r, w := humago.Unwrap(c)
		now := time.Now()
		ip, _, err := net.SplitHostPort(c.RemoteAddr())
		if err != nil {
			ip = c.RemoteAddr()
		}
		mu.Lock()
		for key, entry := range entries {
			if !now.Before(entry.reset) {
				delete(entries, key)
			}
		}
		entry, exists := entries[ip]
		allowed := (exists || len(entries) < 4096) && entry.count < 10
		if allowed {
			if !exists {
				entry.reset = now.Add(time.Minute)
			}
			entry.count++
			entries[ip] = entry
		}
		mu.Unlock()
		if allowed {
			select {
			case active <- struct{}{}:
				defer func() { <-active }()
				next(c)
				return
			default:
			}
		}
		c.SetHeader("Retry-After", "60")
		response.Fail(w, r, http.StatusTooManyRequests, response.CodeRateLimited, "请求过于频繁，请稍后重试")
	}
}
