package command

import (
	"context"
	"time"

	"qalaim-backend/internal/modules/users/domain/entity"
	"qalaim-backend/internal/modules/users/domain/repository"
)

// CreateUserHandler creates a new User entity.
type CreateUserHandler struct {
	repo repository.UserRepository
	now  func() time.Time
}

// NewCreateUserHandler constructs a CreateUserHandler.
func NewCreateUserHandler(repo repository.UserRepository) *CreateUserHandler {
	return &CreateUserHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Handle validates email, creates a new User, and persists it.
func (h *CreateUserHandler) Handle(ctx context.Context, email string) (entity.User, error) {
	user, err := entity.NewUser(email, h.now())
	if err != nil {
		return entity.User{}, err
	}
	return h.repo.Create(ctx, user)
}
