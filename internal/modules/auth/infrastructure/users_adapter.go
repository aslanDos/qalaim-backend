package infrastructure

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/users"
	usersdomain "qalaim-backend/internal/modules/users/domain"
)

// UsersAdapter adapts the users module's public contract to auth/application/port.UserDirectory.
type UsersAdapter struct {
	mod *users.Module
}

// NewUsersAdapter constructs a UsersAdapter.
func NewUsersAdapter(mod *users.Module) *UsersAdapter {
	return &UsersAdapter{mod: mod}
}

func (a *UsersAdapter) CreateUser(ctx context.Context, email string) (port.UserSummary, error) {
	u, err := a.mod.CreateUser(ctx, email)
	if err != nil {
		return port.UserSummary{}, mapUsersError(err)
	}
	return toSummary(u), nil
}

func (a *UsersAdapter) GetByEmail(ctx context.Context, email string) (port.UserSummary, error) {
	u, err := a.mod.GetByEmail(ctx, email)
	if err != nil {
		return port.UserSummary{}, mapUsersError(err)
	}
	return toSummary(u), nil
}

func (a *UsersAdapter) GetByID(ctx context.Context, id uuid.UUID) (port.UserSummary, error) {
	u, err := a.mod.GetByID(ctx, id)
	if err != nil {
		return port.UserSummary{}, mapUsersError(err)
	}
	return toSummary(u), nil
}

func toSummary(u users.PublicUser) port.UserSummary {
	return port.UserSummary{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

func mapUsersError(err error) error {
	switch {
	case errors.Is(err, usersdomain.ErrUserNotFound):
		return domain.ErrUserNotFound
	case errors.Is(err, usersdomain.ErrEmailAlreadyExists):
		return domain.ErrEmailAlreadyExists
	case errors.Is(err, usersdomain.ErrInvalidEmail):
		return domain.ErrInvalidEmail
	default:
		return err
	}
}
