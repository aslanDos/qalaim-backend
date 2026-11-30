package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/google/uuid"
)

const userIDContextKey contextKey = "authenticated_user_id"

// AccessTokenParser validates an access token and extracts the subject user ID.
type AccessTokenParser interface {
	ParseAccessToken(token string) (uuid.UUID, error)
}

// ErrUnauthorized is returned by OpenAPI authentication checks when credentials are missing or invalid.
var ErrUnauthorized = errors.New("missing or invalid bearer token")

// WithUserID stores the authenticated user's UUID in ctx.
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDContextKey, userID)
}

// UserIDFromContext retrieves the authenticated user's UUID from ctx.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	if ctx == nil {
		return uuid.Nil, false
	}
	id, ok := ctx.Value(userIDContextKey).(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

// NewOpenAPIAuthFunc builds an openapi3filter.AuthenticationFunc that validates
// Bearer JWT tokens and injects the authenticated user ID into the request context.
func NewOpenAPIAuthFunc(parser AccessTokenParser) openapi3filter.AuthenticationFunc {
	return func(_ context.Context, input *openapi3filter.AuthenticationInput) error {
		if input.SecuritySchemeName != "bearerAuth" {
			return ErrUnauthorized
		}
		if parser == nil {
			return ErrUnauthorized
		}

		req := input.RequestValidationInput.Request
		authHeader := strings.TrimSpace(req.Header.Get("Authorization"))
		if authHeader == "" {
			return ErrUnauthorized
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return ErrUnauthorized
		}

		token := strings.TrimSpace(parts[1])
		if token == "" {
			return ErrUnauthorized
		}

		userID, err := parser.ParseAccessToken(token)
		if err != nil {
			return ErrUnauthorized
		}

		// Update the underlying *http.Request context so downstream chi handlers
		// receive the authenticated user ID.
		*req = *req.WithContext(WithUserID(req.Context(), userID))
		return nil
	}
}
