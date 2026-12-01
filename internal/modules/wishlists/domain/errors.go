package domain

import "errors"

var (
	ErrWishlistNotFound          = errors.New("wishlist not found")
	ErrWishlistAlreadyExists     = errors.New("wishlist with this title already exists")
	ErrInvalidWishlistTitle      = errors.New("wishlist title must be between 1 and 120 characters")
	ErrInvalidDescription        = errors.New("description must not exceed 500 characters")
	ErrWishlistItemNotFound      = errors.New("wishlist item not found")
	ErrWishlistItemAlreadyExists = errors.New("catalog item is already in this wishlist")
	ErrCatalogItemNotFound       = errors.New("catalog item not found")
	ErrInvalidItemStatus         = errors.New("status must be 'wanted' or 'purchased'")
	ErrInvalidNote               = errors.New("note must not exceed 500 characters")
	ErrInvalidShareToken         = errors.New("invalid share token")
)
