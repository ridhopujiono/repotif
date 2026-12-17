package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role represents a user's RBAC role in the system.
type Role string

const (
	RoleAdmin     Role = "admin"
	RoleDosen     Role = "dosen"
	RoleMahasiswa Role = "mahasiswa"
)

// IsValid reports whether the role is one of the allowed RBAC roles.
func (r Role) IsValid() bool {
	switch r {
	case RoleAdmin, RoleDosen, RoleMahasiswa:
		return true
	default:
		return false
	}
}

// User represents an authenticated user account.
type User struct {
	ID           uuid.UUID  `json:"id"`
	Name         string     `json:"name"`
	Email        string     `json:"email"`
	Identifier   string     `json:"identifier"`
	PasswordHash string     `json:"-"`
	Role         Role       `json:"role"`
	ProdiID      *uuid.UUID `json:"prodi_id,omitempty"`
	ProdiName    *string    `json:"prodi_name,omitempty"`
	IsActive     bool       `json:"is_active"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// RefreshToken represents a persisted refresh token record.
type RefreshToken struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
