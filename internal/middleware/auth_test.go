package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/security"
)

func TestRBACMiddleware(t *testing.T) {
	t.Parallel()

	jwtMgr, err := security.NewJWTManager("test-secret-key-at-least-32-chars", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	issueFor := func(role domain.Role) string {
		tok, _, err := jwtMgr.IssueAccessToken(domain.User{
			ID:   uuid.New(),
			Name: "Test User",
			Role: role,
		})
		if err != nil {
			t.Fatalf("IssueAccessToken() error = %v", err)
		}
		return tok
	}

	mahasiswaToken := issueFor(domain.RoleMahasiswa)
	dosenToken := issueFor(domain.RoleDosen)
	adminToken := issueFor(domain.RoleAdmin)

	r := chi.NewRouter()
	r.With(OptionalAuth(jwtMgr)).Get("/optional", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserFromContext(r.Context()); ok {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	r.With(Authenticated(jwtMgr)).Get("/auth", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.With(Authenticated(jwtMgr), DosenOrAdmin).Get("/dosen-or-admin", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.With(Authenticated(jwtMgr), AdminOnly).Get("/admin", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cases := []struct {
		name       string
		path       string
		token      string
		wantStatus int
	}{
		{"optional guest", "/optional", "", http.StatusNoContent},
		{"optional authenticated", "/optional", mahasiswaToken, http.StatusOK},
		{"optional invalid token", "/optional", "bad.token", http.StatusUnauthorized},
		{"auth missing", "/auth", "", http.StatusUnauthorized},
		{"auth mahasiswa", "/auth", mahasiswaToken, http.StatusOK},
		{"dosenOrAdmin mahasiswa forbidden", "/dosen-or-admin", mahasiswaToken, http.StatusForbidden},
		{"dosenOrAdmin dosen ok", "/dosen-or-admin", dosenToken, http.StatusOK},
		{"dosenOrAdmin admin ok", "/dosen-or-admin", adminToken, http.StatusOK},
		{"adminOnly mahasiswa forbidden", "/admin", mahasiswaToken, http.StatusForbidden},
		{"adminOnly dosen forbidden", "/admin", dosenToken, http.StatusForbidden},
		{"adminOnly admin ok", "/admin", adminToken, http.StatusOK},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status = %d, want %d (body=%s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}
