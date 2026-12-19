package handlers_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"matchmaking/internal/adapter/inbound/httpapi"
	"matchmaking/internal/adapter/inbound/httpapi/handlers"
	"matchmaking/internal/adapter/outbound/llm"
	"matchmaking/internal/adapter/outbound/memory"
	"matchmaking/internal/domain/matching"
	"matchmaking/internal/platform/metrics"
	"matchmaking/internal/usecase/matchmaking"
)

func newService(t *testing.T) *matchmaking.Service {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return matchmaking.NewService(
		memory.NewQueueRepo(),
		memory.NewVectorIndex(),
		memory.NewFakeEmbedder(),
		memory.NewSessionRepo(),
		memory.NewLogNotifier(log),
		llm.NewFakeScorer(),
		matching.Policy{
			VectorThreshold: 0.1, LLMThreshold: 0.1,
			TopK: 5, BatchSize: 10, LLMConcurrency: 2, VectorConcurrency: 2,
		},
		time.Minute, log, metrics.New(),
	)
}

func withUser(r *http.Request, uid string) *http.Request {
	return r.WithContext(httpapi.WithUserID(r.Context(), uid))
}

func reqWithCtx(method, target string, body io.Reader) *http.Request {
	return httptest.NewRequestWithContext(context.Background(), method, target, body)
}

func TestEnqueueHandler_Success(t *testing.T) {
	svc := newService(t)
	h := handlers.NewEnqueueHandler(svc)

	body := `{"display_name":"Alice","bio":"loves go","tags":["backend"]}`
	req := withUser(
		reqWithCtx(http.MethodPost, "/queue", strings.NewReader(body)),
		"u1",
	)
	rec := httptest.NewRecorder()
	h.Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"status":"waiting"`) {
		t.Fatalf("body = %s, want waiting", rec.Body.String())
	}
}

func TestEnqueueHandler_NoAuth(t *testing.T) {
	h := handlers.NewEnqueueHandler(newService(t))
	req := reqWithCtx(http.MethodPost, "/queue", strings.NewReader(`{"bio":"x"}`))
	rec := httptest.NewRecorder()
	h.Handle(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestEnqueueHandler_InvalidJSON(t *testing.T) {
	h := handlers.NewEnqueueHandler(newService(t))
	req := withUser(
		reqWithCtx(http.MethodPost, "/queue", strings.NewReader("not-json")),
		"u1",
	)
	rec := httptest.NewRecorder()
	h.Handle(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestEnqueueHandler_EmptyBody(t *testing.T) {
	h := handlers.NewEnqueueHandler(newService(t))
	req := withUser(
		reqWithCtx(http.MethodPost, "/queue", strings.NewReader(`{}`)),
		"u1",
	)
	rec := httptest.NewRecorder()
	h.Handle(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestEnqueueHandler_AlreadyEnqueued(t *testing.T) {
	svc := newService(t)
	h := handlers.NewEnqueueHandler(svc)

	mk := func() *http.Request {
		return withUser(
			reqWithCtx(http.MethodPost, "/queue", strings.NewReader(`{"bio":"loves go"}`)),
			"u1",
		)
	}

	rec := httptest.NewRecorder()
	h.Handle(rec, mk())
	if rec.Code != http.StatusOK {
		t.Fatalf("first: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.Handle(rec, mk())
	if rec.Code != http.StatusConflict {
		t.Fatalf("second: status = %d, want 409", rec.Code)
	}
}

func TestCancelHandler(t *testing.T) {
	svc := newService(t)
	enq := handlers.NewEnqueueHandler(svc)
	cancel := handlers.NewCancelHandler(svc)

	// enqueue first
	rec := httptest.NewRecorder()
	enq.Handle(rec, withUser(
		reqWithCtx(http.MethodPost, "/queue", strings.NewReader(`{"bio":"x"}`)),
		"u1",
	))
	if rec.Code != http.StatusOK {
		t.Fatalf("enqueue: %d", rec.Code)
	}

	// cancel
	rec = httptest.NewRecorder()
	cancel.Handle(rec, withUser(
		reqWithCtx(http.MethodDelete, "/queue", nil),
		"u1",
	))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("cancel: %d, want 204", rec.Code)
	}

	// cancel again → 404
	rec = httptest.NewRecorder()
	cancel.Handle(rec, withUser(
		reqWithCtx(http.MethodDelete, "/queue", nil),
		"u1",
	))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("second cancel: %d, want 404", rec.Code)
	}
}

func TestStatusHandler_NotFound(t *testing.T) {
	h := handlers.NewStatusHandler(newService(t))
	rec := httptest.NewRecorder()
	h.Handle(rec, withUser(
		reqWithCtx(http.MethodGet, "/queue/status", nil),
		"unknown",
	))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestStatusHandler_Waiting(t *testing.T) {
	svc := newService(t)
	enq := handlers.NewEnqueueHandler(svc)
	status := handlers.NewStatusHandler(svc)

	rec := httptest.NewRecorder()
	enq.Handle(rec, withUser(
		reqWithCtx(http.MethodPost, "/queue", strings.NewReader(`{"bio":"x"}`)),
		"u1",
	))

	rec = httptest.NewRecorder()
	status.Handle(rec, withUser(
		reqWithCtx(http.MethodGet, "/queue/status", nil),
		"u1",
	))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"status":"waiting"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
}
