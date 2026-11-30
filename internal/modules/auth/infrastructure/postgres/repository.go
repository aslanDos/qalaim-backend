package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/entity"
	"qalaim-backend/internal/modules/auth/domain/repository"
	"qalaim-backend/internal/modules/auth/infrastructure/postgres/sqlc"
)

// AuthRepository implements domain/repository.AuthRepository using PostgreSQL and sqlc.
type AuthRepository struct {
	queries *sqlc.Queries
}

// TxManager implements domain/repository.TxManager using pgxpool.Pool.
type TxManager struct {
	pool *pgxpool.Pool
}

// NewAuthRepository constructs a PostgreSQL-backed AuthRepository.
func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{
		queries: sqlc.New(pool),
	}
}

// NewTxManager constructs a PostgreSQL-backed TxManager.
func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

// WithinTx executes fn inside a PostgreSQL transaction.
func (m *TxManager) WithinTx(ctx context.Context, fn func(ctx context.Context, repo repository.AuthRepository) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	txRepo := &AuthRepository{
		queries: sqlc.New(tx),
	}

	if err := fn(ctx, txRepo); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *AuthRepository) CreateCredentials(ctx context.Context, creds entity.Credentials) error {
	if err := r.queries.CreateCredentials(ctx, sqlc.CreateCredentialsParams{
		UserID:       creds.UserID,
		PasswordHash: creds.PasswordHash,
		UpdatedAt:    creds.UpdatedAt,
	}); err != nil {
		return fmt.Errorf("create credentials: %w", err)
	}
	return nil
}

func (r *AuthRepository) GetCredentialsByUserID(ctx context.Context, userID uuid.UUID) (entity.Credentials, error) {
	row, err := r.queries.GetCredentialsByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Credentials{}, domain.ErrUserNotFound
		}
		return entity.Credentials{}, fmt.Errorf("get credentials: %w", err)
	}
	return entity.Credentials{
		UserID:       row.UserID,
		PasswordHash: row.PasswordHash,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}

func (r *AuthRepository) UpdatePasswordHash(ctx context.Context, userID uuid.UUID, passwordHash string, updatedAt time.Time) error {
	rows, err := r.queries.UpdatePasswordHash(ctx, sqlc.UpdatePasswordHashParams{
		UserID:       userID,
		PasswordHash: passwordHash,
		UpdatedAt:    updatedAt,
	})
	if err != nil {
		return fmt.Errorf("update password hash: %w", err)
	}
	if rows == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *AuthRepository) CreateRefreshToken(ctx context.Context, token entity.RefreshToken) (entity.RefreshToken, error) {
	row, err := r.queries.CreateRefreshToken(ctx, sqlc.CreateRefreshTokenParams{
		ID:        token.ID,
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		FamilyID:  token.FamilyID,
		ExpiresAt: token.ExpiresAt,
		CreatedAt: token.CreatedAt,
	})
	if err != nil {
		return entity.RefreshToken{}, fmt.Errorf("create refresh token: %w", err)
	}
	return toDomainRefreshToken(row), nil
}

func (r *AuthRepository) GetRefreshTokenByHashForUpdate(ctx context.Context, tokenHash string) (entity.RefreshToken, error) {
	row, err := r.queries.GetRefreshTokenByHashForUpdate(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.RefreshToken{}, domain.ErrInvalidRefreshToken
		}
		return entity.RefreshToken{}, fmt.Errorf("get refresh token: %w", err)
	}
	return toDomainRefreshToken(row), nil
}

func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, id uuid.UUID, revokedAt time.Time, replacedByID *uuid.UUID) error {
	var pgReplaced pgtype.UUID
	if replacedByID != nil {
		pgReplaced = pgtype.UUID{Bytes: *replacedByID, Valid: true}
	}

	_, err := r.queries.RevokeRefreshToken(ctx, sqlc.RevokeRefreshTokenParams{
		ID:           id,
		RevokedAt:    pgtype.Timestamptz{Time: revokedAt, Valid: true},
		ReplacedByID: pgReplaced,
	})
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (r *AuthRepository) RevokeRefreshTokenFamily(ctx context.Context, familyID uuid.UUID, revokedAt time.Time) error {
	if err := r.queries.RevokeRefreshTokenFamily(ctx, sqlc.RevokeRefreshTokenFamilyParams{
		FamilyID:  familyID,
		RevokedAt: pgtype.Timestamptz{Time: revokedAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("revoke refresh token family: %w", err)
	}
	return nil
}

func (r *AuthRepository) RevokeUserRefreshTokens(ctx context.Context, userID uuid.UUID, revokedAt time.Time) error {
	if err := r.queries.RevokeUserRefreshTokens(ctx, sqlc.RevokeUserRefreshTokensParams{
		UserID:    userID,
		RevokedAt: pgtype.Timestamptz{Time: revokedAt, Valid: true},
	}); err != nil {
		return fmt.Errorf("revoke user refresh tokens: %w", err)
	}
	return nil
}

func toDomainRefreshToken(row sqlc.RefreshToken) entity.RefreshToken {
	var revokedAt *time.Time
	if row.RevokedAt.Valid {
		t := row.RevokedAt.Time
		revokedAt = &t
	}

	var replacedByID *uuid.UUID
	if row.ReplacedByID.Valid {
		id := uuid.UUID(row.ReplacedByID.Bytes)
		replacedByID = &id
	}

	return entity.RefreshToken{
		ID:           row.ID,
		UserID:       row.UserID,
		TokenHash:    row.TokenHash,
		FamilyID:     row.FamilyID,
		ExpiresAt:    row.ExpiresAt,
		RevokedAt:    revokedAt,
		ReplacedByID: replacedByID,
		CreatedAt:    row.CreatedAt,
	}
}
