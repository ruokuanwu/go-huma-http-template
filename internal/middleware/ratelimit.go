package middleware

import (
	"net"
	"net/http"

	"example.com/go-http-template/internal/pkg/ratelimit"
	"github.com/danielgtaylor/huma/v2"
)

func RateLimit(api huma.API, limiter *ratelimit.Limiter) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		ip, _, err := net.SplitHostPort(c.RemoteAddr())
		if err != nil {
			ip = c.RemoteAddr()
		}
		release, ok := limiter.TryAcquire(ip)
		if !ok {
			c.SetHeader("Retry-After", "60")
			huma.WriteErr(api, c, http.StatusTooManyRequests, "Too many requests. Please try again later.")
			return
		}
		defer release()
		next(c)
	}
}
