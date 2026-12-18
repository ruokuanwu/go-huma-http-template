package repository

import (
	"context"

	"example.com/go-http-template/internal/model"
	"gorm.io/gorm"
)

type User struct{ db *gorm.DB }

func NewUser(db *gorm.DB) *User { return &User{db: db} }

func (r *User) Create(ctx context.Context, user model.User) (model.User, error) {
	if err := r.db.WithContext(ctx).Create(&user).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

func (r *User) ByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	return user, err
}

func (r *User) ByID(ctx context.Context, id uint) (model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	return user, err
}
