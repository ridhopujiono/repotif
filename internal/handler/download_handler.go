package handler

import (
	"net/http"
	"strings"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// DownloadHandler exposes HTTP endpoints for /downloads.
type DownloadHandler struct {
	svc          *service.CatalogService
	maxDefaultMB int64
}

// NewDownloadHandler creates a DownloadHandler.
func NewDownloadHandler(svc *service.CatalogService, maxDefaultMB int64) *DownloadHandler {
	if maxDefaultMB <= 0 {
		maxDefaultMB = 15
	}
	return &DownloadHandler{svc: svc, maxDefaultMB: maxDefaultMB}
}

func (h *DownloadHandler) List(w http.ResponseWriter, r *http.Request) {
	var cat *domain.DownloadCategory
	if raw := strings.TrimSpace(r.URL.Query().Get("category")); raw != "" {
		c := domain.DownloadCategory(raw)
		switch c {
		case domain.DownloadCategoryTemplate, domain.DownloadCategoryGuideline, domain.DownloadCategoryForm, domain.DownloadCategoryCalendar:
			cat = &c
		default:
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
	}

	page, perPage := parsePagination(r)
	filter := domain.DownloadFilter{
		Category: cat,
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
		Sort:     strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:     page,
		PerPage:  perPage,
	}

	items, total, err := h.svc.ListDownloads(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Paginated(w, r, items, buildMeta(page, perPage, total))
}

func (h *DownloadHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	item, err := h.svc.GetDownload(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

func (h *DownloadHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	in, cleanup, err := h.parseDownloadInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateDownload(r.Context(), user.UserID, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, created)
}

func (h *DownloadHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	in, cleanup, err := h.parseDownloadInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.UpdateDownload(r.Context(), id, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, updated)
}

func (h *DownloadHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	if err := h.svc.DeleteDownload(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{"message": "Dokumen pusat unduhan berhasil dihapus."})
}

func (h *DownloadHandler) parseDownloadInput(w http.ResponseWriter, r *http.Request) (service.UpsertDownloadInput, func(), error) {
	noop := func() {}
	if err := parseMultipartWithLimit(w, r, h.maxDefaultMB*1024*1024); err != nil {
		return service.UpsertDownloadInput{}, noop, err
	}

	upload, cleanup, err := extractOptionalUpload(r, "file")
	if err != nil {
		return service.UpsertDownloadInput{}, cleanup, err
	}

	return service.UpsertDownloadInput{
		Category:     domain.DownloadCategory(strings.TrimSpace(r.FormValue("category"))),
		Title:        r.FormValue("title"),
		Description:  r.FormValue("description"),
		VersionLabel: optionalFormString(r, "version_label"),
		File:         upload,
	}, cleanup, nil
}
