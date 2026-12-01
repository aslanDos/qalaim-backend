package application

import (
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
)

// WishlistItemDetail combines a wishlist entry with its underlying catalog item summary.
type WishlistItemDetail struct {
	Entry   entity.WishlistItem
	Catalog port.CatalogItemSummary
}

// WishlistDetail combines a wishlist with its resolved items.
type WishlistDetail struct {
	Wishlist entity.Wishlist
	Items    []WishlistItemDetail
}
