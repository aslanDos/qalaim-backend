package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// UpdateItemCommand contains inputs for partially updating a catalog item.
type UpdateItemCommand struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	CategoryID    *uuid.UUID
	ClearCategory bool
	Title         *string
	URL           *string
	PriceMinor    *int64
	Currency      *string
	ClearPrice    bool
	Store         *string
	ImageURL      *string
	Notes         *string
}

// UpdateItemHandler handles partial updates to user-owned catalog items.
type UpdateItemHandler struct {
	items      repository.ItemRepository
	categories repository.CategoryRepository
	now        func() time.Time
}

// NewUpdateItemHandler constructs an UpdateItemHandler.
func NewUpdateItemHandler(items repository.ItemRepository, categories repository.CategoryRepository) *UpdateItemHandler {
	return &UpdateItemHandler{
		items:      items,
		categories: categories,
		now:        time.Now,
	}
}

// Handle updates an existing catalog item owned by the user.
func (h *UpdateItemHandler) Handle(ctx context.Context, cmd UpdateItemCommand) (entity.Item, error) {
	item, err := h.items.GetByID(ctx, cmd.ID, cmd.UserID)
	if err != nil {
		return entity.Item{}, err
	}

	if !cmd.ClearCategory && cmd.CategoryID != nil {
		if _, err := h.categories.GetByID(ctx, *cmd.CategoryID, cmd.UserID); err != nil {
			return entity.Item{}, err
		}
	}

	if err := item.Update(entity.UpdateItemParams{
		CategoryID:    cmd.CategoryID,
		ClearCategory: cmd.ClearCategory,
		Title:         cmd.Title,
		URL:           cmd.URL,
		PriceMinor:    cmd.PriceMinor,
		Currency:      cmd.Currency,
		ClearPrice:    cmd.ClearPrice,
		Store:         cmd.Store,
		ImageURL:      cmd.ImageURL,
		Notes:         cmd.Notes,
	}, h.now()); err != nil {
		return entity.Item{}, err
	}

	return h.items.Update(ctx, item)
}
