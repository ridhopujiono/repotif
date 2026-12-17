package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/handler"
	"repotif/internal/security"
	"repotif/internal/service"
)

type stubAuthRepo struct {
	users  map[string]domain.User
	byID   map[uuid.UUID]domain.User
	tokens map[string]domain.RefreshToken
}

func (s *stubAuthRepo) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (s *stubAuthRepo) GetUserByIdentifierOrEmail(_ context.Context, identifier string) (domain.User, error) {
	u, ok := s.users[identifier]
	if !ok {
		return domain.User{}, domain.ErrNotFound
	}
	return u, nil
}

func (s *stubAuthRepo) UpdateUserPassword(_ context.Context, userID uuid.UUID, hash string) error {
	u, ok := s.byID[userID]
	if !ok {
		return domain.ErrNotFound
	}
	u.PasswordHash = hash
	s.byID[userID] = u
	s.users[u.Identifier] = u
	return nil
}

func (s *stubAuthRepo) CreateRefreshToken(_ context.Context, userID uuid.UUID, tokenHash string, expiresAt time.Time) (domain.RefreshToken, error) {
	rt := domain.RefreshToken{ID: uuid.New(), UserID: userID, TokenHash: tokenHash, ExpiresAt: expiresAt}
	s.tokens[tokenHash] = rt
	return rt, nil
}

func (s *stubAuthRepo) GetRefreshTokenByHash(_ context.Context, tokenHash string) (domain.RefreshToken, error) {
	rt, ok := s.tokens[tokenHash]
	if !ok {
		return domain.RefreshToken{}, domain.ErrNotFound
	}
	return rt, nil
}

func (s *stubAuthRepo) RevokeRefreshTokenByID(_ context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	for k, rt := range s.tokens {
		if rt.ID == id {
			rt.RevokedAt = &now
			s.tokens[k] = rt
		}
	}
	return nil
}

func (s *stubAuthRepo) RevokeRefreshTokenByHash(_ context.Context, tokenHash string) error {
	if rt, ok := s.tokens[tokenHash]; ok {
		now := time.Now().UTC()
		rt.RevokedAt = &now
		s.tokens[tokenHash] = rt
	}
	return nil
}

func (s *stubAuthRepo) RevokeAllUserRefreshTokens(_ context.Context, _ uuid.UUID) error {
	return nil
}

type stubAdminRepo struct {
	prodis []domain.Prodi
}

func (s *stubAdminRepo) ListProdi(_ context.Context) ([]domain.Prodi, error) {
	return s.prodis, nil
}
func (s *stubAdminRepo) CreateProdi(_ context.Context, code, name string) (domain.Prodi, error) {
	p := domain.Prodi{ID: uuid.New(), Code: code, Name: name}
	s.prodis = append(s.prodis, p)
	return p, nil
}
func (s *stubAdminRepo) UpdateProdi(_ context.Context, id uuid.UUID, code, name string) (domain.Prodi, error) {
	return domain.Prodi{ID: id, Code: code, Name: name}, nil
}
func (s *stubAdminRepo) DeleteProdi(_ context.Context, _ uuid.UUID) error { return nil }
func (s *stubAdminRepo) ListCourses(_ context.Context, _ *uuid.UUID, _ *int16) ([]domain.Course, error) {
	return []domain.Course{}, nil
}
func (s *stubAdminRepo) CreateCourse(_ context.Context, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	return domain.Course{ID: uuid.New(), ProdiID: prodiID, Code: code, Name: name, Semester: semester}, nil
}
func (s *stubAdminRepo) UpdateCourse(_ context.Context, id, prodiID uuid.UUID, code, name string, semester int16) (domain.Course, error) {
	return domain.Course{ID: id, ProdiID: prodiID, Code: code, Name: name, Semester: semester}, nil
}
func (s *stubAdminRepo) DeleteCourse(_ context.Context, _ uuid.UUID) error { return nil }
func (s *stubAdminRepo) ListAnnouncements(_ context.Context, isPublished *bool) ([]domain.Announcement, error) {
	all := []domain.Announcement{
		{ID: uuid.New(), Title: "Publik", Content: "Isi publik", IsPublished: true},
		{ID: uuid.New(), Title: "Draft", Content: "Isi draft", IsPublished: false},
	}
	if isPublished == nil {
		return all, nil
	}
	var out []domain.Announcement
	for _, a := range all {
		if a.IsPublished == *isPublished {
			out = append(out, a)
		}
	}
	return out, nil
}
func (s *stubAdminRepo) CreateAnnouncement(_ context.Context, title, content string, isPublished bool, createdBy uuid.UUID) (domain.Announcement, error) {
	return domain.Announcement{ID: uuid.New(), Title: title, Content: content, IsPublished: isPublished, CreatedBy: createdBy}, nil
}
func (s *stubAdminRepo) UpdateAnnouncement(_ context.Context, id uuid.UUID, title, content string, isPublished bool) (domain.Announcement, error) {
	return domain.Announcement{ID: id, Title: title, Content: content, IsPublished: isPublished}, nil
}
func (s *stubAdminRepo) DeleteAnnouncement(_ context.Context, _ uuid.UUID) error { return nil }
func (s *stubAdminRepo) ListUsers(_ context.Context, _ service.ListUsersFilter) ([]domain.User, int64, error) {
	return []domain.User{}, 0, nil
}
func (s *stubAdminRepo) CreateUser(_ context.Context, input service.CreateUserInput, _ string) (domain.User, error) {
	return domain.User{ID: uuid.New(), Name: input.Name, Email: input.Email, Identifier: input.Identifier, Role: input.Role, IsActive: input.IsActive}, nil
}
func (s *stubAdminRepo) UpdateUser(_ context.Context, id uuid.UUID, input service.UpdateUserInput) (domain.User, error) {
	return domain.User{ID: id, Name: input.Name, Email: input.Email, Identifier: input.Identifier, Role: input.Role}, nil
}
func (s *stubAdminRepo) UpdateUserStatus(_ context.Context, id uuid.UUID, isActive bool) (domain.User, error) {
	return domain.User{ID: id, IsActive: isActive}, nil
}
func (s *stubAdminRepo) UpdateUserPassword(_ context.Context, _ uuid.UUID, _ string) error {
	return nil
}
func (s *stubAdminRepo) RevokeAllUserRefreshTokens(_ context.Context, _ uuid.UUID) error {
	return nil
}

func TestAuthAndAdminRoutesRBAC(t *testing.T) {
	t.Parallel()

	hash, err := security.HashPassword("Password123!")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	adminUser := domain.User{
		ID:           uuid.New(),
		Name:         "Admin",
		Email:        "admin@repotif.ac.id",
		Identifier:   "ADMIN001",
		PasswordHash: hash,
		Role:         domain.RoleAdmin,
		IsActive:     true,
	}
	mhsUser := domain.User{
		ID:           uuid.New(),
		Name:         "Mahasiswa",
		Email:        "mhs@repotif.ac.id",
		Identifier:   "2022001",
		PasswordHash: hash,
		Role:         domain.RoleMahasiswa,
		IsActive:     true,
	}

	authRepo := &stubAuthRepo{
		users: map[string]domain.User{
			adminUser.Identifier: adminUser,
			mhsUser.Identifier:   mhsUser,
		},
		byID: map[uuid.UUID]domain.User{
			adminUser.ID: adminUser,
			mhsUser.ID:   mhsUser,
		},
		tokens: make(map[string]domain.RefreshToken),
	}
	adminRepo := &stubAdminRepo{
		prodis: []domain.Prodi{{ID: uuid.New(), Code: "TI", Name: "Teknik Informatika"}},
	}

	jwtMgr, err := security.NewJWTManager("test-secret-key-at-least-32-chars", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager() error = %v", err)
	}

	router := handler.NewRouter(handler.RouterDeps{
		AllowedOrigins: []string{"http://localhost:5173"},
		JWTManager:     jwtMgr,
		AuthService:    service.NewAuthService(authRepo, jwtMgr, 7*24*time.Hour),
		AdminService:   service.NewAdminService(adminRepo),
	})

	login := func(ident string) string {
		body, _ := json.Marshal(map[string]string{"identifier": ident, "password": "Password123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("login(%s) status = %d, body = %s", ident, rec.Code, rec.Body.String())
		}
		var resp struct {
			Data struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode login response: %v", err)
		}
		return resp.Data.AccessToken
	}

	adminToken := login("ADMIN001")
	mhsToken := login("2022001")

	// Public GET /prodi
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/prodi", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /prodi status = %d, want 200", rec.Code)
	}

	// Mahasiswa forbidden on POST /prodi
	prodiBody, _ := json.Marshal(map[string]string{"code": "IF", "name": "Informatika"})
	reqMhs := httptest.NewRequest(http.MethodPost, "/api/v1/prodi", bytes.NewReader(prodiBody))
	reqMhs.Header.Set("Authorization", "Bearer "+mhsToken)
	recMhs := httptest.NewRecorder()
	router.ServeHTTP(recMhs, reqMhs)
	if recMhs.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa POST /prodi status = %d, want 403", recMhs.Code)
	}

	// Admin allowed on POST /prodi
	reqAdmin := httptest.NewRequest(http.MethodPost, "/api/v1/prodi", bytes.NewReader(prodiBody))
	reqAdmin.Header.Set("Authorization", "Bearer "+adminToken)
	recAdmin := httptest.NewRecorder()
	router.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusCreated {
		t.Fatalf("admin POST /prodi status = %d, want 201", recAdmin.Code)
	}

	// Authenticated GET /auth/me
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+mhsToken)
	recMe := httptest.NewRecorder()
	router.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("GET /auth/me status = %d, want 200", recMe.Code)
	}

	// Admin can toggle user active status via PATCH /users/{id}/status; Mahasiswa cannot.
	statusBody, _ := json.Marshal(map[string]bool{"is_active": false})
	reqStatusMhs := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+mhsUser.ID.String()+"/status", bytes.NewReader(statusBody))
	reqStatusMhs.Header.Set("Authorization", "Bearer "+mhsToken)
	recStatusMhs := httptest.NewRecorder()
	router.ServeHTTP(recStatusMhs, reqStatusMhs)
	if recStatusMhs.Code != http.StatusForbidden {
		t.Fatalf("mahasiswa PATCH /users/{id}/status = %d, want 403", recStatusMhs.Code)
	}

	reqStatusAdmin := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+mhsUser.ID.String()+"/status", bytes.NewReader(statusBody))
	reqStatusAdmin.Header.Set("Authorization", "Bearer "+adminToken)
	recStatusAdmin := httptest.NewRecorder()
	router.ServeHTTP(recStatusAdmin, reqStatusAdmin)
	if recStatusAdmin.Code != http.StatusOK {
		t.Fatalf("admin PATCH /users/{id}/status = %d, want 200 (%s)", recStatusAdmin.Code, recStatusAdmin.Body.String())
	}

	// Refresh token rotation & logout flow via HTTP
	loginBody, _ := json.Marshal(map[string]string{"identifier": "2022001", "password": "Password123!"})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginRec := httptest.NewRecorder()
	router.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login for refresh test = %d", loginRec.Code)
	}
	var loginResp struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(loginRec.Body).Decode(&loginResp); err != nil {
		t.Fatalf("decode loginResp: %v", err)
	}

	refreshBody, _ := json.Marshal(map[string]string{"refresh_token": loginResp.Data.RefreshToken})
	refreshReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	refreshRec := httptest.NewRecorder()
	router.ServeHTTP(refreshRec, refreshReq)
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/refresh = %d, want 200 (%s)", refreshRec.Code, refreshRec.Body.String())
	}
	var refreshResp struct {
		Data struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(refreshRec.Body).Decode(&refreshResp); err != nil {
		t.Fatalf("decode refreshResp: %v", err)
	}
	if refreshResp.Data.RefreshToken == "" || refreshResp.Data.RefreshToken == loginResp.Data.RefreshToken {
		t.Fatalf("expected rotated refresh token")
	}

	// Reusing old refresh token must fail with 401
	reuseReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	reuseRec := httptest.NewRecorder()
	router.ServeHTTP(reuseRec, reuseReq)
	if reuseRec.Code != http.StatusUnauthorized {
		t.Fatalf("reusing old refresh token = %d, want 401", reuseRec.Code)
	}

	// Logout revokes the new refresh token
	logoutBody, _ := json.Marshal(map[string]string{"refresh_token": refreshResp.Data.RefreshToken})
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", bytes.NewReader(logoutBody))
	logoutReq.Header.Set("Authorization", "Bearer "+refreshResp.Data.AccessToken)
	logoutRec := httptest.NewRecorder()
	router.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("POST /auth/logout = %d, want 200 (%s)", logoutRec.Code, logoutRec.Body.String())
	}
}

func TestAnnouncementsPublicDraftProtection(t *testing.T) {
	jwtMgr, err := security.NewJWTManager("test-secret-key-at-least-16", 15*time.Minute)
	if err != nil {
		t.Fatalf("init jwt manager: %v", err)
	}
	adminSvc := service.NewAdminService(&stubAdminRepo{})
	r := handler.NewRouter(handler.RouterDeps{
		AllowedOrigins: []string{"http://localhost:5173"},
		JWTManager:     jwtMgr,
		AdminService:   adminSvc,
	})

	// Public GET /announcements only returns published items
	pubReq := httptest.NewRequest(http.MethodGet, "/api/v1/announcements", nil)
	pubRec := httptest.NewRecorder()
	r.ServeHTTP(pubRec, pubReq)
	if pubRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", pubRec.Code, pubRec.Body.String())
	}
	var pubBody struct {
		Data []domain.Announcement `json:"data"`
	}
	if err := json.Unmarshal(pubRec.Body.Bytes(), &pubBody); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if len(pubBody.Data) != 1 || !pubBody.Data[0].IsPublished {
		t.Fatalf("expected only published announcements for public, got %+v", pubBody.Data)
	}

	// Public GET /announcements?is_published=false returns 403
	draftReq := httptest.NewRequest(http.MethodGet, "/api/v1/announcements?is_published=false", nil)
	draftRec := httptest.NewRecorder()
	r.ServeHTTP(draftRec, draftReq)
	if draftRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for public draft query, got %d", draftRec.Code)
	}

	// Admin GET /announcements?is_published=false returns 200 with drafts
	adminToken, _, err := jwtMgr.IssueAccessToken(domain.User{
		ID:   uuid.New(),
		Role: domain.RoleAdmin,
		Name: "Admin",
	})
	if err != nil {
		t.Fatalf("issue admin token: %v", err)
	}
	adminDraftReq := httptest.NewRequest(http.MethodGet, "/api/v1/announcements?is_published=false", nil)
	adminDraftReq.Header.Set("Authorization", "Bearer "+adminToken)
	adminDraftRec := httptest.NewRecorder()
	r.ServeHTTP(adminDraftRec, adminDraftReq)
	if adminDraftRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin draft query, got %d (%s)", adminDraftRec.Code, adminDraftRec.Body.String())
	}
	var adminBody struct {
		Data []domain.Announcement `json:"data"`
	}
	if err := json.Unmarshal(adminDraftRec.Body.Bytes(), &adminBody); err != nil {
		t.Fatalf("decode admin body: %v", err)
	}
	if len(adminBody.Data) != 1 || adminBody.Data[0].IsPublished {
		t.Fatalf("expected draft announcement for admin, got %+v", adminBody.Data)
	}
}
