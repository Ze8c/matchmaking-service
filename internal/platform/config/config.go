package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPPort string
	LogLevel string

	WorkerInterval time.Duration
	QueueTTL       time.Duration

	VectorThreshold   float32
	LLMThreshold      float32
	TopK              int
	BatchSize         int
	LLMConcurrency    int
	VectorConcurrency int
}

// Load reads the configuration from environment variables. There is no range validation—this is a deliberate choice for the MVP.
// For production: implement Validate() to ensure thresholds are within [0, 1] and limits are > 0.
func Load() Config {
	return Config{
		HTTPPort: env("HTTP_PORT", "8080"),
		LogLevel: env("LOG_LEVEL", "info"),

		WorkerInterval: envDur("WORKER_INTERVAL", 2*time.Second),
		QueueTTL:       envDur("QUEUE_TTL", 5*time.Minute),

		VectorThreshold:   envF32("VECTOR_THRESHOLD", 0.5),
		LLMThreshold:      envF32("LLM_THRESHOLD", 0.6),
		TopK:              envInt("TOP_K", 5),
		BatchSize:         envInt("BATCH_SIZE", 50),
		LLMConcurrency:    envInt("LLM_CONCURRENCY", 3),
		VectorConcurrency: envInt("VECTOR_CONCURRENCY", 4),
	}
}

func (c Config) Validate() error {
	var errs []error

	if c.HTTPPort == "" {
		errs = append(errs, errors.New("HTTP_PORT required"))
	} else if _, err := strconv.Atoi(c.HTTPPort); err != nil {
		errs = append(errs, fmt.Errorf("HTTP_PORT=%q not a number", c.HTTPPort))
	}

	if c.VectorThreshold < 0 || c.VectorThreshold > 1 {
		errs = append(errs, fmt.Errorf("VECTOR_THRESHOLD=%v out of [0,1]", c.VectorThreshold))
	}
	if c.LLMThreshold < 0 || c.LLMThreshold > 1 {
		errs = append(errs, fmt.Errorf("LLM_THRESHOLD=%v out of [0,1]", c.LLMThreshold))
	}
	if c.TopK <= 0 {
		errs = append(errs, fmt.Errorf("TOP_K=%d must be > 0", c.TopK))
	}
	if c.BatchSize <= 0 {
		errs = append(errs, fmt.Errorf("BATCH_SIZE=%d must be > 0", c.BatchSize))
	}
	if c.LLMConcurrency <= 0 {
		errs = append(errs, fmt.Errorf("LLM_CONCURRENCY=%d must be > 0", c.LLMConcurrency))
	}
	if c.VectorConcurrency <= 0 {
		errs = append(errs, fmt.Errorf("VECTOR_CONCURRENCY=%d must be > 0", c.VectorConcurrency))
	}
	if c.WorkerInterval <= 0 {
		errs = append(errs, fmt.Errorf("WORKER_INTERVAL=%v must be > 0", c.WorkerInterval))
	}
	if c.QueueTTL <= 0 {
		errs = append(errs, fmt.Errorf("QUEUE_TTL=%v must be > 0", c.QueueTTL))
	}
	return errors.Join(errs...)
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func envF32(k string, def float32) float32 {
	if v := os.Getenv(k); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			return float32(f)
		}
	}
	return def
}

func envDur(k string, def time.Duration) time.Duration {
	if v := os.Getenv(k); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
