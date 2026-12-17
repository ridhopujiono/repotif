package response

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"repotif/internal/domain"
)

// Meta holds pagination metadata for list endpoints.
type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// ErrorBody matches the standard API error envelope defined in API.md.
type ErrorBody struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Details []domain.FieldError `json:"details,omitempty"`
}

type envelope struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Meta    *Meta      `json:"meta,omitempty"`
	Error   *ErrorBody `json:"error,omitempty"`
}

// JSON writes a JSON payload with the given HTTP status code.
func JSON(w http.ResponseWriter, r *http.Request, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.ErrorContext(r.Context(), "encode_json_response", "error", err, "path", r.URL.Path)
	}
}

// Success writes a standard 200 OK JSON response.
func Success(w http.ResponseWriter, r *http.Request, data any) {
	JSON(w, r, http.StatusOK, envelope{
		Success: true,
		Data:    data,
	})
}

// Created writes a standard 201 Created JSON response.
func Created(w http.ResponseWriter, r *http.Request, data any) {
	JSON(w, r, http.StatusCreated, envelope{
		Success: true,
		Data:    data,
	})
}

// Paginated writes a standard 200 OK JSON response with pagination metadata.
func Paginated(w http.ResponseWriter, r *http.Request, data any, meta Meta) {
	JSON(w, r, http.StatusOK, envelope{
		Success: true,
		Data:    data,
		Meta:    &meta,
	})
}

// Error writes a standard error JSON response.
func Error(w http.ResponseWriter, r *http.Request, status int, code, message string, details []domain.FieldError) {
	JSON(w, r, status, envelope{
		Success: false,
		Error: &ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// HandleError maps domain errors to standard HTTP status codes and masks internal errors.
func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	var badReqErr *domain.BadRequestError
	if errors.As(err, &badReqErr) {
		Error(w, r, http.StatusBadRequest, "BAD_REQUEST", badReqErr.Message, badReqErr.Details)
		return
	}

	var valErr *domain.ValidationError
	if errors.As(err, &valErr) {
		Error(w, r, http.StatusUnprocessableEntity, "VALIDATION_ERROR", valErr.Message, valErr.Details)
		return
	}

	switch {
	case errors.Is(err, domain.ErrValidation):
		Error(w, r, http.StatusBadRequest, "BAD_REQUEST", "Data yang dikirim tidak valid.", nil)
	case errors.Is(err, domain.ErrUnprocessable):
		Error(w, r, http.StatusUnprocessableEntity, "UNPROCESSABLE_ENTITY", "Data tidak memenuhi aturan bisnis.", nil)
	case errors.Is(err, domain.ErrUnauthorized):
		Error(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Autentikasi diperlukan atau sesi telah berakhir.", nil)
	case errors.Is(err, domain.ErrReadOnlyRestricted):
		Error(w, r, http.StatusForbidden, "READ_ONLY_RESTRICTED", "Dokumen skripsi ini bersifat Read-Only dan hanya dapat dibaca melalui pratinjau.", nil)
	case errors.Is(err, domain.ErrForbidden):
		Error(w, r, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk melakukan aksi ini.", nil)
	case errors.Is(err, domain.ErrNotFound):
		Error(w, r, http.StatusNotFound, "NOT_FOUND", "Data atau berkas tidak ditemukan.", nil)
	case errors.Is(err, domain.ErrConflict):
		Error(w, r, http.StatusConflict, "CONFLICT", "Data sudah ada atau terjadi konflik.", nil)
	case errors.Is(err, domain.ErrPayloadTooLarge):
		Error(w, r, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Ukuran berkas melebihi batas maksimal yang diizinkan.", nil)
	default:
		slog.ErrorContext(r.Context(), "internal_server_error", "error", err, "method", r.Method, "path", r.URL.Path)
		Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan internal pada server.", nil)
	}
}
