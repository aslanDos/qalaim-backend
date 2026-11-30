package command_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/auth/application/command"
	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/modules/auth/domain/entity"
	"qalaim-backend/internal/modules/auth/domain/repository"
	"qalaim-backend/internal/modules/auth/infrastructure/security"
)

type fakeUsersDir struct {
	user port.UserSummary
}

func (f fakeUsersDir) CreateUser(_ context.Context, _ string) (port.UserSummary, error) {
	return f.user, nil
}
func (f fakeUsersDir) GetByEmail(_ context.Context, _ string) (port.UserSummary, error) {
	return f.user, nil
}
func (f fakeUsersDir) GetByID(_ context.Context, _ uuid.UUID) (port.UserSummary, error) {
	return f.user, nil
}

type memAuthRepo struct {
	tokens        map[string]entity.RefreshToken
	revokedFamily uuid.UUID
}

func newMemAuthRepo() *memAuthRepo {
	return &memAuthRepo{tokens: make(map[string]entity.RefreshToken)}
}

func (m *memAuthRepo) WithinTx(ctx context.Context, fn func(context.Context, repository.AuthRepository) error) error {
	return fn(ctx, m)
}
func (m *memAuthRepo) CreateCredentials(context.Context, entity.Credentials) error { return nil }
func (m *memAuthRepo) GetCredentialsByUserID(context.Context, uuid.UUID) (entity.Credentials, error) {
	return entity.Credentials{}, nil
}
func (m *memAuthRepo) UpdatePasswordHash(context.Context, uuid.UUID, string, time.Time) error {
	return nil
}
func (m *memAuthRepo) CreateRefreshToken(_ context.Context, t entity.RefreshToken) (entity.RefreshToken, error) {
	m.tokens[t.TokenHash] = t
	return t, nil
}
func (m *memAuthRepo) GetRefreshTokenByHashForUpdate(_ context.Context, hash string) (entity.RefreshToken, error) {
	t, ok := m.tokens[hash]
	if !ok {
		return entity.RefreshToken{}, domain.ErrInvalidRefreshToken
	}
	return t, nil
}
func (m *memAuthRepo) RevokeRefreshToken(_ context.Context, id uuid.UUID, revokedAt time.Time, replacedByID *uuid.UUID) error {
	for h, t := range m.tokens {
		if t.ID == id {
			t.RevokedAt = &revokedAt
			t.ReplacedByID = replacedByID
			m.tokens[h] = t
		}
	}
	return nil
}
func (m *memAuthRepo) RevokeRefreshTokenFamily(_ context.Context, familyID uuid.UUID, revokedAt time.Time) error {
	m.revokedFamily = familyID
	for h, t := range m.tokens {
		if t.FamilyID == familyID && t.RevokedAt == nil {
			t.RevokedAt = &revokedAt
			m.tokens[h] = t
		}
	}
	return nil
}
func (m *memAuthRepo) RevokeUserRefreshTokens(context.Context, uuid.UUID, time.Time) error {
	return nil
}

func TestRefreshHandler_RotatesAndRevokesFamilyOnReuse(t *testing.T) {
	t.Parallel()

	userID := uuid.New()
	familyID := uuid.New()
	tokenSvc := security.NewJWTService("test-secret-key-32-chars-minimum!", "qalaim-backend", 15*time.Minute, 24*time.Hour)
	repo := newMemAuthRepo()

	rawInitial, err := tokenSvc.NewOpaqueToken()
	require.NoError(t, err)

	now := time.Now().UTC()
	_, err = repo.CreateRefreshToken(t.Context(), entity.NewRefreshToken(
		userID,
		familyID,
		tokenSvc.HashOpaqueToken(rawInitial),
		now.Add(time.Hour),
		now,
	))
	require.NoError(t, err)

	handler := command.NewRefreshHandler(fakeUsersDir{
		user: port.UserSummary{ID: userID, Email: "user@example.com"},
	}, repo, tokenSvc)

	// First refresh rotates token.
	res1, err := handler.Handle(t.Context(), command.RefreshCommand{RefreshToken: rawInitial})
	require.NoError(t, err)
	assert.NotEmpty(t, res1.AccessToken)
	assert.NotEqual(t, rawInitial, res1.RefreshToken)

	// Reusing the already-rotated initial token triggers family revocation.
	_, err = handler.Handle(t.Context(), command.RefreshCommand{RefreshToken: rawInitial})
	require.ErrorIs(t, err, domain.ErrRefreshTokenReused)
	assert.Equal(t, familyID, repo.revokedFamily)

	// The rotated token from res1 is now also revoked.
	_, err = handler.Handle(t.Context(), command.RefreshCommand{RefreshToken: res1.RefreshToken})
	require.ErrorIs(t, err, domain.ErrRefreshTokenReused)
}
