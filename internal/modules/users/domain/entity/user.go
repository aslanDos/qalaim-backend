package entity

import (
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/users/domain"
)

// User represents a registered Qalaim user profile.
type User struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser validates and normalizes email and constructs a User with a UUID v7 identifier.
func NewUser(email string, now time.Time) (User, error) {
	normalized, err := NormalizeEmail(email)
	if err != nil {
		return User{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	return User{
		ID:        id,
		Email:     normalized,
		CreatedAt: now.UTC(),
		UpdatedAt: now.UTC(),
	}, nil
}

// NormalizeEmail trims, lowercases, and validates an email address.
func NormalizeEmail(raw string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(raw))
	if trimmed == "" || len(trimmed) > 320 {
		return "", domain.ErrInvalidEmail
	}
	parsed, err := mail.ParseAddress(trimmed)
	if err != nil || parsed.Address != trimmed {
		return "", domain.ErrInvalidEmail
	}
	return trimmed, nil
}
