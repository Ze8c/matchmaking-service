package matchmaking

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"matchmaking/internal/domain/session"
)

// Invariant: after the worker has finished, no user is in more than one
// active session. Additionally, at least one match has been created.
// Catches duplicate matches that could occur due to concurrent ClaimPair
// calls between ticks.
func TestWorker_NoDoubleMatch(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	const N = 10
	for i := 0; i < N; i++ {
		uid := fmt.Sprintf("u%02d", i)
		req := EnqueueRequest{
			DisplayName: uid,
			Bio:         "loves go and rust",
			Tags:        []string{"backend"},
		}
		if _, err := env.uc.Enqueue(ctx, uid, req); err != nil {
			t.Fatalf("enqueue %s: %v", uid, err)
		}
	}

	noopLog := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := NewWorker(env.uc, 50*time.Millisecond, noopLog)
	workerCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	go func() { _ = w.Run(workerCtx) }()

	// Give the worker a few ticks.
	time.Sleep(2 * time.Second)

	totalMemberships := 0
	for i := 0; i < N; i++ {
		uid := fmt.Sprintf("u%02d", i)
		sessions, err := env.sessions.ByUser(ctx, uid)
		if err != nil {
			t.Fatalf("ByUser %s: %v", uid, err)
		}
		active := 0
		for _, s := range sessions {
			if s.Status == session.StatusActive {
				active++
			}
		}
		if active > 1 {
			t.Errorf("user %s in %d active sessions, want ≤1", uid, active)
		}
		totalMemberships += active
	}

	if totalMemberships == 0 {
		t.Fatal("no matches created; expected at least one")
	}
	t.Logf("active memberships=%d across %d users (each ≤1)", totalMemberships, N)
}
