package user

import (
	"context"
	"go-authenticator/internal/dto"
	"go-authenticator/internal/repository"
)

type UserService struct {
	users repository.UserRepositoryInterface
}

// Register implements [UserServiceInterface].
func (u *UserService) Register(ctx context.Context, in *dto.RegisterInput) (*dto.RegisterOutput, error) {
	panic("unimplemented")
}

type UserServiceInterface interface {
	Register(ctx context.Context, in *dto.RegisterInput) (*dto.RegisterOutput, error)
}

func NewUserService(users repository.UserRepositoryInterface) UserServiceInterface {
	return &UserService{
		users: users,
	}
}
