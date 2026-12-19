package matching

import (
	"sort"

	"matchmaking/internal/domain/queue"
)

// LLMScore — the result from an LLM scorer.
type LLMScore struct {
	Score     float32
	Reason    string
	Strengths []string
	Gaps      []string
}

// ScoredPair - a pair of candidates. The LLM is completed in the second stage.
type ScoredPair struct {
	A, B      queue.Entry
	VectorSim float32
	LLM       LLMScore
}

func PairKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "|" + b
}

func TopK(pairs []ScoredPair, k int) []ScoredPair {
	if k <= 0 || len(pairs) <= k {
		return pairs
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].VectorSim > pairs[j].VectorSim
	})
	return pairs[:k]
}
