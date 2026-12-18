package middleware

import (
	"net/http"

	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/service"
	"github.com/alexedwards/scs/v2"
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/rotisserie/eris"
	"go.uber.org/zap"
)

func RequireAuth(api huma.API, sessions *scs.SessionManager, auth *service.Auth) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		id, ok := sessions.Get(c.Context(), "userID").(uint)
		if !ok {
			huma.WriteErr(api, c, http.StatusUnauthorized, "Please log in first")
			return
		}
		user, err := auth.User(c.Context(), id)
		if eris.Is(err, service.ErrUserNotFound) {
			huma.WriteErr(api, c, http.StatusUnauthorized, "Please log in first")
			return
		}
		if err != nil {
			logger.FromContext(c.Context()).Error("load authenticated user", zap.Error(err))
			huma.WriteErr(api, c, http.StatusInternalServerError, "Internal server error")
			return
		}
		next(huma.WithValue(c, "user", user))
	}
}

func CSRF(api huma.API, protection *http.CrossOriginProtection) func(huma.Context, func(huma.Context)) {
	return func(c huma.Context, next func(huma.Context)) {
		r, _ := humago.Unwrap(c)
		if err := protection.Check(r); err != nil {
			huma.WriteErr(api, c, http.StatusForbidden, "Request origin not allowed")
			return
		}
		next(c)
	}
}
