package query

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// GetCategoryHandler handles retrieving a single user-owned category.
type GetCategoryHandler struct {
	repo repository.CategoryRepository
}

// NewGetCategoryHandler constructs a GetCategoryHandler.
func NewGetCategoryHandler(repo repository.CategoryRepository) *GetCategoryHandler {
	return &GetCategoryHandler{repo: repo}
}

// ByID returns a category owned by userID.
func (h *GetCategoryHandler) ByID(ctx context.Context, id, userID uuid.UUID) (entity.Category, error) {
	return h.repo.GetByID(ctx, id, userID)
}
