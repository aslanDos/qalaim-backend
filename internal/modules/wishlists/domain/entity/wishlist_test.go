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

	w, err := entity.NewWishlist(userID, "  Birthday Gifts  ", "  Ideas for December  ", true, now)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, w.ID)
	assert.Equal(t, "Birthday Gifts", w.Title)
	assert.Equal(t, "Ideas for December", w.Description)
	assert.True(t, w.HideReservedFromOwner)
	assert.False(t, w.IsShared)
	assert.Nil(t, w.ShareToken)

	// Invalid title / description
	_, err = entity.NewWishlist(userID, "   ", "", false, now)
	assert.ErrorIs(t, err, domain.ErrInvalidWishlistTitle)

	_, err = entity.NewWishlist(userID, strings.Repeat("a", 121), "", false, now)
	assert.ErrorIs(t, err, domain.ErrInvalidWishlistTitle)

	_, err = entity.NewWishlist(userID, "Valid", strings.Repeat("a", 501), false, now)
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

func TestNewWishlistItemPriorityAndMasking(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	wishlistID := uuid.New()
	catalogItemID := uuid.New()

	high := "HIGH"
	item, err := entity.NewWishlistItem(wishlistID, catalogItemID, nil, &high, "  Size M  ", now)
	require.NoError(t, err)
	assert.Equal(t, entity.StatusWanted, item.Status)
	assert.Equal(t, entity.PriorityHigh, item.Priority)
	assert.Equal(t, "Size M", item.Note)

	// Owner cannot set reserved status directly.
	reservedStatus := "reserved"
	_, err = entity.NewWishlistItem(wishlistID, catalogItemID, &reservedStatus, nil, "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidOwnerItemStatus)

	// Invalid priority.
	badPriority := "urgent"
	_, err = entity.NewWishlistItem(wishlistID, catalogItemID, nil, &badPriority, "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidItemPriority)

	// Surprise mode masking.
	tokenHash := "hash"
	item.Status = entity.StatusReserved
	item.ReservedByName = "Alex"
	item.ReservationTokenHash = &tokenHash
	item.ReservedAt = &now

	masked := item.MaskReservedForOwner()
	assert.Equal(t, entity.StatusWanted, masked.Status)
	assert.Empty(t, masked.ReservedByName)
	assert.Nil(t, masked.ReservationTokenHash)
	assert.Nil(t, masked.ReservedAt)

	// Owner update clears reservation fields.
	purchased := "PURCHASED"
	low := "low"
	newNote := "Bought on sale"
	require.NoError(t, item.Update(&purchased, &low, &newNote, now.Add(time.Hour)))
	assert.Equal(t, entity.StatusPurchased, item.Status)
	assert.Equal(t, entity.PriorityLow, item.Priority)
	assert.Equal(t, "Bought on sale", item.Note)
	assert.Empty(t, item.ReservedByName)
	assert.Nil(t, item.ReservedAt)
}
