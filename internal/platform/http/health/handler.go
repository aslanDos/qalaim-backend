package health

import (
	"context"
	"log/slog"
	"time"

	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/middleware"
	"qalaim-backend/internal/platform/http/problem"
)

// ReadinessChecker verifies that a required dependency is reachable.
type ReadinessChecker interface {
	Ping(ctx context.Context) error
}

// Handler implements OpenAPI health probe endpoints.
type Handler struct {
	checker       ReadinessChecker
	healthTimeout time.Duration
	log           *slog.Logger
}

// NewHandler creates a health Handler with the given readiness checker and timeout.
func NewHandler(checker ReadinessChecker, healthTimeout time.Duration, log *slog.Logger) *Handler {
	return &Handler{
		checker:       checker,
		healthTimeout: healthTimeout,
		log:           log,
	}
}

// GetHealthLive handles GET /health/live without querying external dependencies.
func (h *Handler) GetHealthLive(_ context.Context, _ generated.GetHealthLiveRequestObject) (generated.GetHealthLiveResponseObject, error) {
	return generated.GetHealthLive200JSONResponse{
		Status: "ok",
	}, nil
}

// GetHealthReady handles GET /health/ready by checking PostgreSQL connectivity
// within a bounded timeout.
func (h *Handler) GetHealthReady(ctx context.Context, _ generated.GetHealthReadyRequestObject) (generated.GetHealthReadyResponseObject, error) {
	if h.checker == nil {
		return unavailableResponse(ctx, "Required dependency is unavailable."), nil
	}

	checkCtx, cancel := context.WithTimeout(ctx, h.healthTimeout)
	defer cancel()

	if err := h.checker.Ping(checkCtx); err != nil {
		if h.log != nil {
			h.log.WarnContext(ctx, "readiness check failed",
				slog.String("request_id", middleware.RequestIDFromContext(ctx)),
				slog.String("error", err.Error()),
			)
		}
		return unavailableResponse(ctx, "Required dependency is unavailable."), nil
	}

	return generated.GetHealthReady200JSONResponse{
		Status: "ready",
	}, nil
}

func unavailableResponse(ctx context.Context, detail string) generated.GetHealthReady503ApplicationProblemPlusJSONResponse {
	p := problem.ServiceUnavailable(detail)
	reqID := middleware.RequestIDFromContext(ctx)
	var reqIDPtr *string
	if reqID != "" {
		reqIDPtr = &reqID
	}

	return generated.GetHealthReady503ApplicationProblemPlusJSONResponse{
		ServiceUnavailableApplicationProblemPlusJSONResponse: generated.ServiceUnavailableApplicationProblemPlusJSONResponse{
			Type:      p.Type,
			Title:     p.Title,
			Status:    p.Status,
			Detail:    p.Detail,
			Code:      p.Code,
			RequestId: reqIDPtr,
		},
	}
}
