package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain"
)

const (
	MaxWishlistTitleLength       = 120
	MaxWishlistDescriptionLength = 500
	MaxWishlistNoteLength        = 500
)

// ItemStatus represents the acquisition state of an item inside a wishlist.
type ItemStatus string

const (
	StatusWanted    ItemStatus = "wanted"
	StatusPurchased ItemStatus = "purchased"
)

// ParseItemStatus validates and returns a normalized ItemStatus.
func ParseItemStatus(raw string) (ItemStatus, error) {
	switch ItemStatus(strings.ToLower(strings.TrimSpace(raw))) {
	case StatusWanted:
		return StatusWanted, nil
	case StatusPurchased:
		return StatusPurchased, nil
	default:
		return "", domain.ErrInvalidItemStatus
	}
}

// Wishlist represents a user-owned curated collection of catalog items.
type Wishlist struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Title       string
	Description string
	IsShared    bool
	ShareToken  *string
	ItemCount   int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewWishlist validates inputs and constructs a Wishlist with a UUID v7 identifier.
func NewWishlist(userID uuid.UUID, title, description string, now time.Time) (Wishlist, error) {
	normalizedTitle, err := NormalizeWishlistTitle(title)
	if err != nil {
		return Wishlist{}, err
	}
	normalizedDesc, err := NormalizeWishlistDescription(description)
	if err != nil {
		return Wishlist{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	ts := now.UTC()
	return Wishlist{
		ID:          id,
		UserID:      userID,
		Title:       normalizedTitle,
		Description: normalizedDesc,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}, nil
}

// Update validates and applies partial updates to a Wishlist.
func (w *Wishlist) Update(title, description *string, now time.Time) error {
	if title != nil {
		normalizedTitle, err := NormalizeWishlistTitle(*title)
		if err != nil {
			return err
		}
		w.Title = normalizedTitle
	}
	if description != nil {
		normalizedDesc, err := NormalizeWishlistDescription(*description)
		if err != nil {
			return err
		}
		w.Description = normalizedDesc
	}
	w.UpdatedAt = now.UTC()
	return nil
}

// EnableShare activates public read-only sharing with the provided token.
func (w *Wishlist) EnableShare(token string, now time.Time) error {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return domain.ErrInvalidShareToken
	}
	w.IsShared = true
	w.ShareToken = &trimmed
	w.UpdatedAt = now.UTC()
	return nil
}

// DisableShare revokes public read-only sharing and clears the token.
func (w *Wishlist) DisableShare(now time.Time) {
	w.IsShared = false
	w.ShareToken = nil
	w.UpdatedAt = now.UTC()
}

// WishlistItem represents a catalog item added to a wishlist with status and note.
type WishlistItem struct {
	ID            uuid.UUID
	WishlistID    uuid.UUID
	CatalogItemID uuid.UUID
	Status        ItemStatus
	Note          string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewWishlistItem validates inputs and constructs a WishlistItem with a UUID v7 identifier.
func NewWishlistItem(wishlistID, catalogItemID uuid.UUID, status *string, note string, now time.Time) (WishlistItem, error) {
	itemStatus := StatusWanted
	if status != nil {
		parsed, err := ParseItemStatus(*status)
		if err != nil {
			return WishlistItem{}, err
		}
		itemStatus = parsed
	}

	normalizedNote, err := NormalizeWishlistNote(note)
	if err != nil {
		return WishlistItem{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	ts := now.UTC()
	return WishlistItem{
		ID:            id,
		WishlistID:    wishlistID,
		CatalogItemID: catalogItemID,
		Status:        itemStatus,
		Note:          normalizedNote,
		CreatedAt:     ts,
		UpdatedAt:     ts,
	}, nil
}

// Update validates and applies partial updates to a WishlistItem.
func (wi *WishlistItem) Update(status, note *string, now time.Time) error {
	if status != nil {
		parsed, err := ParseItemStatus(*status)
		if err != nil {
			return err
		}
		wi.Status = parsed
	}
	if note != nil {
		normalizedNote, err := NormalizeWishlistNote(*note)
		if err != nil {
			return err
		}
		wi.Note = normalizedNote
	}
	wi.UpdatedAt = now.UTC()
	return nil
}

// NormalizeWishlistTitle trims and validates a wishlist title.
func NormalizeWishlistTitle(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 || length > MaxWishlistTitleLength {
		return "", domain.ErrInvalidWishlistTitle
	}
	return trimmed, nil
}

// NormalizeWishlistDescription trims and validates a wishlist description.
func NormalizeWishlistDescription(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxWishlistDescriptionLength {
		return "", domain.ErrInvalidDescription
	}
	return trimmed, nil
}

// NormalizeWishlistNote trims and validates a wishlist item note.
func NormalizeWishlistNote(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxWishlistNoteLength {
		return "", domain.ErrInvalidNote
	}
	return trimmed, nil
}
