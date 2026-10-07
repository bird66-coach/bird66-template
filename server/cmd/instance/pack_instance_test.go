package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/storage/secret"
)

func packEvents(t *testing.T, super *sql.DB) int {
	t.Helper()
	var n int
	if err := super.QueryRowContext(context.Background(),
		`SELECT count(*) FROM event_log WHERE event_type = 'pack_loaded'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// waitForLog waits up to a hundred retry intervals for the log to hold s.
func waitForLog(t *testing.T, c *running, s string) {
	t.Helper()
	deadline := time.Now().Add(100 * retry)
	for !strings.Contains(c.out.String(), s) {
		if time.Now().After(deadline) {
			t.Fatalf("the log never held %q:\n%s", s, c.out.String())
		}
		time.Sleep(retry / 5)
	}
}

func TestAGoodPackIsLoadedRecordedOnceAndReady(t *testing.T) {
	super, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	loader := goodPack(t)
	p, err := loader.Load()
	if err != nil {
		t.Fatal(err)
	}
	c := startWith(t, testConfig(base, s), prefix, rand.Int63(), loader)
	eventually(t, c.base+"/readyz", http.StatusOK)
	// More passes run; the event is still written once.
	time.Sleep(10 * retry)
	if n := packEvents(t, super); n != 1 {
		t.Fatalf("the log holds %d pack_loaded rows, want 1", n)
	}
	var version, hash string
	if err := super.QueryRowContext(context.Background(),
		`SELECT version, pack_hash FROM event_log WHERE event_type = 'pack_loaded'`).Scan(&version, &hash); err != nil {
		t.Fatal(err)
	}
	if version != p.Version || hash != p.Hash {
		t.Errorf("the row carries %q %q, want %q %q", version, hash, p.Version, p.Hash)
	}
	out := c.out.String()
	if !strings.Contains(out, `msg="pack loaded" version=`+p.Version+` pack_hash=`+p.Hash+` draft=true`) {
		t.Errorf("no pack loaded line with the version, the hash and the draft mark:\n%s", out)
	}
	if n := strings.Count(out, "msg=ready"); n != 1 {
		t.Errorf("the log says ready %d times, want once:\n%s", n, out)
	}
	if strings.Contains(out, "pack_unrecorded") {
		t.Errorf("a good start logged pack_unrecorded:\n%s", out)
	}
}

func TestEachRefusedPackKeepsTheInstanceNotReady(t *testing.T) {
	super, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	for word, loader := range refusedPacks(t) {
		t.Run(word, func(t *testing.T) {
			c := startWith(t, testConfig(base, s), prefix, rand.Int63(), loader)
			accepts(t, c.base)
			if got := status(t, c.base+"/healthz"); got != http.StatusOK {
				t.Fatalf("/healthz = %d, want 200", got)
			}
			waitForLog(t, c, `msg="not ready" reason=`+word)
			stays(t, c.base+"/readyz", http.StatusServiceUnavailable)
			c.stop(t)
			out := c.out.String()
			if !strings.Contains(out, `msg="pack refused" reason=`+word) {
				t.Errorf("no pack refused line with %s:\n%s", word, out)
			}
			if strings.Contains(out, "pack_unrecorded") || strings.Contains(out, "msg=ready") {
				t.Errorf("a refused pack logged pack_unrecorded or ready:\n%s", out)
			}
			if n := packEvents(t, super); n != 0 {
				t.Errorf("a refused pack wrote %d pack_loaded rows", n)
			}
		})
	}
}

// plantAppendFault plants, as the superuser, a switch table and a BEFORE INSERT trigger on
// event_log that raises while the table says fail, and sleeps while it says stall. The
// append runs as the log's owner, in its definer function, so the trigger's function is a
// definer owned by the superuser, which can read the switch. It is named to fire before
// the chain trigger.
func plantAppendFault(t *testing.T, super *sql.DB, fail, stall bool) {
	t.Helper()
	for _, stmt := range []string{
		`CREATE TABLE planted_fault (fail boolean NOT NULL, stall boolean NOT NULL)`,
		`CREATE FUNCTION planted_fault_fn() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path FROM CURRENT AS $$
		 BEGIN
			IF EXISTS (SELECT 1 FROM planted_fault WHERE fail) THEN
				RAISE EXCEPTION 'planted append failure';
			END IF;
			IF EXISTS (SELECT 1 FROM planted_fault WHERE stall) THEN
				PERFORM pg_sleep(3);
			END IF;
			RETURN NEW;
		 END $$`,
		`CREATE TRIGGER a_planted_fault BEFORE INSERT ON event_log FOR EACH ROW EXECUTE FUNCTION planted_fault_fn()`,
	} {
		if _, err := super.ExecContext(context.Background(), stmt); err != nil {
			t.Fatalf("plant: %v", err)
		}
	}
	if _, err := super.ExecContext(context.Background(), `INSERT INTO planted_fault VALUES ($1, $2)`, fail, stall); err != nil {
		t.Fatalf("plant: %v", err)
	}
}

func clearAppendFault(t *testing.T, super *sql.DB) {
	t.Helper()
	if _, err := super.ExecContext(context.Background(), `UPDATE planted_fault SET fail = false, stall = false`); err != nil {
		t.Fatal(err)
	}
}

func TestAFailedPackEventIsRetried(t *testing.T) {
	super, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	plantAppendFault(t, super, true, false)
	c := startWith(t, testConfig(base, s), prefix, rand.Int63(), goodPack(t))
	waitForLog(t, c, `msg="pack event failed"`)
	waitForLog(t, c, `msg="not ready" reason=pack_unrecorded`)
	if got := status(t, c.base+"/readyz"); got != http.StatusServiceUnavailable {
		t.Fatalf("/readyz = %d before the event is written, want 503", got)
	}
	if n := packEvents(t, super); n != 0 {
		t.Fatalf("a failed append wrote %d rows", n)
	}
	// Several passes fail the same way; the failure is logged once, not on each.
	time.Sleep(10 * retry)
	if n := strings.Count(c.out.String(), `msg="pack event failed"`); n != 1 {
		t.Errorf("the same failure was logged %d times, want once:\n%s", n, c.out.String())
	}
	clearAppendFault(t, super)
	eventually(t, c.base+"/readyz", http.StatusOK)
	time.Sleep(5 * retry)
	if n := packEvents(t, super); n != 1 {
		t.Fatalf("after the retry the log holds %d pack_loaded rows, want 1", n)
	}
}

// An append that does not answer is given up after its bound, so the maintenance loop and
// the stop are not held by it. The planted trigger sleeps for three seconds; under a bound
// of 200 ms the append fails and is logged, and with no bound it would simply succeed late.
func TestAStalledPackEventIsBounded(t *testing.T) {
	super, base, prefix, superURL, schemaName := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schemaName, prefix, s)
	plantAppendFault(t, super, false, true)
	c := startWith(t, testConfig(base, s), prefix, rand.Int63(), goodPack(t), func(o *options) { o.Append = 200 * time.Millisecond })
	begun := time.Now()
	waitForLog(t, c, `msg="pack event failed"`)
	if took := time.Since(begun); took > 2*time.Second {
		t.Errorf("the stalled append was given up after %v, want about its 200 ms bound", took)
	}
	if n := packEvents(t, super); n != 0 {
		t.Fatalf("a stalled append wrote %d rows", n)
	}
	clearAppendFault(t, super)
	eventually(t, c.base+"/readyz", http.StatusOK)
	if n := packEvents(t, super); n != 1 {
		t.Fatalf("after the stall the log holds %d pack_loaded rows, want 1", n)
	}
}

func TestRunRefusesToStartWithNoPackLoader(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	defer func() {
		if recover() == nil {
			t.Fatal("run with no pack loader did not panic: it would have fallen back to a pack nobody named")
		}
	}()
	// Bounded, so that a run that did start ends and the test fails instead of hanging.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = run(ctx, testConfig(closedDatabase(t), secret.Secrets{Current: newSecret(t)}), newLogger(io.Discard, slog.LevelDebug), ln,
		options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound})
}

// Every pack refusal and the unrecorded state has its own reason word, also when the
// loader has wrapped it.
func TestEveryPackRefusalHasItsReason(t *testing.T) {
	for word, err := range map[string]error{
		"pack_unsigned":       pack.ErrUnsigned,
		"pack_unknown_key":    pack.ErrUnknownKey,
		"pack_retired_key":    pack.ErrRetiredKey,
		"pack_altered":        pack.ErrAltered,
		"pack_unknown_schema": pack.ErrUnknownSchema,
		"pack_malformed":      pack.ErrMalformed,
		"pack_extra_file":     pack.ErrExtraFile,
		"pack_missing_file":   pack.ErrMissingFile,
		"pack_unrecorded":     errPackUnrecorded,
	} {
		if got := reasonOf(err); got != word {
			t.Errorf("reasonOf(%v) = %q, want %q", err, got, word)
		}
		if got := reasonOf(fmt.Errorf("pack: load: %w", err)); got != word {
			t.Errorf("reasonOf(wrapped %v) = %q, want %q", err, got, word)
		}
	}
}

// The log scan's refused-pack case: a pack whose bytes and file names carry the planted
// fields is refused, and its log carries none of them.
func TestLogScanPath5ARefusedPack(t *testing.T) {
	files := signedPackFiles(t, packTestKey("instance test pack"))
	files = maps.Clone(files)
	var all strings.Builder
	for _, v := range planted {
		all.WriteString(v + "\n")
	}
	files[planted["code"]] = []byte(all.String())
	loader := packLoaderOver(files, trustOnly(packTestKey("instance test pack")))

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	var out safeBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, testConfig(closedDatabase(t), secret.Secrets{Current: newSecret(t)}), newLogger(&out, slog.LevelDebug), ln,
			options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound, pack: loader})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "pack refused") && time.Now().Before(deadline) {
		time.Sleep(retry)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
	}
	if !strings.Contains(out.String(), `msg="pack refused" reason=pack_extra_file`) {
		t.Fatalf("path 5 control: the refused pack's line is absent:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 5: a refused pack's log wrote %q:\n%s", found, out.String())
	}
}
