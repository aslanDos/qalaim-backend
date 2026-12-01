package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// CreateWishlistCommand contains inputs for creating a wishlist.
type CreateWishlistCommand struct {
	UserID                uuid.UUID
	Title                 string
	Description           string
	HideReservedFromOwner bool
}

// CreateWishlistHandler handles creation of user-owned wishlists.
type CreateWishlistHandler struct {
	repo repository.WishlistRepository
	now  func() time.Time
}

// NewCreateWishlistHandler constructs a CreateWishlistHandler.
func NewCreateWishlistHandler(repo repository.WishlistRepository) *CreateWishlistHandler {
	return &CreateWishlistHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Handle creates a new wishlist for the user.
func (h *CreateWishlistHandler) Handle(ctx context.Context, cmd CreateWishlistCommand) (entity.Wishlist, error) {
	wishlist, err := entity.NewWishlist(cmd.UserID, cmd.Title, cmd.Description, cmd.HideReservedFromOwner, h.now())
	if err != nil {
		return entity.Wishlist{}, err
	}
	return h.repo.Create(ctx, wishlist)
}
