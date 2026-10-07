package transport

import (
	"bytes"
	"errors"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

var errPlantedReason = errors.New("HEALTH-REASON-0001")

func probeMux(ready func() error) *http.ServeMux {
	mux := http.NewServeMux()
	Health(mux, ready)
	return mux
}

func serveProbe(h http.Handler, method, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestLivenessAnswersWhileReadinessFails(t *testing.T) {
	rec := serveProbe(probeMux(func() error { return errPlantedReason }), http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK || rec.Body.String() != `{"status":"live"}` {
		t.Fatalf("/healthz = %d %q, want 200 {\"status\":\"live\"}", rec.Code, rec.Body.String())
	}
}

func TestReadinessAnswersEachState(t *testing.T) {
	rec := serveProbe(probeMux(func() error { return nil }), http.MethodGet, "/readyz")
	if rec.Code != http.StatusOK || rec.Body.String() != `{"status":"ready"}` {
		t.Errorf("/readyz ready = %d %q", rec.Code, rec.Body.String())
	}
	rec = serveProbe(probeMux(func() error { return errPlantedReason }), http.MethodGet, "/readyz")
	if rec.Code != http.StatusServiceUnavailable || rec.Body.String() != `{"error":"not_ready"}` {
		t.Errorf("/readyz not ready = %d %q", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), errPlantedReason.Error()) {
		t.Errorf("the 503 body carries the reason: %q", rec.Body.String())
	}
}

func TestTheProbesAnswerHeadAndAreNotCached(t *testing.T) {
	mux := probeMux(func() error { return nil })
	for _, path := range []string{"/healthz", "/readyz"} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			rec := serveProbe(mux, method, path)
			if rec.Code != http.StatusOK {
				t.Errorf("%s %s = %d", method, path, rec.Code)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("%s %s Cache-Control = %q", method, path, got)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("%s %s Content-Type = %q", method, path, got)
			}
		}
	}
}

// syncBuffer is a buffer written from a server goroutine and read by the test.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestTheAccessLogCarriesOnlyItsFourFields(t *testing.T) {
	var out syncBuffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	h := AccessLog(probeMux(func() error { return nil }), logger)

	req := httptest.NewRequest(http.MethodGet, "/readyz?q=ACCESS-QUERY-0001", strings.NewReader("ACCESS-BODY-0001"))
	req.Header.Set("X-Planted", "ACCESS-HEADER-0001")
	req.RemoteAddr = "192.0.2.77:4000"
	h.ServeHTTP(httptest.NewRecorder(), req)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ACCESS-PATH-0001", nil))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("ACCESS-METHOD-0001", "/healthz", nil))

	got := out.String()
	for _, want := range []string{"method=GET", `route="GET /readyz"`, "status=200", "ms=", "route=unmatched", "status=404", "method=other", "status=405"} {
		if !strings.Contains(got, want) {
			t.Errorf("the access log lacks %q:\n%s", want, got)
		}
	}
	for _, planted := range []string{"ACCESS-QUERY-0001", "ACCESS-BODY-0001", "ACCESS-HEADER-0001", "192.0.2.77", "ACCESS-PATH-0001", "ACCESS-METHOD-0001"} {
		if strings.Contains(got, planted) {
			t.Errorf("the access log carries %q:\n%s", planted, got)
		}
	}
}

func TestAPanickingHandlerIsLoggedOnceAndTheServerLogsNothing(t *testing.T) {
	var out, serverLog syncBuffer
	logger := slog.New(slog.NewTextHandler(&out, nil))
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("HEALTH-PANIC-0001") })

	srv := httptest.NewUnstartedServer(AccessLog(mux, logger))
	srv.Config.ErrorLog = log.New(&serverLog, "", 0)
	srv.Start()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/boom")
	if err == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	srv.Close()

	if n := strings.Count(out.String(), "handler panicked"); n != 1 || !strings.Contains(out.String(), `route="GET /boom"`) {
		t.Errorf("want one \"handler panicked\" line with the route, got:\n%s", out.String())
	}
	if serverLog.String() != "" {
		t.Errorf("the server logged the panic:\n%s", serverLog.String())
	}
}
