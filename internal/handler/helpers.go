package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"repotif/internal/domain"
	"repotif/internal/response"
	"repotif/internal/service"
)

const maxJSONBodyBytes = 1 << 20 // 1 MB

func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return domain.ErrPayloadTooLarge
		}
		return domain.ErrValidation
	}
	return nil
}

func parseUUIDParam(r *http.Request, key string) (uuid.UUID, error) {
	raw := chi.URLParam(r, key)
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domain.ErrValidation
	}
	return id, nil
}

func parsePagination(r *http.Request) (page, perPage int) {
	page = 1
	perPage = 20

	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed >= 1 {
			page = parsed
		}
	}
	if pp := r.URL.Query().Get("per_page"); pp != "" {
		if parsed, err := strconv.Atoi(pp); err == nil && parsed >= 1 {
			if parsed > 100 {
				parsed = 100
			}
			perPage = parsed
		}
	}
	return page, perPage
}

func buildMeta(page, perPage int, total int64) response.Meta {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(perPage) - 1) / int64(perPage))
	}
	return response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
}

func isBadJSONError(err error) bool {
	return errors.Is(err, domain.ErrValidation)
}

func parseMultipartWithLimit(w http.ResponseWriter, r *http.Request, maxBytes int64) error {
	// Allow extra overhead for multipart boundaries and form fields.
	limit := maxBytes + (2 << 20)
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return domain.ErrPayloadTooLarge
		}
		return domain.ErrValidation
	}
	return nil
}

func extractOptionalUpload(r *http.Request, field string) (*service.UploadInput, func(), error) {
	cleanupForm := func() {
		if r.MultipartForm != nil {
			if err := r.MultipartForm.RemoveAll(); err != nil {
				slog.ErrorContext(r.Context(), "remove_multipart_temp_files", "error", err)
			}
		}
	}

	file, header, err := r.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, cleanupForm, nil
		}
		return nil, cleanupForm, domain.ErrValidation
	}

	cleanup := func() {
		if closeErr := file.Close(); closeErr != nil {
			slog.ErrorContext(r.Context(), "close_multipart_upload_file", "error", closeErr)
		}
		cleanupForm()
	}

	return &service.UploadInput{
		Filename: header.Filename,
		Reader:   file,
	}, cleanup, nil
}

func parseQueryUUID(r *http.Request, key string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, domain.ErrValidation
	}
	return &id, nil
}

func parseQueryInt16(r *http.Request, key string) (*int16, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseInt(raw, 10, 16)
	if err != nil {
		return nil, domain.ErrValidation
	}
	val := int16(v)
	return &val, nil
}

func parseQueryBool(r *http.Request, key string) (*bool, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(key))
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return nil, domain.ErrValidation
	}
	return &v, nil
}

func optionalFormString(r *http.Request, key string) *string {
	v := strings.TrimSpace(r.FormValue(key))
	if v == "" {
		return nil
	}
	return &v
}

func isMultipartRequest(r *http.Request) bool {
	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	return strings.HasPrefix(ct, "multipart/form-data")
}
