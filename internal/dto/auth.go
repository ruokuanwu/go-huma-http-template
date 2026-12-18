package dto

import "example.com/go-http-template/internal/model"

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

type MeInput struct{}
type LogoutInput struct{}

type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewUserResponse(user model.User) UserResponse {
	return UserResponse{ID: user.ID, Name: user.Name, Email: user.Email}
}

type SignInOutput = Output[UserResponse]
type MeOutput = Output[UserResponse]
type LogoutOutput = Output[struct{}]
