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
	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Auth struct {
	service  *service.Auth
	sessions *scs.SessionManager
}

func NewAuth(service *service.Auth, sessions *scs.SessionManager) *Auth {
	return &Auth{service: service, sessions: sessions}
}

func (h *Auth) Register(ctx context.Context, input *struct{ Body dto.RegisterRequest }) (*response.Output[dto.SessionResponse], error) {
	user, err := h.service.Register(ctx, input.Body.Name, input.Body.Email, input.Body.Password)
	if err != nil {
		return nil, authError(ctx, err)
	}
	return h.signIn(ctx, user)
}

func (h *Auth) Login(ctx context.Context, input *struct{ Body dto.LoginRequest }) (*response.Output[dto.SessionResponse], error) {
	user, err := h.service.Login(ctx, input.Body.Email, input.Body.Password)
	if err != nil {
		return nil, authError(ctx, err)
	}
	return h.signIn(ctx, user)
}

func (h *Auth) signIn(ctx context.Context, user model.User) (*response.Output[dto.SessionResponse], error) {
	if err := h.sessions.RenewToken(ctx); err != nil {
		return nil, authError(ctx, err)
	}
	h.sessions.Put(ctx, "userID", user.ID)
	return response.Success(dto.NewSessionResponse(user)), nil
}

type SessionEnvelope response.Response[*dto.SessionResponse]

func (SessionEnvelope) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	schema.Properties["data"] = &huma.Schema{AnyOf: []*huma.Schema{schema.Properties["data"], {Type: "null"}}}
	return schema
}

type SessionOutput struct{ Body SessionEnvelope }

func (h *Auth) Session(ctx context.Context, _ *struct{}) (*SessionOutput, error) {
	id, ok := h.sessions.Get(ctx, "userID").(uint)
	if !ok {
		return &SessionOutput{}, nil
	}
	user, err := h.service.User(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := h.sessions.Destroy(ctx); err != nil {
			return nil, authError(ctx, err)
		}
		return &SessionOutput{}, nil
	}
	if err != nil {
		return nil, authError(ctx, err)
	}
	data := dto.NewSessionResponse(user)
	return &SessionOutput{Body: SessionEnvelope{Data: &data}}, nil
}

type LogoutData struct{}

func (h *Auth) Logout(ctx context.Context, _ *struct{}) (*response.Output[LogoutData], error) {
	if err := h.sessions.Destroy(ctx); err != nil {
		return nil, authError(ctx, err)
	}
	return response.Success(LogoutData{}), nil
}

func authError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, service.ErrInvalidRegistration):
		return response.NewError(http.StatusBadRequest, response.CodeInvalidRequest, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials):
		return response.NewError(http.StatusUnauthorized, response.CodeCredentials, err.Error())
	case errors.Is(err, service.ErrEmailTaken):
		return response.NewError(http.StatusConflict, response.CodeEmailTaken, err.Error())
	default:
		logger.FromContext(ctx).Error("authentication failed", zap.Error(err))
		return response.NewError(http.StatusInternalServerError, response.CodeInternalError, "服务器内部错误")
	}
}
