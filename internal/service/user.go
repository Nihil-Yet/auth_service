package service

import (
	"context"
	"errors"
	"strings"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
	"github.com/Nihil-Yet/auth_service/internal/security"
	"github.com/google/uuid"
)

type UserService struct {
	users UserRepository
}

type UserIDKey struct{}

func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey{}).(uuid.UUID)
	return id, ok && id != uuid.Nil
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

type UpdateMeInput struct {
	Name  *string
	Email *string
}

// для обращения к репозиторию без копирования при каждом вызове метода
func (service *UserService) Register(ctx context.Context, in RegisterUserInput) (*appdom.User, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return nil, apperrors.ErrInvalidInput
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

	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, apperrors.ErrInvalidCreds
	}
	if err != nil {
		return nil, err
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

func (service *UserService) Me(ctx context.Context, id uuid.UUID) (*appdom.User, error) {
	return service.users.ByID(ctx, id)
}

func (service *UserService) UpdateMe(ctx context.Context, id uuid.UUID, in UpdateMeInput) (*appdom.User, error) {
	if in.Name == nil && in.Email == nil {
		return nil, apperrors.ErrInvalidInput
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return nil, apperrors.ErrInvalidInput
		}
		in.Name = &name
	}
	if in.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*in.Email))
		if email == "" {
			return nil, apperrors.ErrInvalidInput
		}
		in.Email = &email
	}
	return service.users.Update(ctx, id, appdom.UpdateUserParams{Name: in.Name, Email: in.Email})
}

func (service *UserService) ChangePassword(ctx context.Context, id uuid.UUID, oldPassword, newPassword string) error {
	if oldPassword == "" || newPassword == "" {
		return apperrors.ErrInvalidInput
	}
	user, err := service.users.ByID(ctx, id)
	if err != nil {
		return err
	}
	valid, err := security.VerifyPassword(oldPassword, user.PasswordHash)
	if err != nil {
		return err
	}
	if !valid {
		return apperrors.ErrInvalidCreds
	}
	hash, err := security.HashPassword(newPassword)
	if err != nil {
		return err
	}
	return service.users.UpdatePassword(ctx, id, hash)
}

func (service *UserService) ArchiveMe(ctx context.Context, id uuid.UUID) error {
	return service.users.Archive(ctx, id)
}
