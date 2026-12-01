package domain

import "errors"

var (
	ErrCategoryNotFound      = errors.New("catalog category not found")
	ErrCategoryAlreadyExists = errors.New("catalog category already exists")
	ErrInvalidCategoryName   = errors.New("category name must be between 1 and 100 characters")
	ErrInvalidDescription    = errors.New("description must not exceed 500 characters")

	ErrItemNotFound         = errors.New("catalog item not found")
	ErrInvalidItemTitle     = errors.New("item title must be between 1 and 255 characters")
	ErrInvalidURL           = errors.New("url must be a valid http or https URL")
	ErrInvalidPrice         = errors.New("price must be non-negative and paired with a currency")
	ErrInvalidCurrency      = errors.New("currency must be a 3-letter ISO code")
	ErrInvalidStore         = errors.New("store must not exceed 120 characters")
	ErrInvalidNotes         = errors.New("notes must not exceed 2000 characters")
	ErrInvalidPagination    = errors.New("invalid pagination parameters")
	ErrInvalidFilter        = errors.New("cannot filter by both category_id and uncategorized")
	ErrEmptyImage           = errors.New("image file must not be empty")
	ErrImageTooLarge        = errors.New("image file exceeds maximum allowed size")
	ErrUnsupportedImageType = errors.New("image must be JPEG, PNG, WebP, or GIF")
	ErrImageStorageDisabled = errors.New("image storage is not configured")
	ErrPreviewBlockedURL    = errors.New("preview URL points to a disallowed host")
	ErrPreviewFetchFailed   = errors.New("failed to fetch product page metadata")
)
