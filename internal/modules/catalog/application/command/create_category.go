package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

// CreateCategoryCommand contains inputs for creating a catalog category.
type CreateCategoryCommand struct {
	UserID      uuid.UUID
	Name        string
	Description string
}

// CreateCategoryHandler handles creation of user-owned catalog categories.
type CreateCategoryHandler struct {
	repo repository.CategoryRepository
	now  func() time.Time
}

// NewCreateCategoryHandler constructs a CreateCategoryHandler.
func NewCreateCategoryHandler(repo repository.CategoryRepository) *CreateCategoryHandler {
	return &CreateCategoryHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Handle creates a new category for the user.
func (h *CreateCategoryHandler) Handle(ctx context.Context, cmd CreateCategoryCommand) (entity.Category, error) {
	category, err := entity.NewCategory(cmd.UserID, cmd.Name, cmd.Description, h.now())
	if err != nil {
		return entity.Category{}, err
	}
	return h.repo.Create(ctx, category)
}
