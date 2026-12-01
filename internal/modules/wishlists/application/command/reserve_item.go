package command

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/application"
	"qalaim-backend/internal/modules/wishlists/application/port"
	"qalaim-backend/internal/modules/wishlists/domain"
	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

const reservationTokenBytes = 24

// ReserveWishlistItemResult contains the reserved item detail and a one-time cancellation token.
type ReserveWishlistItemResult struct {
	Item             application.WishlistItemDetail
	ReservationToken string
}

// ReserveWishlistItemHandler handles guest reservations and cancellations on shared wishlists.
type ReserveWishlistItemHandler struct {
	wishlists repository.WishlistRepository
	items     repository.WishlistItemRepository
	catalog   port.CatalogReader
	now       func() time.Time
}

// NewReserveWishlistItemHandler constructs a ReserveWishlistItemHandler.
func NewReserveWishlistItemHandler(
	wishlists repository.WishlistRepository,
	items repository.WishlistItemRepository,
	catalog port.CatalogReader,
) *ReserveWishlistItemHandler {
	return &ReserveWishlistItemHandler{
		wishlists: wishlists,
		items:     items,
		catalog:   catalog,
		now:       time.Now,
	}
}

// Reserve reserves a wanted item on a publicly shared wishlist and returns a guest cancellation token.
func (h *ReserveWishlistItemHandler) Reserve(ctx context.Context, shareToken string, itemID uuid.UUID, guestName string) (ReserveWishlistItemResult, error) {
	trimmedShare := strings.TrimSpace(shareToken)
	if trimmedShare == "" {
		return ReserveWishlistItemResult{}, domain.ErrWishlistNotFound
	}

	normalizedGuest, err := entity.NormalizeGuestName(guestName)
	if err != nil {
		return ReserveWishlistItemResult{}, err
	}

	wishlist, err := h.wishlists.GetSharedByToken(ctx, trimmedShare)
	if err != nil {
		return ReserveWishlistItemResult{}, err
	}

	rawToken, err := generateOpaqueToken(reservationTokenBytes)
	if err != nil {
		return ReserveWishlistItemResult{}, err
	}
	tokenHash := hashToken(rawToken)

	reserved, err := h.items.Reserve(ctx, itemID, wishlist.ID, normalizedGuest, tokenHash, h.now().UTC())
	if err != nil {
		if errors.Is(err, domain.ErrWishlistItemNotFound) {
			// Check whether the item exists in this shared wishlist to distinguish 404 vs 409 conflict.
			if _, lookupErr := h.items.GetSharedByID(ctx, itemID, wishlist.ID); lookupErr == nil {
				return ReserveWishlistItemResult{}, domain.ErrWishlistItemNotAvailable
			}
		}
		return ReserveWishlistItemResult{}, err
	}

	catalogItem, err := h.catalog.GetItemByID(ctx, reserved.CatalogItemID, wishlist.UserID)
	if err != nil {
		return ReserveWishlistItemResult{}, err
	}

	return ReserveWishlistItemResult{
		Item: application.WishlistItemDetail{
			Entry:   reserved,
			Catalog: catalogItem,
		},
		ReservationToken: rawToken,
	}, nil
}

// Cancel cancels an existing guest reservation using the cancellation token returned by Reserve.
func (h *ReserveWishlistItemHandler) Cancel(ctx context.Context, shareToken string, itemID uuid.UUID, reservationToken string) error {
	trimmedShare := strings.TrimSpace(shareToken)
	if trimmedShare == "" {
		return domain.ErrWishlistNotFound
	}

	trimmedResToken := strings.TrimSpace(reservationToken)
	if trimmedResToken == "" {
		return domain.ErrInvalidReservationToken
	}

	wishlist, err := h.wishlists.GetSharedByToken(ctx, trimmedShare)
	if err != nil {
		return err
	}

	tokenHash := hashToken(trimmedResToken)
	_, err = h.items.CancelReservation(ctx, itemID, wishlist.ID, tokenHash, h.now().UTC())
	if err != nil {
		if errors.Is(err, domain.ErrWishlistItemNotFound) {
			existing, lookupErr := h.items.GetSharedByID(ctx, itemID, wishlist.ID)
			if lookupErr != nil {
				return lookupErr
			}
			if existing.Status != entity.StatusReserved {
				return domain.ErrWishlistItemNotReserved
			}
			return domain.ErrInvalidReservationToken
		}
		return err
	}

	return nil
}

func generateOpaqueToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
