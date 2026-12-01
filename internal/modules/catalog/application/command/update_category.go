package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// UpdateCategoryCommand contains inputs for updating a catalog category.
type UpdateCategoryCommand struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        *string
	Description *string
}

// UpdateCategoryHandler handles updates to user-owned catalog categories.
type UpdateCategoryHandler struct {
	repo repository.CategoryRepository
	now  func() time.Time
}

// NewUpdateCategoryHandler constructs an UpdateCategoryHandler.
func NewUpdateCategoryHandler(repo repository.CategoryRepository) *UpdateCategoryHandler {
	return &UpdateCategoryHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Handle updates an existing category owned by the user.
func (h *UpdateCategoryHandler) Handle(ctx context.Context, cmd UpdateCategoryCommand) (entity.Category, error) {
	category, err := h.repo.GetByID(ctx, cmd.ID, cmd.UserID)
	if err != nil {
		return entity.Category{}, err
	}

	if err := category.Update(cmd.Name, cmd.Description, h.now()); err != nil {
		return entity.Category{}, err
	}

	return h.repo.Update(ctx, category)
}
