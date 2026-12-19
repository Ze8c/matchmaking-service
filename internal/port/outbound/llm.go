package outbound

import (
	"context"

	"matchmaking/internal/domain/matching"
	"matchmaking/internal/domain/profile"
)

// LLMScorer — evaluates the compatibility of a pair of profiles.
//
// Contract:
//   - Score returns an LLMScore.Score in the range [0, 1].
//   - If an error occurs, the pair is skipped, and no match is created.
//   - Implementations: llm/fake (a deterministic stub); a real client will be added later.
//   - The context must be propagated (to handle timeouts/cancellation).
type LLMScorer interface {
	Score(ctx context.Context, a, b profile.Summary) (matching.LLMScore, error)
}
