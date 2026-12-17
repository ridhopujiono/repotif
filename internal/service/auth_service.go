package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/security"
)

// AuthRepository defines the persistence operations required by AuthService.
type AuthRepository interface {
	GetUserByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	GetUserByIdentifierOrEmail(ctx context.Context, identifier string) (domain.User, error)
	UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error

	CreateRefreshToken(ctx context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error)
	GetRefreshTokenByHash(ctx context.Context, tokenHash string) (domain.RefreshToken, error)
	RevokeRefreshTokenByID(ctx context.Context, id uuid.UUID) error
	RevokeRefreshTokenByHash(ctx context.Context, tokenHash string) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error
}

// AuthResult represents the payload returned after login or token refresh.
type AuthResult struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int64       `json:"expires_in"`
	User         domain.User `json:"user"`
}

// AuthService handles user authentication, token rotation, and password changes.
type AuthService struct {
	repo       AuthRepository
	jwtMgr     *security.JWTManager
	refreshTTL time.Duration
	now        func() time.Time
}

// NewAuthService creates a new AuthService.
func NewAuthService(repo AuthRepository, jwtMgr *security.JWTManager, refreshTTL time.Duration) *AuthService {
	return &AuthService{
		repo:       repo,
		jwtMgr:     jwtMgr,
		refreshTTL: refreshTTL,
		now:        time.Now,
	}
}

// Login authenticates a user by email/NIM/NIDN and password, returning a JWT + refresh token pair.
func (s *AuthService) Login(ctx context.Context, identifier, password string) (AuthResult, error) {
	ident := strings.TrimSpace(identifier)
	if ident == "" || password == "" {
		return AuthResult{}, &domain.ValidationError{
			Message: "Data login tidak lengkap.",
			Details: []domain.FieldError{
				{Field: "identifier", Message: "Identifier dan password wajib diisi"},
			},
		}
	}

	user, err := s.repo.GetUserByIdentifierOrEmail(ctx, ident)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.ErrUnauthorized
		}
		return AuthResult{}, fmt.Errorf("login lookup user: %w", err)
	}

	if !user.IsActive {
		return AuthResult{}, domain.ErrForbidden
	}

	ok, err := security.VerifyPassword(password, user.PasswordHash)
	if err != nil {
		return AuthResult{}, fmt.Errorf("verify password: %w", err)
	}
	if !ok {
		return AuthResult{}, domain.ErrUnauthorized
	}

	return s.issueTokenPair(ctx, user)
}

// Refresh rotates a valid refresh token and issues a new access + refresh token pair.
func (s *AuthService) Refresh(ctx context.Context, rawRefreshToken string) (AuthResult, error) {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return AuthResult{}, domain.ErrUnauthorized
	}

	tokenHash := security.HashRefreshToken(trimmed)
	rt, err := s.repo.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.ErrUnauthorized
		}
		return AuthResult{}, fmt.Errorf("lookup refresh token: %w", err)
	}

	if rt.RevokedAt != nil {
		// Possible token reuse: revoke all active sessions for this user.
		if revokeErr := s.repo.RevokeAllUserRefreshTokens(ctx, rt.UserID); revokeErr != nil {
			return AuthResult{}, fmt.Errorf("revoke compromised tokens: %w", revokeErr)
		}
		return AuthResult{}, domain.ErrUnauthorized
	}

	if s.now().UTC().After(rt.ExpiresAt) {
		return AuthResult{}, domain.ErrUnauthorized
	}

	if err := s.repo.RevokeRefreshTokenByID(ctx, rt.ID); err != nil {
		return AuthResult{}, fmt.Errorf("revoke rotated token: %w", err)
	}

	user, err := s.repo.GetUserByID(ctx, rt.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return AuthResult{}, domain.ErrUnauthorized
		}
		return AuthResult{}, fmt.Errorf("load user for refresh: %w", err)
	}
	if !user.IsActive {
		return AuthResult{}, domain.ErrForbidden
	}

	return s.issueTokenPair(ctx, user)
}

// Logout revokes the provided refresh token if it exists.
func (s *AuthService) Logout(ctx context.Context, rawRefreshToken string) error {
	trimmed := strings.TrimSpace(rawRefreshToken)
	if trimmed == "" {
		return &domain.ValidationError{
			Message: "Refresh token wajib diisi.",
			Details: []domain.FieldError{
				{Field: "refresh_token", Message: "Refresh token tidak boleh kosong"},
			},
		}
	}

	tokenHash := security.HashRefreshToken(trimmed)
	if err := s.repo.RevokeRefreshTokenByHash(ctx, tokenHash); err != nil {
		return fmt.Errorf("logout revoke refresh token: %w", err)
	}
	return nil
}

// GetMe returns the profile of the authenticated user.
func (s *AuthService) GetMe(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return domain.User{}, fmt.Errorf("get me: %w", err)
	}
	return user, nil
}

// ChangePassword verifies the current password, updates to the new Argon2id hash, and revokes active refresh tokens.
func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, currentPassword, newPassword string) error {
	var details []domain.FieldError
	if currentPassword == "" {
		details = append(details, domain.FieldError{Field: "current_password", Message: "Password saat ini wajib diisi"})
	}
	if len(newPassword) < 8 {
		details = append(details, domain.FieldError{Field: "new_password", Message: "Password baru minimal 8 karakter"})
	}
	if len(details) > 0 {
		return &domain.ValidationError{
			Message: "Data perubahan password tidak valid.",
			Details: details,
		}
	}

	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("change password load user: %w", err)
	}

	ok, err := security.VerifyPassword(currentPassword, user.PasswordHash)
	if err != nil {
		return fmt.Errorf("verify current password: %w", err)
	}
	if !ok {
		return &domain.ValidationError{
			Message: "Password saat ini tidak sesuai.",
			Details: []domain.FieldError{
				{Field: "current_password", Message: "Password saat ini salah"},
			},
		}
	}

	newHash, err := security.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	if err := s.repo.UpdateUserPassword(ctx, userID, newHash); err != nil {
		return fmt.Errorf("update user password: %w", err)
	}

	if err := s.repo.RevokeAllUserRefreshTokens(ctx, userID); err != nil {
		return fmt.Errorf("revoke sessions after password change: %w", err)
	}

	return nil
}

func (s *AuthService) issueTokenPair(ctx context.Context, user domain.User) (AuthResult, error) {
	accessToken, expiresIn, err := s.jwtMgr.IssueAccessToken(user)
	if err != nil {
		return AuthResult{}, fmt.Errorf("issue access token: %w", err)
	}

	rawRefresh, tokenHash, err := security.GenerateRefreshToken()
	if err != nil {
		return AuthResult{}, fmt.Errorf("generate refresh token: %w", err)
	}

	expiresAt := s.now().UTC().Add(s.refreshTTL)
	if _, err := s.repo.CreateRefreshToken(ctx, user.ID, tokenHash, expiresAt); err != nil {
		return AuthResult{}, fmt.Errorf("persist refresh token: %w", err)
	}

	return AuthResult{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		ExpiresIn:    expiresIn,
		User:         user,
	}, nil
}
