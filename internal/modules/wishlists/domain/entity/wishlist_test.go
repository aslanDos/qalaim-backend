package entity_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
)

func TestNewWishlistAndSharing(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	userID := uuid.New()

	w, err := entity.NewWishlist(userID, "  Birthday Gifts  ", "  Ideas for December  ", now)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, w.ID)
	assert.Equal(t, "Birthday Gifts", w.Title)
	assert.Equal(t, "Ideas for December", w.Description)
	assert.False(t, w.IsShared)
	assert.Nil(t, w.ShareToken)

	// Invalid title / description
	_, err = entity.NewWishlist(userID, "   ", "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidWishlistTitle)

	_, err = entity.NewWishlist(userID, strings.Repeat("a", 121), "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidWishlistTitle)

	_, err = entity.NewWishlist(userID, "Valid", strings.Repeat("a", 501), now)
	assert.ErrorIs(t, err, domain.ErrInvalidDescription)

	// Sharing lifecycle
	assert.ErrorIs(t, w.EnableShare("   ", now), domain.ErrInvalidShareToken)
	require.NoError(t, w.EnableShare("abc123token", now.Add(time.Minute)))
	assert.True(t, w.IsShared)
	require.NotNil(t, w.ShareToken)
	assert.Equal(t, "abc123token", *w.ShareToken)

	w.DisableShare(now.Add(2 * time.Minute))
	assert.False(t, w.IsShared)
	assert.Nil(t, w.ShareToken)
}

func TestNewWishlistItemAndUpdate(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	wishlistID := uuid.New()
	catalogItemID := uuid.New()

	item, err := entity.NewWishlistItem(wishlistID, catalogItemID, nil, "  Size M  ", now)
	require.NoError(t, err)
	assert.Equal(t, entity.StatusWanted, item.Status)
	assert.Equal(t, "Size M", item.Note)

	badStatus := "archived"
	_, err = entity.NewWishlistItem(wishlistID, catalogItemID, &badStatus, "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidItemStatus)

	purchased := "PURCHASED"
	newNote := "Bought on sale"
	require.NoError(t, item.Update(&purchased, &newNote, now.Add(time.Hour)))
	assert.Equal(t, entity.StatusPurchased, item.Status)
	assert.Equal(t, "Bought on sale", item.Note)
}
