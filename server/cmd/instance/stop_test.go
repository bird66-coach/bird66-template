package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/storage/lifetime"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
)

// closedDatabase returns a base database URL, with no user, at a local port nothing
// listens on.
func closedDatabase(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()
	return "postgres://" + addr + "/app"
}

var errPlantedAccept = errors.New("planted accept failure")

// failingListener fails every Accept with an error the server does not retry.
type failingListener struct{ net.Listener }

func (failingListener) Accept() (net.Conn, error) { return nil, errPlantedAccept }

// stepRecorder records run's stop steps.
type stepRecorder struct {
	mu    sync.Mutex
	steps []string
}

func (r *stepRecorder) record(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.steps = append(r.steps, s)
}

func (r *stepRecorder) got() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.steps...)
}

// When serving fails with no stop signal, run stops in order and returns the failure, so
// the process exits and lets the lock go. It does not wait for a signal that never comes.
func TestAServeFailureStopsTheInstance(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var out safeBuffer
	var rec stepRecorder
	loader := goodPack(t)
	done := make(chan error, 1)
	go func() {
		done <- run(context.Background(), testConfig(closedDatabase(t), secret.Secrets{Current: newSecret(t)}), newLogger(&out, slog.LevelDebug), failingListener{ln},
			options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound, pack: loader, step: rec.record})
	}()

	select {
	case err := <-done:
		if !errors.Is(err, errPlantedAccept) {
			t.Fatalf("run returned %v, want the accept failure", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return after serving failed with no stop signal")
	}
	if !strings.Contains(out.String(), `msg="serving failed"`) {
		t.Errorf("no \"serving failed\" line:\n%s", out.String())
	}
	want := []string{"not_ready", "maintenance_stopped", "publishing_stopped", "served", "closed"}
	if got := rec.got(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("steps = %q, want %q", got, want)
	}
}

// A server that has not drained within the shutdown bound has its connections closed
// before the lock is released, and the overrun is logged and returned.
func TestAShutdownPastItsBoundClosesConnectionsBeforeTheLockGoes(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var out safeBuffer
	var rec stepRecorder
	loader := goodPack(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, testConfig(closedDatabase(t), secret.Secrets{Current: newSecret(t)}), newLogger(&out, slog.LevelDebug), ln,
			options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: 200 * time.Millisecond, Append: appendBound, pack: loader, step: rec.record})
	}()

	// A request whose header never finishes keeps the connection busy past the bound.
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	if _, err := io.WriteString(conn, "GET /healthz HTTP/1.1\r\nHost: x\r\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	time.Sleep(2 * retry)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("run returned %v, want the shutdown bound's overrun", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return")
	}
	if !strings.Contains(out.String(), `msg="shutdown timed out"`) {
		t.Errorf("no \"shutdown timed out\" line:\n%s", out.String())
	}
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := conn.Read(make([]byte, 1)); err != nil {
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			t.Fatal("the connection was still open after the lock was released")
		}
	}
	want := []string{"not_ready", "maintenance_stopped", "publishing_stopped", "served", "closed"}
	if got := rec.got(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("steps = %q, want %q", got, want)
	}
}

// A Maintain that ends after the stop logs nothing, so no "ready" line follows run's
// "stopping".
func TestAMaintainEndingAfterTheStopLogsNothing(t *testing.T) {
	pools, err := roles.Open(closedDatabase(t), testPrefix, secret.Secrets{Current: newSecret(t)})
	if err != nil {
		t.Fatalf("roles.Open: %v", err)
	}
	defer pools.Close()
	h := lifetime.Open(pools.DB(roles.Console), rand.Int63())
	defer h.Close()

	// Control: with the context live, the loop logs the state it finds.
	var live safeBuffer
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		maintain(ctx, h, h.Ready, func(context.Context) {}, pools.UsingPrevious, retry, newLogger(&live, slog.LevelDebug))
	}()
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(live.String(), "reason=database_unreachable") && time.Now().Before(deadline) {
		time.Sleep(retry)
	}
	cancel()
	<-stopped
	if !strings.Contains(live.String(), "reason=database_unreachable") {
		t.Fatalf("control: the loop logged nothing with its context live:\n%s", live.String())
	}

	// The stop has landed before the first Maintain ends.
	var out safeBuffer
	ended, end := context.WithCancel(context.Background())
	end()
	maintain(ended, h, h.Ready, func(context.Context) {}, pools.UsingPrevious, retry, newLogger(&out, slog.LevelDebug))
	if out.String() != "" {
		t.Errorf("a Maintain that ended after the stop logged:\n%s", out.String())
	}
}

func TestTheLoginRefusalHasItsReason(t *testing.T) {
	if got := reasonOf(lifetime.ErrLoginRefused); got != "login_refused" {
		t.Errorf("reasonOf(ErrLoginRefused) = %q, want login_refused", got)
	}
}
