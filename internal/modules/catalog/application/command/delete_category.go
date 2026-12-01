package command

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// DeleteCategoryHandler handles deletion of user-owned catalog categories.
type DeleteCategoryHandler struct {
	repo repository.CategoryRepository
}

// NewDeleteCategoryHandler constructs a DeleteCategoryHandler.
func NewDeleteCategoryHandler(repo repository.CategoryRepository) *DeleteCategoryHandler {
	return &DeleteCategoryHandler{repo: repo}
}

// Handle deletes a category owned by the user.
func (h *DeleteCategoryHandler) Handle(ctx context.Context, id, userID uuid.UUID) error {
	return h.repo.Delete(ctx, id, userID)
}
