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
		Id:                    w.ID,
		Title:                 w.Title,
		Description:           w.Description,
		IsShared:              w.IsShared,
		ShareToken:            w.ShareToken,
		HideReservedFromOwner: w.HideReservedFromOwner,
		ItemCount:             w.ItemCount,
		CreatedAt:             w.CreatedAt,
		UpdatedAt:             w.UpdatedAt,
	}
}

func toWishlistItem(d application.WishlistItemDetail) generated.WishlistItem {
	return generated.WishlistItem{
		Id:             d.Entry.ID,
		WishlistId:     d.Entry.WishlistID,
		CatalogItemId:  d.Entry.CatalogItemID,
		Status:         generated.WishlistItemStatus(d.Entry.Status),
		Priority:       generated.WishlistItemPriority(d.Entry.Priority),
		Note:           d.Entry.Note,
		ReservedByName: d.Entry.ReservedByName,
		ReservedAt:     d.Entry.ReservedAt,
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

func toWishlistSummary(s application.WishlistSummary) generated.WishlistSummary {
	totals := make([]generated.WishlistCurrencyTotal, 0, len(s.TotalsByCurrency))
	for _, t := range s.TotalsByCurrency {
		totals = append(totals, generated.WishlistCurrencyTotal{
			Currency:       t.Currency,
			TotalMinor:     t.TotalMinor,
			WantedMinor:    t.WantedMinor,
			ReservedMinor:  t.ReservedMinor,
			PurchasedMinor: t.PurchasedMinor,
		})
	}
	return generated.WishlistSummary{
		TotalItems:       s.TotalItems,
		WantedCount:      s.WantedCount,
		ReservedCount:    s.ReservedCount,
		PurchasedCount:   s.PurchasedCount,
		TotalsByCurrency: totals,
	}
}

func toWishlistDetail(d application.WishlistDetail) generated.WishlistDetail {
	return generated.WishlistDetail{
		Id:                    d.Wishlist.ID,
		Title:                 d.Wishlist.Title,
		Description:           d.Wishlist.Description,
		IsShared:              d.Wishlist.IsShared,
		ShareToken:            d.Wishlist.ShareToken,
		HideReservedFromOwner: d.Wishlist.HideReservedFromOwner,
		Summary:               toWishlistSummary(d.Summary),
		Items:                 toWishlistItems(d.Items),
		CreatedAt:             d.Wishlist.CreatedAt,
		UpdatedAt:             d.Wishlist.UpdatedAt,
	}
}

func toSharedWishlist(d application.WishlistDetail) generated.SharedWishlistResponse {
	return generated.SharedWishlistResponse{
		Id:          d.Wishlist.ID,
		Title:       d.Wishlist.Title,
		Description: d.Wishlist.Description,
		Summary:     toWishlistSummary(d.Summary),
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

func derefBool(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

func statusPtrToStringPtr(s *generated.WishlistItemStatus) *string {
	if s == nil {
		return nil
	}
	v := string(*s)
	return &v
}

func priorityPtrToStringPtr(p *generated.WishlistItemPriority) *string {
	if p == nil {
		return nil
	}
	v := string(*p)
	return &v
}

func sortPtrToStringPtr(s *generated.GetWishlistParamsSort) *string {
	if s == nil {
		return nil
	}
	v := string(*s)
	return &v
}
