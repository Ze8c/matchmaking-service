package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	reg *prometheus.Registry

	QueueSize      prometheus.Gauge
	MatchesTotal   prometheus.Counter
	LLMCallsTotal  prometheus.Counter
	LLMErrorsTotal prometheus.Counter
	LLMLatency     prometheus.Histogram
	ClaimConflicts prometheus.Counter
	VectorSearches prometheus.Counter
	VectorLatency  prometheus.Histogram
	HTTPRequests   *prometheus.CounterVec
	HTTPLatency    *prometheus.HistogramVec
}

func New() *Metrics {
	reg := prometheus.NewRegistry()

	m := &Metrics{
		reg: reg,
		QueueSize: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "matchmaking", Name: "queue_size",
			Help: "Current number of waiting entries in queue",
		}),
		MatchesTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "matches_total",
			Help: "Total successfully created matches",
		}),
		LLMCallsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "llm_calls_total",
			Help: "Total LLM scorer calls",
		}),
		LLMErrorsTotal: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "llm_errors_total",
			Help: "Total LLM scorer errors",
		}),
		LLMLatency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "matchmaking", Name: "llm_latency_seconds",
			Help: "LLM scorer latency", Buckets: prometheus.DefBuckets,
		}),
		ClaimConflicts: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "claim_conflicts_total",
			Help: "Total ClaimPair conflicts (pair already claimed)",
		}),
		VectorSearches: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "vector_searches_total",
			Help: "Total vector searches",
		}),
		VectorLatency: prometheus.NewHistogram(prometheus.HistogramOpts{
			Namespace: "matchmaking", Name: "vector_search_latency_seconds",
			Help: "Vector search latency", Buckets: prometheus.DefBuckets,
		}),
		HTTPRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "matchmaking", Name: "http_requests_total",
			Help: "HTTP requests total",
		}, []string{"method", "path", "status"}),
		HTTPLatency: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "matchmaking", Name: "http_request_latency_seconds",
			Help: "HTTP request latency", Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
	}

	reg.MustRegister(
		m.QueueSize,
		m.MatchesTotal,
		m.LLMCallsTotal,
		m.LLMErrorsTotal,
		m.LLMLatency,
		m.ClaimConflicts,
		m.VectorSearches,
		m.VectorLatency,
		m.HTTPRequests,
		m.HTTPLatency,
	)
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.reg, promhttp.HandlerOpts{})
}
