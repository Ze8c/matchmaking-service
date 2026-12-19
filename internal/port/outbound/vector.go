package outbound

import "context"

// Candidate — the result of a search in a vector index.
type Candidate struct {
	UserID string
	Score  float32
}

// Embedder — converts text into a vector.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// VectorIndex - storage of vectors and search for the closest ones.
//
// Contract:
// - Upsert: saves a copy of the vec (the caller cannot retroactively mutate).
// - Remove: idempotent, missing userID is not an error.
// - Search: top-N by cosine proximity, only existing vectors.
type VectorIndex interface {
	Upsert(ctx context.Context, userID string, vec []float32) error
	Remove(ctx context.Context, userID string) error
	Search(ctx context.Context, vec []float32, limit int) ([]Candidate, error)
}
