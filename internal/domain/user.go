package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin   Role = "ADMIN"
	RoleBuyer   Role = "BUYER"
	RoleSupport Role = "SUPPORT"
)

type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	PasswordHash string
	Role         Role
	TeamID       *int
	FileID       *int
	CreatedAt    time.Time
	UpdatedAt    time.Time
	ArchivedAt   *time.Time
}

type CreateUserInput struct {
	Name         string
	Email        string
	PasswordHash string
	Role         Role
}

type UpdateUserParams struct {
	Name  *string
	Email *string
	Role  *Role
}
