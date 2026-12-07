package apperrors

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrEmailTaken   = errors.New("email already taken")
	ErrInvalidCreds = errors.New("invalid credentials")
	ErrConflict     = errors.New("conflict")
)
