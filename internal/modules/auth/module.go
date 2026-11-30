package auth

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/config"
	"qalaim-backend/internal/modules/auth/application/command"
	authhttp "qalaim-backend/internal/modules/auth/delivery/http"
	"qalaim-backend/internal/modules/auth/infrastructure"
	"qalaim-backend/internal/modules/auth/infrastructure/postgres"
	"qalaim-backend/internal/modules/auth/infrastructure/security"
	"qalaim-backend/internal/modules/users"
	"qalaim-backend/internal/platform/http/middleware"
)

// Module exposes the auth HTTP handler and access token parser for platform middleware.
type Module struct {
	HTTPHandler *authhttp.Handler
	TokenParser middleware.AccessTokenParser
}

// NewModule wires the auth module using manual dependency injection.
func NewModule(pool *pgxpool.Pool, cfg config.AuthConfig, usersMod *users.Module) *Module {
	repo := postgres.NewAuthRepository(pool)
	txManager := postgres.NewTxManager(pool)
	hasher := security.NewBcryptHasher(cfg.BcryptCost)
	tokenSvc := security.NewJWTService(cfg.JWTSecret, cfg.JWTIssuer, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	usersAdapter := infrastructure.NewUsersAdapter(usersMod)

	registerCmd := command.NewRegisterHandler(usersAdapter, txManager, hasher, tokenSvc)
	loginCmd := command.NewLoginHandler(usersAdapter, repo, hasher, tokenSvc)
	refreshCmd := command.NewRefreshHandler(usersAdapter, txManager, tokenSvc)
	logoutCmd := command.NewLogoutHandler(txManager, tokenSvc)
	changePasswordCmd := command.NewChangePasswordHandler(txManager, hasher)

	httpHandler := authhttp.NewHandler(
		registerCmd,
		loginCmd,
		refreshCmd,
		logoutCmd,
		changePasswordCmd,
	)

	return &Module{
		HTTPHandler: httpHandler,
		TokenParser: tokenSvc,
	}
}
