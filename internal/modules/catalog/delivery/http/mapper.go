package http

import (
	"context"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

func toCatalogCategory(c entity.Category) generated.CatalogCategory {
	return generated.CatalogCategory{
		Id:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func toCatalogItem(i entity.Item) generated.CatalogItem {
	return generated.CatalogItem{
		Id:         i.ID,
		CategoryId: i.CategoryID,
		Title:      i.Title,
		Url:        i.URL,
		PriceMinor: i.PriceMinor,
		Currency:   i.Currency,
		Store:      i.Store,
		ImageUrl:   i.ImageURL,
		Notes:      i.Notes,
		CreatedAt:  i.CreatedAt,
		UpdatedAt:  i.UpdatedAt,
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
