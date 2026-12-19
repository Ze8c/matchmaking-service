package matching

import "testing"

func TestPairKey_Deterministic(t *testing.T) {
	if PairKey("a", "b") != PairKey("b", "a") {
		t.Fatal("PairKey must be order-independent")
	}
	if PairKey("a", "b") == PairKey("a", "c") {
		t.Fatal("different pairs must have different keys")
	}
}

func TestTopK(t *testing.T) {
	pairs := []ScoredPair{
		{VectorSim: 0.1}, {VectorSim: 0.9}, {VectorSim: 0.5},
		{VectorSim: 0.7}, {VectorSim: 0.3},
	}
	got := TopK(pairs, 3)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	for i := 0; i < len(got)-1; i++ {
		if got[i].VectorSim < got[i+1].VectorSim {
			t.Fatalf("not sorted descending at %d: %v", i, got)
		}
	}
	if got[0].VectorSim != 0.9 {
		t.Fatalf("top[0] = %v, want 0.9", got[0].VectorSim)
	}
}

func TestTopK_LessThanK(t *testing.T) {
	pairs := []ScoredPair{{VectorSim: 0.1}, {VectorSim: 0.2}}
	if got := TopK(pairs, 5); len(got) != 2 {
		t.Fatalf("len = %d, want 2 (input smaller than k)", len(got))
	}
}
