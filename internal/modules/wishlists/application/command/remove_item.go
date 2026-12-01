package command

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// RemoveWishlistItemHandler handles removing an item from a user-owned wishlist.
type RemoveWishlistItemHandler struct {
	items repository.WishlistItemRepository
}

// NewRemoveWishlistItemHandler constructs a RemoveWishlistItemHandler.
func NewRemoveWishlistItemHandler(items repository.WishlistItemRepository) *RemoveWishlistItemHandler {
	return &RemoveWishlistItemHandler{items: items}
}

// Handle removes a wishlist item owned by the user.
func (h *RemoveWishlistItemHandler) Handle(ctx context.Context, id, wishlistID, userID uuid.UUID) error {
	return h.items.Delete(ctx, id, wishlistID, userID)
}
