package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
	"qalaim-backend/internal/modules/catalog/infrastructure/postgres/sqlc"
)

const pgUniqueViolationCode = "23505"

// CategoryRepository implements domain/repository.CategoryRepository using PostgreSQL and sqlc.
type CategoryRepository struct {
	queries *sqlc.Queries
}

// NewCategoryRepository constructs a PostgreSQL-backed CategoryRepository.
func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{queries: sqlc.New(pool)}
}

func (r *CategoryRepository) Create(ctx context.Context, category entity.Category) (entity.Category, error) {
	row, err := r.queries.CreateCategory(ctx, sqlc.CreateCategoryParams{
		ID:          category.ID,
		UserID:      category.UserID,
		Name:        category.Name,
		Description: category.Description,
		CreatedAt:   category.CreatedAt,
		UpdatedAt:   category.UpdatedAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.Category{}, domain.ErrCategoryAlreadyExists
		}
		return entity.Category{}, fmt.Errorf("create category: %w", err)
	}
	return categoryToDomain(row), nil
}

func (r *CategoryRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Category, error) {
	row, err := r.queries.GetCategoryByID(ctx, sqlc.GetCategoryByIDParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Category{}, domain.ErrCategoryNotFound
		}
		return entity.Category{}, fmt.Errorf("get category by id: %w", err)
	}
	return categoryToDomain(row), nil
}

func (r *CategoryRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.Category, error) {
	rows, err := r.queries.ListCategories(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	categories := make([]entity.Category, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, categoryToDomain(row))
	}
	return categories, nil
}

func (r *CategoryRepository) Update(ctx context.Context, category entity.Category) (entity.Category, error) {
	row, err := r.queries.UpdateCategory(ctx, sqlc.UpdateCategoryParams{
		ID:          category.ID,
		UserID:      category.UserID,
		Name:        category.Name,
		Description: category.Description,
		UpdatedAt:   category.UpdatedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Category{}, domain.ErrCategoryNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.Category{}, domain.ErrCategoryAlreadyExists
		}
		return entity.Category{}, fmt.Errorf("update category: %w", err)
	}
	return categoryToDomain(row), nil
}

func (r *CategoryRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	affected, err := r.queries.DeleteCategory(ctx, sqlc.DeleteCategoryParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	if affected == 0 {
		return domain.ErrCategoryNotFound
	}
	return nil
}

// ItemRepository implements domain/repository.ItemRepository using PostgreSQL and sqlc.
type ItemRepository struct {
	queries *sqlc.Queries
}

// NewItemRepository constructs a PostgreSQL-backed ItemRepository.
func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{queries: sqlc.New(pool)}
}

func (r *ItemRepository) Create(ctx context.Context, item entity.Item) (entity.Item, error) {
	row, err := r.queries.CreateItem(ctx, sqlc.CreateItemParams{
		ID:         item.ID,
		UserID:     item.UserID,
		CategoryID: uuidPtrToPG(item.CategoryID),
		Title:      item.Title,
		Url:        item.URL,
		PriceMinor: int64PtrToPG(item.PriceMinor),
		Currency:   stringPtrToPG(item.Currency),
		Store:      item.Store,
		ImageUrl:   item.ImageURL,
		Notes:      item.Notes,
		CreatedAt:  item.CreatedAt,
		UpdatedAt:  item.UpdatedAt,
	})
	if err != nil {
		return entity.Item{}, fmt.Errorf("create item: %w", err)
	}
	return itemToDomain(row), nil
}

func (r *ItemRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Item, error) {
	row, err := r.queries.GetItemByID(ctx, sqlc.GetItemByIDParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Item{}, domain.ErrItemNotFound
		}
		return entity.Item{}, fmt.Errorf("get item by id: %w", err)
	}
	return itemToDomain(row), nil
}

func (r *ItemRepository) GetByIDs(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) ([]entity.Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.queries.GetItemsByIDs(ctx, sqlc.GetItemsByIDsParams{
		UserID: userID,
		Ids:    ids,
	})
	if err != nil {
		return nil, fmt.Errorf("get items by ids: %w", err)
	}
	items := make([]entity.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, itemToDomain(row))
	}
	return items, nil
}

func (r *ItemRepository) List(ctx context.Context, filter repository.ItemFilter) (repository.ItemListResult, error) {
	var uncategorized pgtype.Bool
	if filter.Uncategorized {
		uncategorized = pgtype.Bool{Bool: true, Valid: true}
	}

	catID := uuidPtrToPG(filter.CategoryID)
	store := stringPtrToPG(filter.Store)
	q := stringPtrToPG(filter.Query)

	total, err := r.queries.CountItems(ctx, sqlc.CountItemsParams{
		UserID:        filter.UserID,
		CategoryID:    catID,
		Uncategorized: uncategorized,
		Store:         store,
		Q:             q,
	})
	if err != nil {
		return repository.ItemListResult{}, fmt.Errorf("count items: %w", err)
	}

	rows, err := r.queries.ListItems(ctx, sqlc.ListItemsParams{
		UserID:        filter.UserID,
		Limit:         filter.Limit,
		Offset:        filter.Offset,
		CategoryID:    catID,
		Uncategorized: uncategorized,
		Store:         store,
		Q:             q,
	})
	if err != nil {
		return repository.ItemListResult{}, fmt.Errorf("list items: %w", err)
	}

	items := make([]entity.Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, itemToDomain(row))
	}

	return repository.ItemListResult{
		Items: items,
		Total: total,
	}, nil
}

func (r *ItemRepository) Update(ctx context.Context, item entity.Item) (entity.Item, error) {
	row, err := r.queries.UpdateItem(ctx, sqlc.UpdateItemParams{
		ID:         item.ID,
		UserID:     item.UserID,
		CategoryID: uuidPtrToPG(item.CategoryID),
		Title:      item.Title,
		Url:        item.URL,
		PriceMinor: int64PtrToPG(item.PriceMinor),
		Currency:   stringPtrToPG(item.Currency),
		Store:      item.Store,
		ImageUrl:   item.ImageURL,
		Notes:      item.Notes,
		UpdatedAt:  item.UpdatedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Item{}, domain.ErrItemNotFound
		}
		return entity.Item{}, fmt.Errorf("update item: %w", err)
	}
	return itemToDomain(row), nil
}

func (r *ItemRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	affected, err := r.queries.DeleteItem(ctx, sqlc.DeleteItemParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	if affected == 0 {
		return domain.ErrItemNotFound
	}
	return nil
}

func categoryToDomain(row sqlc.CatalogCategory) entity.Category {
	return entity.Category{
		ID:          row.ID,
		UserID:      row.UserID,
		Name:        row.Name,
		Description: row.Description,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func itemToDomain(row sqlc.CatalogItem) entity.Item {
	return entity.Item{
		ID:         row.ID,
		UserID:     row.UserID,
		CategoryID: pgToUUIDPtr(row.CategoryID),
		Title:      row.Title,
		URL:        row.Url,
		PriceMinor: pgToInt64Ptr(row.PriceMinor),
		Currency:   pgToStringPtr(row.Currency),
		Store:      row.Store,
		ImageURL:   row.ImageUrl,
		Notes:      row.Notes,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}

func uuidPtrToPG(id *uuid.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{Valid: false}
	}
	return pgtype.UUID{Bytes: *id, Valid: true}
}

func pgToUUIDPtr(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	v := uuid.UUID(id.Bytes)
	return &v
}

func int64PtrToPG(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{Valid: false}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func pgToInt64Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func stringPtrToPG(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func pgToStringPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	val := v.String
	return &val
}
