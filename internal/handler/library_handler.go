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

// LibraryHandler exposes HTTP endpoints for /library.
type LibraryHandler struct {
	svc        *service.CatalogService
	maxBookMB  int64
}

// NewLibraryHandler creates a LibraryHandler.
func NewLibraryHandler(svc *service.CatalogService, maxBookMB int64) *LibraryHandler {
	if maxBookMB <= 0 {
		maxBookMB = 25
	}
	return &LibraryHandler{svc: svc, maxBookMB: maxBookMB}
}

func (h *LibraryHandler) List(w http.ResponseWriter, r *http.Request) {
	var itemType *domain.LibraryItemType
	if raw := strings.TrimSpace(r.URL.Query().Get("item_type")); raw != "" {
		t := domain.LibraryItemType(raw)
		if t != domain.LibraryTypeBook && t != domain.LibraryTypeTeachingMaterial {
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
		itemType = &t
	}

	prodiID, err := parseQueryUUID(r, "prodi_id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	courseID, err := parseQueryUUID(r, "course_id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	year, err := parseQueryInt16(r, "year")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	hasEbook, err := parseQueryBool(r, "has_ebook")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	page, perPage := parsePagination(r)
	filter := domain.LibraryFilter{
		ItemType: itemType,
		ProdiID:  prodiID,
		CourseID: courseID,
		Year:     year,
		HasEbook: hasEbook,
		Query:    strings.TrimSpace(r.URL.Query().Get("q")),
		Sort:     strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:     page,
		PerPage:  perPage,
	}

	items, total, err := h.svc.ListLibraryItems(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Paginated(w, r, items, buildMeta(page, perPage, total))
}

func (h *LibraryHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	item, err := h.svc.GetLibraryItem(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, item)
}

func (h *LibraryHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	in, cleanup, err := h.parseLibraryInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateLibraryItem(r.Context(), user.UserID, user.Role, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, created)
}

func (h *LibraryHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	in, cleanup, err := h.parseLibraryInput(w, r)
	defer cleanup()
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	updated, err := h.svc.UpdateLibraryItem(r.Context(), id, user.UserID, user.Role, in)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, updated)
}

func (h *LibraryHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

	if err := h.svc.DeleteLibraryItem(r.Context(), id, user.UserID, user.Role); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{"message": "Koleksi berhasil dihapus."})
}

func (h *LibraryHandler) parseLibraryInput(w http.ResponseWriter, r *http.Request) (service.UpsertLibraryInput, func(), error) {
	noop := func() {}
	if !isMultipartRequest(r) {
		var req struct {
			ItemType      domain.LibraryItemType `json:"item_type"`
			Title         string                 `json:"title"`
			AuthorName    string                 `json:"author_name"`
			Publisher     *string                `json:"publisher"`
			ISBN          *string                `json:"isbn"`
			ProdiID       uuid.UUID              `json:"prodi_id"`
			CourseID      *uuid.UUID             `json:"course_id"`
			Year          int16                  `json:"year"`
			Semester      *int16                 `json:"semester"`
			Description   string                 `json:"description"`
			ShelfLocation *string                `json:"shelf_location"`
		}
		if err := decodeJSON(r, &req); err != nil {
			return service.UpsertLibraryInput{}, noop, err
		}
		return service.UpsertLibraryInput{
			ItemType:      req.ItemType,
			Title:         req.Title,
			AuthorName:    req.AuthorName,
			Publisher:     req.Publisher,
			ISBN:          req.ISBN,
			ProdiID:       req.ProdiID,
			CourseID:      req.CourseID,
			Year:          req.Year,
			Semester:      req.Semester,
			Description:   req.Description,
			ShelfLocation: req.ShelfLocation,
		}, noop, nil
	}

	if err := parseMultipartWithLimit(w, r, h.maxBookMB*1024*1024); err != nil {
		return service.UpsertLibraryInput{}, noop, err
	}

	prodiID, err := uuid.Parse(strings.TrimSpace(r.FormValue("prodi_id")))
	if err != nil {
		return service.UpsertLibraryInput{}, noop, domain.ErrValidation
	}

	var courseID *uuid.UUID
	if rawCourse := strings.TrimSpace(r.FormValue("course_id")); rawCourse != "" {
		cid, err := uuid.Parse(rawCourse)
		if err != nil {
			return service.UpsertLibraryInput{}, noop, domain.ErrValidation
		}
		courseID = &cid
	}

	yearVal, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("year")), 10, 16)
	if err != nil {
		return service.UpsertLibraryInput{}, noop, domain.ErrValidation
	}

	var semesterPtr *int16
	if rawSem := strings.TrimSpace(r.FormValue("semester")); rawSem != "" {
		semVal, err := strconv.ParseInt(rawSem, 10, 16)
		if err != nil {
			return service.UpsertLibraryInput{}, noop, domain.ErrValidation
		}
		s16 := int16(semVal)
		semesterPtr = &s16
	}

	upload, cleanup, err := extractOptionalUpload(r, "file")
	if err != nil {
		return service.UpsertLibraryInput{}, cleanup, err
	}

	return service.UpsertLibraryInput{
		ItemType:      domain.LibraryItemType(strings.TrimSpace(r.FormValue("item_type"))),
		Title:         r.FormValue("title"),
		AuthorName:    r.FormValue("author_name"),
		Publisher:     optionalFormString(r, "publisher"),
		ISBN:          optionalFormString(r, "isbn"),
		ProdiID:       prodiID,
		CourseID:      courseID,
		Year:          int16(yearVal),
		Semester:      semesterPtr,
		Description:   r.FormValue("description"),
		ShelfLocation: optionalFormString(r, "shelf_location"),
		File:          upload,
	}, cleanup, nil
}
