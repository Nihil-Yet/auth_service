package domain

import (
	"time"

	"github.com/google/uuid"
)

type App struct {
	ID         uuid.UUID
	SecretHash string
	Domain     string
	Data       string
	UserID     uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

type CreateAppInput struct {
	UserID     uuid.UUID
	Domain     string
	SecretHash string
	Data       string
}

type UpdateAppParams struct {
	Domain *string
	Data   *string
}
