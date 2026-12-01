package entity

import (
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain"
)

const (
	MaxItemTitleLength = 255
	MaxItemURLLength   = 2048
	MaxItemStoreLength = 120
	MaxItemNotesLength = 2000
)

// Item represents a saved product/item in a user's personal catalog.
type Item struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	CategoryID *uuid.UUID
	Title      string
	URL        string
	PriceMinor *int64
	Currency   *string
	Store      string
	ImageURL   string
	Notes      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewItemParams holds the validated inputs required to create an Item.
type NewItemParams struct {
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

// NewItem validates inputs and constructs an Item with a UUID v7 identifier.
func NewItem(params NewItemParams, now time.Time) (Item, error) {
	title, err := NormalizeItemTitle(params.Title)
	if err != nil {
		return Item{}, err
	}
	itemURL, err := NormalizeOptionalURL(params.URL)
	if err != nil {
		return Item{}, err
	}
	imageURL, err := NormalizeOptionalURL(params.ImageURL)
	if err != nil {
		return Item{}, err
	}
	store, err := NormalizeStore(params.Store)
	if err != nil {
		return Item{}, err
	}
	notes, err := NormalizeNotes(params.Notes)
	if err != nil {
		return Item{}, err
	}
	priceMinor, currency, err := NormalizePrice(params.PriceMinor, params.Currency)
	if err != nil {
		return Item{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	ts := now.UTC()
	return Item{
		ID:         id,
		UserID:     params.UserID,
		CategoryID: cloneUUIDPtr(params.CategoryID),
		Title:      title,
		URL:        itemURL,
		PriceMinor: priceMinor,
		Currency:   currency,
		Store:      store,
		ImageURL:   imageURL,
		Notes:      notes,
		CreatedAt:  ts,
		UpdatedAt:  ts,
	}, nil
}

// UpdateItemParams holds optional fields for updating an Item.
type UpdateItemParams struct {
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

// Update validates and applies partial updates to the item.
func (i *Item) Update(params UpdateItemParams, now time.Time) error {
	if params.ClearCategory {
		i.CategoryID = nil
	} else if params.CategoryID != nil {
		i.CategoryID = cloneUUIDPtr(params.CategoryID)
	}

	if params.Title != nil {
		title, err := NormalizeItemTitle(*params.Title)
		if err != nil {
			return err
		}
		i.Title = title
	}
	if params.URL != nil {
		u, err := NormalizeOptionalURL(*params.URL)
		if err != nil {
			return err
		}
		i.URL = u
	}
	if params.ImageURL != nil {
		u, err := NormalizeOptionalURL(*params.ImageURL)
		if err != nil {
			return err
		}
		i.ImageURL = u
	}
	if params.Store != nil {
		s, err := NormalizeStore(*params.Store)
		if err != nil {
			return err
		}
		i.Store = s
	}
	if params.Notes != nil {
		n, err := NormalizeNotes(*params.Notes)
		if err != nil {
			return err
		}
		i.Notes = n
	}

	if params.ClearPrice {
		i.PriceMinor = nil
		i.Currency = nil
	} else if params.PriceMinor != nil || params.Currency != nil {
		nextPrice := i.PriceMinor
		if params.PriceMinor != nil {
			nextPrice = params.PriceMinor
		}
		nextCurrency := i.Currency
		if params.Currency != nil {
			nextCurrency = params.Currency
		}
		priceMinor, currency, err := NormalizePrice(nextPrice, nextCurrency)
		if err != nil {
			return err
		}
		i.PriceMinor = priceMinor
		i.Currency = currency
	}

	i.UpdatedAt = now.UTC()
	return nil
}

// NormalizeItemTitle trims and validates an item title.
func NormalizeItemTitle(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 || length > MaxItemTitleLength {
		return "", domain.ErrInvalidItemTitle
	}
	return trimmed, nil
}

// NormalizeOptionalURL validates an optional HTTP/HTTPS URL.
func NormalizeOptionalURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > MaxItemURLLength {
		return "", domain.ErrInvalidURL
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", domain.ErrInvalidURL
	}
	return trimmed, nil
}

// NormalizeStore trims and validates a store/brand name.
func NormalizeStore(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxItemStoreLength {
		return "", domain.ErrInvalidStore
	}
	return trimmed, nil
}

// NormalizeNotes trims and validates item notes.
func NormalizeNotes(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxItemNotesLength {
		return "", domain.ErrInvalidNotes
	}
	return trimmed, nil
}

// NormalizePrice validates that price_minor and currency are either both unset or both valid.
func NormalizePrice(priceMinor *int64, currency *string) (*int64, *string, error) {
	if priceMinor == nil && currency == nil {
		return nil, nil, nil
	}
	if priceMinor == nil || currency == nil {
		return nil, nil, domain.ErrInvalidPrice
	}
	if *priceMinor < 0 {
		return nil, nil, domain.ErrInvalidPrice
	}

	curr := strings.ToUpper(strings.TrimSpace(*currency))
	if len(curr) != 3 || !isASCIIAlpha(curr) {
		return nil, nil, domain.ErrInvalidCurrency
	}

	p := *priceMinor
	return &p, &curr, nil
}

func isASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 'A' || s[i] > 'Z' {
			return false
		}
	}
	return true
}

func cloneUUIDPtr(id *uuid.UUID) *uuid.UUID {
	if id == nil {
		return nil
	}
	v := *id
	return &v
}
