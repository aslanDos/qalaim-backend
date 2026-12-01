package infrastructure

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog"
	catalogdomain "qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain"
)

// CatalogAdapter adapts the catalog module's public contract to wishlists/application/port.CatalogReader.
type CatalogAdapter struct {
	mod *catalog.Module
}

// NewCatalogAdapter constructs a CatalogAdapter.
func NewCatalogAdapter(mod *catalog.Module) *CatalogAdapter {
	return &CatalogAdapter{mod: mod}
}

func (a *CatalogAdapter) GetItemByID(ctx context.Context, itemID, userID uuid.UUID) (port.CatalogItemSummary, error) {
	item, err := a.mod.GetItemByID(ctx, itemID, userID)
	if err != nil {
		if errors.Is(err, catalogdomain.ErrItemNotFound) {
			return port.CatalogItemSummary{}, domain.ErrCatalogItemNotFound
		}
		return port.CatalogItemSummary{}, err
	}
	return toSummary(item), nil
}

func (a *CatalogAdapter) GetItemsByIDs(ctx context.Context, userID uuid.UUID, itemIDs []uuid.UUID) ([]port.CatalogItemSummary, error) {
	items, err := a.mod.GetItemsByIDs(ctx, userID, itemIDs)
	if err != nil {
		return nil, err
	}
	out := make([]port.CatalogItemSummary, 0, len(items))
	for _, item := range items {
		out = append(out, toSummary(item))
	}
	return out, nil
}

func toSummary(item catalog.PublicItem) port.CatalogItemSummary {
	return port.CatalogItemSummary{
		ID:         item.ID,
		Title:      item.Title,
		URL:        item.URL,
		PriceMinor: item.PriceMinor,
		Currency:   item.Currency,
		Store:      item.Store,
		ImageURL:   item.ImageURL,
		Notes:      item.Notes,
	}
}
