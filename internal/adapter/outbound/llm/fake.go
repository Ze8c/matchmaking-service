package llm

import (
	"context"
	"hash/fnv"
	"time"

	"matchmaking/internal/domain/matching"
	"matchmaking/internal/domain/profile"
)

// FakeScorer — a deterministic stub that simulates a delay.
// Score depends on a hash of the fields from both profiles, making it stable across calls
// and sensitive to the content — which is useful for testing.
type FakeScorer struct {
	latency time.Duration
}

func NewFakeScorer() *FakeScorer {
	return &FakeScorer{latency: 50 * time.Millisecond}
}

func (f *FakeScorer) Score(ctx context.Context, a, b profile.Summary) (matching.LLMScore, error) {
	select {
	case <-time.After(f.latency):
	case <-ctx.Done():
		return matching.LLMScore{}, ctx.Err()
	}
	h := fnv.New32a()
	h.Write([]byte(a.DisplayName))
	h.Write([]byte(b.DisplayName))
	h.Write([]byte(a.Bio))
	h.Write([]byte(b.Bio))
	score := float32(h.Sum32()%100) / 100.0
	reason := "synthetic compatibility score (dev)"
	if score >= 0.7 {
		reason = "profiles appear compatible (dev score)"
	}
	return matching.LLMScore{
		Score:     score,
		Reason:    reason,
		Strengths: []string{"dev placeholder"},
	}, nil
}
