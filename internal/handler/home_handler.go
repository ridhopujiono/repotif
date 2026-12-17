package handler

import (
	"net/http"
	"strings"

	"repotif/internal/domain"
	"repotif/internal/response"
	"repotif/internal/service"
)

// HomeHandler exposes HTTP endpoints for /home and /search.
type HomeHandler struct {
	svc *service.CatalogService
}

// NewHomeHandler creates a HomeHandler.
func NewHomeHandler(svc *service.CatalogService) *HomeHandler {
	return &HomeHandler{svc: svc}
}

func (h *HomeHandler) Home(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.GetHomeData(r.Context())
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, data)
}

func (h *HomeHandler) Search(w http.ResponseWriter, r *http.Request) {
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
	filter := domain.SearchFilter{
		Query:   strings.TrimSpace(r.URL.Query().Get("q")),
		Type:    strings.TrimSpace(r.URL.Query().Get("type")),
		ProdiID: prodiID,
		Year:    year,
		Sort:    strings.TrimSpace(r.URL.Query().Get("sort")),
		Page:    page,
		PerPage: perPage,
	}

	items, total, err := h.svc.GlobalSearch(r.Context(), filter)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Paginated(w, r, items, buildMeta(page, perPage, total))
}
