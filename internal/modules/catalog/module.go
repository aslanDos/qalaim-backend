package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/catalog/application/command"
	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/application/query"
	cataloghttp "qalaim-backend/internal/modules/catalog/delivery/http"
	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
	"qalaim-backend/internal/modules/catalog/infrastructure/postgres"
	"qalaim-backend/internal/modules/catalog/infrastructure/preview"
)

// PublicItem is the cross-module projection of a catalog item.
type PublicItem struct {
	ID         uuid.UUID
	Title      string
	URL        string
	PriceMinor *int64
	Currency   *string
	Store      string
	ImageURL   string
	Notes      string
}

// Module wires the catalog module's repositories, use cases, public contract, and HTTP handler.
type Module struct {
	itemRepo    repository.ItemRepository
	getItem     *query.GetItemHandler
	HTTPHandler *cataloghttp.Handler
}

// NewModule constructs the catalog module using manual dependency injection.
func NewModule(pool *pgxpool.Pool, imageStorage port.ImageStorage, maxImageBytes int64) *Module {
	categoryRepo := postgres.NewCategoryRepository(pool)
	itemRepo := postgres.NewItemRepository(pool)

	createCategory := command.NewCreateCategoryHandler(categoryRepo)
	updateCategory := command.NewUpdateCategoryHandler(categoryRepo)
	deleteCategory := command.NewDeleteCategoryHandler(categoryRepo)
	getCategory := query.NewGetCategoryHandler(categoryRepo)
	listCategories := query.NewListCategoriesHandler(categoryRepo)

	createItem := command.NewCreateItemHandler(itemRepo, categoryRepo)
	updateItem := command.NewUpdateItemHandler(itemRepo, categoryRepo)
	deleteItem := command.NewDeleteItemHandler(itemRepo)
	getItem := query.NewGetItemHandler(itemRepo)
	listItems := query.NewListItemsHandler(itemRepo)
	uploadImage := command.NewUploadImageHandler(imageStorage, maxImageBytes)
	previewLink := query.NewPreviewLinkHandler(preview.NewFetcher())

	handler := cataloghttp.NewHandler(
		createCategory,
		updateCategory,
		deleteCategory,
		getCategory,
		listCategories,
		createItem,
		updateItem,
		deleteItem,
		getItem,
		listItems,
		uploadImage,
		previewLink,
	)

	return &Module{
		itemRepo:    itemRepo,
		getItem:     getItem,
		HTTPHandler: handler,
	}
}

// GetItemByID retrieves a single user-owned catalog item via the catalog public contract.
func (m *Module) GetItemByID(ctx context.Context, itemID, userID uuid.UUID) (PublicItem, error) {
	item, err := m.getItem.ByID(ctx, itemID, userID)
	if err != nil {
		return PublicItem{}, err
	}
	return toPublicItem(item), nil
}

// GetItemsByIDs retrieves multiple user-owned catalog items in a single batch query.
func (m *Module) GetItemsByIDs(ctx context.Context, userID uuid.UUID, itemIDs []uuid.UUID) ([]PublicItem, error) {
	items, err := m.itemRepo.GetByIDs(ctx, userID, itemIDs)
	if err != nil {
		return nil, err
	}
	out := make([]PublicItem, 0, len(items))
	for _, item := range items {
		out = append(out, toPublicItem(item))
	}
	return out, nil
}

func toPublicItem(item entity.Item) PublicItem {
	return PublicItem{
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
