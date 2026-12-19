package shutdown

import (
	"context"
	"time"
)

type hook struct {
	name    string
	timeout time.Duration // 0 = share the total budget
	fn      func(ctx context.Context) error
}

func Hook(name string, timeout time.Duration, fn func(ctx context.Context) error) hook {
	return hook{name: name, timeout: timeout, fn: fn}
}
