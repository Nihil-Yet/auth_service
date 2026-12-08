package oauth

import (
	"time"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/manage"
	"github.com/go-oauth2/oauth2/v4/server"
)

// создаем сервер для протокола
func NewServer(tokenStore oauth2.TokenStore, clientStore oauth2.ClientStore, lifetime time.Duration) *server.Server {
	manager := manage.NewDefaultManager()
	manager.MapTokenStorage(tokenStore)   // операции с токенами
	manager.MapClientStorage(clientStore) // операции с клиентскими приложениями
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

	return server.NewDefaultServer(manager)
}
