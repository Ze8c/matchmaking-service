package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"time"

	"matchmaking/internal/adapter/inbound/httpapi"
	"matchmaking/internal/adapter/inbound/httpapi/handlers"
	"matchmaking/internal/adapter/outbound/llm"
	"matchmaking/internal/adapter/outbound/memory"
	"matchmaking/internal/domain/matching"
	"matchmaking/internal/platform/config"
	"matchmaking/internal/platform/logger"
	"matchmaking/internal/platform/metrics"
	"matchmaking/internal/platform/shutdown"
	"matchmaking/internal/usecase/matchmaking"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid config", "err", err)
		os.Exit(1)
	}

	log := logger.New(cfg.LogLevel)
	m := metrics.New()

	// ---- adapters ----
	queueRepo := memory.NewQueueRepo()
	vectorIdx := memory.NewVectorIndex()
	sessions := memory.NewSessionRepo()
	notifier := memory.NewLogNotifier(log)
	embedder := memory.NewFakeEmbedder()
	scorer := llm.NewFakeScorer()

	// ---- policy ----
	policy := matching.Policy{
		VectorThreshold:   cfg.VectorThreshold,
		LLMThreshold:      cfg.LLMThreshold,
		TopK:              cfg.TopK,
		BatchSize:         cfg.BatchSize,
		LLMConcurrency:    cfg.LLMConcurrency,
		VectorConcurrency: cfg.VectorConcurrency,
	}

	// ---- usecase + worker ----
	uc := matchmaking.NewService(
		queueRepo, vectorIdx, embedder, sessions, notifier, scorer,
		policy, cfg.QueueTTL, log, m,
	)
	worker := matchmaking.NewWorker(uc, cfg.WorkerInterval, log)

	workerCtx, workerCancel := context.WithCancel(context.Background())
	var workerWG sync.WaitGroup
	workerWG.Add(1)
	go func() {
		defer workerWG.Done()
		if err := worker.Run(workerCtx); err != nil && !errors.Is(err, context.Canceled) {
			log.Error("worker stopped unexpectedly", "err", err)
		}
	}()

	// ---- http ----
	router, err := httpapi.StartHttpRouter(cfg.HTTPPort)
	if err != nil {
		log.Error("start http", "err", err)
		workerCancel()
		workerWG.Wait()
		panic(err)
	}

	// healthz и metrics — без логирования и без auth
	router.NewUse(
		httpapi.MetricsMiddleware(m),
		httpapi.LoggerMiddleware(log),
	)
	router.SetHandler(handlers.NewHealthHandler())
	router.SetHandler(handlers.NewMetricsHandler(m.Handler()))

	router.AddUse(httpapi.AuthMiddleware)
	router.SetHandler(handlers.NewEnqueueHandler(uc))
	router.SetHandler(handlers.NewCancelHandler(uc))
	router.SetHandler(handlers.NewStatusHandler(uc))

	// ---- shutdown ----
	err = shutdown.WaitSequential(context.Background(), 10*time.Second,
		shutdown.Hook("http", 5*time.Second, router.Shutdown),
		shutdown.Hook("worker", 3*time.Second, func(ctx context.Context) error {
			workerCancel()
			done := make(chan struct{})
			go func() { workerWG.Wait(); close(done) }()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}),
	)
	if err != nil {
		log.Error("shutdown errors", "err", err)
	}
	log.Info("shutdown complete")
}
