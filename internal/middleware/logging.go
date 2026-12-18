package middleware

import (
	"net/http"
	"time"

	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/pkg/requestid"
	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/zap"
)

func Logging(api huma.API, base *zap.Logger) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		start := time.Now()
		log := base.With(zap.String("request_id", requestid.FromContext(c.Context())))
		c = huma.WithContext(c, logger.WithContext(c.Context(), log))
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				log.Error("request panic", zap.Any("panic", recovered), zap.Stack("stack"))
				if c.Status() == 0 {
					huma.WriteErr(api, c, http.StatusInternalServerError, "Internal server error")
				}
			}
			log.Info("http request", zap.String("method", c.Method()), zap.String("path", c.URL().Path), zap.Int("status", c.Status()), zap.Duration("duration", time.Since(start)))
		}()
		next(c)
	}
}
