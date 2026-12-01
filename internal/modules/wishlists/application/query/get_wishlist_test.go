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
	shared entity.Wishlist
}

func (s *stubWishlistRepo) Create(_ context.Context, w entity.Wishlist) (entity.Wishlist, error) {
	return w, nil
}
func (s *stubWishlistRepo) GetByID(_ context.Context, _, _ uuid.UUID) (entity.Wishlist, error) {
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
func (s *stubWishlistItemRepo) ListByWishlist(_ context.Context, _ uuid.UUID) ([]entity.WishlistItem, error) {
	return s.items, nil
}
func (s *stubWishlistItemRepo) Update(_ context.Context, i entity.WishlistItem) (entity.WishlistItem, error) {
	return i, nil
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

func TestGetWishlistHandler_ByShareToken(t *testing.T) {
	now := time.Now().UTC()
	ownerID := uuid.New()
	wishlistID := uuid.New()
	catalogID := uuid.New()
	token := "share-token-123"

	h := query.NewGetWishlistHandler(
		&stubWishlistRepo{
			shared: entity.Wishlist{
				ID:         wishlistID,
				UserID:     ownerID,
				Title:      "Vacation",
				IsShared:   true,
				ShareToken: &token,
				CreatedAt:  now,
				UpdatedAt:  now,
			},
		},
		&stubWishlistItemRepo{
			items: []entity.WishlistItem{
				{
					ID:            uuid.New(),
					WishlistID:    wishlistID,
					CatalogItemID: catalogID,
					Status:        entity.StatusWanted,
					Note:          "Carry-on size",
				},
			},
		},
		&stubCatalogReader{
			items: []port.CatalogItemSummary{
				{
					ID:    catalogID,
					Title: "Travel Backpack",
					Store: "Peak Design",
				},
			},
		},
	)

	_, err := h.ByShareToken(context.Background(), "   ")
	assert.ErrorIs(t, err, domain.ErrWishlistNotFound)

	_, err = h.ByShareToken(context.Background(), "wrong-token")
	assert.ErrorIs(t, err, domain.ErrWishlistNotFound)

	detail, err := h.ByShareToken(context.Background(), token)
	require.NoError(t, err)
	assert.Equal(t, "Vacation", detail.Wishlist.Title)
	require.Len(t, detail.Items, 1)
	assert.Equal(t, "Travel Backpack", detail.Items[0].Catalog.Title)
	assert.Equal(t, entity.StatusWanted, detail.Items[0].Entry.Status)
}
