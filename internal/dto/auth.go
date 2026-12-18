package dto

import (
	"reflect"

	"example.com/go-http-template/internal/model"
	"github.com/danielgtaylor/huma/v2"
)

type RegisterInput struct {
	Body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
}

type LoginInput struct {
	Body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
}

type SessionInput struct{}
type LogoutInput struct{}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUserResponse(user model.User) UserResponse {
	return UserResponse{ID: user.ID, Name: user.Name, Email: user.Email}
}

type NullableSession struct {
	User UserResponse `json:"user"`
}

func (NullableSession) Schema(r huma.Registry) *huma.Schema {
	type SessionResponse NullableSession
	return &huma.Schema{AnyOf: []*huma.Schema{
		r.Schema(reflect.TypeFor[SessionResponse](), true, ""),
		{Type: "null"},
	}}
}

type SignInOutput = Output[UserResponse]
type SessionOutput = Output[*NullableSession]
type LogoutOutput = Output[struct{}]
