package handlers

import (
	"net/http"

	"matchmaking/internal/adapter/inbound/httpapi"
)

type metricsHandler struct{ h http.Handler }

func NewMetricsHandler(h http.Handler) httpapi.HttpHandler { return &metricsHandler{h: h} }

func (h *metricsHandler) Path() string                                  { return "GET /metrics" }
func (h *metricsHandler) Handle(w http.ResponseWriter, r *http.Request) { h.h.ServeHTTP(w, r) }
