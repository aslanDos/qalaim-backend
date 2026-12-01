package catalog

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/catalog/application/command"
	"qalaim-backend/internal/modules/catalog/application/port"
	"qalaim-backend/internal/modules/catalog/application/query"
	cataloghttp "qalaim-backend/internal/modules/catalog/delivery/http"
	"qalaim-backend/internal/modules/catalog/infrastructure/postgres"
)

// Module wires the catalog module's repositories, use cases, and HTTP handler.
type Module struct {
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
	)

	return &Module{
		HTTPHandler: handler,
	}
}
