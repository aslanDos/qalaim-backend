package http

import (
	"context"
	"errors"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"qalaim-backend/internal/modules/users/application/query"
	"qalaim-backend/internal/modules/users/domain"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// Handler handles HTTP endpoints owned by the users module.
type Handler struct {
	getUser *query.GetUserHandler
}

// NewHandler constructs a users HTTP Handler.
func NewHandler(getUser *query.GetUserHandler) *Handler {
	return &Handler{getUser: getUser}
}

// GetCurrentUser handles GET /api/v1/users/me.
func (h *Handler) GetCurrentUser(ctx context.Context, _ generated.GetCurrentUserRequestObject) (generated.GetCurrentUserResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return unauthorizedResponse(ctx), nil
	}

	user, err := h.getUser.ByID(ctx, userID)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return notFoundResponse(ctx), nil
		}
		return nil, err
	}

	return generated.GetCurrentUser200JSONResponse{
		Id:        user.ID,
		Email:     openapi_types.Email(user.Email),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

func unauthorizedResponse(ctx context.Context) generated.GetCurrentUser401ApplicationProblemPlusJSONResponse {
	p := problem.Unauthorized("Authentication is required.")
	return generated.GetCurrentUser401ApplicationProblemPlusJSONResponse{
		UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse{
			Type:      p.Type,
			Title:     p.Title,
			Status:    p.Status,
			Detail:    p.Detail,
			Code:      p.Code,
			RequestId: reqIDPtr(ctx),
		},
	}
}

func notFoundResponse(ctx context.Context) generated.GetCurrentUser404ApplicationProblemPlusJSONResponse {
	p := problem.NotFound("User not found.")
	return generated.GetCurrentUser404ApplicationProblemPlusJSONResponse{
		NotFoundApplicationProblemPlusJSONResponse: generated.NotFoundApplicationProblemPlusJSONResponse{
			Type:      p.Type,
			Title:     p.Title,
			Status:    p.Status,
			Detail:    p.Detail,
			Code:      p.Code,
			RequestId: reqIDPtr(ctx),
		},
	}
}

func reqIDPtr(ctx context.Context) *string {
	reqID := middleware.RequestIDFromContext(ctx)
	if reqID == "" {
		return nil
	}
	return &reqID
}
