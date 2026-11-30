package command

import (
	"context"
	"time"

	"github.com/google/uuid"

	"qalaim-backend/internal/modules/auth/application"
	"qalaim-backend/internal/modules/auth/application/port"
	"qalaim-backend/internal/modules/auth/domain/entity"
	"qalaim-backend/internal/modules/auth/domain/repository"
)

func issueTokenPair(
	ctx context.Context,
	repo repository.AuthRepository,
	tokens port.TokenService,
	user port.UserSummary,
	familyID uuid.UUID,
	now time.Time,
) (application.AuthResult, entity.RefreshToken, error) {
	accessToken, expiresIn, err := tokens.IssueAccessToken(user.ID)
	if err != nil {
		return application.AuthResult{}, entity.RefreshToken{}, err
	}

	rawRefresh, err := tokens.NewOpaqueToken()
	if err != nil {
		return application.AuthResult{}, entity.RefreshToken{}, err
	}

	refreshEntity := entity.NewRefreshToken(
		user.ID,
		familyID,
		tokens.HashOpaqueToken(rawRefresh),
		now.Add(tokens.RefreshTokenTTL()),
		now,
	)

	saved, err := repo.CreateRefreshToken(ctx, refreshEntity)
	if err != nil {
		return application.AuthResult{}, entity.RefreshToken{}, err
	}

	return application.AuthResult{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         user,
	}, saved, nil
}
