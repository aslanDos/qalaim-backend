package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/infrastructure/postgres/sqlc"
)

const pgUniqueViolationCode = "23505"

// WishlistRepository implements domain/repository.WishlistRepository using PostgreSQL and sqlc.
type WishlistRepository struct {
	queries *sqlc.Queries
}

// NewWishlistRepository constructs a PostgreSQL-backed WishlistRepository.
func NewWishlistRepository(pool *pgxpool.Pool) *WishlistRepository {
	return &WishlistRepository{queries: sqlc.New(pool)}
}

func (r *WishlistRepository) Create(ctx context.Context, wishlist entity.Wishlist) (entity.Wishlist, error) {
	row, err := r.queries.CreateWishlist(ctx, sqlc.CreateWishlistParams{
		ID:                    wishlist.ID,
		UserID:                wishlist.UserID,
		Title:                 wishlist.Title,
		Description:           wishlist.Description,
		IsShared:              wishlist.IsShared,
		ShareToken:            stringPtrToPG(wishlist.ShareToken),
		HideReservedFromOwner: wishlist.HideReservedFromOwner,
		CreatedAt:             wishlist.CreatedAt,
		UpdatedAt:             wishlist.UpdatedAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.Wishlist{}, domain.ErrWishlistAlreadyExists
		}
		return entity.Wishlist{}, fmt.Errorf("create wishlist: %w", err)
	}
	return wishlistToDomain(row), nil
}

func (r *WishlistRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (entity.Wishlist, error) {
	row, err := r.queries.GetWishlistByID(ctx, sqlc.GetWishlistByIDParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Wishlist{}, domain.ErrWishlistNotFound
		}
		return entity.Wishlist{}, fmt.Errorf("get wishlist by id: %w", err)
	}
	return wishlistToDomain(row), nil
}

func (r *WishlistRepository) GetSharedByToken(ctx context.Context, token string) (entity.Wishlist, error) {
	row, err := r.queries.GetSharedWishlistByToken(ctx, pgtype.Text{String: token, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Wishlist{}, domain.ErrWishlistNotFound
		}
		return entity.Wishlist{}, fmt.Errorf("get shared wishlist by token: %w", err)
	}
	return wishlistToDomain(row), nil
}

func (r *WishlistRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]entity.Wishlist, error) {
	rows, err := r.queries.ListWishlistsByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list wishlists: %w", err)
	}
	out := make([]entity.Wishlist, 0, len(rows))
	for _, row := range rows {
		out = append(out, entity.Wishlist{
			ID:                    row.ID,
			UserID:                row.UserID,
			Title:                 row.Title,
			Description:           row.Description,
			IsShared:              row.IsShared,
			ShareToken:            pgToStringPtr(row.ShareToken),
			HideReservedFromOwner: row.HideReservedFromOwner,
			ItemCount:             row.ItemCount,
			CreatedAt:             row.CreatedAt,
			UpdatedAt:             row.UpdatedAt,
		})
	}
	return out, nil
}

func (r *WishlistRepository) Update(ctx context.Context, wishlist entity.Wishlist) (entity.Wishlist, error) {
	row, err := r.queries.UpdateWishlist(ctx, sqlc.UpdateWishlistParams{
		ID:                    wishlist.ID,
		UserID:                wishlist.UserID,
		Title:                 wishlist.Title,
		Description:           wishlist.Description,
		IsShared:              wishlist.IsShared,
		ShareToken:            stringPtrToPG(wishlist.ShareToken),
		HideReservedFromOwner: wishlist.HideReservedFromOwner,
		UpdatedAt:             wishlist.UpdatedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Wishlist{}, domain.ErrWishlistNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.Wishlist{}, domain.ErrWishlistAlreadyExists
		}
		return entity.Wishlist{}, fmt.Errorf("update wishlist: %w", err)
	}
	return wishlistToDomain(row), nil
}

func (r *WishlistRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	affected, err := r.queries.DeleteWishlist(ctx, sqlc.DeleteWishlistParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("delete wishlist: %w", err)
	}
	if affected == 0 {
		return domain.ErrWishlistNotFound
	}
	return nil
}

// WishlistItemRepository implements domain/repository.WishlistItemRepository using PostgreSQL and sqlc.
type WishlistItemRepository struct {
	queries *sqlc.Queries
}

// NewWishlistItemRepository constructs a PostgreSQL-backed WishlistItemRepository.
func NewWishlistItemRepository(pool *pgxpool.Pool) *WishlistItemRepository {
	return &WishlistItemRepository{queries: sqlc.New(pool)}
}

func (r *WishlistItemRepository) Add(ctx context.Context, item entity.WishlistItem) (entity.WishlistItem, error) {
	row, err := r.queries.AddWishlistItem(ctx, sqlc.AddWishlistItemParams{
		ID:                   item.ID,
		WishlistID:           item.WishlistID,
		CatalogItemID:        item.CatalogItemID,
		Status:               string(item.Status),
		Priority:             string(item.Priority),
		Note:                 item.Note,
		ReservedByName:       item.ReservedByName,
		ReservationTokenHash: stringPtrToPG(item.ReservationTokenHash),
		ReservedAt:           timePtrToPG(item.ReservedAt),
		CreatedAt:            item.CreatedAt,
		UpdatedAt:            item.UpdatedAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolationCode {
			return entity.WishlistItem{}, domain.ErrWishlistItemAlreadyExists
		}
		return entity.WishlistItem{}, fmt.Errorf("add wishlist item: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) GetByID(ctx context.Context, id, wishlistID, userID uuid.UUID) (entity.WishlistItem, error) {
	row, err := r.queries.GetWishlistItemByID(ctx, sqlc.GetWishlistItemByIDParams{
		ID:         id,
		WishlistID: wishlistID,
		UserID:     userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
		}
		return entity.WishlistItem{}, fmt.Errorf("get wishlist item by id: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) GetSharedByID(ctx context.Context, id, wishlistID uuid.UUID) (entity.WishlistItem, error) {
	row, err := r.queries.GetSharedWishlistItemByID(ctx, sqlc.GetSharedWishlistItemByIDParams{
		ID:         id,
		WishlistID: wishlistID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
		}
		return entity.WishlistItem{}, fmt.Errorf("get shared wishlist item by id: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) ListByWishlist(ctx context.Context, wishlistID uuid.UUID) ([]entity.WishlistItem, error) {
	rows, err := r.queries.ListWishlistItems(ctx, wishlistID)
	if err != nil {
		return nil, fmt.Errorf("list wishlist items: %w", err)
	}
	out := make([]entity.WishlistItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, wishlistItemToDomain(row))
	}
	return out, nil
}

func (r *WishlistItemRepository) Update(ctx context.Context, item entity.WishlistItem) (entity.WishlistItem, error) {
	row, err := r.queries.UpdateWishlistItem(ctx, sqlc.UpdateWishlistItemParams{
		ID:                   item.ID,
		WishlistID:           item.WishlistID,
		Status:               string(item.Status),
		Priority:             string(item.Priority),
		Note:                 item.Note,
		ReservedByName:       item.ReservedByName,
		ReservationTokenHash: stringPtrToPG(item.ReservationTokenHash),
		ReservedAt:           timePtrToPG(item.ReservedAt),
		UpdatedAt:            item.UpdatedAt,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
		}
		return entity.WishlistItem{}, fmt.Errorf("update wishlist item: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) Reserve(ctx context.Context, id, wishlistID uuid.UUID, guestName, tokenHash string, now time.Time) (entity.WishlistItem, error) {
	row, err := r.queries.ReserveWishlistItem(ctx, sqlc.ReserveWishlistItemParams{
		ID:                   id,
		WishlistID:           wishlistID,
		ReservedByName:       guestName,
		ReservationTokenHash: pgtype.Text{String: tokenHash, Valid: true},
		ReservedAt:           pgtype.Timestamptz{Time: now.UTC(), Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
		}
		return entity.WishlistItem{}, fmt.Errorf("reserve wishlist item: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) CancelReservation(ctx context.Context, id, wishlistID uuid.UUID, tokenHash string, now time.Time) (entity.WishlistItem, error) {
	row, err := r.queries.CancelWishlistItemReservation(ctx, sqlc.CancelWishlistItemReservationParams{
		ID:                   id,
		WishlistID:           wishlistID,
		ReservationTokenHash: pgtype.Text{String: tokenHash, Valid: true},
		UpdatedAt:            now.UTC(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.WishlistItem{}, domain.ErrWishlistItemNotFound
		}
		return entity.WishlistItem{}, fmt.Errorf("cancel wishlist item reservation: %w", err)
	}
	return wishlistItemToDomain(row), nil
}

func (r *WishlistItemRepository) Delete(ctx context.Context, id, wishlistID, userID uuid.UUID) error {
	affected, err := r.queries.DeleteWishlistItem(ctx, sqlc.DeleteWishlistItemParams{
		ID:         id,
		WishlistID: wishlistID,
		UserID:     userID,
	})
	if err != nil {
		return fmt.Errorf("delete wishlist item: %w", err)
	}
	if affected == 0 {
		return domain.ErrWishlistItemNotFound
	}
	return nil
}

func wishlistToDomain(row sqlc.Wishlist) entity.Wishlist {
	return entity.Wishlist{
		ID:                    row.ID,
		UserID:                row.UserID,
		Title:                 row.Title,
		Description:           row.Description,
		IsShared:              row.IsShared,
		ShareToken:            pgToStringPtr(row.ShareToken),
		HideReservedFromOwner: row.HideReservedFromOwner,
		CreatedAt:             row.CreatedAt,
		UpdatedAt:             row.UpdatedAt,
	}
}

func wishlistItemToDomain(row sqlc.WishlistItem) entity.WishlistItem {
	return entity.WishlistItem{
		ID:                   row.ID,
		WishlistID:           row.WishlistID,
		CatalogItemID:        row.CatalogItemID,
		Status:               entity.ItemStatus(row.Status),
		Priority:             entity.ItemPriority(row.Priority),
		Note:                 row.Note,
		ReservedByName:       row.ReservedByName,
		ReservationTokenHash: pgToStringPtr(row.ReservationTokenHash),
		ReservedAt:           pgToTimePtr(row.ReservedAt),
		CreatedAt:            row.CreatedAt,
		UpdatedAt:            row.UpdatedAt,
	}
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

func timePtrToPG(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{Valid: false}
	}
	return pgtype.Timestamptz{Time: v.UTC(), Valid: true}
}

func pgToTimePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}
