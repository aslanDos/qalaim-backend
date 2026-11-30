package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"qalaim-backend/internal/modules/auth/application"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

func toAuthResponse(res application.AuthResult) generated.AuthResponse {
	return generated.AuthResponse{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		TokenType:    res.TokenType,
		ExpiresIn:    int(res.ExpiresIn),
		User: generated.UserProfile{
			Id:        res.User.ID,
			Email:     openapi_types.Email(res.User.Email),
			CreatedAt: res.User.CreatedAt,
			UpdatedAt: res.User.UpdatedAt,
		},
	}
}

func toProblemDetails(ctx context.Context, p problem.Problem) generated.ProblemDetails {
	return generated.ProblemDetails{
		Type:      p.Type,
		Title:     p.Title,
		Status:    p.Status,
		Detail:    p.Detail,
		Code:      p.Code,
		RequestId: reqIDPtr(ctx),
	}
}

func reqIDPtr(ctx context.Context) *string {
	reqID := middleware.RequestIDFromContext(ctx)
	if reqID == "" {
		return nil
	}
	return &reqID
}
