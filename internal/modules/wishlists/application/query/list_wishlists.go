package query

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// ListWishlistsHandler handles listing all wishlists owned by a user.
type ListWishlistsHandler struct {
	repo repository.WishlistRepository
}

// NewListWishlistsHandler constructs a ListWishlistsHandler.
func NewListWishlistsHandler(repo repository.WishlistRepository) *ListWishlistsHandler {
	return &ListWishlistsHandler{repo: repo}
}

// ByUser returns all wishlists belonging to userID.
func (h *ListWishlistsHandler) ByUser(ctx context.Context, userID uuid.UUID) ([]entity.Wishlist, error) {
	return h.repo.ListByUser(ctx, userID)
}
