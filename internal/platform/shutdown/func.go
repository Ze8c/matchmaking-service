package shutdown

import "context"

// Func - adapter for “non-contextual” closers (db.Close(), etc.)
func Func(fn func() error) func(ctx context.Context) error {
	return func(context.Context) error { return fn() }
}
