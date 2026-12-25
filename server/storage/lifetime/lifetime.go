// Package lifetime is the instance's own database connection: it holds the lifetime lock
// and keeps the readiness state.
//
// One running copy of the instance serves a deployment. The copy that holds a Postgres
// session advisory lock on InstanceKey is that copy; any other copy on the same database
// reports not ready for as long as the lock is held elsewhere.
//
// The pinned connection comes from the console role's pool, which the composition root
// owns. A session lock lives on one physical connection and lasts as long as that session. So
// the lock is taken on a pinned *sql.Conn, and it is released only by ending the session.
// Nothing else runs on that connection except under this package's own bound: pgx closes
// a connection whose context ends mid-read, which would end the session and hand the lock
// to a waiting copy. A readiness probe therefore reads the state Maintain last recorded
// and does no I/O.
//
// This package serves no member data.
package lifetime

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync"
	"time"

	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/schema"
)

// Every advisory lock key Go code takes is declared in this file.
const (
	// InstanceKey is the key of the instance's lifetime lock: "instance" in ASCII.
	InstanceKey int64 = 0x696E7374616E6365

	// MigratorKey is the key the migrator holds for its run: "migrator" in ASCII.
	MigratorKey int64 = 0x6D69677261746F72

	// The four chain keys are the transaction locks the logs' chain triggers take, one per
	// log. The migration 0003_append_only_logs.sql writes each in decimal as its trigger's
	// argument; no Go code takes them.

	// EventLogKey is "chainevt" in ASCII.
	EventLogKey int64 = 0x636861696E657674

	// SafetyLogKey is "chainsaf" in ASCII.
	SafetyLogKey int64 = 0x636861696E736166

	// SuppressionLogKey is "chainsup" in ASCII.
	SuppressionLogKey int64 = 0x636861696E737570

	// ConsentRecordKey is "chaincon" in ASCII.
	ConsentRecordKey int64 = 0x636861696E636F6E

	// RevocationSeqKey is the transaction lock next_revocation_seq takes, so that no two
	// revocations get one number: "revocseq" in ASCII. The migration 0012_identity_provider.sql
	// writes it in decimal; no Go code takes it.
	RevocationSeqKey int64 = 0x7265766F63736571
)

// ChainKeys maps each log to its chain trigger's lock key.
var ChainKeys = map[string]int64{
	"event_log":       EventLogKey,
	"safety_log":      SafetyLogKey,
	"suppression_log": SuppressionLogKey,
	"consent_record":  ConsentRecordKey,
}

// stepBound bounds each network step Maintain takes.
const stepBound = 5 * time.Second

var (
	ErrStarting            = errors.New("lifetime: not yet checked")
	ErrDatabaseUnreachable = errors.New("lifetime: the database cannot be reached")
	ErrLoginRefused        = errors.New("lifetime: the database refused the instance's login")
	ErrLockHeldElsewhere   = errors.New("lifetime: another running copy holds the lock")
	ErrConnectionLost      = errors.New("lifetime: the lock's connection is lost")
	ErrSchemaBehind        = errors.New("lifetime: the recorded schema version is behind this binary's")
	ErrClosed              = errors.New("lifetime: closed")
)

// Holder holds the lifetime lock and the readiness state.
type Holder struct {
	db  *sql.DB
	key int64

	mu     sync.Mutex // guards the fields below; never held across I/O
	conn   *sql.Conn  // the pinned connection holding the lock, or nil
	state  error
	closed bool
}

// Open prepares a holder on a pool its caller owns. It does not connect and does not take
// the lock.
func Open(db *sql.DB, key int64) *Holder {
	return &Holder{db: db, key: key, state: ErrStarting}
}

// Maintain takes the lock if it is not held and checks it if it is, reads the
// schema version, and records the state Ready reports. Call it from one goroutine,
// with a context nothing but the process's end cancels.
func (h *Holder) Maintain(ctx context.Context) error {
	h.mu.Lock()
	closed, conn := h.closed, h.conn
	h.mu.Unlock()
	if closed {
		return ErrClosed
	}

	if conn == nil {
		taken, err := h.take(ctx)
		if err != nil {
			return h.record(err)
		}
		h.mu.Lock()
		if h.closed {
			h.mu.Unlock()
			discard(taken)
			return ErrClosed
		}
		h.conn = taken
		h.mu.Unlock()
	} else {
		step, cancel := context.WithTimeout(ctx, stepBound)
		err := conn.PingContext(step)
		cancel()
		if err != nil {
			h.mu.Lock()
			if h.conn == conn {
				h.conn = nil
			}
			h.mu.Unlock()
			discard(conn)
			return h.record(ErrConnectionLost)
		}
	}

	step, cancel := context.WithTimeout(ctx, stepBound)
	recorded, err := schema.Recorded(step, h.db)
	cancel()
	if err != nil {
		return h.record(ErrDatabaseUnreachable)
	}
	if recorded < schema.Expected() {
		return h.record(ErrSchemaBehind)
	}
	return h.record(nil)
}

// take connects and tries the lock. It returns the connection holding it, or a sentinel.
func (h *Holder) take(ctx context.Context) (*sql.Conn, error) {
	step, cancel := context.WithTimeout(ctx, stepBound)
	defer cancel()
	conn, err := h.db.Conn(step)
	if err != nil {
		if errors.Is(err, roles.ErrLoginRefused) {
			return nil, ErrLoginRefused
		}
		return nil, ErrDatabaseUnreachable
	}
	var locked bool
	if err := conn.QueryRowContext(step, `SELECT pg_try_advisory_lock($1)`, h.key).Scan(&locked); err != nil {
		discard(conn)
		return nil, ErrDatabaseUnreachable
	}
	if !locked {
		// This session holds no lock and is unchanged, so it may go back to the pool.
		_ = conn.Close()
		return nil, ErrLockHeldElsewhere
	}
	// The lock lives as long as this session. After a partition the server keeps a dead
	// client's session, and its lock, until its own keepalive reaps it, by default after
	// about two hours; these settings make that about a minute. They need no grant, and
	// are set only on the session that holds the lock, so no pooled session carries them.
	if _, err := conn.ExecContext(step, `SELECT set_config('tcp_keepalives_idle', '30', false), `+
		`set_config('tcp_keepalives_interval', '10', false), set_config('tcp_keepalives_count', '3', false)`); err != nil {
		discard(conn)
		return nil, ErrDatabaseUnreachable
	}
	return conn, nil
}

// discard ends a connection's session rather than returning it to the pool, so a lock it
// holds is released on the server.
func discard(conn *sql.Conn) {
	_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	_ = conn.Close()
}

func (h *Holder) record(state error) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return ErrClosed
	}
	h.state = state
	return state
}

// Ready returns the state Maintain last recorded: nil, or one of the sentinels.
// It does no I/O.
func (h *Holder) Ready() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state
}

// Close ends the lock's session. The pool is its caller's, and stays open.
func (h *Holder) Close() error {
	h.mu.Lock()
	conn := h.conn
	h.conn = nil
	h.closed = true
	h.state = ErrClosed
	h.mu.Unlock()
	if conn != nil {
		discard(conn)
	}
	return nil
}
