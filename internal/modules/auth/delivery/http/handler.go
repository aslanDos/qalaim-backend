package http

import (
	"context"
	"errors"

	"qalaim-backend/internal/modules/auth/application/command"
	"qalaim-backend/internal/modules/auth/domain"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// Handler implements auth HTTP endpoints using the generated StrictServerInterface types.
type Handler struct {
	register       *command.RegisterHandler
	login          *command.LoginHandler
	refresh        *command.RefreshHandler
	logout         *command.LogoutHandler
	changePassword *command.ChangePasswordHandler
}

// NewHandler constructs an auth HTTP Handler.
func NewHandler(
	register *command.RegisterHandler,
	login *command.LoginHandler,
	refresh *command.RefreshHandler,
	logout *command.LogoutHandler,
	changePassword *command.ChangePasswordHandler,
) *Handler {
	return &Handler{
		register:       register,
		login:          login,
		refresh:        refresh,
		logout:         logout,
		changePassword: changePassword,
	}
}

// Register handles POST /api/v1/auth/register.
func (h *Handler) Register(ctx context.Context, req generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	if req.Body == nil {
		return generated.Register400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: generated.BadRequestApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.BadRequest("Request body is required.")),
			),
		}, nil
	}

	res, err := h.register.Handle(ctx, command.RegisterCommand{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			return generated.Register409ApplicationProblemPlusJSONResponse{
				ConflictApplicationProblemPlusJSONResponse: generated.ConflictApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.Conflict("An account with this email already exists.")),
				),
			}, nil
		case errors.Is(err, domain.ErrInvalidEmail), errors.Is(err, domain.ErrWeakPassword):
			return generated.Register422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: generated.ValidationFailedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.ValidationFailed(err.Error())),
				),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.Register201JSONResponse(toAuthResponse(res)), nil
}

// Login handles POST /api/v1/auth/login.
func (h *Handler) Login(ctx context.Context, req generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	if req.Body == nil {
		return generated.Login400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: generated.BadRequestApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.BadRequest("Request body is required.")),
			),
		}, nil
	}

	res, err := h.login.Handle(ctx, command.LoginCommand{
		Email:    string(req.Body.Email),
		Password: req.Body.Password,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			return generated.Login401ApplicationProblemPlusJSONResponse{
				UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.Unauthorized("Invalid email or password.")),
				),
			}, nil
		}
		return nil, err
	}

	return generated.Login200JSONResponse(toAuthResponse(res)), nil
}

// RefreshToken handles POST /api/v1/auth/refresh.
func (h *Handler) RefreshToken(ctx context.Context, req generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	if req.Body == nil {
		return generated.RefreshToken400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: generated.BadRequestApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.BadRequest("Request body is required.")),
			),
		}, nil
	}

	res, err := h.refresh.Handle(ctx, command.RefreshCommand{
		RefreshToken: req.Body.RefreshToken,
	})
	if err != nil {
		if errors.Is(err, domain.ErrInvalidRefreshToken) || errors.Is(err, domain.ErrRefreshTokenReused) {
			return generated.RefreshToken401ApplicationProblemPlusJSONResponse{
				UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.Unauthorized("Invalid or expired refresh token.")),
				),
			}, nil
		}
		return nil, err
	}

	return generated.RefreshToken200JSONResponse(toAuthResponse(res)), nil
}

// Logout handles POST /api/v1/auth/logout.
func (h *Handler) Logout(ctx context.Context, req generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	if req.Body == nil {
		return generated.Logout400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: generated.BadRequestApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.BadRequest("Request body is required.")),
			),
		}, nil
	}

	if err := h.logout.Handle(ctx, command.LogoutCommand{
		RefreshToken: req.Body.RefreshToken,
	}); err != nil {
		return nil, err
	}

	return generated.Logout204Response{}, nil
}

// ChangePassword handles POST /api/v1/auth/change-password.
func (h *Handler) ChangePassword(ctx context.Context, req generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		return generated.ChangePassword401ApplicationProblemPlusJSONResponse{
			UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.Unauthorized("Authentication is required.")),
			),
		}, nil
	}

	if req.Body == nil {
		return generated.ChangePassword400ApplicationProblemPlusJSONResponse{
			BadRequestApplicationProblemPlusJSONResponse: generated.BadRequestApplicationProblemPlusJSONResponse(
				toProblemDetails(ctx, problem.BadRequest("Request body is required.")),
			),
		}, nil
	}

	err := h.changePassword.Handle(ctx, command.ChangePasswordCommand{
		UserID:          userID,
		CurrentPassword: req.Body.CurrentPassword,
		NewPassword:     req.Body.NewPassword,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			return generated.ChangePassword401ApplicationProblemPlusJSONResponse{
				UnauthorizedApplicationProblemPlusJSONResponse: generated.UnauthorizedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.Unauthorized("Current password is incorrect.")),
				),
			}, nil
		case errors.Is(err, domain.ErrWeakPassword):
			return generated.ChangePassword422ApplicationProblemPlusJSONResponse{
				ValidationFailedApplicationProblemPlusJSONResponse: generated.ValidationFailedApplicationProblemPlusJSONResponse(
					toProblemDetails(ctx, problem.ValidationFailed(err.Error())),
				),
			}, nil
		default:
			return nil, err
		}
	}

	return generated.ChangePassword204Response{}, nil
}
