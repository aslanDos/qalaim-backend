package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/entity"
)

// WishlistRepository defines persistence operations for user-owned wishlists.
type WishlistRepository interface {
	Create(ctx context.Context, wishlist entity.Wishlist) (entity.Wishlist, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Wishlist, error)
	GetSharedByToken(ctx context.Context, token string) (entity.Wishlist, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.Wishlist, error)
	Update(ctx context.Context, wishlist entity.Wishlist) (entity.Wishlist, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

// WishlistItemRepository defines persistence operations for items inside wishlists.
type WishlistItemRepository interface {
	Add(ctx context.Context, item entity.WishlistItem) (entity.WishlistItem, error)
	GetByID(ctx context.Context, id, wishlistID, userID uuid.UUID) (entity.WishlistItem, error)
	GetSharedByID(ctx context.Context, id, wishlistID uuid.UUID) (entity.WishlistItem, error)
	ListByWishlist(ctx context.Context, wishlistID uuid.UUID) ([]entity.WishlistItem, error)
	Update(ctx context.Context, item entity.WishlistItem) (entity.WishlistItem, error)
	Reserve(ctx context.Context, id, wishlistID uuid.UUID, guestName, tokenHash string, now time.Time) (entity.WishlistItem, error)
	CancelReservation(ctx context.Context, id, wishlistID uuid.UUID, tokenHash string, now time.Time) (entity.WishlistItem, error)
	Delete(ctx context.Context, id, wishlistID, userID uuid.UUID) error
}
