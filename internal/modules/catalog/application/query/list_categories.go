package query

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// ListCategoriesHandler handles listing all categories owned by a user.
type ListCategoriesHandler struct {
	repo repository.CategoryRepository
}

// NewListCategoriesHandler constructs a ListCategoriesHandler.
func NewListCategoriesHandler(repo repository.CategoryRepository) *ListCategoriesHandler {
	return &ListCategoriesHandler{repo: repo}
}

// ByUser returns all categories belonging to userID.
func (h *ListCategoriesHandler) ByUser(ctx context.Context, userID uuid.UUID) ([]entity.Category, error) {
	return h.repo.ListByUser(ctx, userID)
}
