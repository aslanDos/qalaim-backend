package entity_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
)

func TestNewCategory(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	userID := uuid.New()

	cat, err := entity.NewCategory(userID, "  Footwear  ", "  Running shoes  ", now)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, cat.ID)
	assert.Equal(t, userID, cat.UserID)
	assert.Equal(t, "Footwear", cat.Name)
	assert.Equal(t, "Running shoes", cat.Description)
	assert.Equal(t, now, cat.CreatedAt)
	assert.Equal(t, now, cat.UpdatedAt)

	_, err = entity.NewCategory(userID, "   ", "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidCategoryName)

	_, err = entity.NewCategory(userID, strings.Repeat("a", 101), "", now)
	assert.ErrorIs(t, err, domain.ErrInvalidCategoryName)

	_, err = entity.NewCategory(userID, "Valid", strings.Repeat("a", 501), now)
	assert.ErrorIs(t, err, domain.ErrInvalidDescription)
}

func TestNewItemAndUpdate(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	userID := uuid.New()
	catID := uuid.New()
	price := int64(14999)
	curr := "usd"

	item, err := entity.NewItem(entity.NewItemParams{
		UserID:     userID,
		CategoryID: &catID,
		Title:      "  Pegasus 41  ",
		URL:        "https://example.com/pegasus-41",
		PriceMinor: &price,
		Currency:   &curr,
		Store:      "  Nike ",
		ImageURL:   "https://example.com/pegasus-41.jpg",
		Notes:      "  Wait for sale  ",
	}, now)
	require.NoError(t, err)
	assert.Equal(t, "Pegasus 41", item.Title)
	require.NotNil(t, item.PriceMinor)
	assert.Equal(t, int64(14999), *item.PriceMinor)
	require.NotNil(t, item.Currency)
	assert.Equal(t, "USD", *item.Currency)
	assert.Equal(t, "Nike", item.Store)
	assert.Equal(t, "Wait for sale", item.Notes)

	// Invalid URL
	_, err = entity.NewItem(entity.NewItemParams{
		UserID: userID,
		Title:  "Shoes",
		URL:    "ftp://example.com/file",
	}, now)
	assert.ErrorIs(t, err, domain.ErrInvalidURL)

	// Price without currency
	_, err = entity.NewItem(entity.NewItemParams{
		UserID:     userID,
		Title:      "Shoes",
		PriceMinor: &price,
	}, now)
	assert.ErrorIs(t, err, domain.ErrInvalidPrice)

	// Invalid currency
	badCurr := "US"
	_, err = entity.NewItem(entity.NewItemParams{
		UserID:     userID,
		Title:      "Shoes",
		PriceMinor: &price,
		Currency:   &badCurr,
	}, now)
	assert.ErrorIs(t, err, domain.ErrInvalidCurrency)

	// Partial update: clear category and clear price
	later := now.Add(time.Hour)
	newTitle := "Pegasus 41 GTX"
	err = item.Update(entity.UpdateItemParams{
		ClearCategory: true,
		ClearPrice:    true,
		Title:         &newTitle,
	}, later)
	require.NoError(t, err)
	assert.Nil(t, item.CategoryID)
	assert.Nil(t, item.PriceMinor)
	assert.Nil(t, item.Currency)
	assert.Equal(t, "Pegasus 41 GTX", item.Title)
	assert.Equal(t, later, item.UpdatedAt)
}
