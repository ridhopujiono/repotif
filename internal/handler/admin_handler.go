package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// AdminHandler handles master data (prodi, courses, announcements) and user administration endpoints.
type AdminHandler struct {
	svc *service.AdminService
}

// NewAdminHandler creates a new AdminHandler.
func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

type prodiRequest struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type courseRequest struct {
	ProdiID  uuid.UUID `json:"prodi_id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Semester int16     `json:"semester"`
}

type announcementRequest struct {
	Title       string `json:"title"`
	Content     string `json:"content"`
	IsPublished *bool  `json:"is_published"`
}

type createUserRequest struct {
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	Identifier string      `json:"identifier"`
	Password   string      `json:"password"`
	Role       domain.Role `json:"role"`
	ProdiID    *uuid.UUID  `json:"prodi_id"`
	IsActive   *bool       `json:"is_active"`
}

type updateUserRequest struct {
	Name       string      `json:"name"`
	Email      string      `json:"email"`
	Identifier string      `json:"identifier"`
	Role       domain.Role `json:"role"`
	ProdiID    *uuid.UUID  `json:"prodi_id"`
}

type updateUserStatusRequest struct {
	IsActive *bool `json:"is_active"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

// ListProdi handles GET /api/v1/prodi.
func (h *AdminHandler) ListProdi(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListProdi(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, items)
}

// CreateProdi handles POST /api/v1/prodi.
func (h *AdminHandler) CreateProdi(w http.ResponseWriter, r *http.Request) {
	var req prodiRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.CreateProdi(r.Context(), req.Code, req.Name)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, item)
}

// UpdateProdi handles PUT /api/v1/prodi/{id}.
func (h *AdminHandler) UpdateProdi(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req prodiRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.UpdateProdi(r.Context(), id, req.Code, req.Name)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

// DeleteProdi handles DELETE /api/v1/prodi/{id}.
func (h *AdminHandler) DeleteProdi(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteProdi(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{
		"message": "Program studi berhasil dihapus.",
	})
}

// ListCourses handles GET /api/v1/courses.
func (h *AdminHandler) ListCourses(w http.ResponseWriter, r *http.Request) {
	var prodiID *uuid.UUID
	if raw := r.URL.Query().Get("prodi_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		prodiID = &parsed
	}

	var semester *int16
	if raw := r.URL.Query().Get("semester"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 16)
		if err != nil {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		s := int16(parsed)
		semester = &s
	}

	items, err := h.svc.ListCourses(r.Context(), prodiID, semester)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, items)
}

// CreateCourse handles POST /api/v1/courses.
func (h *AdminHandler) CreateCourse(w http.ResponseWriter, r *http.Request) {
	var req courseRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.CreateCourse(r.Context(), req.ProdiID, req.Code, req.Name, req.Semester)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, item)
}

// UpdateCourse handles PUT /api/v1/courses/{id}.
func (h *AdminHandler) UpdateCourse(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req courseRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.UpdateCourse(r.Context(), id, req.ProdiID, req.Code, req.Name, req.Semester)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

// DeleteCourse handles DELETE /api/v1/courses/{id}.
func (h *AdminHandler) DeleteCourse(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteCourse(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{
		"message": "Mata kuliah berhasil dihapus.",
	})
}

// ListAnnouncements handles GET /api/v1/announcements.
func (h *AdminHandler) ListAnnouncements(w http.ResponseWriter, r *http.Request) {
	var isPublished *bool
	if raw := r.URL.Query().Get("is_published"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		isPublished = &parsed
	}

	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok || authUser.Role != domain.RoleAdmin {
		if isPublished != nil && !*isPublished {
			response.HandleError(w, r, domain.ErrForbidden)
			return
		}
		publishedOnly := true
		isPublished = &publishedOnly
	}

	items, err := h.svc.ListAnnouncements(r.Context(), isPublished)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, items)
}

// CreateAnnouncement handles POST /api/v1/announcements.
func (h *AdminHandler) CreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	var req announcementRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.CreateAnnouncement(r.Context(), req.Title, req.Content, req.IsPublished, authUser.UserID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, item)
}

// UpdateAnnouncement handles PUT /api/v1/announcements/{id}.
func (h *AdminHandler) UpdateAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req announcementRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	item, err := h.svc.UpdateAnnouncement(r.Context(), id, req.Title, req.Content, req.IsPublished)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

// DeleteAnnouncement handles DELETE /api/v1/announcements/{id}.
func (h *AdminHandler) DeleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteAnnouncement(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{
		"message": "Pengumuman berhasil dihapus.",
	})
}

// ListUsers handles GET /api/v1/users.
func (h *AdminHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, perPage := parsePagination(r)

	var rolePtr *domain.Role
	if rawRole := r.URL.Query().Get("role"); rawRole != "" {
		role := domain.Role(rawRole)
		if !role.IsValid() {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		rolePtr = &role
	}

	var activePtr *bool
	if rawActive := r.URL.Query().Get("is_active"); rawActive != "" {
		parsed, err := strconv.ParseBool(rawActive)
		if err != nil {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		activePtr = &parsed
	}

	users, total, err := h.svc.ListUsers(r.Context(), service.ListUsersFilter{
		Role:     rolePtr,
		IsActive: activePtr,
		Query:    r.URL.Query().Get("q"),
		Page:     page,
		PerPage:  perPage,
	})
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Paginated(w, r, users, buildMeta(page, perPage, total))
}

// CreateUser handles POST /api/v1/users.
func (h *AdminHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	user, err := h.svc.CreateUser(r.Context(), service.CreateUserInput{
		Name:       req.Name,
		Email:      req.Email,
		Identifier: req.Identifier,
		Password:   req.Password,
		Role:       req.Role,
		ProdiID:    req.ProdiID,
		IsActive:   isActive,
	})
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, user)
}

// UpdateUser handles PUT /api/v1/users/{id}.
func (h *AdminHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req updateUserRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	user, err := h.svc.UpdateUser(r.Context(), id, service.UpdateUserInput{
		Name:       req.Name,
		Email:      req.Email,
		Identifier: req.Identifier,
		Role:       req.Role,
		ProdiID:    req.ProdiID,
	})
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, user)
}

// UpdateUserStatus handles PATCH /api/v1/users/{id}/status.
func (h *AdminHandler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req updateUserStatusRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}
	if req.IsActive == nil {
		response.HandleError(w, r, domain.ErrValidation)
		return
	}

	user, err := h.svc.UpdateUserStatus(r.Context(), id, *req.IsActive)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, user)
}

// ResetUserPassword handles POST /api/v1/users/{id}/reset-password.
func (h *AdminHandler) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	var req resetPasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.ResetUserPassword(r.Context(), id, req.NewPassword); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{
		"message": "Password pengguna berhasil direset.",
	})
}
