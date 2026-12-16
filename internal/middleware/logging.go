package middleware

import (
	"net/http"
	"time"

	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/pkg/requestid"
	"example.com/go-http-template/internal/pkg/response"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"go.uber.org/zap"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *statusWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func Logging(base *zap.Logger) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		r, w := humago.Unwrap(c)
		start := time.Now()
		log := base.With(zap.String("request_id", requestid.FromContext(r.Context())))
		r = r.WithContext(logger.WithContext(r.Context(), log))
		writer := &statusWriter{ResponseWriter: w}
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Error("request panic", zap.Any("panic", recovered), zap.Stack("stack"))
				if writer.status == 0 {
					response.Fail(writer, r, http.StatusInternalServerError, response.CodeInternalError, "服务器内部错误")
				}
			}
			if writer.status == 0 {
				writer.status = http.StatusOK
			}
			log.Info("http request", zap.String("method", r.Method), zap.String("path", r.URL.Path), zap.Int("status", writer.status), zap.Duration("duration", time.Since(start)))
		}()
		next(humago.NewContext(c.Operation(), r, writer))
	}
}
