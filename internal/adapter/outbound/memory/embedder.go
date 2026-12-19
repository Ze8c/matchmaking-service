package memory

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
)

// FakeEmbedder — bag-of-words: hashes words into a dim-dimensional space,
// then applies L2 normalization. It is deterministic; proximity reflects shared words.
// Intended for demo workflows, not for achieving high-quality results.
type FakeEmbedder struct {
	dim int
}

func NewFakeEmbedder() *FakeEmbedder { return &FakeEmbedder{dim: 8} }

func (f *FakeEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	vec := make([]float32, f.dim)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		h := fnv.New32a()
		h.Write([]byte(w))
		vec[int(h.Sum32())%f.dim]++
	}
	var norm float64
	for _, v := range vec {
		norm += float64(v) * float64(v)
	}
	if norm > 0 {
		n := float32(math.Sqrt(norm))
		for i := range vec {
			vec[i] /= n
		}
	}
	return vec, nil
}
