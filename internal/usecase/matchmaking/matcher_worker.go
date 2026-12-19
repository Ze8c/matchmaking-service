package matchmaking

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"matchmaking/internal/domain/matching"
	"matchmaking/internal/domain/queue"
	"matchmaking/internal/domain/session"
)

type Worker struct {
	uc       *Service
	log      *slog.Logger
	interval time.Duration
	cache    *scoreCache
}

func NewWorker(uc *Service, interval time.Duration, log *slog.Logger) *Worker {
	return &Worker{uc: uc, log: log, interval: interval, cache: newScoreCache()}
}

func (w *Worker) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.tick(ctx); err != nil && !errors.Is(err, context.Canceled) {
				w.log.Error("matcher tick failed", "err", err)
			}
		}
	}
}

func (w *Worker) tick(ctx context.Context) error {
	entries, err := w.uc.queue.Snapshot(ctx, w.uc.policy.BatchSize)
	if err != nil {
		return fmt.Errorf("snapshot: %w", err)
	}
	if len(entries) < 2 {
		return nil
	}

	byID := make(map[string]queue.Entry, len(entries))
	for _, e := range entries {
		byID[e.UserID()] = e
	}

	pairMap := make(map[string]matching.ScoredPair)
	var mu sync.Mutex

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(w.uc.policy.VectorConcurrency)
	for _, e := range entries {
		e := e
		g.Go(func() error {
			start := time.Now()
			cands, err := w.uc.vector.Search(gctx, e.Embedding(), w.uc.policy.TopK)
			w.uc.metrics.VectorSearches.Inc()
			w.uc.metrics.VectorLatency.Observe(time.Since(start).Seconds())
			if err != nil {
				return fmt.Errorf("search %s: %w", e.UserID(), err)
			}
			for _, c := range cands {
				if c.UserID == e.UserID() {
					continue // self-match: self embedding in the index
				}
				other, ok := byID[c.UserID]
				if !ok {
					continue
				}
				if c.Score < w.uc.policy.VectorThreshold {
					continue
				}
				key := matching.PairKey(e.UserID(), other.UserID())
				mu.Lock()
				if _, dup := pairMap[key]; !dup {
					pairMap[key] = matching.ScoredPair{
						A: e, B: other, VectorSim: c.Score,
					}
				}
				mu.Unlock()
			}
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return fmt.Errorf("vector stage: %w", err)
	}

	pairs := make([]matching.ScoredPair, 0, len(pairMap))
	for _, p := range pairMap {
		pairs = append(pairs, p)
	}
	pairs = matching.TopK(pairs, w.uc.policy.TopK)
	if len(pairs) == 0 {
		return nil
	}
	return w.scoreAndClaim(ctx, pairs)
}

func (w *Worker) scoreAndClaim(ctx context.Context, pairs []matching.ScoredPair) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(w.uc.policy.LLMConcurrency)

	for _, p := range pairs {
		p := p
		g.Go(func() error {
			score, err := w.scoreLLM(gctx, p)
			if err != nil {
				if errors.Is(err, context.Canceled) {
					return nil
				}
				w.log.Warn("llm score failed",
					"a", p.A.UserID(), "b", p.B.UserID(), "err", err)
				return nil
			}
			if score.Score < w.uc.policy.LLMThreshold {
				return nil
			}

			claimed, err := w.uc.queue.ClaimPair(gctx, p.A.UserID(), p.B.UserID())
			if err != nil {
				return fmt.Errorf("claim %s-%s: %w", p.A.UserID(), p.B.UserID(), err)
			}
			if !claimed {
				w.uc.metrics.ClaimConflicts.Inc()
				w.log.Info("claim conflict", "a", p.A.UserID(), "b", p.B.UserID())
				return nil
			}

			sess := session.Session{
				ID:        newSessionID(),
				UserA:     p.A.UserID(),
				UserB:     p.B.UserID(),
				Status:    session.StatusActive,
				CreatedAt: time.Now(),
				Score:     score.Score,
				Reason:    score.Reason,
			}
			if err := w.uc.sessions.Create(gctx, sess); err != nil {
				w.log.Error("session create failed", "err", err)
				// compensation: use an external ctx so that Release
				// executes even if gctx is cancelled
				if relErr := w.uc.queue.Release(ctx, p.A.UserID(), p.B.UserID()); relErr != nil {
					w.log.Error("release failed",
						"a", p.A.UserID(), "b", p.B.UserID(), "err", relErr)
				}
				return nil
			}

			w.uc.metrics.MatchesTotal.Inc()

			if err := w.uc.notifier.Notify(gctx, sess); err != nil {
				w.log.Warn("notify failed", "session", sess.ID, "err", err)
			}
			w.log.Info("match created",
				"session", sess.ID, "a", p.A.UserID(), "b", p.B.UserID(),
				"score", score.Score)
			return nil
		})
	}
	return g.Wait()
}

func (w *Worker) scoreLLM(ctx context.Context, p matching.ScoredPair) (matching.LLMScore, error) {
	key := matching.PairKey(p.A.UserID(), p.B.UserID())
	if v, ok := w.cache.get(key); ok {
		return v, nil
	}
	start := time.Now()
	v, err := w.uc.llm.Score(ctx, p.A.Profile.Summary(), p.B.Profile.Summary())
	w.uc.metrics.LLMCallsTotal.Inc()
	w.uc.metrics.LLMLatency.Observe(time.Since(start).Seconds())
	if err != nil {
		w.uc.metrics.LLMErrorsTotal.Inc()
		return matching.LLMScore{}, err
	}
	w.cache.set(key, v)
	return v, nil
}

func newSessionID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

type scoreCache struct {
	mu sync.RWMutex
	m  map[string]matching.LLMScore
}

func newScoreCache() *scoreCache {
	return &scoreCache{m: make(map[string]matching.LLMScore)}
}

func (c *scoreCache) get(k string) (matching.LLMScore, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	return v, ok
}

func (c *scoreCache) set(k string, v matching.LLMScore) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[k] = v
}
