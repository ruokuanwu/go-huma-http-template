package middleware

import (
	"example.com/go-http-template/internal/pkg/requestid"
	"github.com/danielgtaylor/huma/v2"
)

func RequestID(c huma.Context, next func(huma.Context)) {
	id := requestid.New()
	c.SetHeader("X-Request-ID", id)
	next(huma.WithContext(c, requestid.WithContext(c.Context(), id)))
}
