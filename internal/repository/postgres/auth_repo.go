package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/repository/db"
)

// AuthRepository implements service.AuthRepository backed by PostgreSQL via sqlc.
type AuthRepository struct {
	q *db.Queries
}

// NewAuthRepository creates a new AuthRepository.
func NewAuthRepository(q *db.Queries) *AuthRepository {
	return &AuthRepository{q: q}
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	u, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return domain.User{}, mapDBError("get user by id", err)
	}
	return mapDBUser(u), nil
}

func (r *AuthRepository) GetUserByIdentifierOrEmail(ctx context.Context, identifier string) (domain.User, error) {
	u, err := r.q.GetUserByIdentifierOrEmail(ctx, identifier)
	if err != nil {
		return domain.User{}, mapDBError("get user by identifier or email", err)
	}
	return mapDBUser(u), nil
}

func (r *AuthRepository) UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error {
	_, err := r.q.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           userID,
		PasswordHash: passwordHash,
	})
	return mapDBError("update user password", err)
}

func (r *AuthRepository) CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error) {
	rt, err := r.q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return domain.RefreshToken{}, mapDBError("create refresh token", err)
	}
	return mapDBRefreshToken(rt), nil
}

func (r *AuthRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error) {
	rt, err := r.q.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return domain.RefreshToken{}, mapDBError("get refresh token by hash", err)
	}
	return mapDBRefreshToken(rt), nil
}

func (r *AuthRepository) RevokeRefreshTokenByID(ctx context.Context, id uuid.UUID) error {
	return mapDBError("revoke refresh token by id", r.q.RevokeRefreshTokenByID(ctx, id))
}

func (r *AuthRepository) RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error {
	return mapDBError("revoke refresh token by hash", r.q.RevokeRefreshTokenByHash(ctx, tokenHash))
}

func (r *AuthRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error {
	return mapDBError("revoke all user refresh tokens", r.q.RevokeAllUserRefreshTokens(ctx, userID))
}

func mapDBUser(u db.User) domain.User {
	return domain.User{
		ID:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		Identifier:   u.Identifier,
		PasswordHash: u.PasswordHash,
		Role:         domain.Role(u.Role),
		ProdiID:      fromPgUUID(u.ProdiID),
		IsActive:     u.IsActive,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
}

func mapDBRefreshToken(rt db.RefreshToken) domain.RefreshToken {
	var revokedAt *time.Time
	if rt.RevokedAt.Valid {
		t := rt.RevokedAt.Time
		revokedAt = &t
	}
	return domain.RefreshToken{
		ID:        rt.ID,
		UserID:    rt.UserID,
		TokenHash: rt.TokenHash,
		ExpiresAt: rt.ExpiresAt,
		RevokedAt: revokedAt,
		CreatedAt: rt.CreatedAt,
	}
}
