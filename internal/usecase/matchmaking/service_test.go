package matchmaking

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"matchmaking/internal/adapter/outbound/llm"
	"matchmaking/internal/adapter/outbound/memory"
	"matchmaking/internal/domain/matching"
	"matchmaking/internal/platform/metrics"
)

type testEnv struct {
	uc       *Service
	queue    *memory.QueueRepo
	sessions *memory.SessionRepo
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	noopLog := slog.New(slog.NewTextHandler(io.Discard, nil))
	q := memory.NewQueueRepo()
	v := memory.NewVectorIndex()
	e := memory.NewFakeEmbedder()
	s := memory.NewSessionRepo()
	n := memory.NewLogNotifier(noopLog)
	l := llm.NewFakeScorer()
	m := metrics.New()
	p := matching.Policy{
		VectorThreshold:   0.1,
		LLMThreshold:      0.1,
		TopK:              5,
		BatchSize:         10,
		LLMConcurrency:    2,
		VectorConcurrency: 2,
	}
	uc := NewService(q, v, e, s, n, l, p, time.Minute, noopLog, m)
	return &testEnv{uc: uc, queue: q, sessions: s}
}

func TestService_Enqueue(t *testing.T) {
	ctx := context.Background()
	valid := EnqueueRequest{DisplayName: "Alice", Bio: "loves go", Tags: []string{"backend"}}

	t.Run("success", func(t *testing.T) {
		env := newTestEnv(t)
		resp, err := env.uc.Enqueue(ctx, "u1", valid)
		if err != nil {
			t.Fatalf("enqueue: %v", err)
		}
		if resp.UserID != "u1" || resp.Status != "waiting" {
			t.Fatalf("unexpected resp: %+v", resp)
		}
	})

	t.Run("already enqueued", func(t *testing.T) {
		env := newTestEnv(t)
		if _, err := env.uc.Enqueue(ctx, "u1", valid); err != nil {
			t.Fatal(err)
		}
		_, err := env.uc.Enqueue(ctx, "u1", valid)
		if !errors.Is(err, ErrAlreadyEnqueued) {
			t.Fatalf("got %v, want ErrAlreadyEnqueued", err)
		}
	})

	t.Run("empty user id", func(t *testing.T) {
		env := newTestEnv(t)
		_, err := env.uc.Enqueue(ctx, "", valid)
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v, want ErrInvalidInput", err)
		}
	})

	t.Run("empty bio and tags", func(t *testing.T) {
		env := newTestEnv(t)
		_, err := env.uc.Enqueue(ctx, "u1", EnqueueRequest{})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("got %v, want ErrInvalidInput", err)
		}
	})
}

func TestService_Cancel(t *testing.T) {
	ctx := context.Background()
	env := newTestEnv(t)
	_, _ = env.uc.Enqueue(ctx, "u1", EnqueueRequest{Bio: "bio"})

	if err := env.uc.Cancel(ctx, "u1"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	err := env.uc.Cancel(ctx, "u1")
	if !errors.Is(err, ErrNotInQueue) {
		t.Fatalf("second cancel: got %v, want ErrNotInQueue", err)
	}
}

func TestService_Status_NotFound(t *testing.T) {
	env := newTestEnv(t)
	_, err := env.uc.Status(context.Background(), "unknown")
	if !errors.Is(err, ErrNotInQueue) {
		t.Fatalf("got %v, want ErrNotInQueue", err)
	}
}
