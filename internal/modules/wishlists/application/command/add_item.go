package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// AddWishlistItemCommand contains inputs for adding a catalog item to a wishlist.
type AddWishlistItemCommand struct {
	WishlistID    uuid.UUID
	UserID        uuid.UUID
	CatalogItemID uuid.UUID
	Status        *string
	Priority      *string
	Note          string
}

// AddWishlistItemHandler handles adding catalog items to a user's wishlist.
type AddWishlistItemHandler struct {
	wishlists repository.WishlistRepository
	items     repository.WishlistItemRepository
	catalog   port.CatalogReader
	now       func() time.Time
}

// NewAddWishlistItemHandler constructs an AddWishlistItemHandler.
func NewAddWishlistItemHandler(
	wishlists repository.WishlistRepository,
	items repository.WishlistItemRepository,
	catalog port.CatalogReader,
) *AddWishlistItemHandler {
	return &AddWishlistItemHandler{
		wishlists: wishlists,
		items:     items,
		catalog:   catalog,
		now:       time.Now,
	}
}

// Handle validates wishlist and catalog item ownership, then adds the item to the wishlist.
func (h *AddWishlistItemHandler) Handle(ctx context.Context, cmd AddWishlistItemCommand) (application.WishlistItemDetail, error) {
	if _, err := h.wishlists.GetByID(ctx, cmd.WishlistID, cmd.UserID); err != nil {
		return application.WishlistItemDetail{}, err
	}

	catalogItem, err := h.catalog.GetItemByID(ctx, cmd.CatalogItemID, cmd.UserID)
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	entry, err := entity.NewWishlistItem(cmd.WishlistID, cmd.CatalogItemID, cmd.Status, cmd.Priority, cmd.Note, h.now())
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	saved, err := h.items.Add(ctx, entry)
	if err != nil {
		return application.WishlistItemDetail{}, err
	}

	return application.WishlistItemDetail{
		Entry:   saved,
		Catalog: catalogItem,
	}, nil
}
