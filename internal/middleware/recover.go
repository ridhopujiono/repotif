package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"repotif/internal/response"
)

// Recover catches panics in HTTP handlers and returns a 500 JSON response.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.ErrorContext(r.Context(), "panic_recovered",
					"panic", rec,
					"stack", string(debug.Stack()),
					"path", r.URL.Path,
				)
				response.Error(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan internal pada server.", nil)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
