package handlers

import (
	"errors"

	"github.com/Nihil-Yet/auth_service/internal/apperrors"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

func ErrorHandler(logger *logrus.Entry) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		code := "INTERNAL_ERROR"
		message := "Внутренняя ошибка сервера"

		var fiberErr *fiber.Error
		switch {
		//err - ошибка fiber или обернутая ошибка?
		case errors.As(err, &fiberErr):
			status = fiberErr.Code
			if status < 500 {
				code = "REQUEST_ERROR"
				message = fiberErr.Message
			}
		// 404
		case errors.Is(err, apperrors.ErrNotFound):
			status = fiber.StatusNotFound
			code = "NOT_FOUND"
			message = "Не найдено"
		// 409
		case errors.Is(err, apperrors.ErrEmailTaken):
			status = fiber.StatusConflict
			code = "EMAIL_TAKEN"
			message = "Пользователь с таким email уже существует"
		// 401
		case errors.Is(err, apperrors.ErrInvalidCreds):
			status = fiber.StatusUnauthorized
			code = "INVALID_CREDENTIALS"
			message = "Неверные учетные данные"
		// 409
		case errors.Is(err, apperrors.ErrConflict):
			status = fiber.StatusConflict
			code = "CONFLICT"
			message = "Конфликт данных"
		}
		if status >= 500 {
			logger.WithError(err).WithField("path", c.Path()).Error("request failed")
		}
		// http-ответ
		return c.Status(status).JSON(fiber.Map{
			"error": fiber.Map{
				"code":    code,
				"message": message,
			},
		})
	}
}
