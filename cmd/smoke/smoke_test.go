//go:build smoke

package smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("free port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func waitForHealth(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/healthz", port))
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("server on port %d did not become healthy within %v", port, timeout)
}

// buildServer собирает бинарь во временную директорию.
// Запускать «go run .» в тесте нельзя: CommandContext убивает go,
// но не дочерний бинарь, и cmd.Wait() в cleanup висит на pipe'ах.
func buildServer(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "server")
	cmd := exec.Command("go", "build", "-o", bin, "./..")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func TestSmoke(t *testing.T) {
	port := freePort(t)
	bin := buildServer(t)

	ctx, cancel := context.WithCancel(context.Background())

	cmd := exec.CommandContext(ctx, bin)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 10 * time.Second
	cmd.Env = append(cmd.Environ(),
		fmt.Sprintf("HTTP_PORT=%d", port),
		"VECTOR_THRESHOLD=0.1",
		"LLM_THRESHOLD=0.1",
	)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("start server: %v", err)
	}

	t.Cleanup(func() {
		cancel()       // триггерит cmd.Cancel → SIGTERM
		_ = cmd.Wait() // ждёт до WaitDelay, потом SIGKILL принудительно
		t.Logf("server output:\n%s", out.String())
	})

	waitForHealth(t, port, 10*time.Second)
	base := fmt.Sprintf("http://127.0.0.1:%d", port)

	// 1. healthz без auth
	resp, err := http.Get(base + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("healthz: got %d, want 200", resp.StatusCode)
	}

	// 2. metrics без auth
	resp, err = http.Get(base + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("metrics: got %d, want 200", resp.StatusCode)
	}

	// 3. enqueue u1, u2 (с auth)
	enqueue := func(uid, body string) {
		t.Helper()
		req, _ := http.NewRequest("POST", base+"/queue", bytes.NewBufferString(body))
		req.Header.Set("X-User-ID", uid)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("enqueue %s: %v", uid, err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("enqueue %s: got %d, want 200", uid, resp.StatusCode)
		}
	}
	enqueue("u1", `{"display_name":"Alice","bio":"loves go and rust","tags":["golang","backend"]}`)
	enqueue("u2", `{"display_name":"Bob","bio":"rust and go enthusiast","tags":["rust","backend"]}`)

	// 4. ждём тик воркера (по умолчанию 2s)
	time.Sleep(3 * time.Second)

	// 5. status u1 — ожидаем matched
	req, _ := http.NewRequest("GET", base+"/queue/status", nil)
	req.Header.Set("X-User-ID", "u1")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	defer resp.Body.Close()
	var status struct {
		Status    string `json:"status"`
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if status.Status != "matched" {
		t.Fatalf("status: got %q, want matched (session_id=%q)", status.Status, status.SessionID)
	}
	if status.SessionID == "" {
		t.Fatal("status: matched but session_id is empty")
	}
	t.Logf("smoke ok: u1 matched with session %s", status.SessionID)
}
