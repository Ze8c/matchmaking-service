package profile

import (
	"errors"
	"fmt"
	"math"
)

// CosineSimilarity — cosine similarity.
func CosineSimilarity(a, b []float32) (float32, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("cosine: dim mismatch %d != %d", len(a), len(b))
	}
	if len(a) == 0 {
		return 0, errors.New("cosine: empty vectors")
	}
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		na += x * x
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0, errors.New("cosine: zero vector")
	}
	return float32(dot / (math.Sqrt(na) * math.Sqrt(nb))), nil
}
