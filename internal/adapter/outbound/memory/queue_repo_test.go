package memory

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"matchmaking/internal/domain/profile"
	"matchmaking/internal/domain/queue"
)

func mkEntry(t *testing.T, uid string) queue.Entry {
	t.Helper()
	p := profile.Profile{UserID: uid, Embedding: profile.Embedding{Vec: []float32{1}}}
	e, err := queue.NewEntry(uid, p, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestQueueRepo_Enqueue_Duplicate(t *testing.T) {
	r := NewQueueRepo()
	ctx := context.Background()
	e := mkEntry(t, "u1")
	if err := r.Enqueue(ctx, e); err != nil {
		t.Fatal(err)
	}
	err := r.Enqueue(ctx, e)
	if !errors.Is(err, queue.ErrAlreadyEnqueued) {
		t.Fatalf("got %v, want ErrAlreadyEnqueued", err)
	}
}

// Key consistency test: 100 goroutines simultaneously attempt
// to claim the same pair. Exactly one ClaimPair must return true.
// Run via `make test-race` — this detects race conditions within the mutex.
func TestQueueRepo_ClaimPair_OnlyOneWins(t *testing.T) {
	r := NewQueueRepo()
	ctx := context.Background()
	if err := r.Enqueue(ctx, mkEntry(t, "a")); err != nil {
		t.Fatal(err)
	}
	if err := r.Enqueue(ctx, mkEntry(t, "b")); err != nil {
		t.Fatal(err)
	}

	const N = 100
	var wins atomic.Int32
	var wg sync.WaitGroup
	wg.Add(N)
	for i := 0; i < N; i++ {
		go func() {
			defer wg.Done()
			ok, err := r.ClaimPair(ctx, "a", "b")
			if err != nil {
				t.Errorf("claim: %v", err)
				return
			}
			if ok {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := wins.Load(); got != 1 {
		t.Fatalf("wins = %d, want exactly 1", got)
	}
}

func TestQueueRepo_ClaimPair_Release(t *testing.T) {
	r := NewQueueRepo()
	ctx := context.Background()
	_ = r.Enqueue(ctx, mkEntry(t, "a"))
	_ = r.Enqueue(ctx, mkEntry(t, "b"))

	ok, _ := r.ClaimPair(ctx, "a", "b")
	if !ok {
		t.Fatal("first claim should succeed")
	}
	ok, _ = r.ClaimPair(ctx, "a", "b")
	if ok {
		t.Fatal("second claim should fail")
	}
	if err := r.Release(ctx, "a", "b"); err != nil {
		t.Fatal(err)
	}
	ok, _ = r.ClaimPair(ctx, "a", "b")
	if !ok {
		t.Fatal("claim after release should succeed")
	}
}

func TestQueueRepo_ClaimPair_Self(t *testing.T) {
	r := NewQueueRepo()
	ctx := context.Background()
	_ = r.Enqueue(ctx, mkEntry(t, "u1"))

	ok, err := r.ClaimPair(ctx, "u1", "u1")
	if err != nil {
		t.Fatalf("claim self: %v", err)
	}
	if ok {
		t.Fatal("self-claim must be rejected")
	}
	st, _ := r.Status(ctx, "u1")
	if st != queue.StatusWaiting {
		t.Fatalf("status = %q, want waiting", st)
	}
}
