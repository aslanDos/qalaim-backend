package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// UpdateWishlistCommand contains inputs for updating a wishlist.
type UpdateWishlistCommand struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	Title                 *string
	Description           *string
	HideReservedFromOwner *bool
}

// UpdateWishlistHandler handles partial updates to user-owned wishlists.
type UpdateWishlistHandler struct {
	repo repository.WishlistRepository
	now  func() time.Time
}

// NewUpdateWishlistHandler constructs an UpdateWishlistHandler.
func NewUpdateWishlistHandler(repo repository.WishlistRepository) *UpdateWishlistHandler {
	return &UpdateWishlistHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Handle updates an existing wishlist owned by the user.
func (h *UpdateWishlistHandler) Handle(ctx context.Context, cmd UpdateWishlistCommand) (entity.Wishlist, error) {
	wishlist, err := h.repo.GetByID(ctx, cmd.ID, cmd.UserID)
	if err != nil {
		return entity.Wishlist{}, err
	}

	if err := wishlist.Update(cmd.Title, cmd.Description, cmd.HideReservedFromOwner, h.now()); err != nil {
		return entity.Wishlist{}, err
	}

	return h.repo.Update(ctx, wishlist)
}
