package shutdown

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/signal"
	"syscall"
	"time"
)

func WaitSequential(ctx context.Context, timeout time.Duration, hooks ...hook) error {
	if timeout <= 0 {
		return errors.New("shutdown: timeout must be positive")
	}

	sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	<-sigCtx.Done()
	reason := sigCtx.Err()
	stop() // restore default handlers: a second Ctrl+C will perform a hard kill

	slog.Info("shutdown started", "reason", reason, "timeout", timeout)

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	var errs []error
	for _, h := range hooks {
		if shutdownCtx.Err() != nil {
			errs = append(errs, fmt.Errorf("%s: skipped: %w", h.name, shutdownCtx.Err()))
			continue
		}

		hookCtx := shutdownCtx
		var hCancel context.CancelFunc
		if h.timeout > 0 {
			hookCtx, hCancel = context.WithTimeout(shutdownCtx, h.timeout)
		}

		start := time.Now()
		err := runHook(hookCtx, h.fn)
		dur := time.Since(start)
		if hCancel != nil {
			hCancel()
		}

		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", h.name, err))
			slog.Error("shutdown hook failed", "hook", h.name, "dur", dur, "err", err)
		} else {
			slog.Info("shutdown hook done", "hook", h.name, "dur", dur)
		}
	}
	return errors.Join(errs...)
}
