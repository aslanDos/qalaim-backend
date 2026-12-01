package query

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// GetItemHandler handles retrieving a single user-owned catalog item.
type GetItemHandler struct {
	repo repository.ItemRepository
}

// NewGetItemHandler constructs a GetItemHandler.
func NewGetItemHandler(repo repository.ItemRepository) *GetItemHandler {
	return &GetItemHandler{repo: repo}
}

// ByID returns a catalog item owned by userID.
func (h *GetItemHandler) ByID(ctx context.Context, id, userID uuid.UUID) (entity.Item, error) {
	return h.repo.GetByID(ctx, id, userID)
}
