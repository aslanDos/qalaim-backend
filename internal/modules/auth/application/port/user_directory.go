package port

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// UserSummary is the cross-module representation of a user profile needed by auth.
type UserSummary struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// UserDirectory is the public contract used by auth to interact with the users module.
type UserDirectory interface {
	CreateUser(ctx context.Context, email string) (UserSummary, error)
	GetByEmail(ctx context.Context, email string) (UserSummary, error)
	GetByID(ctx context.Context, id uuid.UUID) (UserSummary, error)
}
