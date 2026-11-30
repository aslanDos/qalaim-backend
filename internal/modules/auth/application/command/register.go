package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/application"
	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain/entity"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

// RegisterCommand holds input for registering a new user account.
type RegisterCommand struct {
	Email    string
	Password string
}

// RegisterHandler registers a new user, stores hashed credentials, and issues tokens.
type RegisterHandler struct {
	users  port.UserDirectory
	tx     repository.TxManager
	hasher port.PasswordHasher
	tokens port.TokenService
	now    func() time.Time
}

// NewRegisterHandler constructs a RegisterHandler.
func NewRegisterHandler(
	users port.UserDirectory,
	tx repository.TxManager,
	hasher port.PasswordHasher,
	tokens port.TokenService,
) *RegisterHandler {
	return &RegisterHandler{
		users:  users,
		tx:     tx,
		hasher: hasher,
		tokens: tokens,
		now:    time.Now,
	}
}

// Handle validates credentials, creates the user, and issues an initial token pair.
func (h *RegisterHandler) Handle(ctx context.Context, cmd RegisterCommand) (application.AuthResult, error) {
	if err := entity.ValidatePassword(cmd.Password); err != nil {
		return application.AuthResult{}, err
	}

	hash, err := h.hasher.Hash(cmd.Password)
	if err != nil {
		return application.AuthResult{}, err
	}

	user, err := h.users.CreateUser(ctx, cmd.Email)
	if err != nil {
		return application.AuthResult{}, err
	}

	now := h.now().UTC()
	var result application.AuthResult

	err = h.tx.WithinTx(ctx, func(txCtx context.Context, repo repository.AuthRepository) error {
		if err := repo.CreateCredentials(txCtx, entity.Credentials{
			UserID:       user.ID,
			PasswordHash: hash,
			UpdatedAt:    now,
		}); err != nil {
			return err
		}

		res, _, err := issueTokenPair(txCtx, repo, h.tokens, user, uuid.Nil, now)
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return application.AuthResult{}, err
	}

	return result, nil
}
