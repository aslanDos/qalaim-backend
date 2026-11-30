package command

import (
	"context"
	"errors"
	"strings"
	"time"

	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

// LogoutCommand holds the refresh token to revoke.
type LogoutCommand struct {
	RefreshToken string
}

// LogoutHandler revokes a refresh token on logout.
type LogoutHandler struct {
	tx     repository.TxManager
	tokens port.TokenService
	now    func() time.Time
}

// NewLogoutHandler constructs a LogoutHandler.
func NewLogoutHandler(tx repository.TxManager, tokens port.TokenService) *LogoutHandler {
	return &LogoutHandler{
		tx:     tx,
		tokens: tokens,
		now:    time.Now,
	}
}

// Handle revokes the refresh token if it exists; unknown or already-revoked tokens are a no-op.
func (h *LogoutHandler) Handle(ctx context.Context, cmd LogoutCommand) error {
	if strings.TrimSpace(cmd.RefreshToken) == "" {
		return nil
	}

	now := h.now().UTC()
	tokenHash := h.tokens.HashOpaqueToken(cmd.RefreshToken)

	return h.tx.WithinTx(ctx, func(txCtx context.Context, repo repository.AuthRepository) error {
		stored, err := repo.GetRefreshTokenByHashForUpdate(txCtx, tokenHash)
		if err != nil {
			if errors.Is(err, domain.ErrInvalidRefreshToken) {
				return nil
			}
			return err
		}

		if stored.IsRevoked() {
			return nil
		}

		return repo.RevokeRefreshToken(txCtx, stored.ID, now, nil)
	})
}
