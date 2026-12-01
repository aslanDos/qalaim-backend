package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// UpdateWishlistItemCommand contains inputs for updating an item inside a wishlist.
type UpdateWishlistItemCommand struct {
	ID         uuid.UUID
	WishlistID uuid.UUID
	UserID     uuid.UUID
	Status     *string
	Note       *string
}

// UpdateWishlistItemHandler handles updating status or note on a wishlist item.
type UpdateWishlistItemHandler struct {
	items   repository.WishlistItemRepository
	catalog port.CatalogReader
	now     func() time.Time
}

// NewUpdateWishlistItemHandler constructs an UpdateWishlistItemHandler.
func NewUpdateWishlistItemHandler(items repository.WishlistItemRepository, catalog port.CatalogReader) *UpdateWishlistItemHandler {
	return &UpdateWishlistItemHandler{
		items:   items,
		catalog: catalog,
		now:     time.Now,
	}
}

// Handle updates a wishlist item owned by the user and returns the resolved detail.
func (h *UpdateWishlistItemHandler) Handle(ctx context.Context, cmd UpdateWishlistItemCommand) (application.WishlistItemDetail, error) {
	entry, err := h.items.GetByID(ctx, cmd.ID, cmd.WishlistID, cmd.UserID)
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	if err := entry.Update(cmd.Status, cmd.Note, h.now()); err != nil {
		return application.WishlistItemDetail{}, err
	}

	updated, err := h.items.Update(ctx, entry)
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	catalogItem, err := h.catalog.GetItemByID(ctx, updated.CatalogItemID, cmd.UserID)
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	return application.WishlistItemDetail{
		Entry:   updated,
		Catalog: catalogItem,
	}, nil
}
