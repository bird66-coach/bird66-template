package main

import (
	"bytes"
	"context"
	"database/sql"
	"log/slog"
	"math/rand"
	"net"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/config"
	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schema"
	"mentor.example/server/storage/secret"
)

const (
	currentPlant  = "MIGRATE-SECRET-0001-xxxxxxxxxxxxxxxxxxxx"
	previousPlant = "MIGRATE-PREVIOUS-0001-xxxxxxxxxxxxxxxxxx"
)

// safeBuffer is written by the logger and read by the test.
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

// fixture is a private schema, its superuser handle and URL, and a role prefix.
func fixture(t *testing.T) (super *sql.DB, superURL string, o options) {
	t.Helper()
	super, superURL = dbtest.OpenWithURL(t)
	var schemaName string
	if err := super.QueryRowContext(context.Background(), `SELECT current_schema()`).Scan(&schemaName); err != nil {
		t.Fatal(err)
	}
	return super, superURL, options{
		LockKey:  rand.Int63(),
		LockWait: 5 * time.Second,
		Schema:   schemaName,
		Prefix:   dbtest.RolePrefix(t),
	}
}

func migratorConfig(databaseURL string) config.MigratorConfig {
	return config.MigratorConfig{
		DatabaseURL: databaseURL,
		LogLevel:    "debug",
		Secret:      config.SecretConfig{Current: currentPlant},
	}
}

func TestARunLogsTheVersion(t *testing.T) {
	super, superURL, o := fixture(t)
	var out safeBuffer
	if err := run(context.Background(), migratorConfig(superURL), newLogger(&out, slog.LevelDebug), o); err != nil {
		t.Fatalf("run: %v", err)
	}
	history, err := schema.History(context.Background(), super)
	if err != nil {
		t.Fatal(err)
	}
	log := out.String()
	for _, h := range history {
		if n := strings.Count(log, "msg=applied file="+h.Filename+"\n"); n != 1 {
			t.Errorf("%d applied lines for %s, want 1:\n%s", n, h.Filename, log)
		}
	}
	if strings.Count(log, "msg=applied ") != len(history) {
		t.Errorf("the applied lines do not match the %d rows of the history:\n%s", len(history), log)
	}
	for _, want := range []string{`msg="roles ready" count=5`, "msg=migrated version=" + schema.Expected()} {
		if !strings.Contains(log, want) {
			t.Errorf("the log does not hold %q:\n%s", want, log)
		}
	}
}

func TestAFailedRunNamesItsReason(t *testing.T) {
	super, superURL, o := fixture(t)
	ctx := context.Background()
	holder, err := super.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, o.LockKey); err != nil {
		t.Fatal(err)
	}
	o.LockWait = 500 * time.Millisecond
	var out safeBuffer
	if err := run(ctx, migratorConfig(superURL), newLogger(&out, slog.LevelDebug), o); err == nil {
		t.Error("run returned nil while another holds the lock")
	}
	if !strings.Contains(out.String(), `msg="migration failed" reason=lock_held`) {
		t.Errorf("the log does not name the reason:\n%s", out.String())
	}
}

func TestTheMigratorLogsNoSecret(t *testing.T) {
	// Path 1: the logger.
	plants := map[string]string{
		"secret":   currentPlant,
		"previous": previousPlant,
		"password": "MIGRATE-PASSWORD-0001",
		"verifier": "SCRAM-SHA-256$4096:MIGRATE-VERIFIER-0001",
		"url":      "postgres://u:MIGRATE-URL-0001@localhost/d",
	}
	var one safeBuffer
	l := newLogger(&one, slog.LevelDebug)
	for key, v := range plants {
		l.Info("applied", key, v)
		l.Info("applied", slog.Group("g", key, v))
		l.Info("applied", slog.Group("g", "reason", v))
		l.Info("applied", "msg", v)
		l.Info("applied", "time", v)
		l.Info("applied", "level", v)
		l.Info(v)
	}
	l.Info("migrated", "reason", "MIGRATE-CONTROL-0001")
	for key, v := range plants {
		if strings.Contains(one.String(), v) {
			t.Errorf("path 1: the logger wrote the %s plant", key)
		}
	}
	if !strings.Contains(one.String(), "MIGRATE-CONTROL-0001") {
		t.Errorf("path 1 control: the reason plant is absent:\n%s", one.String())
	}

	// Path 2: a run that reaches the connection, to a closed port, with a password in its URL.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := ln.Addr().String()
	ln.Close()
	const passwordPlant = "MIGRATE-PASSWORD-0002"
	cfg := migratorConfig("postgres://admin:" + passwordPlant + "@" + closed + "/app?sslmode=disable&connect_timeout=2")
	cfg.Secret.Previous = previousPlant
	var two safeBuffer
	_ = run(context.Background(), cfg, newLogger(&two, slog.LevelDebug),
		options{LockKey: rand.Int63(), LockWait: time.Second, Schema: "fine", Prefix: "t1_1_"})
	for _, v := range []string{currentPlant, previousPlant, passwordPlant} {
		if strings.Contains(two.String(), v) {
			t.Errorf("path 2: the run wrote %q:\n%s", v, two.String())
		}
	}
	if !strings.Contains(two.String(), "reason=database_unreachable") {
		t.Errorf("path 2 control: the failure line is absent:\n%s", two.String())
	}

	// Path 3: a successful run.
	_, superURL, o := fixture(t)
	cfg = migratorConfig(superURL)
	cfg.Secret.Previous = previousPlant
	var three safeBuffer
	if err := run(context.Background(), cfg, newLogger(&three, slog.LevelDebug), o); err != nil {
		t.Fatalf("path 3: run: %v", err)
	}
	found := []string{currentPlant, previousPlant}
	if u, err := url.Parse(superURL); err == nil {
		if p, ok := u.User.Password(); ok && p != "" {
			found = append(found, p)
		}
		if name := u.User.Username(); name != "" {
			found = append(found, "user="+name)
		}
	}
	for _, k := range roles.Serving() {
		name := roles.Name(o.Prefix, k)
		found = append(found,
			secret.Password([]byte(currentPlant), name), secret.Verifier([]byte(currentPlant), name),
			secret.Password([]byte(previousPlant), name), secret.Verifier([]byte(previousPlant), name))
	}
	for _, v := range found {
		if strings.Contains(three.String(), v) {
			t.Errorf("path 3: the run wrote a secret, a password or a verifier:\n%s", three.String())
			break
		}
	}
	if !strings.Contains(three.String(), "msg=migrated") {
		t.Errorf("path 3 control: the migrated line is absent:\n%s", three.String())
	}
}
