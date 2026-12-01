//go:build integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/modules/auth"
	authhttp "qalaim-backend/internal/modules/auth/delivery/http"
	"qalaim-backend/internal/modules/catalog"
	cataloghttp "qalaim-backend/internal/modules/catalog/delivery/http"
	"qalaim-backend/internal/modules/users"
	usershttp "qalaim-backend/internal/modules/users/delivery/http"
	"qalaim-backend/internal/modules/wishlists"
	wishlistshttp "qalaim-backend/internal/modules/wishlists/delivery/http"
	"qalaim-backend/internal/platform/database"
	httpserver "qalaim-backend/internal/platform/http"
	"qalaim-backend/internal/platform/http/generated"
	"qalaim-backend/internal/platform/http/health"
	"qalaim-backend/internal/platform/http/problem"
	"qalaim-backend/internal/platform/jobs"
)

type integrationServer struct {
	health    *health.Handler
	auth      *authhttp.Handler
	users     *usershttp.Handler
	catalog   *cataloghttp.Handler
	wishlists *wishlistshttp.Handler
}

func (s *integrationServer) GetHealthLive(ctx context.Context, req generated.GetHealthLiveRequestObject) (generated.GetHealthLiveResponseObject, error) {
	return s.health.GetHealthLive(ctx, req)
}
func (s *integrationServer) GetHealthReady(ctx context.Context, req generated.GetHealthReadyRequestObject) (generated.GetHealthReadyResponseObject, error) {
	return s.health.GetHealthReady(ctx, req)
}
func (s *integrationServer) Register(ctx context.Context, req generated.RegisterRequestObject) (generated.RegisterResponseObject, error) {
	return s.auth.Register(ctx, req)
}
func (s *integrationServer) Login(ctx context.Context, req generated.LoginRequestObject) (generated.LoginResponseObject, error) {
	return s.auth.Login(ctx, req)
}
func (s *integrationServer) RefreshToken(ctx context.Context, req generated.RefreshTokenRequestObject) (generated.RefreshTokenResponseObject, error) {
	return s.auth.RefreshToken(ctx, req)
}
func (s *integrationServer) Logout(ctx context.Context, req generated.LogoutRequestObject) (generated.LogoutResponseObject, error) {
	return s.auth.Logout(ctx, req)
}
func (s *integrationServer) ChangePassword(ctx context.Context, req generated.ChangePasswordRequestObject) (generated.ChangePasswordResponseObject, error) {
	return s.auth.ChangePassword(ctx, req)
}
func (s *integrationServer) GetCurrentUser(ctx context.Context, req generated.GetCurrentUserRequestObject) (generated.GetCurrentUserResponseObject, error) {
	return s.users.GetCurrentUser(ctx, req)
}
func (s *integrationServer) ListCatalogCategories(ctx context.Context, req generated.ListCatalogCategoriesRequestObject) (generated.ListCatalogCategoriesResponseObject, error) {
	return s.catalog.ListCatalogCategories(ctx, req)
}
func (s *integrationServer) CreateCatalogCategory(ctx context.Context, req generated.CreateCatalogCategoryRequestObject) (generated.CreateCatalogCategoryResponseObject, error) {
	return s.catalog.CreateCatalogCategory(ctx, req)
}
func (s *integrationServer) GetCatalogCategory(ctx context.Context, req generated.GetCatalogCategoryRequestObject) (generated.GetCatalogCategoryResponseObject, error) {
	return s.catalog.GetCatalogCategory(ctx, req)
}
func (s *integrationServer) UpdateCatalogCategory(ctx context.Context, req generated.UpdateCatalogCategoryRequestObject) (generated.UpdateCatalogCategoryResponseObject, error) {
	return s.catalog.UpdateCatalogCategory(ctx, req)
}
func (s *integrationServer) DeleteCatalogCategory(ctx context.Context, req generated.DeleteCatalogCategoryRequestObject) (generated.DeleteCatalogCategoryResponseObject, error) {
	return s.catalog.DeleteCatalogCategory(ctx, req)
}
func (s *integrationServer) ListCatalogItems(ctx context.Context, req generated.ListCatalogItemsRequestObject) (generated.ListCatalogItemsResponseObject, error) {
	return s.catalog.ListCatalogItems(ctx, req)
}
func (s *integrationServer) CreateCatalogItem(ctx context.Context, req generated.CreateCatalogItemRequestObject) (generated.CreateCatalogItemResponseObject, error) {
	return s.catalog.CreateCatalogItem(ctx, req)
}
func (s *integrationServer) GetCatalogItem(ctx context.Context, req generated.GetCatalogItemRequestObject) (generated.GetCatalogItemResponseObject, error) {
	return s.catalog.GetCatalogItem(ctx, req)
}
func (s *integrationServer) UpdateCatalogItem(ctx context.Context, req generated.UpdateCatalogItemRequestObject) (generated.UpdateCatalogItemResponseObject, error) {
	return s.catalog.UpdateCatalogItem(ctx, req)
}
func (s *integrationServer) DeleteCatalogItem(ctx context.Context, req generated.DeleteCatalogItemRequestObject) (generated.DeleteCatalogItemResponseObject, error) {
	return s.catalog.DeleteCatalogItem(ctx, req)
}
func (s *integrationServer) UploadCatalogImage(ctx context.Context, req generated.UploadCatalogImageRequestObject) (generated.UploadCatalogImageResponseObject, error) {
	return s.catalog.UploadCatalogImage(ctx, req)
}
func (s *integrationServer) PreviewCatalogLink(ctx context.Context, req generated.PreviewCatalogLinkRequestObject) (generated.PreviewCatalogLinkResponseObject, error) {
	return s.catalog.PreviewCatalogLink(ctx, req)
}
func (s *integrationServer) ListWishlists(ctx context.Context, req generated.ListWishlistsRequestObject) (generated.ListWishlistsResponseObject, error) {
	return s.wishlists.ListWishlists(ctx, req)
}
func (s *integrationServer) CreateWishlist(ctx context.Context, req generated.CreateWishlistRequestObject) (generated.CreateWishlistResponseObject, error) {
	return s.wishlists.CreateWishlist(ctx, req)
}
func (s *integrationServer) GetSharedWishlist(ctx context.Context, req generated.GetSharedWishlistRequestObject) (generated.GetSharedWishlistResponseObject, error) {
	return s.wishlists.GetSharedWishlist(ctx, req)
}
func (s *integrationServer) ReserveSharedWishlistItem(ctx context.Context, req generated.ReserveSharedWishlistItemRequestObject) (generated.ReserveSharedWishlistItemResponseObject, error) {
	return s.wishlists.ReserveSharedWishlistItem(ctx, req)
}
func (s *integrationServer) CancelSharedWishlistItemReservation(ctx context.Context, req generated.CancelSharedWishlistItemReservationRequestObject) (generated.CancelSharedWishlistItemReservationResponseObject, error) {
	return s.wishlists.CancelSharedWishlistItemReservation(ctx, req)
}
func (s *integrationServer) GetWishlist(ctx context.Context, req generated.GetWishlistRequestObject) (generated.GetWishlistResponseObject, error) {
	return s.wishlists.GetWishlist(ctx, req)
}
func (s *integrationServer) UpdateWishlist(ctx context.Context, req generated.UpdateWishlistRequestObject) (generated.UpdateWishlistResponseObject, error) {
	return s.wishlists.UpdateWishlist(ctx, req)
}
func (s *integrationServer) DeleteWishlist(ctx context.Context, req generated.DeleteWishlistRequestObject) (generated.DeleteWishlistResponseObject, error) {
	return s.wishlists.DeleteWishlist(ctx, req)
}
func (s *integrationServer) EnableWishlistShare(ctx context.Context, req generated.EnableWishlistShareRequestObject) (generated.EnableWishlistShareResponseObject, error) {
	return s.wishlists.EnableWishlistShare(ctx, req)
}
func (s *integrationServer) DisableWishlistShare(ctx context.Context, req generated.DisableWishlistShareRequestObject) (generated.DisableWishlistShareResponseObject, error) {
	return s.wishlists.DisableWishlistShare(ctx, req)
}
func (s *integrationServer) AddWishlistItem(ctx context.Context, req generated.AddWishlistItemRequestObject) (generated.AddWishlistItemResponseObject, error) {
	return s.wishlists.AddWishlistItem(ctx, req)
}
func (s *integrationServer) UpdateWishlistItem(ctx context.Context, req generated.UpdateWishlistItemRequestObject) (generated.UpdateWishlistItemResponseObject, error) {
	return s.wishlists.UpdateWishlistItem(ctx, req)
}
func (s *integrationServer) RemoveWishlistItem(ctx context.Context, req generated.RemoveWishlistItemRequestObject) (generated.RemoveWishlistItemResponseObject, error) {
	return s.wishlists.RemoveWishlistItem(ctx, req)
}

func TestPostgres_Migrations_River_Auth_And_Users(t *testing.T) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("qalaim_test"),
		postgres.WithUsername("qalaim"),
		postgres.WithPassword("qalaim"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, pgContainer.Terminate(context.Background()))
	})

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		App: config.AppConfig{
			Name:        "qalaim-backend",
			Environment: "test",
		},
		HTTP: config.HTTPConfig{
			MaxBodyBytes: 1 << 20,
		},
		Database: config.DatabaseConfig{
			URL:             connStr,
			MaxConns:        5,
			MinConns:        1,
			MaxConnLifetime: time.Hour,
			MaxConnIdleTime: 10 * time.Minute,
			HealthTimeout:   3 * time.Second,
		},
		Worker: config.WorkerConfig{
			Enabled:         true,
			MaxJobs:         2,
			ShutdownTimeout: 5 * time.Second,
		},
		Auth: config.AuthConfig{
			JWTSecret:       "integration-test-jwt-secret-32chars!",
			JWTIssuer:       "qalaim-backend",
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 24 * time.Hour,
			BcryptCost:      4,
		},
	}

	pool, err := database.NewPool(ctx, cfg.Database)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	// Apply Goose application migrations (users + auth tables).
	migrator := database.NewMigrator(pool, "../../migrations", log)
	t.Cleanup(func() { _ = migrator.Close() })
	require.NoError(t, migrator.Up(ctx))
	require.NoError(t, migrator.Status(ctx))

	// Apply official River schema migrations and verify client lifecycle.
	require.NoError(t, jobs.MigrateUp(ctx, pool, log))
	riverClient, err := jobs.NewClient(pool, cfg.Worker, log, nil)
	require.NoError(t, err)
	waitCtx, cancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancel()
	require.NoError(t, jobs.StartAndWait(waitCtx, riverClient, cfg.Worker, log, false))

	// Wire modules and HTTP router.
	usersMod := users.NewModule(pool)
	authMod := auth.NewModule(pool, cfg.Auth, usersMod)
	catalogMod := catalog.NewModule(pool, nil, cfg.S3.MaxImageBytes)
	wishlistsMod := wishlists.NewModule(pool, catalogMod)
	healthHandler := health.NewHandler(pool, cfg.Database.HealthTimeout, log)
	router, err := httpserver.NewRouter(cfg, log, &integrationServer{
		health:    healthHandler,
		auth:      authMod.HTTPHandler,
		users:     usersMod.HTTPHandler,
		catalog:   catalogMod.HTTPHandler,
		wishlists: wishlistsMod.HTTPHandler,
	}, authMod.TokenParser)
	require.NoError(t, err)

	// 1. Readiness returns 200.
	rec := doJSON(t, router, http.MethodGet, "/health/ready", nil, "")
	assert.Equal(t, http.StatusOK, rec.Code)

	// 2. Protected /api/v1/users/me rejects unauthenticated request with 401 Problem Details.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/users/me", nil, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, problem.ContentType, rec.Header().Get("Content-Type"))

	// 3. Register new user -> 201.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "Alice@Example.com",
		"password": "strong-password-123",
	}, "")
	require.Equal(t, http.StatusCreated, rec.Code)

	var regResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &regResp))
	assert.NotEmpty(t, regResp.AccessToken)
	assert.NotEmpty(t, regResp.RefreshToken)
	assert.Equal(t, "Bearer", regResp.TokenType)
	assert.Equal(t, "alice@example.com", string(regResp.User.Email))

	// 4. Duplicate registration -> 409 Conflict.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	assert.Equal(t, http.StatusConflict, rec.Code)

	// 5. GET /api/v1/users/me with Bearer token -> 200.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/users/me", nil, regResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	var me generated.UserProfile
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &me))
	assert.Equal(t, regResp.User.Id, me.Id)
	assert.Equal(t, "alice@example.com", string(me.Email))

	// 6. Refresh token rotation -> 200, then reuse of old token -> 401 + family revoked.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": regResp.RefreshToken,
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var refreshResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &refreshResp))
	assert.NotEqual(t, regResp.RefreshToken, refreshResp.RefreshToken)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": regResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// 7. Login -> 200.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var loginResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &loginResp))

	// 8. Change password -> 204, old password fails, new password succeeds.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/change-password", map[string]string{
		"current_password": "strong-password-123",
		"new_password":     "newer-password-456",
	}, loginResp.AccessToken)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "strong-password-123",
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "newer-password-456",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var newLoginResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &newLoginResp))

	// 9. Logout -> 204, refresh token rejected.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/logout", map[string]string{
		"refresh_token": newLoginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": newLoginResp.RefreshToken,
	}, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// 10. Catalog CRUD, search, filtering, and user isolation.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/catalog/categories", map[string]string{
		"name":        "Footwear",
		"description": "Running and casual shoes",
	}, newLoginResp.AccessToken)
	require.Equal(t, http.StatusCreated, rec.Code)
	var catResp generated.CatalogCategory
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &catResp))
	assert.Equal(t, "Footwear", catResp.Name)

	// Case-insensitive duplicate category name -> 409 Conflict.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/catalog/categories", map[string]string{
		"name": "footwear",
	}, newLoginResp.AccessToken)
	assert.Equal(t, http.StatusConflict, rec.Code)

	// Create catalog item linked to category.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/catalog/items", map[string]any{
		"category_id": catResp.Id.String(),
		"title":       "Pegasus 41",
		"url":         "https://example.com/pegasus-41",
		"price_minor": 14000,
		"currency":    "USD",
		"store":       "Nike",
		"notes":       "Wait for seasonal sale",
	}, newLoginResp.AccessToken)
	require.Equal(t, http.StatusCreated, rec.Code)
	var itemResp generated.CatalogItem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &itemResp))
	assert.Equal(t, "Pegasus 41", itemResp.Title)
	require.NotNil(t, itemResp.CategoryId)
	assert.Equal(t, catResp.Id, *itemResp.CategoryId)

	// Search items by query and store.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/catalog/items?q=pegasus&store=nike", nil, newLoginResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	var listResp generated.CatalogItemListResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
	assert.Equal(t, int64(1), listResp.Total)
	require.Len(t, listResp.Items, 1)

	// Register second user and verify isolation (cannot access Alice's category or item).
	rec = doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "bob@example.com",
		"password": "bob-password-123",
	}, "")
	require.Equal(t, http.StatusCreated, rec.Code)
	var bobResp generated.AuthResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &bobResp))

	rec = doJSON(t, router, http.MethodGet, "/api/v1/catalog/items/"+itemResp.Id.String(), nil, bobResp.AccessToken)
	assert.Equal(t, http.StatusNotFound, rec.Code)

	// Delete Alice's category -> 204, item remains uncategorized.
	rec = doJSON(t, router, http.MethodDelete, "/api/v1/catalog/categories/"+catResp.Id.String(), nil, newLoginResp.AccessToken)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodGet, "/api/v1/catalog/items?uncategorized=true", nil, newLoginResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listResp))
	assert.Equal(t, int64(1), listResp.Total)
	require.Len(t, listResp.Items, 1)
	assert.Nil(t, listResp.Items[0].CategoryId)

	// 11. Wishlists CRUD, priority, summary, guest reservations, and surprise mode.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/wishlists", map[string]any{
		"title":                    "Birthday Gifts",
		"description":              "Ideas for December",
		"hide_reserved_from_owner": true,
	}, newLoginResp.AccessToken)
	require.Equal(t, http.StatusCreated, rec.Code)
	var wlResp generated.Wishlist
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &wlResp))
	assert.Equal(t, "Birthday Gifts", wlResp.Title)
	assert.True(t, wlResp.HideReservedFromOwner)
	assert.False(t, wlResp.IsShared)

	// Add Alice's catalog item to wishlist with high priority.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/wishlists/"+wlResp.Id.String()+"/items", map[string]any{
		"catalog_item_id": itemResp.Id.String(),
		"priority":        "high",
		"note":            "US 10",
	}, newLoginResp.AccessToken)
	require.Equal(t, http.StatusCreated, rec.Code)
	var wlItemResp generated.WishlistItem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &wlItemResp))
	assert.Equal(t, generated.Wanted, wlItemResp.Status)
	assert.Equal(t, generated.High, wlItemResp.Priority)
	assert.Equal(t, "Pegasus 41", wlItemResp.Item.Title)

	// Enable share link -> public unauthenticated GET /api/v1/wishlists/shared/{token} succeeds.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/wishlists/"+wlResp.Id.String()+"/share", nil, newLoginResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &wlResp))
	assert.True(t, wlResp.IsShared)
	require.NotNil(t, wlResp.ShareToken)

	// Guest reserves item without authentication -> 200 with reservation_token.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/wishlists/shared/"+*wlResp.ShareToken+"/items/"+wlItemResp.Id.String()+"/reserve", map[string]string{
		"guest_name": "Bob",
	}, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var reserveResp generated.ReserveWishlistItemResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &reserveResp))
	assert.Equal(t, generated.Reserved, reserveResp.Item.Status)
	assert.Equal(t, "Bob", reserveResp.Item.ReservedByName)
	assert.NotEmpty(t, reserveResp.ReservationToken)

	// Second guest trying to reserve the same item gets 409 Conflict.
	rec = doJSON(t, router, http.MethodPost, "/api/v1/wishlists/shared/"+*wlResp.ShareToken+"/items/"+wlItemResp.Id.String()+"/reserve", map[string]string{
		"guest_name": "Charlie",
	}, "")
	assert.Equal(t, http.StatusConflict, rec.Code)

	// Guest view shows reserved status and summary.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/wishlists/shared/"+*wlResp.ShareToken, nil, "")
	require.Equal(t, http.StatusOK, rec.Code)
	var sharedResp generated.SharedWishlistResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sharedResp))
	assert.Equal(t, "Birthday Gifts", sharedResp.Title)
	assert.Equal(t, 1, sharedResp.Summary.ReservedCount)
	require.Len(t, sharedResp.Summary.TotalsByCurrency, 1)
	assert.Equal(t, "USD", sharedResp.Summary.TotalsByCurrency[0].Currency)
	assert.Equal(t, int64(14000), sharedResp.Summary.TotalsByCurrency[0].ReservedMinor)
	require.Len(t, sharedResp.Items, 1)
	assert.Equal(t, generated.Reserved, sharedResp.Items[0].Status)

	// Owner view respects surprise mode (hide_reserved_from_owner=true): masks reserved as wanted.
	rec = doJSON(t, router, http.MethodGet, "/api/v1/wishlists/"+wlResp.Id.String()+"?sort=priority", nil, newLoginResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	var ownerDetail generated.WishlistDetail
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ownerDetail))
	assert.Equal(t, 1, ownerDetail.Summary.WantedCount)
	assert.Equal(t, 0, ownerDetail.Summary.ReservedCount)
	require.Len(t, ownerDetail.Items, 1)
	assert.Equal(t, generated.Wanted, ownerDetail.Items[0].Status)
	assert.Empty(t, ownerDetail.Items[0].ReservedByName)

	// Wrong reservation token returns 401; valid token cancels reservation -> 204.
	cancelPath := "/api/v1/wishlists/shared/" + *wlResp.ShareToken + "/items/" + wlItemResp.Id.String() + "/reserve"
	rec = doJSONWithHeaders(t, router, http.MethodDelete, cancelPath, nil, "", map[string]string{"X-Reservation-Token": "wrong-token"})
	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	rec = doJSONWithHeaders(t, router, http.MethodDelete, cancelPath, nil, "", map[string]string{"X-Reservation-Token": reserveResp.ReservationToken})
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// Owner updates wishlist item status to purchased.
	rec = doJSON(t, router, http.MethodPatch, "/api/v1/wishlists/"+wlResp.Id.String()+"/items/"+wlItemResp.Id.String(), map[string]string{
		"status": "purchased",
	}, newLoginResp.AccessToken)
	require.Equal(t, http.StatusOK, rec.Code)
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &wlItemResp))
	assert.Equal(t, generated.Purchased, wlItemResp.Status)

	// Disable share link -> public link returns 404.
	rec = doJSON(t, router, http.MethodDelete, "/api/v1/wishlists/"+wlResp.Id.String()+"/share", nil, newLoginResp.AccessToken)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	rec = doJSON(t, router, http.MethodGet, "/api/v1/wishlists/shared/"+*wlResp.ShareToken, nil, "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func doJSONWithHeaders(t *testing.T, h http.Handler, method, path string, body any, bearer string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequestWithContext(t.Context(), method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, bearer string) *httptest.ResponseRecorder {
	t.Helper()
	return doJSONWithHeaders(t, h, method, path, body, bearer, nil)
}
