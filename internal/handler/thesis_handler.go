package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// ThesisHandler exposes HTTP endpoints for /theses.
type ThesisHandler struct {
	svc         *service.CatalogService
	maxThesisMB int64
}

// NewThesisHandler creates a ThesisHandler.
func NewThesisHandler(svc *service.CatalogService, maxThesisMB int64) *ThesisHandler {
	if maxThesisMB <= 0 {
		maxThesisMB = 25
	}
	return &ThesisHandler{svc: svc, maxThesisMB: maxThesisMB}
}

func (h *ThesisHandler) List(w http.ResponseWriter, r *http.Request) {
	prodiID, err := parseQueryUUID(r, "prodi_id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	gradYear, err := parseQueryInt16(r, "graduation_year")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	page, perPage := parsePagination(r)
	filter := domain.ThesisFilter{
		ProdiID:        prodiID,
		GraduationYear: gradYear,
		Query:          strings.TrimSpace(r.URL.Query().Get("q")),
		Sort:           strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:           page,
		PerPage:        perPage,
	}

	items, total, err := h.svc.ListTheses(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Paginated(w, r, items, buildMeta(page, perPage, total))
}

func (h *ThesisHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	item, err := h.svc.GetThesis(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

func (h *ThesisHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	in, cleanup, err := h.parseThesisInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateThesis(r.Context(), user.UserID, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, created)
}

func (h *ThesisHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	in, cleanup, err := h.parseThesisInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.UpdateThesis(r.Context(), id, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, updated)
}

func (h *ThesisHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteThesis(r.Context(), id); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{"message": "Skripsi berhasil dihapus."})
}

func (h *ThesisHandler) parseThesisInput(w http.ResponseWriter, r *http.Request) (service.UpsertThesisInput, func(), error) {
	noop := func() {}
	if err := parseMultipartWithLimit(w, r, h.maxThesisMB*1024*1024); err != nil {
		return service.UpsertThesisInput{}, noop, err
	}

	prodiID, err := uuid.Parse(strings.TrimSpace(r.FormValue("prodi_id")))
	if err != nil {
		return service.UpsertThesisInput{}, noop, domain.ErrValidation
	}
	gradYear, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("graduation_year")), 10, 16)
	if err != nil {
		return service.UpsertThesisInput{}, noop, domain.ErrValidation
	}

	var isDownloadable *bool
	if rawDL := strings.TrimSpace(r.FormValue("is_downloadable")); rawDL != "" {
		parsed, err := strconv.ParseBool(rawDL)
		if err != nil {
			return service.UpsertThesisInput{}, noop, domain.ErrValidation
		}
		isDownloadable = &parsed
	}

	upload, cleanup, err := extractOptionalUpload(r, "file")
	if err != nil {
		return service.UpsertThesisInput{}, cleanup, err
	}

	return service.UpsertThesisInput{
		Title:          r.FormValue("title"),
		AuthorName:     r.FormValue("author_name"),
		NIM:            r.FormValue("nim"),
		ProdiID:        prodiID,
		GraduationYear: int16(gradYear),
		Supervisor1:    r.FormValue("supervisor_1"),
		Supervisor2:    optionalFormString(r, "supervisor_2"),
		Abstract:       r.FormValue("abstract"),
		Keywords:       r.FormValue("keywords"),
		IsDownloadable: isDownloadable,
		File:           upload,
	}, cleanup, nil
}
