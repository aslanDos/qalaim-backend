package entity

import (
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/domain"
)

const (
	MinPasswordLength = 8
	MaxPasswordBytes  = 72
)

// Credentials stores a user's hashed password.
type Credentials struct {
	UserID       uuid.UUID
	PasswordHash string
	UpdatedAt    time.Time
}

// ValidatePassword enforces baseline password length rules (including bcrypt's 72-byte limit).
func ValidatePassword(raw string) error {
	if len(raw) < MinPasswordLength || len(raw) > MaxPasswordBytes {
		return domain.ErrWeakPassword
	}
	return nil
}
