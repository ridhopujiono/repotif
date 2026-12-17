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

// JournalHandler exposes HTTP endpoints for /journals.
type JournalHandler struct {
	svc          *service.CatalogService
	maxDefaultMB int64
}

// NewJournalHandler creates a JournalHandler.
func NewJournalHandler(svc *service.CatalogService, maxDefaultMB int64) *JournalHandler {
	if maxDefaultMB <= 0 {
		maxDefaultMB = 15
	}
	return &JournalHandler{svc: svc, maxDefaultMB: maxDefaultMB}
}

func (h *JournalHandler) List(w http.ResponseWriter, r *http.Request) {
	var jType *domain.JournalType
	if raw := strings.TrimSpace(r.URL.Query().Get("journal_type")); raw != "" {
		t := domain.JournalType(raw)
		if t != domain.JournalTypeInternalStudent && t != domain.JournalTypeExternal {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		jType = &t
	}

	prodiID, err := parseQueryUUID(r, "prodi_id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	year, err := parseQueryInt16(r, "year")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	page, perPage := parsePagination(r)
	filter := domain.JournalFilter{
		JournalType: jType,
		ProdiID:     prodiID,
		Year:        year,
		Query:       strings.TrimSpace(r.URL.Query().Get("q")),
		Sort:        strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:        page,
		PerPage:     perPage,
	}

	items, total, err := h.svc.ListJournals(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Paginated(w, r, items, buildMeta(page, perPage, total))
}

func (h *JournalHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	item, err := h.svc.GetJournal(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

func (h *JournalHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	in, cleanup, err := h.parseJournalInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateJournal(r.Context(), user.UserID, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, created)
}

func (h *JournalHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	in, cleanup, err := h.parseJournalInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.UpdateJournal(r.Context(), id, user.UserID, user.Role, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, updated)
}

func (h *JournalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteJournal(r.Context(), id, user.UserID, user.Role); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{"message": "Jurnal berhasil dihapus."})
}

func (h *JournalHandler) ExternalClick(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	targetURL, err := h.svc.RecordExternalClick(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{
		"external_url": targetURL,
	})
}

func (h *JournalHandler) parseJournalInput(w http.ResponseWriter, r *http.Request) (service.UpsertJournalInput, func(), error) {
	noop := func() {}
	if !isMultipartRequest(r) {
		var req struct {
			JournalType      domain.JournalType `json:"journal_type"`
			Title            string             `json:"title"`
			Authors          string             `json:"authors"`
			PublisherJournal *string            `json:"publisher_journal"`
			ProdiID          uuid.UUID          `json:"prodi_id"`
			Year             int16              `json:"year"`
			VolumeIssue      *string            `json:"volume_issue"`
			DOI              *string            `json:"doi"`
			ExternalURL      *string            `json:"external_url"`
			Abstract         string             `json:"abstract"`
			Keywords         string             `json:"keywords"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return service.UpsertJournalInput{}, noop, err
		}
		return service.UpsertJournalInput{
			JournalType:      req.JournalType,
			Title:            req.Title,
			Authors:          req.Authors,
			PublisherJournal: req.PublisherJournal,
			ProdiID:          req.ProdiID,
			Year:             req.Year,
			VolumeIssue:      req.VolumeIssue,
			DOI:              req.DOI,
			ExternalURL:      req.ExternalURL,
			Abstract:         req.Abstract,
			Keywords:         req.Keywords,
		}, noop, nil
	}

	if err := parseMultipartWithLimit(w, r, h.maxDefaultMB*1024*1024); err != nil {
		return service.UpsertJournalInput{}, noop, err
	}

	prodiID, err := uuid.Parse(strings.TrimSpace(r.FormValue("prodi_id")))
	if err != nil {
		return service.UpsertJournalInput{}, noop, domain.ErrValidation
	}
	yearVal, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("year")), 10, 16)
	if err != nil {
		return service.UpsertJournalInput{}, noop, domain.ErrValidation
	}

	upload, cleanup, err := extractOptionalUpload(r, "file")
	if err != nil {
		return service.UpsertJournalInput{}, cleanup, err
	}

	return service.UpsertJournalInput{
		JournalType:      domain.JournalType(strings.TrimSpace(r.FormValue("journal_type"))),
		Title:            r.FormValue("title"),
		Authors:          r.FormValue("authors"),
		PublisherJournal: optionalFormString(r, "publisher_journal"),
		ProdiID:          prodiID,
		Year:             int16(yearVal),
		VolumeIssue:      optionalFormString(r, "volume_issue"),
		DOI:              optionalFormString(r, "doi"),
		ExternalURL:      optionalFormString(r, "external_url"),
		Abstract:         r.FormValue("abstract"),
		Keywords:         r.FormValue("keywords"),
		File:             upload,
	}, cleanup, nil
}
