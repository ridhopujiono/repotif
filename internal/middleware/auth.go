package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/response"
	"repotif/internal/security"
)

const authUserKey ctxKey = "auth_user"

// AuthUser represents the authenticated principal extracted from a JWT access token.
type AuthUser struct {
	UserID uuid.UUID
	Role   domain.Role
	Name   string
}

// ContextWithUser stores an AuthUser in the request context.
func ContextWithUser(ctx context.Context, user AuthUser) context.Context {
	setLogUser(ctx, user.UserID.String(), string(user.Role))
	return context.WithValue(ctx, authUserKey, user)
}

// UserFromContext retrieves the authenticated user from the request context, if any.
func UserFromContext(ctx context.Context) (AuthUser, bool) {
	u, ok := ctx.Value(authUserKey).(AuthUser)
	return u, ok
}

// OptionalAuth parses an Authorization Bearer token if present and attaches AuthUser to context.
// Requests without an Authorization header proceed as guest.
func OptionalAuth(jwtMgr *security.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			user, err := parseBearerHeader(jwtMgr, authHeader)
			if err != nil {
				response.HandleError(w, r, domain.ErrUnauthorized)
				return
			}

			next.ServeHTTP(w, r.WithContext(ContextWithUser(r.Context(), user)))
		})
	}
}

// Authenticated requires a valid Authorization Bearer token and attaches AuthUser to context.
func Authenticated(jwtMgr *security.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				response.HandleError(w, r, domain.ErrUnauthorized)
				return
			}

			user, err := parseBearerHeader(jwtMgr, authHeader)
			if err != nil {
				response.HandleError(w, r, domain.ErrUnauthorized)
				return
			}

			next.ServeHTTP(w, r.WithContext(ContextWithUser(r.Context(), user)))
		})
	}
}

// DosenOrAdmin restricts access to users with role dosen or admin.
func DosenOrAdmin(next http.Handler) http.Handler {
	return requireRole(domain.RoleDosen, domain.RoleAdmin)(next)
}

// AdminOnly restricts access to users with role admin.
func AdminOnly(next http.Handler) http.Handler {
	return requireRole(domain.RoleAdmin)(next)
}

func requireRole(allowed ...domain.Role) func(http.Handler) http.Handler {
	allowedSet := make(map[domain.Role]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := UserFromContext(r.Context())
			if !ok {
				response.HandleError(w, r, domain.ErrUnauthorized)
				return
			}
			if _, permitted := allowedSet[user.Role]; !permitted {
				response.HandleError(w, r, domain.ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func parseBearerHeader(jwtMgr *security.JWTManager, header string) (AuthUser, error) {
	if jwtMgr == nil {
		return AuthUser{}, domain.ErrUnauthorized
	}
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return AuthUser{}, domain.ErrUnauthorized
	}

	tokenStr := strings.TrimSpace(header[len(prefix):])
	if tokenStr == "" {
		return AuthUser{}, domain.ErrUnauthorized
	}

	claims, err := jwtMgr.ParseAccessToken(tokenStr)
	if err != nil {
		return AuthUser{}, err
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return AuthUser{}, domain.ErrUnauthorized
	}

	return AuthUser{
		UserID: userID,
		Role:   claims.Role,
		Name:   claims.Name,
	}, nil
}
