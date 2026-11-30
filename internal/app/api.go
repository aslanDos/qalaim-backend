package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/modules/auth"
	authhttp "qalaim-backend/internal/modules/auth/delivery/http"
	"qalaim-backend/internal/modules/users"
	usershttp "qalaim-backend/internal/modules/users/delivery/http"
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/logger"
)

type apiServer struct {
	health *health.Handler
	auth   *authhttp.Handler
	users  *usershttp.Handler
}

func (s *apiServer) GetHealthLive(ctx context.Context, req generated.GetHealthLiveRequestObject) (generated.GetHealthLiveResponseObject, error) {
	return s.health.GetHealthLive(ctx, req)
}

func (s *apiServer) GetHealthReady(ctx context.Context, req generated.GetHealthReadyRequestObject) (generated.GetHealthReadyResponseObject, error) {
	return s.health.GetHealthReady(ctx, req)
}

func (s *apiServer) Register(ctx context.Context, req generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	return s.auth.Register(ctx, req)
}

func (s *apiServer) Login(ctx context.Context, req generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	return s.auth.Login(ctx, req)
}

func (s *apiServer) RefreshToken(ctx context.Context, req generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	return s.auth.RefreshToken(ctx, req)
}

func (s *apiServer) Logout(ctx context.Context, req generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	return s.auth.Logout(ctx, req)
}

func (s *apiServer) ChangePassword(ctx context.Context, req generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	return s.auth.ChangePassword(ctx, req)
}

func (s *apiServer) GetCurrentUser(ctx context.Context, req generated.GetCurrentUserRequestObject) (generated.GetCurrentUserResponseObject, error) {
	return s.users.GetCurrentUser(ctx, req)
}

// RunAPI composes and runs the HTTP API server until a termination signal is received.
func RunAPI(ctx context.Context) error {
	cfg, err := config.Load(config.ModeAPI)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.Logger, cfg.App)
	log.Info("starting api service")

	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(sigCtx, cfg.Database)
	if err != nil {
		log.Error("failed to initialize database pool", slog.String("error", err.Error()))
		return err
	}
	defer pool.Close()

	usersMod := users.NewModule(pool)
	authMod := auth.NewModule(pool, cfg.Auth, usersMod)
	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)

	composed := &apiServer{
		health: healthHandler,
		auth:   authMod.HTTPHandler,
		users:  usersMod.HTTPHandler,
	}

	router, err := httpserver.NewRouter(cfg, log, composed, authMod.TokenParser)
	if err != nil {
		log.Error("failed to build http router", slog.String("error", err.Error()))
		return err
	}

	srv := httpserver.NewServer(cfg.HTTP, router, log)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(sigCtx)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Error("http server exited with error", slog.String("error", err.Error()))
			return err
		}
		return nil
	case <-sigCtx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	var shutdownErr error
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("http server shutdown error", slog.String("error", err.Error()))
		shutdownErr = err
	}

	if err := <-errCh; err != nil {
		shutdownErr = errors.Join(shutdownErr, err)
	}

	log.Info("api service stopped")
	return shutdownErr
}
