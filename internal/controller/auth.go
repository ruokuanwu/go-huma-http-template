package controller

import (
	"context"
	"net/http"

	"example.com/go-http-template/internal/dto"
	"example.com/go-http-template/internal/model"
	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/pkg/response"
	"example.com/go-http-template/internal/service"
	"github.com/alexedwards/scs/v2"
	"github.com/rotisserie/eris"
	"go.uber.org/zap"
)

const (
	CodeInvalidCredentials  = "invalid_credentials"
	CodeEmailTaken          = "email_taken"
	CodeInvalidRegistration = "invalid_registration"
)

type Auth struct {
	service  *service.Auth
	sessions *scs.SessionManager
}

func NewAuth(service *service.Auth, sessions *scs.SessionManager) *Auth {
	return &Auth{service: service, sessions: sessions}
}

func (h *Auth) Register(ctx context.Context, input *dto.RegisterInput) (*dto.SignInOutput, error) {
	user, err := h.service.Register(ctx, input.Body.Name, input.Body.Email, input.Body.Password)
	if err != nil {
		return nil, authError(ctx, err)
	}
	return h.signIn(ctx, user)
}

func (h *Auth) Login(ctx context.Context, input *dto.LoginInput) (*dto.SignInOutput, error) {
	user, err := h.service.Login(ctx, input.Body.Email, input.Body.Password)
	if err != nil {
		return nil, authError(ctx, err)
	}
	return h.signIn(ctx, user)
}

func (h *Auth) signIn(ctx context.Context, user model.User) (*dto.SignInOutput, error) {
	if err := h.sessions.RenewToken(ctx); err != nil {
		return nil, authError(ctx, eris.Wrapf(err, "renew session token"))
	}
	h.sessions.Put(ctx, "userID", user.ID)
	return dto.Success(dto.NewUserResponse(user)), nil
}

func (h *Auth) Me(ctx context.Context, _ *dto.MeInput) (*dto.MeOutput, error) {
	id, ok := h.sessions.Get(ctx, "userID").(uint)
	if !ok {
		return nil, response.NewError(http.StatusUnauthorized, response.CodeUnauthorized, "Please log in first")
	}
	user, err := h.service.User(ctx, id)
	if eris.Is(err, service.ErrUserNotFound) {
		if err := h.sessions.Destroy(ctx); err != nil {
			return nil, authError(ctx, eris.Wrapf(err, "destroy invalid session"))
		}
		return nil, response.NewError(http.StatusUnauthorized, response.CodeUnauthorized, "Please log in first")
	}
	if err != nil {
		return nil, authError(ctx, err)
	}
	return dto.Success(dto.NewUserResponse(user)), nil
}

func (h *Auth) Logout(ctx context.Context, _ *dto.LogoutInput) (*dto.LogoutOutput, error) {
	if err := h.sessions.Destroy(ctx); err != nil {
		return nil, authError(ctx, eris.Wrapf(err, "destroy session on logout"))
	}
	return dto.Success(struct{}{}), nil
}

func authError(ctx context.Context, err error) error {
	switch {
	case eris.Is(err, service.ErrInvalidRegistration):
		return response.NewError(http.StatusBadRequest, CodeInvalidRegistration, service.ErrInvalidRegistration.Error())
	case eris.Is(err, service.ErrInvalidCredentials):
		return response.NewError(http.StatusUnauthorized, CodeInvalidCredentials, service.ErrInvalidCredentials.Error())
	case eris.Is(err, service.ErrEmailTaken):
		return response.NewError(http.StatusConflict, CodeEmailTaken, service.ErrEmailTaken.Error())
	default:
		logger.FromContext(ctx).Error("authentication failed", zap.Error(err))
		return response.NewError(http.StatusInternalServerError, response.CodeInternalError, "Internal server error")
	}
}
