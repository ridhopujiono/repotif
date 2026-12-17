package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"repotif/internal/domain"
)

// AccessClaims defines the JWT claims embedded in access tokens per API.md.
type AccessClaims struct {
	Role domain.Role `json:"role"`
	Name string      `json:"name"`
	jwt.RegisteredClaims
}

// JWTManager handles signing and validating JWT access tokens and opaque refresh tokens.
type JWTManager struct {
	secret    []byte
	accessTTL time.Duration
}

// NewJWTManager creates a JWTManager using the provided HMAC secret and access TTL.
func NewJWTManager(secret string, accessTTL time.Duration) (*JWTManager, error) {
	if len(secret) < 16 {
		return nil, errors.New("new jwt manager: secret must be at least 16 characters")
	}
	if accessTTL <= 0 {
		return nil, errors.New("new jwt manager: accessTTL must be positive")
	}

	return &JWTManager{
		secret:    []byte(secret),
		accessTTL: accessTTL,
	}, nil
}

// IssueAccessToken creates a signed HS256 JWT access token for the given user.
func (m *JWTManager) IssueAccessToken(user domain.User) (string, int64, error) {
	now := time.Now().UTC()
	expiresAt := now.Add(m.accessTTL)

	claims := AccessClaims{
		Role: user.Role,
		Name: user.Name,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}

	return signed, int64(m.accessTTL.Seconds()), nil
}

// ParseAccessToken validates a JWT access token string and returns its claims.
func (m *JWTManager) ParseAccessToken(tokenString string) (*AccessClaims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&AccessClaims{},
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrUnauthorized, err)
	}

	claims, ok := token.Claims.(*AccessClaims)
	if !ok || !token.Valid {
		return nil, domain.ErrUnauthorized
	}

	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, domain.ErrUnauthorized
	}
	if !claims.Role.IsValid() {
		return nil, domain.ErrUnauthorized
	}

	return claims, nil
}

// GenerateRefreshToken generates a cryptographically random opaque refresh token and its SHA-256 hex digest.
func GenerateRefreshToken() (rawToken string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	rawToken = hex.EncodeToString(buf)
	return rawToken, HashRefreshToken(rawToken), nil
}

// HashRefreshToken computes the SHA-256 hex digest of an opaque refresh token.
func HashRefreshToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}
