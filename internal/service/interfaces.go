package service

import (
	"context"

	"github.com/google/uuid"

	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, in appdom.CreateUserInput) (*appdom.User, error)
	ByID(ctx context.Context, id uuid.UUID) (*appdom.User, error)
	ByEmail(ctx context.Context, email string) (*appdom.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	Update(ctx context.Context,
		id uuid.UUID, p appdom.UpdateUserParams) (*appdom.User, error)
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	Archive(ctx context.Context, id uuid.UUID) error
	ListActive(ctx context.Context, limit, offset int) ([]*appdom.User, error)
}

type AppRepository interface {
	Create(ctx context.Context, in appdom.CreateAppInput) (*appdom.App, error)
	ByID(ctx context.Context, in uuid.UUID) (*appdom.App, error)
	ByDomain(ctx context.Context, domain string) (*appdom.App, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*appdom.App, error)
	Update(ctx context.Context,
		id uuid.UUID, p appdom.UpdateAppParams) (*appdom.App, error)
	RotateSecret(ctx context.Context, id uuid.UUID, newSecretHash string) error
	Archive(ctx context.Context, id uuid.UUID) error
	ListActive(ctx context.Context, limit, offset int) ([]*appdom.App, error)
}

type TokenRepository interface {
	Create(ctx context.Context, in appdom.CreateTokenInput) (*appdom.Token, error)
	// before это unix timestemp. Возвращает кол-во удалённых
	HardDeleteExpiredBefore(ctx context.Context, before int64) (int, error)
	ByID(ctx context.Context, in uuid.UUID) (*appdom.Token, error)
	ByCode(ctx context.Context, code string) (*appdom.Token, error)
	ByAccess(ctx context.Context, access string) (*appdom.Token, error)
	ByRefresh(ctx context.Context, refresh string) (*appdom.Token, error)
	ListByApp(ctx context.Context, appID uuid.UUID) ([]*appdom.Token, error)
	SetCode(ctx context.Context, id uuid.UUID, code string) error
	ClearCode(ctx context.Context, id uuid.UUID) error
	SetAccessAndRefresh(ctx context.Context,
		id uuid.UUID, access, refresh string, expiredAt int64) error
	SetExpiredAt(ctx context.Context, id uuid.UUID, expiredAt int64) error
	Archive(ctx context.Context, id uuid.UUID) error
	ArchiveByApp(ctx context.Context, appID uuid.UUID) error
}
