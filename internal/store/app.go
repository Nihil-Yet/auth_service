package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Nihil-Yet/auth_service/ent"
	"github.com/Nihil-Yet/auth_service/ent/app"
	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
)

type AppStore struct {
	client *ent.Client
}

func NewAppStore(c *ent.Client) *AppStore {
	return &AppStore{client: c}
}

func (s *AppStore) Create(
	ctx context.Context,
	in appdom.CreateAppInput,
) (*appdom.App, error) {
	a, err := s.client.App.Create().
		SetUserID(in.UserID).
		SetDomain(in.Domain).
		SetSecretHash(in.SecretHash).
		SetData(in.Data).
		Save(ctx)
	if err != nil {
		// ошибка FK (например, user_id не существует)
		if ent.IsConstraintError(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("create app: %w", err)
	}
	return toDomainApp(a), nil
}

func (s *AppStore) ByID(
	ctx context.Context,
	id uuid.UUID,
) (*appdom.App, error) {
	a, err := s.client.App.Query().
		Where(
			app.IDEQ(id),
			app.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get app by id: %w", err)
	}
	return toDomainApp(a), nil
}

func (s *AppStore) ByDomain(
	ctx context.Context,
	domain string,
) (*appdom.App, error) {
	a, err := s.client.App.Query().
		Where(
			app.DomainEQ(domain),
			app.ArchivedAtIsNil(),
		).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get app by appdom: %w", err)
	}
	return toDomainApp(a), nil
}

func (s *AppStore) ListByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]*appdom.App, error) {
	as, err := s.client.App.Query().
		Where(
			app.UserIDEQ(userID),
			app.ArchivedAtIsNil(),
		).
		Order(ent.Desc(app.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list apps by user: %w", err)
	}
	return toDomainApps(as), nil
}

func (s *AppStore) Update(
	ctx context.Context,
	id uuid.UUID,
	p appdom.UpdateAppParams,
) (*appdom.App, error) {
	upd := s.client.App.UpdateOneID(id).
		Where(app.ArchivedAtIsNil())
	if p.Domain != nil {
		upd.SetDomain(*p.Domain)
	}
	if p.Data != nil {
		upd.SetData(*p.Data)
	}
	a, err := upd.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("update app: %w", err)
	}
	return toDomainApp(a), nil
}

// смена секрета клиента
func (s *AppStore) RotateSecret(
	ctx context.Context,
	id uuid.UUID,
	newSecretHash string,
) error {
	err := s.client.App.UpdateOneID(id).
		Where(app.ArchivedAtIsNil()).
		SetSecretHash(newSecretHash).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("rotate app secret: %w", err)
	}
	return nil
}

// Удаление
func (s *AppStore) Archive(
	ctx context.Context,
	id uuid.UUID,
) error {
	err := s.client.App.UpdateOneID(id).
		Where(app.ArchivedAtIsNil()).
		SetArchivedAt(time.Now()).
		Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("archive app: %w", err)
	}
	return nil
}

func (s *AppStore) Restore(
	ctx context.Context,
	id uuid.UUID,
) error {
	err := s.client.App.UpdateOneID(id).
		ClearArchivedAt().
		Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("restore app: %w", err)
	}
	return nil
}

func (s *AppStore) ListActive(
	ctx context.Context,
	limit,
	offset int,
) ([]*appdom.App, error) {
	us, err := s.client.App.Query().
		Where(app.ArchivedAtIsNil()).
		Limit(limit).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	return toDomainApps(us), nil
}
