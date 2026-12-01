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
	"qalaim-backend/internal/modules/catalog"
	"qalaim-backend/internal/modules/catalog/application/port"
	cataloghttp "qalaim-backend/internal/modules/catalog/delivery/http"
	catalogs3 "qalaim-backend/internal/modules/catalog/infrastructure/s3"
	"qalaim-backend/internal/modules/users"
	usershttp "qalaim-backend/internal/modules/users/delivery/http"
	"qalaim-backend/internal/modules/wishlists"
	wishlistshttp "qalaim-backend/internal/modules/wishlists/delivery/http"
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/logger"
)

type apiServer struct {
	health    *health.Handler
	auth      *authhttp.Handler
	users     *usershttp.Handler
	catalog   *cataloghttp.Handler
	wishlists *wishlistshttp.Handler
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

func (s *apiServer) ListCatalogCategories(ctx context.Context, req generated.ListCatalogCategoriesRequestObject) (generated.ListCatalogCategoriesResponseObject, error) {
	return s.catalog.ListCatalogCategories(ctx, req)
}

func (s *apiServer) CreateCatalogCategory(ctx context.Context, req generated.CreateCatalogCategoryRequestObject) (generated.CreateCatalogCategoryResponseObject, error) {
	return s.catalog.CreateCatalogCategory(ctx, req)
}

func (s *apiServer) GetCatalogCategory(ctx context.Context, req generated.GetCatalogCategoryRequestObject) (generated.GetCatalogCategoryResponseObject, error) {
	return s.catalog.GetCatalogCategory(ctx, req)
}

func (s *apiServer) UpdateCatalogCategory(ctx context.Context, req generated.UpdateCatalogCategoryRequestObject) (generated.UpdateCatalogCategoryResponseObject, error) {
	return s.catalog.UpdateCatalogCategory(ctx, req)
}

func (s *apiServer) DeleteCatalogCategory(ctx context.Context, req generated.DeleteCatalogCategoryRequestObject) (generated.DeleteCatalogCategoryResponseObject, error) {
	return s.catalog.DeleteCatalogCategory(ctx, req)
}

func (s *apiServer) ListCatalogItems(ctx context.Context, req generated.ListCatalogItemsRequestObject) (generated.ListCatalogItemsResponseObject, error) {
	return s.catalog.ListCatalogItems(ctx, req)
}

func (s *apiServer) CreateCatalogItem(ctx context.Context, req generated.CreateCatalogItemRequestObject) (generated.CreateCatalogItemResponseObject, error) {
	return s.catalog.CreateCatalogItem(ctx, req)
}

func (s *apiServer) GetCatalogItem(ctx context.Context, req generated.GetCatalogItemRequestObject) (generated.GetCatalogItemResponseObject, error) {
	return s.catalog.GetCatalogItem(ctx, req)
}

func (s *apiServer) UpdateCatalogItem(ctx context.Context, req generated.UpdateCatalogItemRequestObject) (generated.UpdateCatalogItemResponseObject, error) {
	return s.catalog.UpdateCatalogItem(ctx, req)
}

func (s *apiServer) DeleteCatalogItem(ctx context.Context, req generated.DeleteCatalogItemRequestObject) (generated.DeleteCatalogItemResponseObject, error) {
	return s.catalog.DeleteCatalogItem(ctx, req)
}

func (s *apiServer) UploadCatalogImage(ctx context.Context, req generated.UploadCatalogImageRequestObject) (generated.UploadCatalogImageResponseObject, error) {
	return s.catalog.UploadCatalogImage(ctx, req)
}

func (s *apiServer) PreviewCatalogLink(ctx context.Context, req generated.PreviewCatalogLinkRequestObject) (generated.PreviewCatalogLinkResponseObject, error) {
	return s.catalog.PreviewCatalogLink(ctx, req)
}

func (s *apiServer) ListWishlists(ctx context.Context, req generated.ListWishlistsRequestObject) (generated.ListWishlistsResponseObject, error) {
	return s.wishlists.ListWishlists(ctx, req)
}

func (s *apiServer) CreateWishlist(ctx context.Context, req generated.CreateWishlistRequestObject) (generated.CreateWishlistResponseObject, error) {
	return s.wishlists.CreateWishlist(ctx, req)
}

func (s *apiServer) GetSharedWishlist(ctx context.Context, req generated.GetSharedWishlistRequestObject) (generated.GetSharedWishlistResponseObject, error) {
	return s.wishlists.GetSharedWishlist(ctx, req)
}

func (s *apiServer) ReserveSharedWishlistItem(ctx context.Context, req generated.ReserveSharedWishlistItemRequestObject) (generated.ReserveSharedWishlistItemResponseObject, error) {
	return s.wishlists.ReserveSharedWishlistItem(ctx, req)
}

func (s *apiServer) CancelSharedWishlistItemReservation(ctx context.Context, req generated.CancelSharedWishlistItemReservationRequestObject) (generated.CancelSharedWishlistItemReservationResponseObject, error) {
	return s.wishlists.CancelSharedWishlistItemReservation(ctx, req)
}

func (s *apiServer) GetWishlist(ctx context.Context, req generated.GetWishlistRequestObject) (generated.GetWishlistResponseObject, error) {
	return s.wishlists.GetWishlist(ctx, req)
}

func (s *apiServer) UpdateWishlist(ctx context.Context, req generated.UpdateWishlistRequestObject) (generated.UpdateWishlistResponseObject, error) {
	return s.wishlists.UpdateWishlist(ctx, req)
}

func (s *apiServer) DeleteWishlist(ctx context.Context, req generated.DeleteWishlistRequestObject) (generated.DeleteWishlistResponseObject, error) {
	return s.wishlists.DeleteWishlist(ctx, req)
}

func (s *apiServer) EnableWishlistShare(ctx context.Context, req generated.EnableWishlistShareRequestObject) (generated.EnableWishlistShareResponseObject, error) {
	return s.wishlists.EnableWishlistShare(ctx, req)
}

func (s *apiServer) DisableWishlistShare(ctx context.Context, req generated.DisableWishlistShareRequestObject) (generated.DisableWishlistShareResponseObject, error) {
	return s.wishlists.DisableWishlistShare(ctx, req)
}

func (s *apiServer) AddWishlistItem(ctx context.Context, req generated.AddWishlistItemRequestObject) (generated.AddWishlistItemResponseObject, error) {
	return s.wishlists.AddWishlistItem(ctx, req)
}

func (s *apiServer) UpdateWishlistItem(ctx context.Context, req generated.UpdateWishlistItemRequestObject) (generated.UpdateWishlistItemResponseObject, error) {
	return s.wishlists.UpdateWishlistItem(ctx, req)
}

func (s *apiServer) RemoveWishlistItem(ctx context.Context, req generated.RemoveWishlistItemRequestObject) (generated.RemoveWishlistItemResponseObject, error) {
	return s.wishlists.RemoveWishlistItem(ctx, req)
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

	var imageStorage port.ImageStorage
	if cfg.S3.Enabled() {
		s3Storage, err := catalogs3.NewImageStorage(sigCtx, cfg.S3)
		if err != nil {
			log.Error("failed to initialize s3 image storage", slog.String("error", err.Error()))
			return err
		}
		if err := s3Storage.EnsureBucket(sigCtx); err != nil {
			log.Warn("failed to ensure s3 bucket on startup", slog.String("bucket", cfg.S3.Bucket), slog.String("error", err.Error()))
		}
		imageStorage = s3Storage
	}

	usersMod := users.NewModule(pool)
	authMod := auth.NewModule(pool, cfg.Auth, usersMod)
	catalogMod := catalog.NewModule(pool, imageStorage, cfg.S3.MaxImageBytes)
	wishlistsMod := wishlists.NewModule(pool, catalogMod)
	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)

	composed := &apiServer{
		health:    healthHandler,
		auth:      authMod.HTTPHandler,
		users:     usersMod.HTTPHandler,
		catalog:   catalogMod.HTTPHandler,
		wishlists: wishlistsMod.HTTPHandler,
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
