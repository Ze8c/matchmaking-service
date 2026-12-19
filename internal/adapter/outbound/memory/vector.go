package memory

import (
	"context"
	"sort"
	"sync"

	"matchmaking/internal/domain/profile"
	"matchmaking/internal/port/outbound"
)

type VectorIndex struct {
	mu    sync.RWMutex
	items map[string][]float32
}

func NewVectorIndex() *VectorIndex {
	return &VectorIndex{items: make(map[string][]float32)}
}

func (v *VectorIndex) Upsert(ctx context.Context, userID string, vec []float32) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	cp := make([]float32, len(vec))
	copy(cp, vec)
	v.items[userID] = cp
	return nil
}

func (v *VectorIndex) Remove(ctx context.Context, userID string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.items, userID)
	return nil
}

func (v *VectorIndex) Search(ctx context.Context, vec []float32, limit int) ([]outbound.Candidate, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	cands := make([]outbound.Candidate, 0, len(v.items))
	for uid, other := range v.items {
		sim, err := profile.CosineSimilarity(vec, other)
		if err != nil {
			continue
		}
		cands = append(cands, outbound.Candidate{UserID: uid, Score: sim})
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Score > cands[j].Score })
	if len(cands) > limit {
		cands = cands[:limit]
	}
	return cands, nil
}
