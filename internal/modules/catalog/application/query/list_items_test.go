package query_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/catalog/application/query"
	"qalaim-backend/internal/modules/catalog/domain"
	"qalaim-backend/internal/modules/catalog/domain/entity"
	"qalaim-backend/internal/modules/catalog/domain/repository"
)

type stubItemRepo struct {
	lastFilter repository.ItemFilter
	result     repository.ItemListResult
}

func (s *stubItemRepo) Create(_ context.Context, item entity.Item) (entity.Item, error) {
	return item, nil
}

func (s *stubItemRepo) GetByID(_ context.Context, _, _ uuid.UUID) (entity.Item, error) {
	return entity.Item{}, domain.ErrItemNotFound
}

func (s *stubItemRepo) GetByIDs(_ context.Context, _ uuid.UUID, _ []uuid.UUID) ([]entity.Item, error) {
	return nil, nil
}

func (s *stubItemRepo) List(_ context.Context, filter repository.ItemFilter) (repository.ItemListResult, error) {
	s.lastFilter = filter
	return s.result, nil
}

func (s *stubItemRepo) Update(_ context.Context, item entity.Item) (entity.Item, error) {
	return item, nil
}

func (s *stubItemRepo) Delete(_ context.Context, _, _ uuid.UUID) error {
	return nil
}

func TestListItemsHandler_ValidationAndDefaults(t *testing.T) {
	repo := &stubItemRepo{
		result: repository.ItemListResult{Total: 1},
	}
	h := query.NewListItemsHandler(repo)
	userID := uuid.New()
	catID := uuid.New()

	// Conflicting filters
	_, err := h.Handle(context.Background(), query.ListItemsQuery{
		UserID:        userID,
		CategoryID:    &catID,
		Uncategorized: true,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidFilter)

	// Invalid limit
	badLimit := 101
	_, err = h.Handle(context.Background(), query.ListItemsQuery{
		UserID: userID,
		Limit:  &badLimit,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidPagination)

	// Invalid offset
	badOffset := -1
	_, err = h.Handle(context.Background(), query.ListItemsQuery{
		UserID: userID,
		Offset: &badOffset,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidPagination)

	// Defaults & whitespace trimming
	blank := "   "
	store := " Nike "
	res, err := h.Handle(context.Background(), query.ListItemsQuery{
		UserID: userID,
		Query:  &blank,
		Store:  &store,
	})
	require.NoError(t, err)
	assert.Equal(t, int(query.DefaultListLimit), res.Limit)
	assert.Equal(t, 0, res.Offset)
	assert.Nil(t, repo.lastFilter.Query)
	require.NotNil(t, repo.lastFilter.Store)
	assert.Equal(t, "Nike", *repo.lastFilter.Store)
}
