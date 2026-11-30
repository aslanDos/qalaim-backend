package command

import (
	"context"
	"errors"
	"strings"
	"time"

	"qalaim-backend/internal/modules/auth/application"
	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

// RefreshCommand holds the opaque refresh token to rotate.
type RefreshCommand struct {
	RefreshToken string
}

// RefreshHandler validates and rotates refresh tokens with reuse detection.
type RefreshHandler struct {
	users  port.UserDirectory
	tx     repository.TxManager
	tokens port.TokenService
	now    func() time.Time
}

// NewRefreshHandler constructs a RefreshHandler.
func NewRefreshHandler(
	users port.UserDirectory,
	tx repository.TxManager,
	tokens port.TokenService,
) *RefreshHandler {
	return &RefreshHandler{
		users:  users,
		tx:     tx,
		tokens: tokens,
		now:    time.Now,
	}
}

// Handle atomically rotates a valid refresh token and revokes the token family on reuse.
func (h *RefreshHandler) Handle(ctx context.Context, cmd RefreshCommand) (application.AuthResult, error) {
	if strings.TrimSpace(cmd.RefreshToken) == "" {
		return application.AuthResult{}, domain.ErrInvalidRefreshToken
	}

	now := h.now().UTC()
	tokenHash := h.tokens.HashOpaqueToken(cmd.RefreshToken)

	var (
		result application.AuthResult
		reused bool
	)

	err := h.tx.WithinTx(ctx, func(txCtx context.Context, repo repository.AuthRepository) error {
		stored, err := repo.GetRefreshTokenByHashForUpdate(txCtx, tokenHash)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidRefreshToken) {
				return domain.ErrInvalidRefreshToken
			}
			return err
		}

		if stored.IsRevoked() {
			// Revoke the entire family and commit that revocation before returning ErrRefreshTokenReused.
			if err := repo.RevokeRefreshTokenFamily(txCtx, stored.FamilyID, now); err != nil {
				return err
			}
			reused = true
			return nil
		}

		if stored.IsExpired(now) {
			return domain.ErrInvalidRefreshToken
		}

		user, err := h.users.GetByID(txCtx, stored.UserID)
		if err != nil {
			return domain.ErrInvalidRefreshToken
		}

		res, nextToken, err := issueTokenPair(txCtx, repo, h.tokens, user, stored.FamilyID, now)
		if err != nil {
			return err
		}

		if err := repo.RevokeRefreshToken(txCtx, stored.ID, now, &nextToken.ID); err != nil {
			return err
		}

		result = res
		return nil
	})
	if err != nil {
		return application.AuthResult{}, err
	}
	if reused {
		return application.AuthResult{}, domain.ErrRefreshTokenReused
	}

	return result, nil
}
