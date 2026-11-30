package port

import (
	"time"

	"github.com/google/uuid"
)

// TokenService issues and parses JWT access tokens and opaque refresh tokens.
type TokenService interface {
	IssueAccessToken(userID uuid.UUID) (token string, expiresInSeconds int64, err error)
	ParseAccessToken(token string) (uuid.UUID, error)
	NewOpaqueToken() (string, error)
	HashOpaqueToken(raw string) string
	RefreshTokenTTL() time.Duration
}
