package main

import (
	"context"
	"log"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mentor.example/server/storage/secret"
	"mentor.example/server/transport"
)

// The log scan plants each banned field through every path the instance writes to stderr
// by, and asserts none appears. Every path has a control that proves the capture read
// something.

var planted = map[string]string{
	"member_id":  "LOGSCAN-MEMBER-0001",
	"pseudonym":  "LOGSCAN-PSEUDONYM-0001",
	"email":      "LOGSCAN-EMAIL-0001",
	"ip":         "192.0.2.77",
	"transcript": "LOGSCAN-TRANSCRIPT-0001",
	"words":      "LOGSCAN-WORDS-0001",
	"audio":      "LOGSCAN-AUDIO-0001",
	"code":       "LOGSCAN-CODE-0001",
	"nonce":      "LOGSCAN-NONCE-0001",
	"token":      "LOGSCAN-TOKEN-0001",
	"output":     "LOGSCAN-OUTPUT-0001",
	"body":       "LOGSCAN-BODY-0001",
	"secret":     "LOGSCAN-SECRET-0001-xxxxxxxxxxxxxxxxxxxx",
	"previous":   "LOGSCAN-PREVIOUS-0001-xxxxxxxxxxxxxxxxxx",
	"cookie":     "LOGSCAN-COOKIE-0001",
	"credential": "LOGSCAN-CREDENTIAL-0001",
	// Three texts of a processor terms record.
	"name":          "LOGSCAN-NAME-0001",
	"host":          "logscan-host-0001.example",
	"terms_version": "LOGSCAN-TERMS-VERSION-0001",
}

func leaked(out string) []string {
	var found []string
	for _, v := range planted {
		if strings.Contains(out, v) {
			found = append(found, v)
		}
	}
	return found
}

func TestLogScanPath1TheLogger(t *testing.T) {
	plant := func(write func(l *slog.Logger, key, v string)) string {
		var out safeBuffer
		l := newLogger(&out, slog.LevelDebug)
		for key, v := range planted {
			write(l, key, v)
		}
		return out.String()
	}

	// (i) each under its natural key at the top level.
	if found := leaked(plant(func(l *slog.Logger, key, v string) { l.Info("ready", key, v) })); len(found) > 0 {
		t.Errorf("path 1 (i): the logger wrote %q under its natural key", found)
	}
	// (ii) each inside a group.
	if found := leaked(plant(func(l *slog.Logger, key, v string) { l.Info("ready", slog.Group("g", key, v)) })); len(found) > 0 {
		t.Errorf("path 1 (ii): the logger wrote %q inside a group", found)
	}
	// (iii) each inside a group under an allowed key.
	if found := leaked(plant(func(l *slog.Logger, _, v string) { l.Info("ready", slog.Group("g", "reason", v)) })); len(found) > 0 {
		t.Errorf("path 1 (iii): the logger wrote %q inside a group under an allowed key", found)
	}
	// (iv) each under the built-in keys, and each as a message of its own.
	if found := leaked(plant(func(l *slog.Logger, _, v string) {
		l.Info("ready", "msg", v)
		l.Info("ready", "time", v)
		l.Info("ready", "level", v)
		l.Info(v)
	})); len(found) > 0 {
		t.Errorf("path 1 (iv): the logger wrote %q under a built-in key or as a message", found)
	}

	// Controls: an allowed key at the top level is written, and a message not on the list
	// is withheld rather than dropped.
	var out safeBuffer
	l := newLogger(&out, slog.LevelDebug)
	l.Info("ready", "reason", "LOGSCAN-CONTROL-0001")
	l.Info("LOGSCAN-CONTROL-0002")
	if !strings.Contains(out.String(), "LOGSCAN-CONTROL-0001") {
		t.Errorf("path 1 control: the allowed key is absent:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "message withheld") {
		t.Errorf("path 1 control: no message was withheld:\n%s", out.String())
	}
}

func TestLogScanPath2TheAccessLog(t *testing.T) {
	var out safeBuffer
	mux := http.NewServeMux()
	transport.Health(mux, func() error { return nil })
	h := transport.AccessLog(mux, newLogger(&out, slog.LevelDebug))

	var sentinels []string
	for _, v := range planted {
		sentinels = append(sentinels, v)
	}
	joined := strings.Join(sentinels, "-")
	for _, path := range []string{"/healthz", "/readyz", "/" + joined} {
		req := httptest.NewRequest(http.MethodGet, path+"?q="+joined, strings.NewReader(joined))
		req.Header.Set("X-Planted", joined)
		req.Header.Set("X-Forwarded-For", planted["ip"])
		req.Header.Set("X-Real-IP", planted["ip"])
		req.Header.Set("Cookie", "c="+joined)
		req.RemoteAddr = planted["ip"] + ":4000"
		h.ServeHTTP(httptest.NewRecorder(), req)
	}
	// The method is a token the client chooses.
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(planted["token"], "/healthz", nil))

	if !strings.Contains(out.String(), "status=200") {
		t.Fatalf("path 2 control: no status=200 line:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 2: the access log wrote %q:\n%s", found, out.String())
	}
}

func TestLogScanPath3Start(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	closed := closedLn.Addr().String()
	closedLn.Close()

	cfg := testConfig("postgres://"+closed+"/"+planted["code"],
		secret.Secrets{Current: []byte(planted["secret"]), Previous: []byte(planted["previous"])})
	cfg.Model.APIKey = planted["token"]

	var out safeBuffer
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, cfg, newLogger(&out, slog.LevelDebug), ln, options{LockKey: rand.Int63(), Prefix: testPrefix, Retry: retry, Shutdown: shutdownBound, Append: appendBound, pack: goodPack(t)})
	}()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(out.String(), "database_unreachable") && time.Now().Before(deadline) {
		time.Sleep(retry)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("run did not return")
	}

	if !strings.Contains(out.String(), "addr="+ln.Addr().String()) {
		t.Fatalf("path 3 control: the start line's addr is absent:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "reason=database_unreachable") {
		t.Fatalf("path 3 control: the readiness line for the planted database is absent:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 3: start wrote %q:\n%s", found, out.String())
	}
}

// failWriter fails the test when anything reaches it.
type failWriter struct{ t *testing.T }

func (w failWriter) Write(p []byte) (int, error) {
	w.t.Errorf("path 4: the standard log package wrote past the redirect: %q", p)
	return len(p), nil
}

func TestLogScanPath4TheStandardLogAndTheServer(t *testing.T) {
	var out safeBuffer
	logger := newLogger(&out, slog.LevelDebug)

	saved, flags := log.Writer(), log.Flags()
	log.SetOutput(failWriter{t})
	t.Cleanup(func() { log.SetOutput(saved); log.SetFlags(flags) })
	redirectStandardLog(logger)

	srv := newServer(http.NewServeMux(), logger)
	for _, v := range planted {
		log.Print(v)
		srv.ErrorLog.Print(v)
	}

	if !strings.Contains(out.String(), "standard log output dropped") {
		t.Fatalf("path 4 control: no dropped line:\n%s", out.String())
	}
	if found := leaked(out.String()); len(found) > 0 {
		t.Errorf("path 4: the standard log or the server wrote %q:\n%s", found, out.String())
	}
}
