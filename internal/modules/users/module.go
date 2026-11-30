package users

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"qalaim-backend/internal/modules/users/application/command"
	"qalaim-backend/internal/modules/users/application/query"
	usershttp "qalaim-backend/internal/modules/users/delivery/http"
	"qalaim-backend/internal/modules/users/domain/entity"
	"qalaim-backend/internal/modules/users/infrastructure/postgres"
)

// PublicUser is the public cross-module projection of a user profile.
type PublicUser struct {
	ID        uuid.UUID
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Module exposes the public contract and HTTP handler for the users module.
type Module struct {
	createUser  *command.CreateUserHandler
	getUser     *query.GetUserHandler
	HTTPHandler *usershttp.Handler
}

// NewModule wires the users module using manual dependency injection.
func NewModule(pool *pgxpool.Pool) *Module {
	repo := postgres.NewUserRepository(pool)
	createCmd := command.NewCreateUserHandler(repo)
	getQuery := query.NewGetUserHandler(repo)
	httpHandler := usershttp.NewHandler(getQuery)

	return &Module{
		createUser:  createCmd,
		getUser:     getQuery,
		HTTPHandler: httpHandler,
	}
}

// CreateUser creates a new user profile via the users module.
func (m *Module) CreateUser(ctx context.Context, email string) (PublicUser, error) {
	u, err := m.createUser.Handle(ctx, email)
	if err != nil {
		return PublicUser{}, err
	}
	return toPublicUser(u), nil
}

// GetByID retrieves a user profile by UUID.
func (m *Module) GetByID(ctx context.Context, id uuid.UUID) (PublicUser, error) {
	u, err := m.getUser.ByID(ctx, id)
	if err != nil {
		return PublicUser{}, err
	}
	return toPublicUser(u), nil
}

// GetByEmail retrieves a user profile by email.
func (m *Module) GetByEmail(ctx context.Context, email string) (PublicUser, error) {
	u, err := m.getUser.ByEmail(ctx, email)
	if err != nil {
		return PublicUser{}, err
	}
	return toPublicUser(u), nil
}

func toPublicUser(u entity.User) PublicUser {
	return PublicUser{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
