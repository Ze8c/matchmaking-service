package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type ctxKey struct{}

var userIDKey = ctxKey{}

func WithUserID(ctx context.Context, uid string) context.Context {
	return context.WithValue(ctx, userIDKey, uid)
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	uid, ok := ctx.Value(userIDKey).(string)
	return uid, ok
}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid := r.Header.Get("X-User-ID")
		if uid == "" {
			http.Error(w, "missing X-User-ID", http.StatusUnauthorized)
			return
		}
		next(w, r.WithContext(WithUserID(r.Context(), uid)))
	}
}

func LoggerMiddleware(log *slog.Logger) MW {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			next(w, r)
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"dur_ms", time.Since(start).Milliseconds(),
				"req_id", r.Header.Get("X-Request-ID"),
			)
		}
	}
}
