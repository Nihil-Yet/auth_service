package store

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
	"github.com/go-oauth2/oauth2/v4"
	"github.com/go-oauth2/oauth2/v4/models"
	"github.com/google/uuid"
)

type OAuthTokenStore struct {
	tokens *TokenStore
}

// для методов oauth2
func NewOAuthTokenStore(repository *TokenStore) *OAuthTokenStore {
	return &OAuthTokenStore{tokens: repository}
}

// обязательные методы интерфейса tokenStore

// сохранение токенов, уже созданных библиотекой oauth2
func (service *OAuthTokenStore) Create(ctx context.Context, info oauth2.TokenInfo) error {

	appID, err := uuid.Parse(info.GetClientID())
	if err != nil {
		return err
	}

	// модель с уже готовыми методами tokenInfo, шоб лишний код не писать
	metadata := models.Token{
		ClientID:         info.GetClientID(),
		UserID:           info.GetUserID(),
		AccessCreateAt:   info.GetAccessCreateAt(),
		AccessExpiresIn:  info.GetAccessExpiresIn(),
		RefreshCreateAt:  info.GetRefreshCreateAt(), // чтобы получить пароль без повторного ввода пароля
		RefreshExpiresIn: info.GetRefreshExpiresIn(),
	}

	// json byte
	data, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	input := appdom.CreateTokenInput{
		AppID:     appID,
		Data:      string(data),
		ExpiredAt: tokenExpiry(info), // для gc
	}

	if info.GetCode() != "" {
		hash := hashToken(info.GetCode())
		input.Code = &hash
	}
	if info.GetAccess() != "" {
		hash := hashToken(info.GetAccess())
		input.Access = &hash
	}
	if info.GetRefresh() != "" {
		hash := hashToken(info.GetRefresh())
		input.Refresh = &hash
	}

	_, err = service.tokens.Create(ctx, input) // сохраняем в бд
	return err
}

func (service *OAuthTokenStore) GetByCode(ctx context.Context, code string) (oauth2.TokenInfo, error) {
	return nil, nil
}

// проверка токена из бд
func (service *OAuthTokenStore) GetByAccess(ctx context.Context, access string) (oauth2.TokenInfo, error) {
	record, err := service.tokens.ByAccess(ctx, hashToken(access))
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// берем oauth
	info, err := readToken(record)
	if err != nil {
		return nil, err
	}

	info.Access = access
	return info, nil
}

// проверка рефреш токена из бд
func (service *OAuthTokenStore) GetByRefresh(ctx context.Context, refresh string) (oauth2.TokenInfo, error) {
	record, err := service.tokens.ByRefresh(ctx, hashToken(refresh))
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	info, err := readToken(record)
	if err != nil {
		return nil, err
	}
	info.Refresh = refresh
	return info, nil
}

func (service *OAuthTokenStore) RemoveByCode(ctx context.Context, code string) error {
	return nil
}

func (service *OAuthTokenStore) RemoveByAccess(ctx context.Context, access string) error {
	record, err := service.tokens.ByAccess(ctx, hashToken(access))

	// если хэш уже был передан
	if errors.Is(err, apperrors.ErrNotFound) {
		record, err = service.tokens.ByAccess(ctx, access)
	}
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return service.tokens.Archive(ctx, record.ID)
}

func (service *OAuthTokenStore) RemoveByRefresh(ctx context.Context, refresh string) error {
	record, err := service.tokens.ByRefresh(ctx, hashToken(refresh))
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return service.tokens.Archive(ctx, record.ID)
}

func readToken(record *appdom.Token) (*models.Token, error) {
	info := models.NewToken()

	if err := json.Unmarshal([]byte(record.Data), info); err != nil {
		return nil, err
	}
	info.ClientID = record.AppID.String()
	if record.Code != nil {
		info.Code = *record.Code
	}
	if record.Access != nil {
		info.Access = *record.Access
	}
	if record.Refresh != nil {
		info.Refresh = *record.Refresh
	}
	return info, nil
}

func hashToken(value string) string {
	hash := sha256.Sum256([]byte(value))
	return base64.RawStdEncoding.EncodeToString(hash[:])
}

func tokenExpiry(info oauth2.TokenInfo) int64 {
	expiresAt := info.GetAccessCreateAt().Add(info.GetAccessExpiresIn())

	refreshExpiry := info.GetRefreshCreateAt().Add(info.GetRefreshExpiresIn())
	if refreshExpiry.After(expiresAt) {
		expiresAt = refreshExpiry
	}
	return expiresAt.Unix()
}
