package query

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// GetWishlistHandler handles retrieving a wishlist with its resolved catalog items.
type GetWishlistHandler struct {
	wishlists repository.WishlistRepository
	items     repository.WishlistItemRepository
	catalog   port.CatalogReader
}

// NewGetWishlistHandler constructs a GetWishlistHandler.
func NewGetWishlistHandler(
	wishlists repository.WishlistRepository,
	items repository.WishlistItemRepository,
	catalog port.CatalogReader,
) *GetWishlistHandler {
	return &GetWishlistHandler{
		wishlists: wishlists,
		items:     items,
		catalog:   catalog,
	}
}

// ByID returns a user-owned wishlist and all its resolved items.
func (h *GetWishlistHandler) ByID(ctx context.Context, id, userID uuid.UUID) (application.WishlistDetail, error) {
	wishlist, err := h.wishlists.GetByID(ctx, id, userID)
	if err != nil {
		return application.WishlistDetail{}, err
	}
	return h.resolveDetail(ctx, wishlist)
}

// ByShareToken returns a publicly shared wishlist and all its resolved items.
func (h *GetWishlistHandler) ByShareToken(ctx context.Context, token string) (application.WishlistDetail, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return application.WishlistDetail{}, domain.ErrWishlistNotFound
	}
	wishlist, err := h.wishlists.GetSharedByToken(ctx, trimmed)
	if err != nil {
		return application.WishlistDetail{}, err
	}
	return h.resolveDetail(ctx, wishlist)
}

func (h *GetWishlistHandler) resolveDetail(ctx context.Context, wishlist entity.Wishlist) (application.WishlistDetail, error) {
	entries, err := h.items.ListByWishlist(ctx, wishlist.ID)
	if err != nil {
		return application.WishlistDetail{}, err
	}

	if len(entries) == 0 {
		return application.WishlistDetail{
			Wishlist: wishlist,
			Items:    []application.WishlistItemDetail{},
		}, nil
	}

	catalogIDs := make([]uuid.UUID, 0, len(entries))
	for _, e := range entries {
		catalogIDs = append(catalogIDs, e.CatalogItemID)
	}

	summaries, err := h.catalog.GetItemsByIDs(ctx, wishlist.UserID, catalogIDs)
	if err != nil {
		return application.WishlistDetail{}, err
	}

	byID := make(map[uuid.UUID]port.CatalogItemSummary, len(summaries))
	for _, s := range summaries {
		byID[s.ID] = s
	}

	resolved := make([]application.WishlistItemDetail, 0, len(entries))
	for _, entry := range entries {
		summary, ok := byID[entry.CatalogItemID]
		if !ok {
			continue
		}
		resolved = append(resolved, application.WishlistItemDetail{
			Entry:   entry,
			Catalog: summary,
		})
	}

	return application.WishlistDetail{
		Wishlist: wishlist,
		Items:    resolved,
	}, nil
}
