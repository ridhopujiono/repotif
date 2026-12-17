package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"repotif/internal/domain"
	"repotif/internal/middleware"
	"repotif/internal/response"
	"repotif/internal/service"
)

// FileHandler exposes protected file streaming and download endpoints.
type FileHandler struct {
	svc *service.FileService
}

// NewFileHandler creates a FileHandler.
func NewFileHandler(svc *service.FileService) *FileHandler {
	return &FileHandler{svc: svc}
}

func (h *FileHandler) Preview(w http.ResponseWriter, r *http.Request) {
	resourceType, id, err := parseFileParams(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	isInitialRange := isInitialPreviewRequest(r.Header.Get("Range"))
	meta, reader, info, err := h.svc.OpenForPreview(r.Context(), resourceType, id, isInitialRange)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil {
			slog.ErrorContext(r.Context(), "close_file_reader", "error", closeErr)
		}
	}()

	safeName := service.SanitizeFilename(meta.OriginalFilename, "pdf")
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, safeName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.Header().Set("Cache-Control", "private, no-store")

	http.ServeContent(w, r, safeName, info.ModTime(), reader)
}

func (h *FileHandler) Download(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.HandleError(w, r, domain.ErrUnauthorized)
		return
	}

	resourceType, id, err := parseFileParams(r)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	meta, reader, info, err := h.svc.OpenForDownload(r.Context(), resourceType, id, user.Role)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}
	defer func() {
		if closeErr := reader.Close(); closeErr != nil {
			slog.ErrorContext(r.Context(), "close_file_reader", "error", closeErr)
		}
	}()

	safeName := service.SanitizeFilename(meta.OriginalFilename, "bin")
	w.Header().Set("Content-Type", meta.FileMime)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")

	http.ServeContent(w, r, safeName, info.ModTime(), reader)
}

func parseFileParams(r *http.Request) (domain.CatalogResourceType, [16]byte, error) {
	rt := domain.CatalogResourceType(strings.TrimSpace(chi.URLParam(r, "type")))
	switch rt {
	case domain.ResourceLibrary, domain.ResourceJournal, domain.ResourceThesis, domain.ResourceDownload:
	default:
		return "", [16]byte{}, domain.ErrValidation
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		return "", [16]byte{}, err
	}
	return rt, id, nil
}

func isInitialPreviewRequest(rangeHeader string) bool {
	trimmed := strings.TrimSpace(rangeHeader)
	if trimmed == "" {
		return true
	}
	return strings.HasPrefix(strings.ToLower(trimmed), "bytes=0-")
}
