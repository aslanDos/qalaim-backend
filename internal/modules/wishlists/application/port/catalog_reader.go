package port

import (
	"context"

	"github.com/google/uuid"
)

// CatalogItemSummary is the read-only catalog item projection needed by wishlists.
type CatalogItemSummary struct {
	ID         uuid.UUID
	Title      string
	URL        string
	PriceMinor *int64
	Currency   *string
	Store      string
	ImageURL   string
	Notes      string
}

// CatalogReader is the cross-module contract used by wishlists to read user catalog items.
type CatalogReader interface {
	GetItemByID(ctx context.Context, itemID, userID uuid.UUID) (CatalogItemSummary, error)
	GetItemsByIDs(ctx context.Context, userID uuid.UUID, itemIDs []uuid.UUID) ([]CatalogItemSummary, error)
}
