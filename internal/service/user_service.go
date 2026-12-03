package service

import (
	"context"
	"errors"
	"go-authenticator/internal/dto"
	"go-authenticator/internal/entity"
	"go-authenticator/internal/repository"
	"go-authenticator/pkg/crypto"
	"go-authenticator/pkg/hash"
	"go-authenticator/pkg/totp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Config struct {
	Issuer        string
	ResetURL      string
	TempTokenTTL  time.Duration
	ResetTokenTTL time.Duration
	crypto        *crypto.AESGCM
}

type UserServiceInterface interface {
	Register(ctx context.Context, in *dto.RegisterInput) (*dto.RegisterOutput, error)
}

type UserService struct {
	users  repository.UserRepositoryInterface
	cfg    Config
	crypto *crypto.AESGCM
}

// Register implements [UserServiceInterface].
func (u *UserService) Register(ctx context.Context, in *dto.RegisterInput) (*dto.RegisterOutput, error) {
	email := normalizeEmail(in.Email)

	hashed, err := hash.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	key, err := totp.Generate(u.cfg.Issuer, email)
	if err != nil {
		return nil, err
	}
	encSecret, err := u.crypto.Encrypt(key.Secret)
	if err != nil {
		return nil, err
	}

	user, err := u.users.FindByEmail(ctx, email)
	switch {
	case err == nil:
		// Akun pending (belum selesai aktivasi 2FA) boleh mendaftar ulang agar tidak "terkunci".
		if user.IsActive || user.Is2FAEnabled {
			return nil, entity.ErrEmailTaken
		}
		user.Name = strings.TrimSpace(in.Name)
		user.PasswordHash = hashed
		user.TOTPSecret = encSecret
		if err := u.users.Update(ctx, user); err != nil {
			return nil, err
		}
	case errors.Is(err, entity.ErrUserNotFound):
		user = &entity.User{
			ID:           uuid.New(),
			Name:         strings.TrimSpace(in.Name),
			Email:        email,
			PasswordHash: hashed,
			TOTPSecret:   encSecret,
		}
		if err := u.users.Create(ctx, user); err != nil {
			return nil, err
		}
	default:
		return nil, err
	}

	return &dto.RegisterOutput{
		UserID:       user.ID,
		Email:        user.Email,
		Secret:       key.Secret,
		OTPAuthURL:   key.URL,
		QRCodeBase64: key.QRBase64,
	}, nil

}

func NewUserService(users repository.UserRepositoryInterface, c *crypto.AESGCM, cfg Config) UserServiceInterface {
	return &UserService{
		users:  users,
		cfg:    cfg,
		crypto: c,
	}
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }
