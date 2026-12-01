package application

import (
	"sort"

	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
)

// CurrencyTotal holds wishlist amount breakdowns for a single ISO currency code.
type CurrencyTotal struct {
	Currency       string
	TotalMinor     int64
	WantedMinor    int64
	ReservedMinor  int64
	PurchasedMinor int64
}

// WishlistSummary holds progress counts and currency totals for a wishlist.
type WishlistSummary struct {
	TotalItems       int
	WantedCount      int
	ReservedCount    int
	PurchasedCount   int
	TotalsByCurrency []CurrencyTotal
}

// WishlistItemDetail combines a wishlist entry with its underlying catalog item summary.
type WishlistItemDetail struct {
	Entry   entity.WishlistItem
	Catalog port.CatalogItemSummary
}

// WishlistDetail combines a wishlist with its computed summary and resolved items.
type WishlistDetail struct {
	Wishlist entity.Wishlist
	Summary  WishlistSummary
	Items    []WishlistItemDetail
}

// ComputeSummary calculates progress counts and per-currency budget totals across items.
func ComputeSummary(items []WishlistItemDetail) WishlistSummary {
	summary := WishlistSummary{
		TotalItems:       len(items),
		TotalsByCurrency: []CurrencyTotal{},
	}

	byCurrency := make(map[string]*CurrencyTotal)
	for _, item := range items {
		switch item.Entry.Status {
		case entity.StatusWanted:
			summary.WantedCount++
		case entity.StatusReserved:
			summary.ReservedCount++
		case entity.StatusPurchased:
			summary.PurchasedCount++
		}

		if item.Catalog.PriceMinor == nil || item.Catalog.Currency == nil {
			continue
		}
		curr := *item.Catalog.Currency
		price := *item.Catalog.PriceMinor

		agg, ok := byCurrency[curr]
		if !ok {
			agg = &CurrencyTotal{Currency: curr}
			byCurrency[curr] = agg
		}
		agg.TotalMinor += price
		switch item.Entry.Status {
		case entity.StatusWanted:
			agg.WantedMinor += price
		case entity.StatusReserved:
			agg.ReservedMinor += price
		case entity.StatusPurchased:
			agg.PurchasedMinor += price
		}
	}

	if len(byCurrency) > 0 {
		currencies := make([]string, 0, len(byCurrency))
		for c := range byCurrency {
			currencies = append(currencies, c)
		}
		sort.Strings(currencies)
		for _, c := range currencies {
			summary.TotalsByCurrency = append(summary.TotalsByCurrency, *byCurrency[c])
		}
	}

	return summary
}
