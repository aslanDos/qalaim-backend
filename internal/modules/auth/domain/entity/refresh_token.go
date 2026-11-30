package entity

import (
	"time"

	"github.com/google/uuid"
)

// RefreshToken represents a persisted, rotatable refresh token.
type RefreshToken struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	TokenHash    string
	FamilyID     uuid.UUID
	ExpiresAt    time.Time
	RevokedAt    *time.Time
	ReplacedByID *uuid.UUID
	CreatedAt    time.Time
}

// NewRefreshToken creates a RefreshToken entity with UUID v7 identifiers.
func NewRefreshToken(userID, familyID uuid.UUID, tokenHash string, expiresAt, now time.Time) RefreshToken {
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	if familyID == uuid.Nil {
		familyID, err = uuid.NewV7()
		if err != nil {
			familyID = uuid.New()
		}
	}

	return RefreshToken{
		ID:        id,
		UserID:    userID,
		TokenHash: tokenHash,
		FamilyID:  familyID,
		ExpiresAt: expiresAt.UTC(),
		CreatedAt: now.UTC(),
	}
}

// IsRevoked reports whether the token has been revoked.
func (t RefreshToken) IsRevoked() bool {
	return t.RevokedAt != nil
}

// IsExpired reports whether the token is expired at now.
func (t RefreshToken) IsExpired(now time.Time) bool {
	return !t.ExpiresAt.After(now.UTC())
}
