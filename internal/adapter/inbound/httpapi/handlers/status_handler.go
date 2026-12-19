package handlers

import (
	"errors"
	"net/http"

	"matchmaking/internal/adapter/inbound/httpapi"
	"matchmaking/internal/usecase/matchmaking"
)

type statusHandler struct{ uc matchmakingUC }

func NewStatusHandler(uc matchmakingUC) httpapi.HttpHandler { return &statusHandler{uc: uc} }

func (h *statusHandler) Path() string { return "GET /queue/status" }

func (h *statusHandler) Handle(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpapi.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	resp, err := h.uc.Status(r.Context(), uid)
	if err != nil {
		if errors.Is(err, matchmaking.ErrNotInQueue) {
			writeError(w, http.StatusNotFound, "not in queue")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
