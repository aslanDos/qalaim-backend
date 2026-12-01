package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// CreateItemCommand contains inputs for creating a catalog item.
type CreateItemCommand struct {
	UserID     uuid.UUID
	CategoryID *uuid.UUID
	Title      string
	URL        string
	PriceMinor *int64
	Currency   *string
	Store      string
	ImageURL   string
	Notes      string
}

// CreateItemHandler handles creation of user-owned catalog items.
type CreateItemHandler struct {
	items      repository.ItemRepository
	categories repository.CategoryRepository
	now        func() time.Time
}

// NewCreateItemHandler constructs a CreateItemHandler.
func NewCreateItemHandler(items repository.ItemRepository, categories repository.CategoryRepository) *CreateItemHandler {
	return &CreateItemHandler{
		items:      items,
		categories: categories,
		now:        time.Now,
	}
}

// Handle creates a new catalog item for the user.
func (h *CreateItemHandler) Handle(ctx context.Context, cmd CreateItemCommand) (entity.Item, error) {
	if cmd.CategoryID != nil {
		if _, err := h.categories.GetByID(ctx, *cmd.CategoryID, cmd.UserID); err != nil {
			return entity.Item{}, err
		}
	}

	item, err := entity.NewItem(entity.NewItemParams{
		UserID:     cmd.UserID,
		CategoryID: cmd.CategoryID,
		Title:      cmd.Title,
		URL:        cmd.URL,
		PriceMinor: cmd.PriceMinor,
		Currency:   cmd.Currency,
		Store:      cmd.Store,
		ImageURL:   cmd.ImageURL,
		Notes:      cmd.Notes,
	}, h.now())
	if err != nil {
		return entity.Item{}, err
	}

	return h.items.Create(ctx, item)
}
