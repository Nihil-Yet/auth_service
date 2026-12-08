package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
	"github.com/Nihil-Yet/auth_service/internal/security"
)

type UserService struct {
	users UserRepository
}

func NewUserService(repository UserRepository) *UserService {
	return &UserService{users: repository}
}

type RegisterUserInput struct {
	Name     string
	Email    string
	Password string
}

type AuthUserInput struct {
	Email    string
	Password string
}

// для обращения к репозиторию без копирования при каждом вызове метода
func (service *UserService) Register(ctx context.Context, in RegisterUserInput) (*appdom.User, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return nil, errors.New("name, email and password are required")
	}

	exists, err := service.users.ExistsByEmail(ctx, in.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperrors.ErrEmailTaken
	}
	passwordHash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	return service.users.Create(ctx, appdom.CreateUserInput{
		Name:         in.Name,
		Email:        in.Email,
		PasswordHash: passwordHash,
	})
}

func (service *UserService) Login(ctx context.Context, in AuthUserInput) (*appdom.User, error) {
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	if in.Email == "" || in.Password == "" {
		return nil, apperrors.ErrInvalidCreds
	}

	user, err := service.users.ByEmail(ctx, in.Email)

	if err != nil {
		return nil, apperrors.ErrInvalidCreds
	}

	valid, err := security.VerifyPassword(in.Password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !valid {
		return nil, apperrors.ErrInvalidCreds
	}

	return user, nil

}
