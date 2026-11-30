package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/entity"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

// ChangePasswordCommand holds input for changing an authenticated user's password.
type ChangePasswordCommand struct {
	UserID          uuid.UUID
	CurrentPassword string
	NewPassword     string
}

// ChangePasswordHandler verifies the current password, updates the hash, and revokes active refresh tokens.
type ChangePasswordHandler struct {
	tx     repository.TxManager
	hasher port.PasswordHasher
	now    func() time.Time
}

// NewChangePasswordHandler constructs a ChangePasswordHandler.
func NewChangePasswordHandler(tx repository.TxManager, hasher port.PasswordHasher) *ChangePasswordHandler {
	return &ChangePasswordHandler{
		tx:     tx,
		hasher: hasher,
		now:    time.Now,
	}
}

// Handle updates the user's password and revokes existing refresh tokens atomically.
func (h *ChangePasswordHandler) Handle(ctx context.Context, cmd ChangePasswordCommand) error {
	if err := entity.ValidatePassword(cmd.NewPassword); err != nil {
		return err
	}

	newHash, err := h.hasher.Hash(cmd.NewPassword)
	if err != nil {
		return err
	}

	now := h.now().UTC()

	return h.tx.WithinTx(ctx, func(txCtx context.Context, repo repository.AuthRepository) error {
		creds, err := repo.GetCredentialsByUserID(txCtx, cmd.UserID)
		if err != nil {
			return err
		}

		if !h.hasher.Verify(creds.PasswordHash, cmd.CurrentPassword) {
			return domain.ErrInvalidCredentials
		}

		if err := repo.UpdatePasswordHash(txCtx, cmd.UserID, newHash, now); err != nil {
			return err
		}

		return repo.RevokeUserRefreshTokens(txCtx, cmd.UserID, now)
	})
}
