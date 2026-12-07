package domain

import (
	"time"

	"github.com/google/uuid"
)

type Token struct {
	ID         uuid.UUID
	AppID      uuid.UUID
	Code       *string
	Access     *string
	Refresh    *string
	Data       string
	ExpiredAt  int64 // unix timestamp
	CreatedAt  time.Time
	UpdatedAt  time.Time
	ArchivedAt *time.Time
}

type CreateTokenInput struct {
	AppID     uuid.UUID
	Code      *string
	Access    *string
	Refresh   *string
	Data      string
	ExpiredAt int64
}
