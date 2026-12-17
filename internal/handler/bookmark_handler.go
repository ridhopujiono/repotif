package handler

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// BookmarkHandler exposes HTTP endpoints for /bookmarks.
type BookmarkHandler struct {
	svc *service.CatalogService
}

// NewBookmarkHandler creates a BookmarkHandler.
func NewBookmarkHandler(svc *service.CatalogService) *BookmarkHandler {
	return &BookmarkHandler{svc: svc}
}

func (h *BookmarkHandler) List(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	var itemType *domain.CatalogResourceType
	if raw := strings.TrimSpace(r.URL.Query().Get("item_type")); raw != "" {
		rt := domain.CatalogResourceType(raw)
		switch rt {
		case domain.ResourceLibrary, domain.ResourceJournal, domain.ResourceThesis, domain.ResourceDownload:
			itemType = &rt
		default:
			response.HandleError(w, r, domain.ErrValidation)
			return
		}
	}

	items, err := h.svc.ListBookmarks(r.Context(), user.UserID, itemType)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, items)
}

func (h *BookmarkHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	var req struct {
		ItemType domain.CatalogResourceType `json:"item_type"`
		ItemID   uuid.UUID                  `json:"item_id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		response.HandleError(w, r, err)
		return
	}

	created, err := h.svc.CreateBookmark(r.Context(), user.UserID, req.ItemType, req.ItemID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Created(w, r, created)
}

func (h *BookmarkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	itemType := domain.CatalogResourceType(strings.TrimSpace(chi.URLParam(r, "item_type")))
	itemID, err := parseUUIDParam(r, "item_id")
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	if err := h.svc.DeleteBookmark(r.Context(), user.UserID, itemType, itemID); err != nil {
		response.HandleError(w, r, err)
		return
	}
	response.Success(w, r, map[string]string{"message": "Bookmark berhasil dihapus."})
}
