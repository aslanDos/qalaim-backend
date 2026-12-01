package query

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

const (
	DefaultListLimit int32 = 20
	MaxListLimit     int32 = 100
)

// ListItemsQuery defines search, filtering, and pagination inputs for listing items.
type ListItemsQuery struct {
	UserID        uuid.UUID
	CategoryID    *uuid.UUID
	Uncategorized bool
	Store         *string
	Query         *string
	Limit         *int
	Offset        *int
}

// ListItemsResult contains the paginated items and applied pagination bounds.
type ListItemsResult struct {
	Items  []entity.Item
	Total  int64
	Limit  int
	Offset int
}

// ListItemsHandler handles searching, filtering, and paginating user-owned catalog items.
type ListItemsHandler struct {
	repo repository.ItemRepository
}

// NewListItemsHandler constructs a ListItemsHandler.
func NewListItemsHandler(repo repository.ItemRepository) *ListItemsHandler {
	return &ListItemsHandler{repo: repo}
}

// Handle validates filters and returns matching catalog items.
func (h *ListItemsHandler) Handle(ctx context.Context, q ListItemsQuery) (ListItemsResult, error) {
	if q.CategoryID != nil && q.Uncategorized {
		return ListItemsResult{}, domain.ErrInvalidFilter
	}

	limit := DefaultListLimit
	if q.Limit != nil {
		if *q.Limit < 1 || int32(*q.Limit) > MaxListLimit {
			return ListItemsResult{}, domain.ErrInvalidPagination
		}
		limit = int32(*q.Limit)
	}

	var offset int32
	if q.Offset != nil {
		if *q.Offset < 0 {
			return ListItemsResult{}, domain.ErrInvalidPagination
		}
		offset = int32(*q.Offset)
	}

	res, err := h.repo.List(ctx, repository.ItemFilter{
		UserID:        q.UserID,
		CategoryID:    q.CategoryID,
		Uncategorized: q.Uncategorized,
		Store:         normalizeOptionalFilter(q.Store),
		Query:         normalizeOptionalFilter(q.Query),
		Limit:         limit,
		Offset:        offset,
	})
	if err != nil {
		return ListItemsResult{}, err
	}

	return ListItemsResult{
		Items:  res.Items,
		Total:  res.Total,
		Limit:  int(limit),
		Offset: int(offset),
	}, nil
}

func normalizeOptionalFilter(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
