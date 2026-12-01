package command

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// DeleteItemHandler handles deletion of user-owned catalog items.
type DeleteItemHandler struct {
	repo repository.ItemRepository
}

// NewDeleteItemHandler constructs a DeleteItemHandler.
func NewDeleteItemHandler(repo repository.ItemRepository) *DeleteItemHandler {
	return &DeleteItemHandler{repo: repo}
}

// Handle deletes a catalog item owned by the user.
func (h *DeleteItemHandler) Handle(ctx context.Context, id, userID uuid.UUID) error {
	return h.repo.Delete(ctx, id, userID)
}
