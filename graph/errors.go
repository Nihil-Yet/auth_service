package graph

import (
	"errors"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func (r *Resolver) gqlError(err error) error {
	code, message := "INTERNAL_ERROR", "Внутренняя ошибка сервера"
	switch {
	case errors.Is(err, apperrors.ErrInvalidInput):
		code, message = "INVALID_INPUT", "Некорректные данные"
	case errors.Is(err, apperrors.ErrEmailTaken):
		code, message = "EMAIL_TAKEN", "Пользователь с таким email уже существует"
	case errors.Is(err, apperrors.ErrInvalidCreds):
		code, message = "INVALID_CREDENTIALS", "Неверные учетные данные"
	case errors.Is(err, apperrors.ErrNotFound):
		code, message = "NOT_FOUND", "Не найдено"
	case errors.Is(err, apperrors.ErrConflict):
		code, message = "CONFLICT", "Конфликт данных"
	default:
		if r.Log != nil {
			r.Log.WithError(err).Error("GraphQL operation failed")
		}
	}
	return &gqlerror.Error{Message: message, Extensions: map[string]any{"code": code}}
}

func unauthorized() error {
	return &gqlerror.Error{Message: "Требуется авторизация", Extensions: map[string]any{"code": "UNAUTHORIZED"}}
}
