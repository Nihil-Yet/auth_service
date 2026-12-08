package oauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"

	"github.com/go-oauth2/oauth2/v4"
	"github.com/golang-jwt/jwt/v5"
)

type JWTAccessGenerate struct {
	privateKey *rsa.PrivateKey
}

func NewJWTAccessGenerate(privateKey *rsa.PrivateKey) *JWTAccessGenerate {
	return &JWTAccessGenerate{privateKey: privateKey}
}

func (generator *JWTAccessGenerate) Token(_ context.Context, data *oauth2.GenerateBasic, isGenRefresh bool) (string, string, error) {
	// Случайный ID делает каждый access-токен уникальным.
	id, err := randomToken()
	if err != nil {
		return "", "", err
	}

	claims := jwt.MapClaims{
		"sub":       data.UserID,          // кому
		"client_id": data.Client.GetID(),  // кому app
		"iat":       data.CreateAt.Unix(), // время выдачи
		"exp":       data.CreateAt.Add(data.TokenInfo.GetAccessExpiresIn()).Unix(),
		"jti":       id, // айди токена
	}

	// добавляем подпись
	access, err := jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(generator.privateKey)
	if err != nil {
		return "", "", err
	}

	if !isGenRefresh {
		return access, "", nil
	}
	refresh, err := randomToken()
	if err != nil {
		return "", "", err
	}
	return access, refresh, nil
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
