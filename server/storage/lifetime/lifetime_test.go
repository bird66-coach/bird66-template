package lifetime

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"testing"
	"time"

	"mentor.example/server/storage/dbtest"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schema"
)

// holder opens a handle of its own on the URL, since two holders on one schema need two
// handles, and a holder on it.
func holder(t *testing.T, url string, key int64) *Holder {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	h := Open(db, key)
	t.Cleanup(func() {
		_ = h.Close()
		_ = db.Close()
	})
	return h
}

// maintainOnceFree calls Maintain until the lock is free. Ending a session returns before
// the server has ended its backend, and the lock is released only then, so a holder that
// asks at once may still find it held.
func maintainOnceFree(t *testing.T, h *Holder) error {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		err := h.Maintain(context.Background())
		if !errors.Is(err, ErrLockHeldElsewhere) || !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func applied(t *testing.T) (string, int64) {
	t.Helper()
	db, url := dbtest.OpenWithURL(t)
	if _, err := schema.Apply(context.Background(), db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	return url, rand.Int63()
}

func TestTheSixKeysAreDistinctAndSpellTheirNames(t *testing.T) {
	want := map[int64]string{
		InstanceKey:       "instance",
		MigratorKey:       "migrator",
		EventLogKey:       "chainevt",
		SafetyLogKey:      "chainsaf",
		SuppressionLogKey: "chainsup",
		ConsentRecordKey:  "chaincon",
	}
	// A duplicate constant key does not compile, which is what holds the six distinct.
	for key, name := range want {
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(key))
		if got := string(b[:]); got != name {
			t.Errorf("key %#x spells %q, want %q", key, got, name)
		}
	}
	if len(ChainKeys) != 4 {
		t.Fatalf("ChainKeys holds %d logs, want 4", len(ChainKeys))
	}
	for log, key := range ChainKeys {
		if want[key] != "chain"+map[string]string{"event_log": "evt", "safety_log": "saf", "suppression_log": "sup", "consent_record": "con"}[log] {
			t.Errorf("ChainKeys[%q] = %#x, which spells %q", log, key, want[key])
		}
	}
}

func TestReadyIsStartingBeforeAnyMaintain(t *testing.T) {
	_, url := dbtest.OpenWithURL(t)
	h := holder(t, url, rand.Int63())
	if err := h.Ready(); !errors.Is(err, ErrStarting) {
		t.Fatalf("Ready before Maintain = %v, want ErrStarting", err)
	}
}

func TestOneHolderTakesTheLockAndASecondWaits(t *testing.T) {
	ctx := context.Background()
	url, key := applied(t)
	first := holder(t, url, key)
	second := holder(t, url, key)

	if err := first.Maintain(ctx); err != nil {
		t.Fatalf("first Maintain = %v, want nil", err)
	}
	if err := second.Maintain(ctx); !errors.Is(err, ErrLockHeldElsewhere) {
		t.Fatalf("second Maintain = %v, want ErrLockHeldElsewhere", err)
	}
	if err := second.Ready(); !errors.Is(err, ErrLockHeldElsewhere) {
		t.Fatalf("second Ready = %v, want ErrLockHeldElsewhere", err)
	}

	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := maintainOnceFree(t, second); err != nil {
		t.Fatalf("second Maintain after the first closed = %v, want nil", err)
	}
}

func TestATerminatedBackendIsLostAndRetaken(t *testing.T) {
	ctx := context.Background()
	db, url := dbtest.OpenWithURL(t)
	if _, err := schema.Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	key := rand.Int63()
	h := holder(t, url, key)
	if err := h.Maintain(ctx); err != nil {
		t.Fatalf("Maintain = %v", err)
	}

	var pid int
	if err := db.QueryRowContext(ctx, `SELECT pid FROM pg_locks WHERE locktype = 'advisory' AND granted AND classid = $1 AND objid = $2`,
		key>>32, key&0xffffffff).Scan(&pid); err != nil {
		t.Fatalf("find the lock's backend: %v", err)
	}
	var ended bool
	if err := db.QueryRowContext(ctx, `SELECT pg_terminate_backend($1, 5000)`, pid).Scan(&ended); err != nil || !ended {
		t.Fatalf("terminate: %v, %v", ended, err)
	}

	if err := h.Maintain(ctx); !errors.Is(err, ErrConnectionLost) {
		t.Fatalf("Maintain after termination = %v, want ErrConnectionLost", err)
	}
	if err := h.Maintain(ctx); err != nil {
		t.Fatalf("Maintain after the loss = %v, want the lock retaken", err)
	}
}

func TestTheSchemaVersionIsAtLeastTheExpectedOne(t *testing.T) {
	ctx := context.Background()
	db, url := dbtest.OpenWithURL(t)
	h := holder(t, url, rand.Int63())

	if err := h.Maintain(ctx); !errors.Is(err, ErrSchemaBehind) {
		t.Fatalf("Maintain on a fresh schema = %v, want ErrSchemaBehind", err)
	}
	if err := h.Ready(); !errors.Is(err, ErrSchemaBehind) {
		t.Fatalf("Ready on a fresh schema = %v, want ErrSchemaBehind", err)
	}
	if _, err := schema.Apply(ctx, db); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if err := h.Maintain(ctx); err != nil {
		t.Fatalf("Maintain after Apply = %v, want nil", err)
	}
	if err := h.Ready(); err != nil {
		t.Fatalf("Ready after Apply = %v, want nil", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO schema_applied (filename, checksum) VALUES ('9999_later.sql', 'planted')`); err != nil {
		t.Fatalf("plant: %v", err)
	}
	if err := h.Maintain(ctx); err != nil {
		t.Fatalf("Maintain with a later row = %v, want nil (at least, not equal)", err)
	}
	if err := h.Ready(); err != nil {
		t.Fatalf("Ready with a later row = %v, want nil (at least, not equal)", err)
	}
}

// A refused port answers at once. A host that accepts and never answers is what the bound
// is for: Maintain gives up on it after one step bound, and not before.
func TestASilentDatabaseIsGivenUpAfterTheBound(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var mu sync.Mutex
	var held []net.Conn
	defer func() {
		ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range held {
			c.Close()
		}
	}()
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			held = append(held, conn)
			mu.Unlock()
		}
	}()

	h := holder(t, "postgres://nobody@"+ln.Addr().String()+"/none?sslmode=disable", rand.Int63())
	done := make(chan error, 1)
	start := time.Now()
	go func() { done <- h.Maintain(context.Background()) }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrDatabaseUnreachable) {
			t.Fatalf("Maintain = %v, want ErrDatabaseUnreachable", err)
		}
		if took := time.Since(start); took < stepBound-time.Second {
			t.Fatalf("Maintain gave up after %v, before the step bound", took)
		}
	case <-time.After(stepBound + 2*time.Second):
		t.Fatal("Maintain did not give up within the step bound")
	}
}

func TestAnUnreachableDatabaseIsReportedWithinTheBound(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	h := holder(t, "postgres://nobody@"+addr+"/none?sslmode=disable", rand.Int63())
	start := time.Now()
	if err := h.Maintain(context.Background()); !errors.Is(err, ErrDatabaseUnreachable) {
		t.Fatalf("Maintain = %v, want ErrDatabaseUnreachable", err)
	}
	if took := time.Since(start); took > stepBound+time.Second {
		t.Fatalf("Maintain took %v, past the step bound", took)
	}
}

func TestReadyAfterCloseIsClosedAndTheLockIsFree(t *testing.T) {
	ctx := context.Background()
	url, key := applied(t)
	first := holder(t, url, key)
	if err := first.Maintain(ctx); err != nil {
		t.Fatalf("Maintain = %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := first.db.PingContext(ctx); err != nil {
		t.Fatalf("the handle after Close = %v, want it still open: the pool is the caller's", err)
	}
	if err := first.Ready(); !errors.Is(err, ErrClosed) {
		t.Fatalf("Ready after Close = %v, want ErrClosed", err)
	}
	if err := first.Maintain(ctx); !errors.Is(err, ErrClosed) {
		t.Fatalf("Maintain after Close = %v, want ErrClosed", err)
	}
	if err := first.Ready(); !errors.Is(err, ErrClosed) {
		t.Fatalf("Ready after a Maintain after Close = %v, want ErrClosed", err)
	}
	second := holder(t, url, key)
	if err := maintainOnceFree(t, second); err != nil {
		t.Fatalf("a second holder after Close = %v, want the lock taken", err)
	}
}

// discard ends a lock-holding session rather than returning it to the pool.
func TestDiscardEndsTheSession(t *testing.T) {
	ctx := context.Background()
	url, key := applied(t)
	first := holder(t, url, key)

	conn, err := first.db.Conn(ctx)
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	var locked bool
	if err := conn.QueryRowContext(ctx, `SELECT pg_try_advisory_lock($1)`, key).Scan(&locked); err != nil || !locked {
		t.Fatalf("take the lock on a pooled connection: %v, %v", locked, err)
	}
	discard(conn)

	second := holder(t, url, key)
	if err := maintainOnceFree(t, second); err != nil {
		t.Fatalf("a second holder after discard = %v, want the lock taken", err)
	}
}

type refusing struct{}

func (refusing) Connect(context.Context) (driver.Conn, error) {
	return nil, fmt.Errorf("%w: x", roles.ErrLoginRefused)
}

func (refusing) Driver() driver.Driver { return nil }

func TestARefusedLoginIsReportedAsSuch(t *testing.T) {
	db := sql.OpenDB(refusing{})
	defer db.Close()
	h := Open(db, rand.Int63())
	defer h.Close()
	if err := h.Maintain(context.Background()); !errors.Is(err, ErrLoginRefused) {
		t.Errorf("Maintain = %v, want ErrLoginRefused", err)
	}
	if err := h.Ready(); !errors.Is(err, ErrLoginRefused) {
		t.Errorf("Ready = %v, want ErrLoginRefused", err)
	}
}

// Over TCP the server reports the session's keepalive settings; over a Unix socket they
// read 0, so this test needs DATABASE_URL to name a host.
func TestTheLockSessionSetsItsKeepalives(t *testing.T) {
	ctx := context.Background()
	url, key := applied(t)
	h := holder(t, url, key)
	if err := h.Maintain(ctx); err != nil {
		t.Fatalf("Maintain = %v", err)
	}
	h.mu.Lock()
	conn := h.conn
	h.mu.Unlock()
	if conn == nil {
		t.Fatal("the holder holds no connection after Maintain")
	}
	for _, c := range []struct{ name, want string }{
		{"tcp_keepalives_idle", "30"},
		{"tcp_keepalives_interval", "10"},
		{"tcp_keepalives_count", "3"},
	} {
		var got string
		if err := conn.QueryRowContext(ctx, `SELECT setting FROM pg_settings WHERE name = $1`, c.name).Scan(&got); err != nil {
			t.Fatalf("read %s: %v", c.name, err)
		}
		if got != c.want {
			t.Errorf("%s on the lock's session = %q, want %q", c.name, got, c.want)
		}
	}
}
