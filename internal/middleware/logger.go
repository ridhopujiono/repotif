package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ctxKey string

const (
	requestIDKey ctxKey = "request_id"
	logFieldsKey ctxKey = "log_fields"
)

type logFields struct {
	UserID string
	Role   string
}

func setLogUser(ctx context.Context, userID, role string) {
	if lf, ok := ctx.Value(logFieldsKey).(*logFields); ok && lf != nil {
		lf.UserID = userID
		lf.Role = role
	}
}

// RequestIDFromContext returns the request correlation ID if present.
func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey).(string); ok {
		return v
	}
	return ""
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// Logger injects a request_id and logs each completed HTTP request via log/slog.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := uuid.NewString()

		lf := &logFields{}
		ctx := context.WithValue(r.Context(), requestIDKey, reqID)
		ctx = context.WithValue(ctx, logFieldsKey, lf)
		w.Header().Set("X-Request-ID", reqID)

		rec := &statusRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r.WithContext(ctx))

		attrs := []any{
			"request_id", reqID,
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		}
		if lf.UserID != "" {
			attrs = append(attrs, "user_id", lf.UserID, "role", lf.Role)
		}
		slog.InfoContext(ctx, "http_request", attrs...)
	})
}
