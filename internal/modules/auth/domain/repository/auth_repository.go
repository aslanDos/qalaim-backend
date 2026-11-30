package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/domain/entity"
)

// AuthRepository defines persistence operations for credentials and refresh tokens.
type AuthRepository interface {
	CreateCredentials(ctx context.Context, creds entity.Credentials) error
	GetCredentialsByUserID(ctx context.Context, userID uuid.UUID) (entity.Credentials, error)
	UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string, updatedAt time.Time) error

	CreateRefreshToken(ctx context.Context, token entity.RefreshToken) (entity.RefreshToken, error)
	GetRefreshTokenByHashForUpdate(ctx context.Context, tokenHash string) (entity.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id uuid.UUID, revokedAt time.Time, replacedByID *uuid.UUID) error
	RevokeRefreshTokenFamily(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error
	RevokeUserRefreshTokens(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error
}

// TxManager executes a unit of work inside a single PostgreSQL transaction.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, repo AuthRepository) error) error
}
