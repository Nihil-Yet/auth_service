package store

import (
	"github.com/Nihil-Yet/auth_service/ent"
	"github.com/Nihil-Yet/auth_service/internal/domain"
)

func toDomainUser(e *ent.User) *domain.User {
	if e == nil {
		return nil
	}
	return &domain.User{
		ID:           e.ID,
		Name:         e.Name,
		Email:        e.Email,
		PasswordHash: e.PasswordHash,
		Role:         domain.Role(e.Role),
		TeamID:       e.TeamID,
		FileID:       e.FileID,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
		ArchivedAt:   e.ArchivedAt,
	}
}

func toDomainApp(e *ent.App) *domain.App {
	if e == nil {
		return nil
	}
	return &domain.App{
		ID:         e.ID,
		SecretHash: e.SecretHash,
		Domain:     e.Domain,
		Data:       e.Data,
		UserID:     e.UserID,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
		ArchivedAt: e.ArchivedAt,
	}
}

func toDomainToken(e *ent.Token) *domain.Token {
	if e == nil {
		return nil
	}
	return &domain.Token{
		ID:         e.ID,
		AppID:      e.AppID,
		Code:       e.Code,
		Access:     e.Access,
		Refresh:    e.Refresh,
		Data:       e.Data,
		ExpiredAt:  e.ExpiredAt,
		CreatedAt:  e.CreatedAt,
		UpdatedAt:  e.UpdatedAt,
		ArchivedAt: e.ArchivedAt,
	}
}

func toDomainUsers(es []*ent.User) []*domain.User {
	out := make([]*domain.User, len(es))
	for i, e := range es {
		out[i] = toDomainUser(e)
	}
	return out
}

func toDomainApps(es []*ent.App) []*domain.App {
	out := make([]*domain.App, len(es))
	for i, e := range es {
		out[i] = toDomainApp(e)
	}
	return out
}

func toDomainTokens(es []*ent.Token) []*domain.Token {
	out := make([]*domain.Token, len(es))
	for i, e := range es {
		out[i] = toDomainToken(e)
	}
	return out
}
