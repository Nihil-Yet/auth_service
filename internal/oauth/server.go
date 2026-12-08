package oauth

import (
	"context"
	"crypto/rsa"
	"errors"
	"net/http"
	"time"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	"github.com/Nihil-Yet/auth_service/internal/service"
	"github.com/go-oauth2/oauth2/v4"
	oautherrors "github.com/go-oauth2/oauth2/v4/errors"
	"github.com/go-oauth2/oauth2/v4/manage"
	"github.com/go-oauth2/oauth2/v4/server"
	"github.com/google/uuid"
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
	oauthServer.SetAllowedGrantType(oauth2.PasswordCredentials, oauth2.Refreshing)
	oauthServer.SetAllowGetAccessRequest(true)
	oauthServer.SetClientInfoHandler(func(r *http.Request) (string, string, error) {
		id, secret, ok := r.BasicAuth()
		if !ok {
			var err error
			id, secret, err = server.ClientFormHandler(r)
			if err != nil {
				return "", "", err
			}
		}
		if r.FormValue("grant_type") != string(oauth2.Refreshing) {
			return id, secret, nil
		}
		client, err := clientStore.GetByID(r.Context(), id)
		if err != nil {
			return "", "", oautherrors.ErrInvalidClient
		}
		verifier, ok := client.(oauth2.ClientPasswordVerifier)
		if !ok || !verifier.VerifyPassword(secret) {
			return "", "", oautherrors.ErrInvalidClient
		}
		stored, err := tokenStore.GetByRefresh(r.Context(), r.FormValue("refresh_token"))
		if err != nil {
			return "", "", oautherrors.ErrServerError
		}
		if stored == nil || stored.GetClientID() != id {
			return "", "", oautherrors.ErrInvalidGrant
		}
		userID, err := uuid.Parse(stored.GetUserID())
		if err != nil {
			return "", "", oautherrors.ErrInvalidGrant
		}
		if _, err := users.Me(r.Context(), userID); err != nil {
			if errors.Is(err, apperrors.ErrNotFound) {
				return "", "", oautherrors.ErrInvalidGrant
			}
			return "", "", oautherrors.ErrServerError
		}
		return id, secret, nil
	})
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
