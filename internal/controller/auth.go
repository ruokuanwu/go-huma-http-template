package controller

import (
	"context"
	"errors"
	"net/http"

	"example.com/go-http-template/internal/dto"
	"example.com/go-http-template/internal/model"
	"example.com/go-http-template/internal/pkg/logger"
	"example.com/go-http-template/internal/pkg/response"
	"example.com/go-http-template/internal/service"
	"github.com/alexedwards/scs/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	codeInvalidCredentials  = "30002"
	codeEmailTaken          = "30003"
	codeInvalidRegistration = "30006"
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
		return nil, authError(ctx, err)
	}
	h.sessions.Put(ctx, "userID", user.ID)
	out := &dto.SignInOutput{}
	out.Body.Data = dto.NewUserResponse(user)
	return out, nil
}

func (h *Auth) Session(ctx context.Context, _ *dto.SessionInput) (*dto.SessionOutput, error) {
	id, ok := h.sessions.Get(ctx, "userID").(uint)
	if !ok {
		return &dto.SessionOutput{}, nil
	}
	user, err := h.service.User(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := h.sessions.Destroy(ctx); err != nil {
			return nil, authError(ctx, err)
		}
		return &dto.SessionOutput{}, nil
	}
	if err != nil {
		return nil, authError(ctx, err)
	}
	out := &dto.SessionOutput{}
	out.Body.Data = &dto.NullableSession{User: dto.NewUserResponse(user)}
	return out, nil
}

func (h *Auth) Logout(ctx context.Context, _ *dto.LogoutInput) (*dto.LogoutOutput, error) {
	if err := h.sessions.Destroy(ctx); err != nil {
		return nil, authError(ctx, err)
	}
	return &dto.LogoutOutput{}, nil
}

func authError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidRegistration):
		return response.NewError(http.StatusBadRequest, codeInvalidRegistration, service.ErrInvalidRegistration.Error())
	case errors.Is(err, service.ErrInvalidCredentials):
		return response.NewError(http.StatusUnauthorized, codeInvalidCredentials, service.ErrInvalidCredentials.Error())
	case errors.Is(err, service.ErrEmailTaken):
		return response.NewError(http.StatusConflict, codeEmailTaken, service.ErrEmailTaken.Error())
	default:
		logger.FromContext(ctx).Error("authentication failed", zap.Error(err))
		return response.NewError(http.StatusInternalServerError, response.CodeInternalError, "服务器内部错误")
	}
}
