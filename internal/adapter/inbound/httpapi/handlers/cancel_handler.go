package handlers

import (
	"errors"
	"net/http"

	"matchmaking/internal/adapter/inbound/httpapi"
	"matchmaking/internal/usecase/matchmaking"
)

type cancelHandler struct{ uc matchmakingUC }

func NewCancelHandler(uc matchmakingUC) httpapi.HttpHandler { return &cancelHandler{uc: uc} }

func (h *cancelHandler) Path() string { return "DELETE /queue" }

func (h *cancelHandler) Handle(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpapi.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.uc.Cancel(r.Context(), uid); err != nil {
		if errors.Is(err, matchmaking.ErrNotInQueue) {
			writeError(w, http.StatusNotFound, "not in queue")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
