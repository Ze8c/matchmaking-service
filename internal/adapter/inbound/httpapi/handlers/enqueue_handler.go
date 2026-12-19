package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"matchmaking/internal/adapter/inbound/httpapi"
	"matchmaking/internal/usecase/matchmaking"
)

type enqueueHandler struct{ uc matchmakingUC }

func NewEnqueueHandler(uc matchmakingUC) httpapi.HttpHandler { return &enqueueHandler{uc: uc} }

func (h *enqueueHandler) Path() string { return "POST /queue" }

func (h *enqueueHandler) Handle(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpapi.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req matchmaking.EnqueueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	resp, err := h.uc.Enqueue(r.Context(), uid, req)
	if err != nil {
		switch {
		case errors.Is(err, matchmaking.ErrAlreadyEnqueued):
			writeError(w, http.StatusConflict, "already enqueued")
		case errors.Is(err, matchmaking.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal error")
		}
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
