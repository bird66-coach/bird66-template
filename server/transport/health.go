package transport

import (
	"log/slog"
	"net/http"
	"time"
)

// The probes. They sit outside /v1/ because the host's health checks name them, and they
// carry no audience: a probe is not a member, an operator or staff.
const (
	HealthPath = "GET /healthz"
	ReadyPath  = "GET /readyz"
)

// Health registers the two probes. ready is asked on every readiness probe and
// must not block.
//
// Liveness answers whenever the process serves HTTP. Readiness answers 503 while ready
// returns an error, and never says why: the reason is logged where it changes, not sent to
// whoever asks.
func Health(mux *http.ServeMux, ready func() error) {
	mux.HandleFunc(HealthPath, func(w http.ResponseWriter, _ *http.Request) {
		probe(w, http.StatusOK, `{"status":"live"}`)
	})
	mux.HandleFunc(ReadyPath, func(w http.ResponseWriter, _ *http.Request) {
		if ready() != nil {
			probe(w, http.StatusServiceUnavailable, `{"error":"not_ready"}`)
			return
		}
		probe(w, http.StatusOK, `{"status":"ready"}`)
	})
}

func probe(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

// AccessLog logs one line per request: method, route pattern, status, milliseconds.
//
// The route is the pattern the mux matched, never the path: a path can carry anything a
// client put in it. The method is one of HTTP's own, or "other": the server accepts any
// token as a method, so a client could put anything in that too. Nothing else about the
// request is logged — not the query, a header, the body or the remote address.
//
// A handler's panic is recovered, logged as one line with its route, and re-raised as
// http.ErrAbortHandler, which the server aborts without logging: the server's own panic
// line carries the client's address.
func AccessLog(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if p := recover(); p != nil {
				log.Error("handler panicked", "route", routeOf(r))
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(rec, r)
		log.Info("request",
			"method", methodOf(r),
			"route", routeOf(r),
			"status", rec.status,
			"ms", time.Since(start).Milliseconds())
	})
}

// methods are HTTP's own methods, the only ones the access log names.
var methods = map[string]bool{
	http.MethodGet: true, http.MethodHead: true, http.MethodPost: true, http.MethodPut: true,
	http.MethodPatch: true, http.MethodDelete: true, http.MethodConnect: true,
	http.MethodOptions: true, http.MethodTrace: true,
}

func methodOf(r *http.Request) string {
	if methods[r.Method] {
		return r.Method
	}
	return "other"
}

func routeOf(r *http.Request) string {
	if r.Pattern == "" {
		return "unmatched"
	}
	return r.Pattern
}

// statusRecorder remembers the status a handler wrote.
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusRecorder) WriteHeader(status int) {
	if !s.wrote {
		s.status, s.wrote = status, true
	}
	s.ResponseWriter.WriteHeader(status)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(b)
}
