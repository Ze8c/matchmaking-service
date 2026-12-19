package memory

import (
	"context"
	"sync"
	"time"

	"matchmaking/internal/domain/queue"
)

type QueueRepo struct {
	mu      sync.RWMutex
	entries map[string]*queue.Entry
}

func NewQueueRepo() *QueueRepo {
	return &QueueRepo{entries: make(map[string]*queue.Entry)}
}

func (r *QueueRepo) Enqueue(ctx context.Context, e queue.Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.entries[e.UserID()]; ok && existing.Status == queue.StatusWaiting {
		return queue.ErrAlreadyEnqueued
	}
	cp := e
	r.entries[e.UserID()] = &cp
	return nil
}

func (r *QueueRepo) Remove(ctx context.Context, userID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	e, ok := r.entries[userID]
	if !ok || e.Status != queue.StatusWaiting {
		return false, nil
	}
	e.Status = queue.StatusCancelled
	return true, nil
}

func (r *QueueRepo) ClaimPair(ctx context.Context, a, b string) (bool, error) {
	if a == b {
		return false, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	ea, ok := r.entries[a]
	if !ok || ea.Status != queue.StatusWaiting {
		return false, nil
	}
	eb, ok := r.entries[b]
	if !ok || eb.Status != queue.StatusWaiting {
		return false, nil
	}
	ea.Status = queue.StatusMatched
	eb.Status = queue.StatusMatched
	return true, nil
}

func (r *QueueRepo) Release(ctx context.Context, a, b string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, uid := range []string{a, b} {
		if e, ok := r.entries[uid]; ok && e.Status == queue.StatusMatched {
			e.Status = queue.StatusWaiting
		}
	}
	return nil
}

func (r *QueueRepo) Snapshot(ctx context.Context, limit int) ([]queue.Entry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	now := time.Now()
	out := make([]queue.Entry, 0, limit)
	for _, e := range r.entries {
		if e.Status != queue.StatusWaiting {
			continue
		}
		if e.IsExpired(now) {
			continue
		}
		out = append(out, *e)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (r *QueueRepo) Status(ctx context.Context, userID string) (queue.Status, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.entries[userID]
	if !ok {
		return "", false
	}
	return e.Status, true
}
