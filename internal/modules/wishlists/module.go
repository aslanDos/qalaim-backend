package wishlists

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/catalog"
	"qalaim-backend/internal/modules/wishlists/application/command"
	"qalaim-backend/internal/modules/wishlists/application/query"
	wishlistshttp "qalaim-backend/internal/modules/wishlists/delivery/http"
	"qalaim-backend/internal/modules/wishlists/infrastructure"
	"qalaim-backend/internal/modules/wishlists/infrastructure/postgres"
)

// Module wires the wishlists module's repositories, cross-module adapters, use cases, and HTTP handler.
type Module struct {
	HTTPHandler *wishlistshttp.Handler
}

// NewModule constructs the wishlists module using manual dependency injection.
func NewModule(pool *pgxpool.Pool, catalogMod *catalog.Module) *Module {
	wishlistRepo := postgres.NewWishlistRepository(pool)
	wishlistItemRepo := postgres.NewWishlistItemRepository(pool)
	catalogAdapter := infrastructure.NewCatalogAdapter(catalogMod)

	createWishlist := command.NewCreateWishlistHandler(wishlistRepo)
	updateWishlist := command.NewUpdateWishlistHandler(wishlistRepo)
	deleteWishlist := command.NewDeleteWishlistHandler(wishlistRepo)
	shareWishlist := command.NewShareWishlistHandler(wishlistRepo)
	addItem := command.NewAddWishlistItemHandler(wishlistRepo, wishlistItemRepo, catalogAdapter)
	updateItem := command.NewUpdateWishlistItemHandler(wishlistRepo, wishlistItemRepo, catalogAdapter)
	removeItem := command.NewRemoveWishlistItemHandler(wishlistItemRepo)
	reserveItem := command.NewReserveWishlistItemHandler(wishlistRepo, wishlistItemRepo, catalogAdapter)
	listWishlists := query.NewListWishlistsHandler(wishlistRepo)
	getWishlist := query.NewGetWishlistHandler(wishlistRepo, wishlistItemRepo, catalogAdapter)

	handler := wishlistshttp.NewHandler(
		createWishlist,
		updateWishlist,
		deleteWishlist,
		shareWishlist,
		addItem,
		updateItem,
		removeItem,
		reserveItem,
		listWishlists,
		getWishlist,
	)

	return &Module{
		HTTPHandler: handler,
	}
}
