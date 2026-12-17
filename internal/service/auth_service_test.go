package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/security"
)

type mockAuthRepo struct {
	usersByID    map[uuid.UUID]domain.User
	usersByIdent map[string]domain.User
	tokensByHash map[string]domain.RefreshToken
	tokensByID   map[uuid.UUID]domain.RefreshToken
}

func newMockAuthRepo() *mockAuthRepo {
	return &mockAuthRepo{
		usersByID:    make(map[uuid.UUID]domain.User),
		usersByIdent: make(map[string]domain.User),
		tokensByHash: make(map[string]domain.RefreshToken),
		tokensByID:   make(map[uuid.UUID]domain.RefreshToken),
	}
}

func (m *mockAuthRepo) addUser(u domain.User) {
	m.usersByID[u.ID] = u
	m.usersByIdent[u.Email] = u
	m.usersByIdent[u.Identifier] = u
}

func (m *mockAuthRepo) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *mockAuthRepo) GetUserByIdentifierOrEmail(_ context.Context, identifier string) (domain.User, error) {
	u, ok := m.usersByIdent[identifier]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (m *mockAuthRepo) UpdateUserPassword(_ context.Context, userID uuid.UUID, passwordHash string) error {
	u, ok := m.usersByID[userID]
	if !ok {
		return domain.ErrNotFound
	}
	u.PasswordHash = passwordHash
	m.addUser(u)
	return nil
}

func (m *mockAuthRepo) CreateRefreshToken(_ context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error) {
	rt := domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now().UTC(),
	}
	m.tokensByHash[tokenHash] = rt
	m.tokensByID[rt.ID] = rt
	return rt, nil
}

func (m *mockAuthRepo) GetRefreshTokenByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	rt, ok := m.tokensByHash[tokenHash]
	if !ok {
		return domain.RefreshToken{}, domain.ErrNotFound
	}
	return rt, nil
}

func (m *mockAuthRepo) RevokeRefreshTokenByID(_ context.Context, id uuid.UUID) error {
	rt, ok := m.tokensByID[id]
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	rt.RevokedAt = &now
	m.tokensByID[id] = rt
	m.tokensByHash[rt.TokenHash] = rt
	return nil
}

func (m *mockAuthRepo) RevokeRefreshTokenByHash(_ context.Context, tokenHash string) error {
	rt, ok := m.tokensByHash[tokenHash]
	if !ok {
		return nil
	}
	now := time.Now().UTC()
	rt.RevokedAt = &now
	m.tokensByID[rt.ID] = rt
	m.tokensByHash[tokenHash] = rt
	return nil
}

func (m *mockAuthRepo) RevokeAllUserRefreshTokens(_ context.Context, userID uuid.UUID) error {
	now := time.Now().UTC()
	for id, rt := range m.tokensByID {
		if rt.UserID == userID && rt.RevokedAt == nil {
			rt.RevokedAt = &now
			m.tokensByID[id] = rt
			m.tokensByHash[rt.TokenHash] = rt
		}
	}
	return nil
}

func TestAuthService_LoginRefreshLogoutChangePassword(t *testing.T) {
	t.Parallel()

	repo := newMockAuthRepo()
	hash, err := security.HashPassword("Password123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	userID := uuid.New()
	repo.addUser(domain.User{
		ID:           userID,
		Name:         "Budi Santoso",
		Email:        "budi@kampus.ac.id",
		Identifier:   "202210370311001",
		PasswordHash: hash,
		Role:         domain.RoleMahasiswa,
		IsActive:     true,
	})

	jwtMgr, err := security.NewJWTManager("test-secret-key-at-least-32-chars", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}
	svc := NewAuthService(repo, jwtMgr, 7*24*time.Hour)
	ctx := context.Background()

	// Wrong password
	if _, err := svc.Login(ctx, "202210370311001", "wrong"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Login(wrong) error = %v, want ErrUnauthorized", err)
	}

	// Valid login
	res, err := svc.Login(ctx, "202210370311001", "Password123!")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if res.AccessToken == "" || res.RefreshToken == "" || res.ExpiresIn != 900 {
		t.Fatalf("unexpected Login result: %+v", res)
	}

	// Refresh rotation
	refreshed, err := svc.Refresh(ctx, res.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}
	if refreshed.RefreshToken == res.RefreshToken {
		t.Fatal("Refresh() did not rotate refresh token")
	}

	// Reusing old refresh token must fail and revoke all user tokens
	if _, err := svc.Refresh(ctx, res.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Refresh(reused) error = %v, want ErrUnauthorized", err)
	}
	if _, err := svc.Refresh(ctx, refreshed.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Refresh(after reuse revocation) error = %v, want ErrUnauthorized", err)
	}

	// Re-login, ChangePassword, and verify old password fails & new password works
	res2, err := svc.Login(ctx, "budi@kampus.ac.id", "Password123!")
	if err != nil {
		t.Fatalf("Login(email) error = %v", err)
	}
	if err := svc.ChangePassword(ctx, userID, "Password123!", "NewPassword456!"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	if _, err := svc.Refresh(ctx, res2.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Refresh(after password change) error = %v, want ErrUnauthorized", err)
	}

	res3, err := svc.Login(ctx, "202210370311001", "NewPassword456!")
	if err != nil {
		t.Fatalf("Login(new password) error = %v", err)
	}
	if err := svc.Logout(ctx, res3.RefreshToken); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if _, err := svc.Refresh(ctx, res3.RefreshToken); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("Refresh(after logout) error = %v, want ErrUnauthorized", err)
	}
}
