package main

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/config"
	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/migrate"
	"mentor.example/server/storage/secret"
)

// testPrefix is a valid role prefix for the tests that reach no database.
const testPrefix = "t1_1_"

const (
	retry         = 50 * time.Millisecond
	shutdownBound = 10 * time.Second
	appendBound   = 10 * time.Second
)

// safeBuffer is written by the instance's goroutines and read by the test.
type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// newSecret is a secret made by the test.
func newSecret(t *testing.T) []byte {
	t.Helper()
	b := make([]byte, 32)
	if _, err := crand.Read(b); err != nil {
		t.Fatal(err)
	}
	return []byte(hex.EncodeToString(b))
}

func testConfig(base string, s secret.Secrets) config.Config {
	return config.Config{
		DatabaseURL: base,
		Secret:      config.SecretConfig{Current: string(s.Current), Previous: string(s.Previous)},
		Addr:        "127.0.0.1:0",
		LogLevel:    "debug",
		Model: config.ModelConfig{
			Vendor:                   "anthropic",
			APIKey:                   "placeholder-credential",
			CoachModel:               config.DefaultCoachModel,
			EscalationModel:          config.DefaultEscalationModel,
			ClassifierModel:          config.DefaultClassifierModel,
			ClassifierTimeoutSeconds: config.DefaultClassifierTimeoutSeconds,
		},
		Voice:     config.VoiceConfig{Voice: config.DefaultTTSVoice, TimeoutSeconds: config.DefaultTTSTimeoutSeconds},
		AllowList: []string{"placeholder.example.test"},
	}
}

// running is one running instance.
type running struct {
	base   string
	cancel context.CancelFunc
	done   chan error
	out    *safeBuffer

	mu    sync.Mutex
	steps []string
}

// migrated sets a test up for the instance: a private schema and its superuser handle and
// URL, a role prefix, and the instance's database URL. A test calls migrate.Run itself
// when it wants the schema.
func migrated(t *testing.T) (super *sql.DB, base, prefix, superURL, schemaName string) {
	t.Helper()
	super, superURL = dbtest.OpenWithURL(t)
	if err := super.QueryRowContext(context.Background(), `SELECT current_schema()`).Scan(&schemaName); err != nil {
		t.Fatal(err)
	}
	return super, dbtest.BaseURL(t), dbtest.RolePrefix(t), superURL, schemaName
}

// runMigrator runs the migrator on a test's schema and prefix, under a random lock key.
func runMigrator(t *testing.T, superURL, schemaName, prefix string, s secret.Secrets) migrate.Result {
	t.Helper()
	res, err := migrate.Run(context.Background(), migrate.Options{
		SuperuserURL: superURL,
		Schema:       schemaName,
		Prefix:       prefix,
		Secrets:      s,
		LockKey:      rand.Int63(),
		LockWait:     5 * time.Second,
	})
	if err != nil {
		t.Fatalf("migrate.Run: %v", err)
	}
	return res
}

func start(t *testing.T, cfg config.Config, prefix string, key int64) *running {
	t.Helper()
	return startWith(t, cfg, prefix, key, goodPack(t))
}

// startWith starts an instance over the given pack loader.
func startWith(t *testing.T, cfg config.Config, prefix string, key int64, loader packLoader, vary ...func(*options)) *running {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &running{base: "http://" + ln.Addr().String(), cancel: cancel, done: make(chan error, 1), out: &safeBuffer{}}
	opts := options{LockKey: key, Prefix: prefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound, pack: loader, step: func(s string) {
		c.mu.Lock()
		c.steps = append(c.steps, s)
		c.mu.Unlock()
	}}
	for _, v := range vary {
		v(&opts)
	}
	go func() { c.done <- run(ctx, cfg, newLogger(c.out, slog.LevelDebug), ln, opts) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-c.done:
		case <-time.After(15 * time.Second):
			t.Errorf("run did not return")
		}
	})
	return c
}

func (c *running) stop(t *testing.T) {
	t.Helper()
	c.cancel()
	select {
	case err := <-c.done:
		if err != nil {
			t.Fatalf("run returned %v", err)
		}
		c.done <- nil
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
	}
}

func status(t *testing.T, url string) int {
	t.Helper()
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

// accepts waits for the listener to accept a connection.
func accepts(t *testing.T, base string) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", base[len("http://"):], 2*time.Second)
	if err != nil {
		t.Fatalf("the listener does not accept: %v", err)
	}
	conn.Close()
}

// eventually waits up to a hundred retry intervals for a status.
func eventually(t *testing.T, url string, want int) {
	t.Helper()
	within(t, url, want, 100)
}

// within waits up to n retry intervals for a status.
func within(t *testing.T, url string, want int, n int) {
	t.Helper()
	deadline := time.Now().Add(time.Duration(n) * retry)
	for time.Now().Before(deadline) {
		if status(t, url) == want {
			return
		}
		time.Sleep(retry / 5)
	}
	t.Fatalf("%s never answered %d", url, want)
}

// stays asserts every probe answers want for twenty retry intervals.
func stays(t *testing.T, url string, want int) bool {
	t.Helper()
	deadline := time.Now().Add(20 * retry)
	for time.Now().Before(deadline) {
		if got := status(t, url); got != want {
			t.Errorf("%s answered %d, want %d throughout", url, got, want)
			return false
		}
		time.Sleep(retry / 5)
	}
	return true
}

// holds reports whether every probe answers want for twenty retry intervals.
func holds(t *testing.T, url string, want int) bool {
	t.Helper()
	deadline := time.Now().Add(20 * retry)
	for time.Now().Before(deadline) {
		if status(t, url) != want {
			return false
		}
		time.Sleep(retry / 5)
	}
	return true
}

// onlyOwnVariables blanks what CI sets for the tests and config.Load refuses: a credential
// URL, and two names with the instance's prefix that the instance does not read. A test calls
// it after it has opened its database, or the database test skips.
func onlyOwnVariables(t *testing.T) {
	t.Helper()
	for _, name := range []string{"DATABASE_URL", "INSTANCE_REQUIRE_DB", "INSTANCE_REQUIRE_PASSWORD_AUTH"} {
		t.Setenv(name, "")
	}
}

// The configuration comes from config.Load itself, over the variables a deployment sets,
// so the instance runs on a URL the configuration's own checks accepted. It sets the
// process's variables, so it does not run in parallel.
func TestOneCopyBecomesReadyWhenTheSchemaIsApplied(t *testing.T) {
	_, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	onlyOwnVariables(t)
	t.Setenv("INSTANCE_DATABASE_URL", base)
	t.Setenv("INSTANCE_SECRET", string(s.Current))
	t.Setenv("INSTANCE_VENDOR_API_KEY", "placeholder-credential")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	c := start(t, cfg, prefix, rand.Int63())
	accepts(t, c.base)

	if got := status(t, c.base+"/healthz"); got != http.StatusOK {
		t.Fatalf("/healthz = %d, want 200", got)
	}
	if !holds(t, c.base+"/readyz", http.StatusServiceUnavailable) {
		t.Fatal("/readyz answered other than 503 before the migrator ran")
	}
	if !strings.Contains(c.out.String(), "reason=login_refused") {
		t.Errorf("before the migrator ran, the log does not say the login was refused:\n%s", c.out.String())
	}
	runMigrator(t, superURL, schemaName, prefix, s)
	within(t, c.base+"/readyz", http.StatusOK, 10)
}

func TestASecondCopyNeverBecomesReady(t *testing.T) {
	_, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	key := rand.Int63()
	first := start(t, testConfig(base, s), prefix, key)
	eventually(t, first.base+"/readyz", http.StatusOK)
	second := start(t, testConfig(base, s), prefix, key)
	accepts(t, second.base)

	stays(t, second.base+"/readyz", http.StatusServiceUnavailable)
	first.stop(t)
	eventually(t, second.base+"/readyz", http.StatusOK)
}

func TestProbesCannotMoveTheLock(t *testing.T) {
	_, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	key := rand.Int63()
	first := start(t, testConfig(base, s), prefix, key)
	eventually(t, first.base+"/readyz", http.StatusOK)
	second := start(t, testConfig(base, s), prefix, key)
	accepts(t, second.base)

	addr := first.base[len("http://"):]
	for i := 0; i < 500; i++ {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		if _, err := io.WriteString(conn, "GET /readyz HTTP/1.1\r\nHost: x\r\n\r\n"); err != nil {
			t.Fatalf("write: %v", err)
		}
		_ = conn.(*net.TCPConn).SetLinger(0)
		conn.Close()
	}
	stays(t, second.base+"/readyz", http.StatusServiceUnavailable)
}

func TestAnUnreachableDatabaseIsNotReadyAndDoesNotExit(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closed := ln.Addr().String()
	ln.Close()

	c := start(t, testConfig("postgres://"+closed+"/app", secret.Secrets{Current: newSecret(t)}), testPrefix, rand.Int63())
	accepts(t, c.base)
	if got := status(t, c.base+"/healthz"); got != http.StatusOK {
		t.Fatalf("/healthz = %d, want 200", got)
	}
	stays(t, c.base+"/readyz", http.StatusServiceUnavailable)
	select {
	case err := <-c.done:
		t.Fatalf("run returned %v with the database unreachable", err)
	default:
	}
}

func TestTheStopOrder(t *testing.T) {
	_, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	key := rand.Int63()
	first := start(t, testConfig(base, s), prefix, key)
	eventually(t, first.base+"/readyz", http.StatusOK)
	second := start(t, testConfig(base, s), prefix, key)
	accepts(t, second.base)

	conn, err := net.Dial("tcp", first.base[len("http://"):])
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	if _, err := io.WriteString(conn, "GET /healthz HTTP/1.1\r\nHost: x\r\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	time.Sleep(2 * retry)

	first.cancel()
	stays(t, second.base+"/readyz", http.StatusServiceUnavailable)

	if _, err := io.WriteString(conn, "\r\n"); err != nil {
		t.Fatalf("finish: %v", err)
	}
	_, _ = io.Copy(io.Discard, conn)
	select {
	case err := <-first.done:
		if err != nil {
			t.Fatalf("run returned %v", err)
		}
		first.done <- nil
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
	}
	eventually(t, second.base+"/readyz", http.StatusOK)

	first.mu.Lock()
	defer first.mu.Unlock()
	want := []string{"not_ready", "maintenance_stopped", "publishing_stopped", "served", "closed"}
	if len(first.steps) != len(want) {
		t.Fatalf("steps = %q, want %q", first.steps, want)
	}
	for i := range want {
		if first.steps[i] != want[i] {
			t.Fatalf("steps = %q, want %q", first.steps, want)
		}
	}
}

// A stop landing while Maintain runs must not cut its step short: a step cut short would
// make pgx close the lock's connection and hand the lock to the waiting copy while this one
// still serves. A one-millisecond retry keeps a step running most of the time.
func TestAStopCannotCutAStepShort(t *testing.T) {
	_, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	loader := goodPack(t)
	for i := 0; i < 20; i++ {
		key := rand.Int63()
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		addr := "http://" + ln.Addr().String()
		go func() {
			done <- run(ctx, testConfig(base, s), newLogger(io.Discard, slog.LevelDebug), ln, options{LockKey: key, Prefix: prefix, Retry: time.Millisecond, Shutdown: shutdownBound, Append: appendBound, pack: loader})
		}()
		eventually(t, addr+"/readyz", http.StatusOK)
		second := start(t, testConfig(base, s), prefix, key)
		accepts(t, second.base)

		conn, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatalf("dial: %v", err)
		}
		if _, err := io.WriteString(conn, "GET /healthz HTTP/1.1\r\nHost: x\r\n"); err != nil {
			t.Fatalf("write: %v", err)
		}
		time.Sleep(2 * retry)

		cancel()
		ok := holds(t, second.base+"/readyz", http.StatusServiceUnavailable)

		_, _ = io.WriteString(conn, "\r\n")
		_, _ = io.Copy(io.Discard, conn)
		conn.Close()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			t.Fatal("run did not return")
		}
		second.stop(t)
		if !ok {
			t.Fatalf("iteration %d: the waiting copy became ready while the first still served", i)
		}
	}
}
