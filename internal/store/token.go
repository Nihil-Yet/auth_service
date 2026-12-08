package store

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/Nihil-Yet/auth_service/ent"
	"github.com/Nihil-Yet/auth_service/ent/token"
	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
)

type TokenStore struct {
	client *ent.Client
}

func NewTokenStore(c *ent.Client) *TokenStore {
	return &TokenStore{client: c}
}

func (s *TokenStore) Create(
	ctx context.Context,
	in appdom.CreateTokenInput,
) (*appdom.Token, error) {
	b := s.client.Token.Create().
		SetAppID(in.AppID).
		SetData(in.Data).
		SetExpiredAt(in.ExpiredAt)
	if in.Code != nil {
		b.SetCode(*in.Code)
	}
	if in.Access != nil {
		b.SetAccess(*in.Access)
	}
	if in.Refresh != nil {
		b.SetRefresh(*in.Refresh)
	}
	t, err := b.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, apperrors.ErrConflict
		}
		return nil, fmt.Errorf("create token: %w", err)
	}
	return toDomainToken(t), nil
}

// before это unix timestemp. Возвращает кол-во удалённых
func (s *TokenStore) HardDeleteExpiredBefore(
	ctx context.Context, before int64) (int, error) {
	n, err := s.client.Token.Delete().
		Where(
			token.Or(
				token.ExpiredAtLT(before),
				token.ArchivedAtNotNil(),
			),
		).
		Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("gc tokens: %w", err)
	}
	return n, nil
}

func (s *TokenStore) ByID(
	ctx context.Context,
	id uuid.UUID,
) (*appdom.Token, error) {
	t, err := s.client.Token.Query().
		Where(
			token.IDEQ(id),
			token.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get token by id: %w", err)
	}
	return toDomainToken(t), nil
}

func (s *TokenStore) ByCode(
	ctx context.Context,
	code string,
) (*appdom.Token, error) {
	t, err := s.client.Token.Query().
		Where(
			token.CodeEQ(code),
			token.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get token by code: %w", err)
	}
	return toDomainToken(t), nil
}

func (s *TokenStore) ByAccess(
	ctx context.Context,
	access string,
) (*appdom.Token, error) {
	t, err := s.client.Token.Query().
		Where(
			token.AccessEQ(access),
			token.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get token by access: %w", err)
	}
	return toDomainToken(t), nil
}

func (s *TokenStore) ByRefresh(
	ctx context.Context,
	refresh string,
) (*appdom.Token, error) {
	t, err := s.client.Token.Query().
		Where(
			token.RefreshEQ(refresh),
			token.ArchivedAtIsNil(),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, apperrors.ErrNotFound
		}
		return nil, fmt.Errorf("get token by refresh: %w", err)
	}
	return toDomainToken(t), nil
}

func (s *TokenStore) ListByApp(
	ctx context.Context,
	appID uuid.UUID,
) ([]*appdom.Token, error) {
	ts, err := s.client.Token.Query().
		Where(
			token.AppIDEQ(appID),
			token.ArchivedAtIsNil(),
		).
		Order(ent.Desc(token.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tokens by app: %w", err)
	}
	return toDomainTokens(ts), nil
}

func (s *TokenStore) SetCode(
	ctx context.Context,
	id uuid.UUID,
	code string,
) error {
	if err := s.client.Token.
		UpdateOneID(id).
		Where(token.ArchivedAtIsNil()).
		SetCode(code).
		Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("set code: %w", err)
	}
	return nil
}

func (s *TokenStore) ClearCode(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := s.client.Token.
		UpdateOneID(id).
		Where(token.ArchivedAtIsNil()).
		ClearCode().
		Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("clear code: %w", err)
	}
	return nil
}

func (s *TokenStore) SetAccessAndRefresh(
	ctx context.Context,
	id uuid.UUID,
	access, refresh string,
	expiredAt int64,
) error {
	err := s.client.Token.UpdateOneID(id).
		SetAccess(access).
		SetRefresh(refresh).
		SetExpiredAt(expiredAt).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("set access/refresh: %w", err)
	}
	return nil
}

func (s *TokenStore) SetExpiredAt(
	ctx context.Context, id uuid.UUID, expiredAt int64) error {
	err := s.client.Token.UpdateOneID(id).
		Where(token.ArchivedAtIsNil()).
		SetExpiredAt(expiredAt).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return apperrors.ErrNotFound
		}
		return fmt.Errorf("set token expired_at: %w", err)
	}
	return nil
}

func (s *TokenStore) Archive(ctx context.Context, id uuid.UUID) error {
	err := s.client.Token.UpdateOneID(id).
		Where(token.ArchivedAtIsNil()).
		SetArchivedAt(time.Now()).
		Exec(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return fmt.Errorf("archive token: %w", err)
	}
	return nil
}

func (s *TokenStore) ArchiveByApp(ctx context.Context, appID uuid.UUID) error {
	tokens, _ := s.ListByApp(ctx, appID)

	for i := range tokens {
		if err := s.Archive(ctx, tokens[i].ID); err != nil {
			return err
		}
	}

	return nil
}
