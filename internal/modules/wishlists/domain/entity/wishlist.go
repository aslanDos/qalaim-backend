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
	MaxGuestNameLength           = 80
)

// ItemStatus represents the acquisition state of an item inside a wishlist.
type ItemStatus string

const (
	StatusWanted    ItemStatus = "wanted"
	StatusReserved  ItemStatus = "reserved"
	StatusPurchased ItemStatus = "purchased"
)

// ParseItemStatus validates and returns any valid ItemStatus.
func ParseItemStatus(raw string) (ItemStatus, error) {
	switch ItemStatus(strings.ToLower(strings.TrimSpace(raw))) {
	case StatusWanted:
		return StatusWanted, nil
	case StatusReserved:
		return StatusReserved, nil
	case StatusPurchased:
		return StatusPurchased, nil
	default:
		return "", domain.ErrInvalidItemStatus
	}
}

// ParseOwnerItemStatus validates statuses an owner can directly assign.
func ParseOwnerItemStatus(raw string) (ItemStatus, error) {
	switch ItemStatus(strings.ToLower(strings.TrimSpace(raw))) {
	case StatusWanted:
		return StatusWanted, nil
	case StatusPurchased:
		return StatusPurchased, nil
	default:
		return "", domain.ErrInvalidOwnerItemStatus
	}
}

// ItemPriority represents the importance of a wishlist item.
type ItemPriority string

const (
	PriorityLow    ItemPriority = "low"
	PriorityNormal ItemPriority = "normal"
	PriorityHigh   ItemPriority = "high"
)

// ParseItemPriority validates and returns a normalized ItemPriority.
func ParseItemPriority(raw string) (ItemPriority, error) {
	switch ItemPriority(strings.ToLower(strings.TrimSpace(raw))) {
	case PriorityLow:
		return PriorityLow, nil
	case PriorityNormal:
		return PriorityNormal, nil
	case PriorityHigh:
		return PriorityHigh, nil
	default:
		return "", domain.ErrInvalidItemPriority
	}
}

// Rank returns a numeric sort order where lower means higher priority.
func (p ItemPriority) Rank() int {
	switch p {
	case PriorityHigh:
		return 1
	case PriorityNormal:
		return 2
	case PriorityLow:
		return 3
	default:
		return 2
	}
}

// Wishlist represents a user-owned curated collection of catalog items.
type Wishlist struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	Title                 string
	Description           string
	IsShared              bool
	ShareToken            *string
	HideReservedFromOwner bool
	ItemCount             int64
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// NewWishlist validates inputs and constructs a Wishlist with a UUID v7 identifier.
func NewWishlist(userID uuid.UUID, title, description string, hideReservedFromOwner bool, now time.Time) (Wishlist, error) {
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
		ID:                    id,
		UserID:                userID,
		Title:                 normalizedTitle,
		Description:           normalizedDesc,
		HideReservedFromOwner: hideReservedFromOwner,
		CreatedAt:             ts,
		UpdatedAt:             ts,
	}, nil
}

// Update validates and applies partial updates to a Wishlist.
func (w *Wishlist) Update(title, description *string, hideReservedFromOwner *bool, now time.Time) error {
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
	if hideReservedFromOwner != nil {
		w.HideReservedFromOwner = *hideReservedFromOwner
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

// WishlistItem represents a catalog item added to a wishlist with status, priority, and reservation info.
type WishlistItem struct {
	ID                   uuid.UUID
	WishlistID           uuid.UUID
	CatalogItemID        uuid.UUID
	Status               ItemStatus
	Priority             ItemPriority
	Note                 string
	ReservedByName       string
	ReservationTokenHash *string
	ReservedAt           *time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// NewWishlistItem validates inputs and constructs a WishlistItem with a UUID v7 identifier.
func NewWishlistItem(wishlistID, catalogItemID uuid.UUID, status, priority *string, note string, now time.Time) (WishlistItem, error) {
	itemStatus := StatusWanted
	if status != nil {
		parsed, err := ParseOwnerItemStatus(*status)
		if err != nil {
			return WishlistItem{}, err
		}
		itemStatus = parsed
	}

	itemPriority := PriorityNormal
	if priority != nil {
		parsed, err := ParseItemPriority(*priority)
		if err != nil {
			return WishlistItem{}, err
		}
		itemPriority = parsed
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
		Priority:      itemPriority,
		Note:          normalizedNote,
		CreatedAt:     ts,
		UpdatedAt:     ts,
	}, nil
}

// Update validates and applies owner updates to a WishlistItem.
func (wi *WishlistItem) Update(status, priority, note *string, now time.Time) error {
	if status != nil {
		parsed, err := ParseOwnerItemStatus(*status)
		if err != nil {
			return err
		}
		wi.Status = parsed
		// Owner explicitly transitioning status clears any guest reservation metadata.
		wi.ReservedByName = ""
		wi.ReservationTokenHash = nil
		wi.ReservedAt = nil
	}
	if priority != nil {
		parsed, err := ParseItemPriority(*priority)
		if err != nil {
			return err
		}
		wi.Priority = parsed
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

// MaskReservedForOwner hides guest reservation details when surprise mode is active.
func (wi WishlistItem) MaskReservedForOwner() WishlistItem {
	if wi.Status != StatusReserved {
		return wi
	}
	wi.Status = StatusWanted
	wi.ReservedByName = ""
	wi.ReservationTokenHash = nil
	wi.ReservedAt = nil
	return wi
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

// NormalizeGuestName trims and validates an optional guest display name.
func NormalizeGuestName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxGuestNameLength {
		return "", domain.ErrInvalidGuestName
	}
	return trimmed, nil
}
