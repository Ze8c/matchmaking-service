package handlers

import (
	"matchmaking/internal/adapter/inbound/httpapi"
	"net/http"
)

type healthHandler struct{}

func NewHealthHandler() httpapi.HttpHandler { return &healthHandler{} }

func (h *healthHandler) Path() string { return "GET /healthz" }
func (h *healthHandler) Handle(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
