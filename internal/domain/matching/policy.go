package matching

// Policy — matching parameters. Populated from the config in main.
type Policy struct {
	VectorThreshold   float32
	LLMThreshold      float32
	TopK              int
	BatchSize         int
	LLMConcurrency    int
	VectorConcurrency int
}
