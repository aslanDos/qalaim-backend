package command

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/application"
	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

// LoginCommand holds credentials for email/password authentication.
type LoginCommand struct {
	Email    string
	Password string
}

// LoginHandler authenticates a user and issues an access/refresh token pair.
type LoginHandler struct {
	users  port.UserDirectory
	repo   repository.AuthRepository
	hasher port.PasswordHasher
	tokens port.TokenService
	now    func() time.Time
}

// NewLoginHandler constructs a LoginHandler.
func NewLoginHandler(
	users port.UserDirectory,
	repo repository.AuthRepository,
	hasher port.PasswordHasher,
	tokens port.TokenService,
) *LoginHandler {
	return &LoginHandler{
		users:  users,
		repo:   repo,
		hasher: hasher,
		tokens: tokens,
		now:    time.Now,
	}
}

// Handle verifies email and password and issues a new token pair.
func (h *LoginHandler) Handle(ctx context.Context, cmd LoginCommand) (application.AuthResult, error) {
	user, err := h.users.GetByEmail(ctx, cmd.Email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) || errors.Is(err, domain.ErrInvalidEmail) {
			return application.AuthResult{}, domain.ErrInvalidCredentials
		}
		return application.AuthResult{}, err
	}

	creds, err := h.repo.GetCredentialsByUserID(ctx, user.ID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return application.AuthResult{}, domain.ErrInvalidCredentials
		}
		return application.AuthResult{}, err
	}

	if !h.hasher.Verify(creds.PasswordHash, cmd.Password) {
		return application.AuthResult{}, domain.ErrInvalidCredentials
	}

	res, _, err := issueTokenPair(ctx, h.repo, h.tokens, user, uuid.Nil, h.now().UTC())
	if err != nil {
		return application.AuthResult{}, err
	}

	return res, nil
}
