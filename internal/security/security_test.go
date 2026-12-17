package security

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
)

func TestHashAndVerifyPassword(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("SecretPassword123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	ok, err := VerifyPassword("SecretPassword123!", hash)
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if !ok {
		t.Fatal("VerifyPassword() = false, want true")
	}

	wrong, err := VerifyPassword("WrongPassword", hash)
	if err != nil {
		t.Fatalf("VerifyPassword(wrong) error = %v", err)
	}
	if wrong {
		t.Fatal("VerifyPassword(wrong) = true, want false")
	}
}

func TestJWTManager_IssueAndParse(t *testing.T) {
	t.Parallel()

	mgr, err := NewJWTManager("super-secret-jwt-key-32-characters-long", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	userID := uuid.New()
	token, expiresIn, err := mgr.IssueAccessToken(domain.User{
		ID:   userID,
		Name: "Admin Repotif",
		Role: domain.RoleAdmin,
	})
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}
	if expiresIn != 900 {
		t.Fatalf("expiresIn = %d, want 900", expiresIn)
	}

	claims, err := mgr.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	if claims.Subject != userID.String() {
		t.Fatalf("Subject = %q, want %q", claims.Subject, userID.String())
	}
	if claims.Role != domain.RoleAdmin {
		t.Fatalf("Role = %q, want %q", claims.Role, domain.RoleAdmin)
	}
}
