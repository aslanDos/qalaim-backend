package query_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/application/query"
	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
)

type stubWishlistRepo struct {
	owned  entity.Wishlist
	shared entity.Wishlist
}

func (s *stubWishlistRepo) Create(_ context.Context, w entity.Wishlist) (entity.Wishlist, error) {
	return w, nil
}
func (s *stubWishlistRepo) GetByID(_ context.Context, id, userID uuid.UUID) (entity.Wishlist, error) {
	if s.owned.ID == id && s.owned.UserID == userID {
		return s.owned, nil
	}
	return entity.Wishlist{}, domain.ErrWishlistNotFound
}
func (s *stubWishlistRepo) GetSharedByToken(_ context.Context, token string) (entity.Wishlist, error) {
	if s.shared.IsShared && s.shared.ShareToken != nil && *s.shared.ShareToken == token {
		return s.shared, nil
	}
	return entity.Wishlist{}, domain.ErrWishlistNotFound
}
func (s *stubWishlistRepo) ListByUser(_ context.Context, _ uuid.UUID) ([]entity.Wishlist, error) {
	return nil, nil
}
func (s *stubWishlistRepo) Update(_ context.Context, w entity.Wishlist) (entity.Wishlist, error) {
	return w, nil
}
func (s *stubWishlistRepo) Delete(_ context.Context, _, _ uuid.UUID) error {
	return nil
}

type stubWishlistItemRepo struct {
	items []entity.WishlistItem
}

func (s *stubWishlistItemRepo) Add(_ context.Context, i entity.WishlistItem) (entity.WishlistItem, error) {
	return i, nil
}
func (s *stubWishlistItemRepo) GetByID(_ context.Context, _, _, _ uuid.UUID) (entity.WishlistItem, error) {
	return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
}
func (s *stubWishlistItemRepo) GetSharedByID(_ context.Context, _, _ uuid.UUID) (entity.WishlistItem, error) {
	return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
}
func (s *stubWishlistItemRepo) ListByWishlist(_ context.Context, _ uuid.UUID) ([]entity.WishlistItem, error) {
	return s.items, nil
}
func (s *stubWishlistItemRepo) Update(_ context.Context, i entity.WishlistItem) (entity.WishlistItem, error) {
	return i, nil
}
func (s *stubWishlistItemRepo) Reserve(_ context.Context, _, _ uuid.UUID, _, _ string, _ time.Time) (entity.WishlistItem, error) {
	return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
}
func (s *stubWishlistItemRepo) CancelReservation(_ context.Context, _, _ uuid.UUID, _ string, _ time.Time) (entity.WishlistItem, error) {
	return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
}
func (s *stubWishlistItemRepo) Delete(_ context.Context, _, _, _ uuid.UUID) error {
	return nil
}

type stubCatalogReader struct {
	items []port.CatalogItemSummary
}

func (s *stubCatalogReader) GetItemByID(_ context.Context, _, _ uuid.UUID) (port.CatalogItemSummary, error) {
	return port.CatalogItemSummary{}, domain.ErrCatalogItemNotFound
}
func (s *stubCatalogReader) GetItemsByIDs(_ context.Context, _ uuid.UUID, _ []uuid.UUID) ([]port.CatalogItemSummary, error) {
	return s.items, nil
}

func TestGetWishlistHandler_SummaryPriorityAndSurpriseMode(t *testing.T) {
	now := time.Now().UTC()
	ownerID := uuid.New()
	wishlistID := uuid.New()
	cat1 := uuid.New()
	cat2 := uuid.New()
	cat3 := uuid.New()
	token := "share-token-123"
	kzt := "KZT"
	usd := "USD"
	p1 := int64(100000)
	p2 := int64(250000)
	p3 := int64(14000)

	wl := entity.Wishlist{
		ID:                    wishlistID,
		UserID:                ownerID,
		Title:                 "Vacation",
		IsShared:              true,
		ShareToken:            &token,
		HideReservedFromOwner: true,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	h := query.NewGetWishlistHandler(
		&stubWishlistRepo{owned: wl, shared: wl},
		&stubWishlistItemRepo{
			items: []entity.WishlistItem{
				{
					ID:            uuid.New(),
					WishlistID:    wishlistID,
					CatalogItemID: cat1,
					Status:        entity.StatusWanted,
					Priority:      entity.PriorityLow,
				},
				{
					ID:             uuid.New(),
					WishlistID:     wishlistID,
					CatalogItemID:  cat2,
					Status:         entity.StatusReserved,
					Priority:       entity.PriorityHigh,
					ReservedByName: "Alex",
					ReservedAt:     &now,
				},
				{
					ID:            uuid.New(),
					WishlistID:    wishlistID,
					CatalogItemID: cat3,
					Status:        entity.StatusPurchased,
					Priority:      entity.PriorityNormal,
				},
			},
		},
		&stubCatalogReader{
			items: []port.CatalogItemSummary{
				{ID: cat1, Title: "Luggage Tag", PriceMinor: &p1, Currency: &kzt},
				{ID: cat2, Title: "Backpack", PriceMinor: &p2, Currency: &kzt},
				{ID: cat3, Title: "Shoes", PriceMinor: &p3, Currency: &usd},
			},
		},
	)

	// Shared view sees reserved item and reserved totals.
	sharedDetail, err := h.ByShareToken(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, 3, sharedDetail.Summary.TotalItems)
	assert.Equal(t, 1, sharedDetail.Summary.WantedCount)
	assert.Equal(t, 1, sharedDetail.Summary.ReservedCount)
	assert.Equal(t, 1, sharedDetail.Summary.PurchasedCount)
	require.Len(t, sharedDetail.Summary.TotalsByCurrency, 2)
	assert.Equal(t, "KZT", sharedDetail.Summary.TotalsByCurrency[0].Currency)
	assert.Equal(t, int64(350000), sharedDetail.Summary.TotalsByCurrency[0].TotalMinor)
	assert.Equal(t, int64(250000), sharedDetail.Summary.TotalsByCurrency[0].ReservedMinor)
	assert.Equal(t, "USD", sharedDetail.Summary.TotalsByCurrency[1].Currency)
	assert.Equal(t, int64(14000), sharedDetail.Summary.TotalsByCurrency[1].PurchasedMinor)

	// Owner view with HideReservedFromOwner=true masks reserved item into wanted and sorts by priority.
	sortByPriority := "priority"
	ownerDetail, err := h.ByID(context.Background(), wishlistID, ownerID, query.WishlistViewOptions{
		Sort: &sortByPriority,
	})
	require.NoError(t, err)
	assert.Equal(t, 2, ownerDetail.Summary.WantedCount)
	assert.Equal(t, 0, ownerDetail.Summary.ReservedCount)
	assert.Equal(t, 1, ownerDetail.Summary.PurchasedCount)
	require.Len(t, ownerDetail.Items, 3)
	assert.Equal(t, entity.PriorityHigh, ownerDetail.Items[0].Entry.Priority)
	assert.Equal(t, entity.StatusWanted, ownerDetail.Items[0].Entry.Status)
	assert.Empty(t, ownerDetail.Items[0].Entry.ReservedByName)
	assert.Equal(t, entity.PriorityNormal, ownerDetail.Items[1].Entry.Priority)
	assert.Equal(t, entity.PriorityLow, ownerDetail.Items[2].Entry.Priority)
}
