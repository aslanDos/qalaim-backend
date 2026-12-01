package command

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// DeleteWishlistHandler handles deletion of user-owned wishlists.
type DeleteWishlistHandler struct {
	repo repository.WishlistRepository
}

// NewDeleteWishlistHandler constructs a DeleteWishlistHandler.
func NewDeleteWishlistHandler(repo repository.WishlistRepository) *DeleteWishlistHandler {
	return &DeleteWishlistHandler{repo: repo}
}

// Handle deletes a wishlist owned by the user.
func (h *DeleteWishlistHandler) Handle(ctx context.Context, id, userID uuid.UUID) error {
	return h.repo.Delete(ctx, id, userID)
}
