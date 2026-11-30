package query

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/users/domain/entity"
	"qalaim-backend/internal/modules/users/domain/repository"
)

// GetUserHandler retrieves User profiles by ID or email.
type GetUserHandler struct {
	repo repository.UserRepository
}

// NewGetUserHandler constructs a GetUserHandler.
func NewGetUserHandler(repo repository.UserRepository) *GetUserHandler {
	return &GetUserHandler{repo: repo}
}

// ByID fetches a user by UUID.
func (h *GetUserHandler) ByID(ctx context.Context, id uuid.UUID) (entity.User, error) {
	return h.repo.GetByID(ctx, id)
}

// ByEmail fetches a user by normalized email.
func (h *GetUserHandler) ByEmail(ctx context.Context, rawEmail string) (entity.User, error) {
	email, err := entity.NormalizeEmail(rawEmail)
	if err != nil {
		return entity.User{}, err
	}
	return h.repo.GetByEmail(ctx, email)
}
