package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	appdom "github.com/Nihil-Yet/auth_service/internal/domain"
	"github.com/Nihil-Yet/auth_service/internal/security"
	"github.com/google/uuid"
)

type AppService struct {
	apps AppRepository
}

func NewAppService(repository AppRepository) *AppService {
	return &AppService{apps: repository}
}

type RegisterAppInput struct {
	UserID uuid.UUID
	Domain string
	Data   string
}

type RegisterAppResult struct {
	AppID  uuid.UUID
	Secret string
}

func (service *AppService) Register(ctx context.Context, in RegisterAppInput) (*RegisterAppResult, error) {
	in.Domain = strings.TrimSpace(in.Domain)
	if in.UserID == uuid.Nil || in.Domain == "" {
		return nil, apperrors.ErrInvalidInput
	}
	if in.Data == "" {
		in.Data = "{}"
	}
	if !json.Valid([]byte(in.Data)) {
		return nil, apperrors.ErrInvalidInput
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, err
	}
	secret := base64.RawURLEncoding.EncodeToString(secretBytes)
	secretHash, err := security.HashPassword(secret)
	if err != nil {
		return nil, err
	}

	app, err := service.apps.Create(ctx, appdom.CreateAppInput{
		UserID:     in.UserID,
		Domain:     in.Domain,
		Data:       in.Data,
		SecretHash: secretHash,
	})
	if err != nil {
		return nil, err
	}
	return &RegisterAppResult{AppID: app.ID, Secret: secret}, nil
}
