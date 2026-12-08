package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Nihil-Yet/auth_service/ent"
	"github.com/Nihil-Yet/auth_service/ent/user"
	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
)

type UserStore struct {
	client *ent.Client
}

func NewUserStore(c *ent.Client) *UserStore {
	return &UserStore{client: c}
}

func (s *UserStore) Create(
	ctx context.Context,
	in appdom.CreateUserInput,
) (*appdom.User, error) {
	builder := s.client.User.Create().
		SetName(in.Name).
		SetEmail(in.Email).
		SetPasswordHash(in.PasswordHash)
	if in.Role != "" {
		builder.SetRole(user.Role(in.Role))
	}
	u, err := builder.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, apperrors.ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return toDomainUser(u), nil
}

func (s *UserStore) ByID(
	ctx context.Context,
	id uuid.UUID,
) (*appdom.User, error) {
	u, err := s.client.User.Query().
		Where(
			user.IDEQ(id),
			user.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return toDomainUser(u), nil
}

// ByEmail — для логина: только активные (не архивные).
func (s *UserStore) ByEmail(
	ctx context.Context,
	email string,
) (*appdom.User, error) {
	u, err := s.client.User.Query().
		Where(
			user.EmailEQ(email),
			user.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return toDomainUser(u), nil
}

// ExistsByEmail для регистрации: проверяем БЕЗ фильтра archived
func (s *UserStore) ExistsByEmail(
	ctx context.Context,
	email string,
) (bool, error) {
	ok, err := s.client.User.Query().
		Where(user.EmailEQ(email)).
		Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("exists user by email: %w", err)
	}
	return ok, nil
}

func (s *UserStore) Update(
	ctx context.Context,
	id uuid.UUID,
	p appdom.UpdateUserParams,
) (*appdom.User, error) {
	upd := s.client.User.UpdateOneID(id).
		Where(user.ArchivedAtIsNil())
	if p.Name != nil {
		upd.SetName(*p.Name)
	}
	if p.Email != nil {
		upd.SetEmail(*p.Email)
	}
	if p.Role != nil {
		upd.SetRole(user.Role(*p.Role))
	}
	u, err := upd.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		if ent.IsConstraintError(err) {
			return nil, apperrors.ErrEmailTaken
		}
		return nil, fmt.Errorf("update user: %w", err)
	}
	return toDomainUser(u), nil
}

func (s *UserStore) UpdatePassword(ctx context.Context,
	id uuid.UUID, passwordHash string) error {
	err := s.client.User.UpdateOneID(id).
		Where(user.ArchivedAtIsNil()).
		SetPasswordHash(passwordHash).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("update user's password: %w", err)
	}
	return nil
}

// Archive, soft-delete
func (s *UserStore) Archive(
	ctx context.Context,
	id uuid.UUID,
) error {
	err := s.client.User.UpdateOneID(id).
		Where(user.ArchivedAtIsNil()).
		SetArchivedAt(time.Now()).
		Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("archive user: %w", err)
	}
	return nil
}

// Воскрешаем юзера
func (s *UserStore) Restore(
	ctx context.Context,
	id uuid.UUID,
) error {
	err := s.client.User.UpdateOneID(id).
		ClearArchivedAt().
		Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("restore user: %w", err)
	}
	return nil
}

func (s *UserStore) ListActive(
	ctx context.Context,
	limit,
	offset int,
) ([]*appdom.User, error) {
	us, err := s.client.User.Query().
		Where(user.ArchivedAtIsNil()).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return toDomainUsers(us), nil
}
