package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"matchmaking/internal/platform/metrics"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func MetricsMiddleware(m *metrics.Metrics) MW {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()
			next(rec, r)
			code := strconv.Itoa(rec.status)
			m.HTTPRequests.WithLabelValues(r.Method, r.URL.Path, code).Inc()
			m.HTTPLatency.WithLabelValues(r.Method, r.URL.Path).Observe(time.Since(start).Seconds())
		}
	}
}
