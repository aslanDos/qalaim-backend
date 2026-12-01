package query

import (
	"context"
	"sort"
	"strings"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

// WishlistViewOptions controls filtering and sorting when viewing a wishlist.
type WishlistViewOptions struct {
	Status *string
	Sort   *string
}

// GetWishlistHandler handles retrieving a wishlist with its summary and resolved catalog items.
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

// ByID returns a user-owned wishlist, its summary, and filtered/sorted items (respecting surprise mode).
func (h *GetWishlistHandler) ByID(ctx context.Context, id, userID uuid.UUID, opts WishlistViewOptions) (application.WishlistDetail, error) {
	statusFilter, sortMode, err := parseViewOptions(opts)
	if err != nil {
		return application.WishlistDetail{}, err
	}

	wishlist, err := h.wishlists.GetByID(ctx, id, userID)
	if err != nil {
		return application.WishlistDetail{}, err
	}

	return h.resolveDetail(ctx, wishlist, wishlist.HideReservedFromOwner, statusFilter, sortMode)
}

// ByShareToken returns a publicly shared wishlist, its summary, and items (always showing reserved status to guests).
func (h *GetWishlistHandler) ByShareToken(ctx context.Context, token string) (application.WishlistDetail, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return application.WishlistDetail{}, domain.ErrWishlistNotFound
	}
	wishlist, err := h.wishlists.GetSharedByToken(ctx, trimmed)
	if err != nil {
		return application.WishlistDetail{}, err
	}
	return h.resolveDetail(ctx, wishlist, false, nil, "newest")
}

func (h *GetWishlistHandler) resolveDetail(
	ctx context.Context,
	wishlist entity.Wishlist,
	maskReserved bool,
	statusFilter *entity.ItemStatus,
	sortMode string,
) (application.WishlistDetail, error) {
	entries, err := h.items.ListByWishlist(ctx, wishlist.ID)
	if err != nil {
		return application.WishlistDetail{}, err
	}

	if len(entries) == 0 {
		return application.WishlistDetail{
			Wishlist: wishlist,
			Summary:  application.ComputeSummary(nil),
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

	allItems := make([]application.WishlistItemDetail, 0, len(entries))
	for _, entry := range entries {
		summary, ok := byID[entry.CatalogItemID]
		if !ok {
			continue
		}
		if maskReserved {
			entry = entry.MaskReservedForOwner()
		}
		allItems = append(allItems, application.WishlistItemDetail{
			Entry:   entry,
			Catalog: summary,
		})
	}

	// Summary is always computed across the full wishlist before applying status filtering.
	overallSummary := application.ComputeSummary(allItems)

	filtered := make([]application.WishlistItemDetail, 0, len(allItems))
	for _, item := range allItems {
		if statusFilter != nil && item.Entry.Status != *statusFilter {
			continue
		}
		filtered = append(filtered, item)
	}

	if sortMode == "priority" {
		sort.SliceStable(filtered, func(i, j int) bool {
			return filtered[i].Entry.Priority.Rank() < filtered[j].Entry.Priority.Rank()
		})
	}

	return application.WishlistDetail{
		Wishlist: wishlist,
		Summary:  overallSummary,
		Items:    filtered,
	}, nil
}

func parseViewOptions(opts WishlistViewOptions) (*entity.ItemStatus, string, error) {
	var statusFilter *entity.ItemStatus
	if opts.Status != nil {
		parsed, err := entity.ParseItemStatus(*opts.Status)
		if err != nil {
			return nil, "", err
		}
		statusFilter = &parsed
	}

	sortMode := "newest"
	if opts.Sort != nil {
		switch strings.ToLower(strings.TrimSpace(*opts.Sort)) {
		case "", "newest":
			sortMode = "newest"
		case "priority":
			sortMode = "priority"
		default:
			return nil, "", domain.ErrInvalidSort
		}
	}

	return statusFilter, sortMode, nil
}
