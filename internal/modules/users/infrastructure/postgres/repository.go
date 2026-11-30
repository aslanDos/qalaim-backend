package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/users/domain"
	"qalaim-backend/internal/modules/users/domain/entity"
	"qalaim-backend/internal/modules/users/infrastructure/postgres/sqlc"
)

const pgUniqueViolationCode = "23505"

// UserRepository implements domain/repository.UserRepository using PostgreSQL and sqlc.
type UserRepository struct {
	queries *sqlc.Queries
}

// NewUserRepository constructs a PostgreSQL-backed UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		queries: sqlc.New(pool),
	}
}

func (r *UserRepository) Create(ctx context.Context, user entity.User) (entity.User, error) {
	row, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.User{}, domain.ErrEmailAlreadyExists
		}
		return entity.User{}, fmt.Errorf("create user: %w", err)
	}
	return toDomain(row), nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (entity.User, error) {
	row, err := r.queries.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, domain.ErrUserNotFound
		}
		return entity.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return toDomain(row), nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	row, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, domain.ErrUserNotFound
		}
		return entity.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return toDomain(row), nil
}

func toDomain(row sqlc.User) entity.User {
	return entity.User{
		ID:        row.ID,
		Email:     row.Email,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}
