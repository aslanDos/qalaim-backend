package http

import (
	"context"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

func toWishlist(w entity.Wishlist) generated.Wishlist {
	return generated.Wishlist{
		Id:          w.ID,
		Title:       w.Title,
		Description: w.Description,
		IsShared:    w.IsShared,
		ShareToken:  w.ShareToken,
		ItemCount:   w.ItemCount,
		CreatedAt:   w.CreatedAt,
		UpdatedAt:   w.UpdatedAt,
	}
}

func toWishlistItem(d application.WishlistItemDetail) generated.WishlistItem {
	return generated.WishlistItem{
		Id:            d.Entry.ID,
		WishlistId:    d.Entry.WishlistID,
		CatalogItemId: d.Entry.CatalogItemID,
		Status:        generated.WishlistItemStatus(d.Entry.Status),
		Note:          d.Entry.Note,
		Item: generated.WishlistCatalogItemSummary{
			Id:         d.Catalog.ID,
			Title:      d.Catalog.Title,
			Url:        d.Catalog.URL,
			PriceMinor: d.Catalog.PriceMinor,
			Currency:   d.Catalog.Currency,
			Store:      d.Catalog.Store,
			ImageUrl:   d.Catalog.ImageURL,
			Notes:      d.Catalog.Notes,
		},
		CreatedAt: d.Entry.CreatedAt,
		UpdatedAt: d.Entry.UpdatedAt,
	}
}

func toWishlistItems(items []application.WishlistItemDetail) []generated.WishlistItem {
	out := make([]generated.WishlistItem, 0, len(items))
	for _, item := range items {
		out = append(out, toWishlistItem(item))
	}
	return out
}

func toWishlistDetail(d application.WishlistDetail) generated.WishlistDetail {
	return generated.WishlistDetail{
		Id:          d.Wishlist.ID,
		Title:       d.Wishlist.Title,
		Description: d.Wishlist.Description,
		IsShared:    d.Wishlist.IsShared,
		ShareToken:  d.Wishlist.ShareToken,
		Items:       toWishlistItems(d.Items),
		CreatedAt:   d.Wishlist.CreatedAt,
		UpdatedAt:   d.Wishlist.UpdatedAt,
	}
}

func toSharedWishlist(d application.WishlistDetail) generated.SharedWishlistResponse {
	return generated.SharedWishlistResponse{
		Id:          d.Wishlist.ID,
		Title:       d.Wishlist.Title,
		Description: d.Wishlist.Description,
		Items:       toWishlistItems(d.Items),
		CreatedAt:   d.Wishlist.CreatedAt,
		UpdatedAt:   d.Wishlist.UpdatedAt,
	}
}

func toProblemDetails(ctx context.Context, p problem.Problem) generated.ProblemDetails {
	return generated.ProblemDetails{
		Type:      p.Type,
		Title:     p.Title,
		Status:    p.Status,
		Detail:    p.Detail,
		Code:      p.Code,
		RequestId: reqIDPtr(ctx),
	}
}

func reqIDPtr(ctx context.Context) *string {
	reqID := middleware.RequestIDFromContext(ctx)
	if reqID == "" {
		return nil
	}
	return &reqID
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func statusPtrToStringPtr(s *generated.WishlistItemStatus) *string {
	if s == nil {
		return nil
	}
	v := string(*s)
	return &v
}
