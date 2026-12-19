package config

import (
	"strings"
	"testing"
	"time"
)

func validConfig() Config {
	return Config{
		HTTPPort:          "8080",
		LogLevel:          "info",
		WorkerInterval:    2 * time.Second,
		QueueTTL:          5 * time.Minute,
		VectorThreshold:   0.5,
		LLMThreshold:      0.6,
		TopK:              5,
		BatchSize:         50,
		LLMConcurrency:    3,
		VectorConcurrency: 4,
	}
}

func TestConfig_Validate_OK(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestConfig_Validate_Errors(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantSub string
	}{
		{"empty port", func(c *Config) { c.HTTPPort = "" }, "HTTP_PORT"},
		{"non-numeric port", func(c *Config) { c.HTTPPort = "abc" }, "HTTP_PORT"},
		{"vector > 1", func(c *Config) { c.VectorThreshold = 1.5 }, "VECTOR_THRESHOLD"},
		{"vector < 0", func(c *Config) { c.VectorThreshold = -0.1 }, "VECTOR_THRESHOLD"},
		{"llm > 1", func(c *Config) { c.LLMThreshold = 5.0 }, "LLM_THRESHOLD"},
		{"top_k zero", func(c *Config) { c.TopK = 0 }, "TOP_K"},
		{"batch zero", func(c *Config) { c.BatchSize = 0 }, "BATCH_SIZE"},
		{"llm_conc zero", func(c *Config) { c.LLMConcurrency = 0 }, "LLM_CONCURRENCY"},
		{"vector_conc zero", func(c *Config) { c.VectorConcurrency = 0 }, "VECTOR_CONCURRENCY"},
		{"worker interval zero", func(c *Config) { c.WorkerInterval = 0 }, "WORKER_INTERVAL"},
		{"queue ttl zero", func(c *Config) { c.QueueTTL = 0 }, "QUEUE_TTL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.mutate(&c)
			err := c.Validate()
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("err = %v, want substring %q", err, tt.wantSub)
			}
		})
	}
}

func TestConfig_Validate_MultipleErrors(t *testing.T) {
	c := validConfig()
	c.VectorThreshold = 2
	c.TopK = 0
	c.HTTPPort = ""

	err := c.Validate()
	if err == nil {
		t.Fatal("expected error")
	}
	s := err.Error()
	for _, sub := range []string{"VECTOR_THRESHOLD", "TOP_K", "HTTP_PORT"} {
		if !strings.Contains(s, sub) {
			t.Errorf("err = %v, want substring %q", err, sub)
		}
	}
}
