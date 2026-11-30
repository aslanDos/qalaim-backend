package application

import "qalaim-backend/internal/modules/auth/application/port"

// AuthResult contains an issued token pair and the authenticated user's profile.
type AuthResult struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
	User         port.UserSummary
}
