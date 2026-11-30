package security_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"qalaim-backend/internal/modules/auth/infrastructure/security"
)

func TestJWTService_IssueAndParseAccessToken(t *testing.T) {
	t.Parallel()

	svc := security.NewJWTService("test-secret-key-32-chars-minimum!", "qalaim-backend", 15*time.Minute, 24*time.Hour)
	userID, err := uuid.NewV7()
	require.NoError(t, err)

	token, expiresIn, err := svc.IssueAccessToken(userID)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Equal(t, int64(900), expiresIn)

	parsedID, err := svc.ParseAccessToken(token)
	require.NoError(t, err)
	assert.Equal(t, userID, parsedID)
}

func TestJWTService_RejectsWrongSecretAndOpaqueTokens(t *testing.T) {
	t.Parallel()

	issuerSvc := security.NewJWTService("secret-one-32-characters-minimum!", "qalaim-backend", 15*time.Minute, 24*time.Hour)
	otherSvc := security.NewJWTService("secret-two-32-characters-minimum!", "qalaim-backend", 15*time.Minute, 24*time.Hour)

	userID := uuid.New()
	token, _, err := issuerSvc.IssueAccessToken(userID)
	require.NoError(t, err)

	_, err = otherSvc.ParseAccessToken(token)
	require.Error(t, err)

	opaque1, err := issuerSvc.NewOpaqueToken()
	require.NoError(t, err)
	opaque2, err := issuerSvc.NewOpaqueToken()
	require.NoError(t, err)
	assert.NotEqual(t, opaque1, opaque2)
	assert.Equal(t, issuerSvc.HashOpaqueToken(opaque1), issuerSvc.HashOpaqueToken(opaque1))
	assert.NotEqual(t, opaque1, issuerSvc.HashOpaqueToken(opaque1))
}

func TestBcryptHasher(t *testing.T) {
	t.Parallel()

	hasher := security.NewBcryptHasher(4)
	hash, err := hasher.Hash("strong-password-123")
	require.NoError(t, err)
	assert.NotEqual(t, "strong-password-123", hash)
	assert.True(t, hasher.Verify(hash, "strong-password-123"))
	assert.False(t, hasher.Verify(hash, "wrong-password"))
}
