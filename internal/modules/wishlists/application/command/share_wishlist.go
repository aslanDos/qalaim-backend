package command

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/wishlists/domain/entity"
	"qalaim-backend/internal/modules/wishlists/domain/repository"
)

const shareTokenBytes = 24

// ShareWishlistHandler manages enabling and disabling public share links on wishlists.
type ShareWishlistHandler struct {
	repo repository.WishlistRepository
	now  func() time.Time
}

// NewShareWishlistHandler constructs a ShareWishlistHandler.
func NewShareWishlistHandler(repo repository.WishlistRepository) *ShareWishlistHandler {
	return &ShareWishlistHandler{
		repo: repo,
		now:  time.Now,
	}
}

// Enable generates a fresh share token and enables public read-only access to the wishlist.
func (h *ShareWishlistHandler) Enable(ctx context.Context, id, userID uuid.UUID) (entity.Wishlist, error) {
	wishlist, err := h.repo.GetByID(ctx, id, userID)
	if err != nil {
		return entity.Wishlist{}, err
	}

	token, err := generateShareToken()
	if err != nil {
		return entity.Wishlist{}, err
	}

	if err := wishlist.EnableShare(token, h.now()); err != nil {
		return entity.Wishlist{}, err
	}

	return h.repo.Update(ctx, wishlist)
}

// Disable revokes public access to the wishlist and clears its share token.
func (h *ShareWishlistHandler) Disable(ctx context.Context, id, userID uuid.UUID) error {
	wishlist, err := h.repo.GetByID(ctx, id, userID)
	if err != nil {
		return err
	}

	wishlist.DisableShare(h.now())
	_, err = h.repo.Update(ctx, wishlist)
	return err
}

func generateShareToken() (string, error) {
	buf := make([]byte, shareTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate share token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
