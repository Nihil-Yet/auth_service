package handlers

import (
	"crypto/rsa"
	"errors"
	"strings"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	"github.com/Nihil-Yet/auth_service/internal/service"
	"github.com/go-oauth2/oauth2/v4"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func AuthMiddleware(publicKey *rsa.PublicKey, tokens oauth2.TokenStore, users *service.UserService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return fiber.NewError(fiber.StatusUnauthorized, "Требуется Bearer-токен")
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(_ *jwt.Token) (any, error) {
			return publicKey, nil
		}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}), jwt.WithExpirationRequired())
		if err != nil || !token.Valid {
			return fiber.NewError(fiber.StatusUnauthorized, "Недействительный токен")
		}

		userID, err := claims.GetSubject()
		if err != nil || userID == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Недействительный токен")
		}
		id, err := uuid.Parse(userID)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Недействительный токен")
		}
		stored, err := tokens.GetByAccess(c.Context(), parts[1])
		if err != nil {
			return err
		}
		if stored == nil || stored.GetUserID() != userID {
			return fiber.NewError(fiber.StatusUnauthorized, "Недействительный токен")
		}
		if _, err := users.Me(c.Context(), id); errors.Is(err, apperrors.ErrNotFound) {
			return fiber.NewError(fiber.StatusUnauthorized, "Пользователь не найден")
		} else if err != nil {
			return err
		}
		c.Locals(service.UserIDKey{}, id)
		return c.Next()
	}
}
