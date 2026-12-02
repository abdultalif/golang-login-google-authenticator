package repository

import (
	"context"
	"errors"
	"go-authenticator/internal/entity"

	"gorm.io/gorm"
)

type UserRepositoryInterface interface {
	create(ctx context.Context, u *entity.User) error
}

type UserRepository struct{ db *gorm.DB }

func (r *UserRepository) create(ctx context.Context, u *entity.User) error {
	if err := r.db.WithContext(ctx).Create(u).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return entity.ErrEmailTaken
		}
		return err
	}
	return nil
}

func NewUserRepository(db *gorm.DB) UserRepositoryInterface {
	return &UserRepository{
		db: db,
	}
}
