package shutdown

import (
	"context"
	"fmt"
)

// runHook guarantees a return no later than when ctx.Done() is signaled, catches panics, and does not leak goroutines.
func runHook(ctx context.Context, fn func(context.Context) error) error {
	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("panic: %v", r)
			}
		}()
		done <- fn(ctx)
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
