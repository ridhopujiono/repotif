package handler

import (
	"net/http"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// AuthHandler handles authentication and self-profile HTTP endpoints.
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	res, err := h.svc.Login(r.Context(), req.Identifier, req.Password)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Success(w, r, res)
}

// Refresh handles POST /api/v1/auth/refresh.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	res, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Success(w, r, res)
}

// Logout handles POST /api/v1/auth/logout.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.Logout(r.Context(), req.RefreshToken); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Success(w, r, map[string]string{
		"message": "Logout berhasil.",
	})
}

// Me handles GET /api/v1/auth/me.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	user, err := h.svc.GetMe(r.Context(), authUser.UserID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Success(w, r, user)
}

// ChangePassword handles PUT /api/v1/auth/me/password.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	authUser, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	var req changePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.ChangePassword(r.Context(), authUser.UserID, req.CurrentPassword, req.NewPassword); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.Success(w, r, map[string]string{
		"message": "Password berhasil diperbarui.",
	})
}
