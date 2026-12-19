package shutdown

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// cancelledCtx is a context that has already been cancelled. Internally,
// WaitSequential calls signal.NotifyContext(parent), which propagates the
// parent's cancellation; as a result, <-sigCtx.Done() triggers immediately,
// without any actual signals being sent to the process.
func cancelledCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestWaitSequential_InvalidTimeout(t *testing.T) {
	if err := WaitSequential(cancelledCtx(), 0); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if err := WaitSequential(cancelledCtx(), -time.Second); err == nil {
		t.Fatal("expected error for negative timeout")
	}
}

func TestWaitSequential_RunsInOrder(t *testing.T) {
	var mu sync.Mutex
	var order []string
	mk := func(name string) hook {
		return Hook(name, 0, func(ctx context.Context) error {
			mu.Lock()
			order = append(order, name)
			mu.Unlock()
			return nil
		})
	}
	err := WaitSequential(cancelledCtx(), 5*time.Second,
		mk("first"), mk("second"), mk("third"))
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	want := []string{"first", "second", "third"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order[%d] = %q, want %q", i, order[i], want[i])
		}
	}
}

func TestWaitSequential_HookTimeout(t *testing.T) {
	var mu sync.Mutex
	var ran []string
	mk := func(name string, sleep time.Duration) hook {
		return Hook(name, 50*time.Millisecond, func(ctx context.Context) error {
			mu.Lock()
			ran = append(ran, name)
			mu.Unlock()
			time.Sleep(sleep)
			return nil
		})
	}
	start := time.Now()
	err := WaitSequential(cancelledCtx(), 5*time.Second,
		mk("slow", 500*time.Millisecond), // превышает per-hook timeout
		mk("fast", 0),
	)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected error from slow hook timeout")
	}
	if !strings.Contains(err.Error(), "slow") {
		t.Errorf("error should mention slow hook: %v", err)
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("took %v; per-hook timeout should have cut it ~50ms", elapsed)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ran) != 2 {
		t.Errorf("expected both hooks to run, got %v", ran)
	}
}

func TestWaitSequential_GlobalTimeoutSkipsRemaining(t *testing.T) {
	var mu sync.Mutex
	var ran []string
	mk := func(name string, sleep time.Duration) hook {
		return Hook(name, 0, func(ctx context.Context) error {
			mu.Lock()
			ran = append(ran, name)
			mu.Unlock()
			time.Sleep(sleep)
			return nil
		})
	}
	err := WaitSequential(cancelledCtx(), 100*time.Millisecond,
		mk("slow", 500*time.Millisecond), // съедает весь глобальный бюджет
		mk("skipped", 0),
	)
	if err == nil {
		t.Fatal("expected error")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "slow") {
		t.Errorf("error should mention slow: %v", err)
	}
	if !strings.Contains(errStr, "skipped") {
		t.Errorf("error should mention skipped: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ran) != 1 || ran[0] != "slow" {
		t.Errorf("only slow hook should run, got %v", ran)
	}
}

func TestWaitSequential_HookPanic(t *testing.T) {
	secondRan := false
	err := WaitSequential(cancelledCtx(), 5*time.Second,
		Hook("panicker", 0, func(ctx context.Context) error {
			panic("boom")
		}),
		Hook("second", 0, func(ctx context.Context) error {
			secondRan = true
			return nil
		}),
	)
	if !secondRan {
		t.Error("second hook should still run after first panicked")
	}
	if err == nil {
		t.Fatal("expected error from panic")
	}
	if !strings.Contains(err.Error(), "panicker") {
		t.Errorf("error should mention panicker: %v", err)
	}
	if !strings.Contains(err.Error(), "boom") {
		t.Errorf("error should mention panic message: %v", err)
	}
}

func TestWaitSequential_ErrorAggregation(t *testing.T) {
	errA := errors.New("err-a")
	errB := errors.New("err-b")
	err := WaitSequential(cancelledCtx(), 5*time.Second,
		Hook("a", 0, func(ctx context.Context) error { return errA }),
		Hook("b", 0, func(ctx context.Context) error { return nil }),
		Hook("c", 0, func(ctx context.Context) error { return errB }),
	)
	if !errors.Is(err, errA) {
		t.Error("joined error should contain errA")
	}
	if !errors.Is(err, errB) {
		t.Error("joined error should contain errB")
	}
}

func TestRunHook_Success(t *testing.T) {
	called := false
	err := runHook(context.Background(), func(ctx context.Context) error {
		called = true
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if !called {
		t.Fatal("fn not called")
	}
}

func TestRunHook_Panic(t *testing.T) {
	err := runHook(context.Background(), func(ctx context.Context) error {
		panic("kaboom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "panic: kaboom") {
		t.Errorf("got %v", err)
	}
}

func TestRunHook_ContextDeadline(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := runHook(ctx, func(ctx context.Context) error {
		time.Sleep(500 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want DeadlineExceeded", err)
	}
}

func TestRunHook_ContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	err := runHook(ctx, func(ctx context.Context) error {
		time.Sleep(500 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want Canceled", err)
	}
}

func TestFunc_Adapter(t *testing.T) {
	called := false
	err := Func(func() error {
		called = true
		return nil
	})(context.Background())
	if err != nil || !called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestFunc_AdapterError(t *testing.T) {
	want := errors.New("close failed")
	err := Func(func() error { return want })(context.Background())
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}
