package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// These tests start the whole program by calling Run, exactly as main does,
// and talk to it over HTTP like a real client.

// testDatabaseURL returns a real Postgres URL, or skips the test.
func testDatabaseURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping test that needs Postgres")
	}
	return url
}

// envFrom turns a map into a getenv function, so a test controls
// configuration without touching the real environment.
func envFrom(env map[string]string) func(string) string {
	return func(key string) string { return env[key] }
}

// freePort asks the operating system for an unused port.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("find free port: %v", err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	return port
}

// startRun starts the program in a goroutine and stops it when the test ends.
// It returns the base URL once /healthz answers.
func startRun(t *testing.T) string {
	t.Helper()
	port := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	dbURL := testDatabaseURL(t)

	// done is closed when Run returns; runErr holds what it returned.
	done := make(chan struct{})
	var runErr error
	go func() {
		defer close(done)
		runErr = Run(ctx, nil, envFrom(map[string]string{
			"RELAY_HOST":   "127.0.0.1",
			"RELAY_PORT":   port,
			"DATABASE_URL": dbURL,
		}), nil, io.Discard)
	}()

	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
			if runErr != nil {
				t.Errorf("Run returned an error on shutdown: %v", runErr)
			}
		case <-time.After(15 * time.Second):
			t.Error("Run did not shut down within 15 seconds")
		}
	})

	baseURL := "http://127.0.0.1:" + port
	if err := waitForReady(baseURL+"/healthz", 5*time.Second, done); err != nil {
		<-done
		t.Fatalf("%v (Run returned: %v)", err, runErr)
	}
	return baseURL
}

// waitForReady polls the endpoint until it returns 200, Run exits early,
// or the timeout passes.
func waitForReady(endpoint string, timeout time.Duration, done <-chan struct{}) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-done:
			return fmt.Errorf("Run exited before it was ready")
		default:
		}
		resp, err := http.Get(endpoint)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("server not ready after %s", timeout)
}

func TestRunServesHealthzAndShutsDown(t *testing.T) {
	t.Parallel()
	baseURL := startRun(t)

	resp, err := http.Get(baseURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Status != "ok" {
		t.Errorf("status field = %q, want ok", body.Status)
	}
	// Shutdown is checked in startRun's cleanup: Run must return nil.
}

// Startup failures: Run must return an error instead of starting.

func TestRunFailsWithoutDatabaseURL(t *testing.T) {
	t.Parallel()
	err := Run(context.Background(), nil, envFrom(nil), nil, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("err = %v, want DATABASE_URL error", err)
	}
}

func TestRunFailsWithInvalidDatabaseURL(t *testing.T) {
	t.Parallel()
	err := Run(context.Background(), nil, envFrom(map[string]string{
		"DATABASE_URL": "postgres://%zz",
	}), nil, io.Discard)
	if err == nil {
		t.Error("expected an error for an unparseable DATABASE_URL, got nil")
	}
}

func TestRunFailsWhenDatabaseUnreachable(t *testing.T) {
	t.Parallel()
	err := Run(context.Background(), nil, envFrom(map[string]string{
		"DATABASE_URL": "postgres://x:y@127.0.0.1:1/none?connect_timeout=2",
	}), nil, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "ping") {
		t.Errorf("err = %v, want ping error", err)
	}
}

func TestRunFailsWhenPortInUse(t *testing.T) {
	t.Parallel()
	dbURL := testDatabaseURL(t)

	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, port, _ := net.SplitHostPort(busy.Addr().String())

	err = Run(context.Background(), nil, envFrom(map[string]string{
		"RELAY_HOST":   "127.0.0.1",
		"RELAY_PORT":   port,
		"DATABASE_URL": dbURL,
	}), nil, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "listen") {
		t.Errorf("err = %v, want listen error", err)
	}
}
