package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/security"
)

// ListUsersFilter defines optional filters and pagination for listing users.
type ListUsersFilter struct {
	Role     *domain.Role
	IsActive *bool
	Query    string
	Page     int
	PerPage  int
}

// CreateUserInput defines payload to create a new user.
type CreateUserInput struct {
	Name       string
	Email      string
	Identifier string
	Password   string
	Role       domain.Role
	ProdiID    *uuid.UUID
	IsActive   bool
}

// UpdateUserInput defines payload to update user metadata and role.
type UpdateUserInput struct {
	Name       string
	Email      string
	Identifier string
	Role       domain.Role
	ProdiID    *uuid.UUID
}

// AdminRepository defines persistence operations for master data and user management.
type AdminRepository interface {
	// Prodi
	ListProdi(ctx context.Context) ([]domain.Prodi, error)
	CreateProdi(ctx context.Context, code, name string) (domain.Prodi, error)
	UpdateProdi(ctx context.Context, id uuid.UUID, code, name string) (domain.Prodi, error)
	DeleteProdi(ctx context.Context, id uuid.UUID) error

	// Courses
	ListCourses(ctx context.Context, prodiID *uuid.UUID, semester *int16) ([]domain.Course, error)
	CreateCourse(ctx context.Context, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error)
	UpdateCourse(ctx context.Context, id, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error)
	DeleteCourse(ctx context.Context, id uuid.UUID) error

	// Announcements
	ListAnnouncements(ctx context.Context, isPublished *bool) ([]domain.Announcement, error)
	CreateAnnouncement(ctx context.Context, title, content string, isPublished bool, createdBy uuid.UUID) (domain.Announcement, error)
	UpdateAnnouncement(ctx context.Context, id uuid.UUID, title, content string, isPublished bool) (domain.Announcement, error)
	DeleteAnnouncement(ctx context.Context, id uuid.UUID) error

	// Users
	ListUsers(ctx context.Context, filter ListUsersFilter) ([]domain.User, int64, error)
	CreateUser(ctx context.Context, input CreateUserInput, passwordHash string) (domain.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, input UpdateUserInput) (domain.User, error)
	UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) (domain.User, error)
	UpdateUserPassword(ctx context.Context, userID uuid.UUID, passwordHash string) error
	RevokeAllUserRefreshTokens(ctx context.Context, userID uuid.UUID) error
}

// AdminService handles master data (prodi, courses, announcements) and user administration.
type AdminService struct {
	repo AdminRepository
}

// NewAdminService creates a new AdminService.
func NewAdminService(repo AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

// ListProdi returns all study programs.
func (s *AdminService) ListProdi(ctx context.Context) ([]domain.Prodi, error) {
	return s.repo.ListProdi(ctx)
}

// CreateProdi creates a new study program.
func (s *AdminService) CreateProdi(ctx context.Context, code, name string) (domain.Prodi, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	n := strings.TrimSpace(name)
	if c == "" || n == "" {
		return domain.Prodi{}, &domain.ValidationError{
			Message: "Kode dan nama prodi wajib diisi.",
		}
	}
	return s.repo.CreateProdi(ctx, c, n)
}

// UpdateProdi updates an existing study program.
func (s *AdminService) UpdateProdi(ctx context.Context, id uuid.UUID, code, name string) (domain.Prodi, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	n := strings.TrimSpace(name)
	if c == "" || n == "" {
		return domain.Prodi{}, &domain.ValidationError{
			Message: "Kode dan nama prodi wajib diisi.",
		}
	}
	return s.repo.UpdateProdi(ctx, id, c, n)
}

// DeleteProdi removes a study program by ID.
func (s *AdminService) DeleteProdi(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteProdi(ctx, id)
}

// ListCourses returns courses optionally filtered by prodiID and semester.
func (s *AdminService) ListCourses(ctx context.Context, prodiID *uuid.UUID, semester *int16) ([]domain.Course, error) {
	return s.repo.ListCourses(ctx, prodiID, semester)
}

// CreateCourse creates a new course.
func (s *AdminService) CreateCourse(ctx context.Context, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	n := strings.TrimSpace(name)
	if c == "" || n == "" || semester < 1 || semester > 14 {
		return domain.Course{}, &domain.ValidationError{
			Message: "Data mata kuliah tidak valid (semester harus antara 1 dan 14).",
		}
	}
	return s.repo.CreateCourse(ctx, prodiID, c, n, semester)
}

// UpdateCourse updates an existing course.
func (s *AdminService) UpdateCourse(ctx context.Context, id, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	n := strings.TrimSpace(name)
	if c == "" || n == "" || semester < 1 || semester > 14 {
		return domain.Course{}, &domain.ValidationError{
			Message: "Data mata kuliah tidak valid (semester harus antara 1 dan 14).",
		}
	}
	return s.repo.UpdateCourse(ctx, id, prodiID, c, n, semester)
}

// DeleteCourse removes a course by ID.
func (s *AdminService) DeleteCourse(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteCourse(ctx, id)
}

// ListAnnouncements returns announcements, optionally filtered by published status.
func (s *AdminService) ListAnnouncements(ctx context.Context, isPublished *bool) ([]domain.Announcement, error) {
	return s.repo.ListAnnouncements(ctx, isPublished)
}

// CreateAnnouncement creates a new announcement.
func (s *AdminService) CreateAnnouncement(ctx context.Context, title, content string, isPublished *bool, createdBy uuid.UUID) (domain.Announcement, error) {
	t := strings.TrimSpace(title)
	c := strings.TrimSpace(content)
	if t == "" || c == "" {
		return domain.Announcement{}, &domain.ValidationError{
			Message: "Judul dan isi pengumuman wajib diisi.",
		}
	}
	published := true
	if isPublished != nil {
		published = *isPublished
	}
	return s.repo.CreateAnnouncement(ctx, t, c, published, createdBy)
}

// UpdateAnnouncement updates an existing announcement.
func (s *AdminService) UpdateAnnouncement(ctx context.Context, id uuid.UUID, title, content string, isPublished *bool) (domain.Announcement, error) {
	t := strings.TrimSpace(title)
	c := strings.TrimSpace(content)
	if t == "" || c == "" {
		return domain.Announcement{}, &domain.ValidationError{
			Message: "Judul dan isi pengumuman wajib diisi.",
		}
	}
	published := true
	if isPublished != nil {
		published = *isPublished
	}
	return s.repo.UpdateAnnouncement(ctx, id, t, c, published)
}

// DeleteAnnouncement deletes an announcement by ID.
func (s *AdminService) DeleteAnnouncement(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteAnnouncement(ctx, id)
}

// ListUsers returns paginated users matching the given filter.
func (s *AdminService) ListUsers(ctx context.Context, filter ListUsersFilter) ([]domain.User, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 {
		filter.PerPage = 20
	}
	if filter.PerPage > 100 {
		filter.PerPage = 100
	}
	return s.repo.ListUsers(ctx, filter)
}

// CreateUser validates input, hashes the password with Argon2id, and creates a user account.
func (s *AdminService) CreateUser(ctx context.Context, input CreateUserInput) (domain.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.Identifier = strings.TrimSpace(input.Identifier)

	if input.Name == "" || input.Email == "" || input.Identifier == "" || len(input.Password) < 8 || !input.Role.IsValid() {
		return domain.User{}, &domain.ValidationError{
			Message: "Data pengguna tidak valid (password minimal 8 karakter, role harus admin/dosen/mahasiswa).",
		}
	}

	hash, err := security.HashPassword(input.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash user password: %w", err)
	}

	return s.repo.CreateUser(ctx, input, hash)
}

// UpdateUser updates user profile metadata and role.
func (s *AdminService) UpdateUser(ctx context.Context, id uuid.UUID, input UpdateUserInput) (domain.User, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(strings.ToLower(input.Email))
	input.Identifier = strings.TrimSpace(input.Identifier)

	if input.Name == "" || input.Email == "" || input.Identifier == "" || !input.Role.IsValid() {
		return domain.User{}, &domain.ValidationError{
			Message: "Data pengguna tidak valid.",
		}
	}

	return s.repo.UpdateUser(ctx, id, input)
}

// UpdateUserStatus activates or deactivates a user account and revokes active tokens when deactivated.
func (s *AdminService) UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) (domain.User, error) {
	user, err := s.repo.UpdateUserStatus(ctx, id, isActive)
	if err != nil {
		return domain.User{}, err
	}
	if !isActive {
		if err := s.repo.RevokeAllUserRefreshTokens(ctx, id); err != nil {
			return domain.User{}, fmt.Errorf("revoke tokens on user deactivation: %w", err)
		}
	}
	return user, nil
}

// ResetUserPassword sets a new Argon2id-hashed password for a user and revokes active refresh tokens.
func (s *AdminService) ResetUserPassword(ctx context.Context, id uuid.UUID, newPassword string) error {
	if len(newPassword) < 8 {
		return &domain.ValidationError{
			Message: "Password baru minimal 8 karakter.",
			Details: []domain.FieldError{
				{Field: "new_password", Message: "Password minimal 8 karakter"},
			},
		}
	}

	hash, err := security.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash reset password: %w", err)
	}

	if err := s.repo.UpdateUserPassword(ctx, id, hash); err != nil {
		return err
	}
	if err := s.repo.RevokeAllUserRefreshTokens(ctx, id); err != nil {
		return fmt.Errorf("revoke tokens on password reset: %w", err)
	}
	return nil
}
