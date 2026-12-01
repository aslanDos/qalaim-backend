package entity

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain"
)

const (
	MaxCategoryNameLength        = 100
	MaxCategoryDescriptionLength = 500
)

// Category represents a user-owned catalog category/collection.
type Category struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewCategory validates inputs and constructs a Category with a UUID v7 identifier.
func NewCategory(userID uuid.UUID, name, description string, now time.Time) (Category, error) {
	normalizedName, err := NormalizeCategoryName(name)
	if err != nil {
		return Category{}, err
	}
	normalizedDesc, err := NormalizeCategoryDescription(description)
	if err != nil {
		return Category{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}

	ts := now.UTC()
	return Category{
		ID:          id,
		UserID:      userID,
		Name:        normalizedName,
		Description: normalizedDesc,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}, nil
}

// Update validates and applies changes to the category.
func (c *Category) Update(name, description *string, now time.Time) error {
	if name != nil {
		normalizedName, err := NormalizeCategoryName(*name)
		if err != nil {
			return err
		}
		c.Name = normalizedName
	}
	if description != nil {
		normalizedDesc, err := NormalizeCategoryDescription(*description)
		if err != nil {
			return err
		}
		c.Description = normalizedDesc
	}
	c.UpdatedAt = now.UTC()
	return nil
}

// NormalizeCategoryName trims and validates a category name.
func NormalizeCategoryName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 || length > MaxCategoryNameLength {
		return "", domain.ErrInvalidCategoryName
	}
	return trimmed, nil
}

// NormalizeCategoryDescription trims and validates a category description.
func NormalizeCategoryDescription(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if utf8.RuneCountInString(trimmed) > MaxCategoryDescriptionLength {
		return "", domain.ErrInvalidDescription
	}
	return trimmed, nil
}
