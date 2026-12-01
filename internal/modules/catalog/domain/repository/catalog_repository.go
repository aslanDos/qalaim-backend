package repository

import (
	"context"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
)

// CategoryRepository defines persistence operations for user-owned catalog categories.
type CategoryRepository interface {
	Create(ctx context.Context, category entity.Category) (entity.Category, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Category, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.Category, error)
	Update(ctx context.Context, category entity.Category) (entity.Category, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

// ItemFilter defines search, filtering, and pagination parameters for listing catalog items.
type ItemFilter struct {
	UserID        uuid.UUID
	CategoryID    *uuid.UUID
	Uncategorized bool
	Store         *string
	Query         *string
	Limit         int32
	Offset        int32
}

// ItemListResult contains a page of catalog items along with the total matching count.
type ItemListResult struct {
	Items []entity.Item
	Total int64
}

// ItemRepository defines persistence operations for user-owned catalog items.
type ItemRepository interface {
	Create(ctx context.Context, item entity.Item) (entity.Item, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Item, error)
	GetByIDs(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]entity.Item, error)
	List(ctx context.Context, filter ItemFilter) (ItemListResult, error)
	Update(ctx context.Context, item entity.Item) (entity.Item, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}
