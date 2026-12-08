package store

import (
	"context"

	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
	"github.com/Nihil-Yet/auth_service/internal/security"
	"github.com/google/uuid"

	"github.com/go-oauth2/oauth2/v4"
)

type OAuthClientStore struct {
	apps *AppStore
}

type OAuthClientInfo struct {
	app *appdom.App
}

// для методов oauth2
func NewOAuthClientStore(repository *AppStore) *OAuthClientStore {
	return &OAuthClientStore{apps: repository}
}

func (service *OAuthClientStore) GetByID(ctx context.Context, id string) (oauth2.ClientInfo, error) {
	appID, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}
	app, err := service.apps.ByID(ctx, appID)
	if err != nil {
		return nil, err
	}
	return OAuthClientInfo{app: app}, nil
}

// обязательные методы интерфейса clientInfo

func (client OAuthClientInfo) GetID() string {
	return client.app.ID.String()
}

func (client OAuthClientInfo) GetSecret() string {
	return ""
}

func (client OAuthClientInfo) GetDomain() string {
	return client.app.Domain
}

func (client OAuthClientInfo) IsPublic() bool {
	return false
}

func (client OAuthClientInfo) GetUserID() string {
	return client.app.UserID.String()
}

func (client OAuthClientInfo) VerifyPassword(secret string) bool {
	ok, err := security.VerifyPassword(secret, client.app.SecretHash)
	return err == nil && ok
}
