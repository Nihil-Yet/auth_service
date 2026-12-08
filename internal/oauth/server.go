package oauth

import (
	"context"
	"crypto/rsa"
	"errors"
	"time"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	"github.com/Nihil-Yet/auth_service/internal/service"
	"github.com/go-oauth2/oauth2/v4"
	oautherrors "github.com/go-oauth2/oauth2/v4/errors"
	"github.com/go-oauth2/oauth2/v4/manage"
	"github.com/go-oauth2/oauth2/v4/server"
)

// создаем сервер для протокола
func NewServer(tokenStore oauth2.TokenStore, clientStore oauth2.ClientStore, users *service.UserService, privateKey *rsa.PrivateKey, lifetime time.Duration) *server.Server {
	manager := manage.NewDefaultManager()
	manager.MapTokenStorage(tokenStore)   // операции с токенами
	manager.MapClientStorage(clientStore) // операции с клиентскими приложениями
	manager.MapAccessGenerate(NewJWTAccessGenerate(privateKey))
	manager.SetPasswordTokenCfg(&manage.Config{
		AccessTokenExp:    lifetime,
		RefreshTokenExp:   lifetime,
		IsGenerateRefresh: true,
	})
	manager.SetRefreshTokenCfg(&manage.RefreshingConfig{
		AccessTokenExp:     lifetime,
		RefreshTokenExp:    lifetime,
		IsGenerateRefresh:  true,
		IsResetRefreshTime: true,
		IsRemoveAccess:     true,
		IsRemoveRefreshing: true,
	})

	oauthServer := server.NewDefaultServer(manager)
	oauthServer.SetPasswordAuthorizationHandler(func(ctx context.Context, _ string, email, password string) (string, error) {
		user, err := users.Login(ctx, service.AuthUserInput{
			Email:    email,
			Password: password,
		})
		if errors.Is(err, apperrors.ErrInvalidCreds) {
			return "", oautherrors.ErrInvalidGrant
		}
		if err != nil {
			return "", oautherrors.ErrServerError
		}
		return user.ID.String(), nil
	})

	return oauthServer
}
