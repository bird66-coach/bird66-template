package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/core"
	"mentor.example/server/identity/operator"
	storeop "mentor.example/server/storage/operator"
	"mentor.example/server/transport"
	consolehttp "mentor.example/server/transport/console"
)

const (
	consoleHost   = "console.example.test"
	consoleOrigin = "https://console.example.test"
)

// consoleMux is the console's routes over a real door whose store is never reached by the
// routes these tests call, and a sender that keeps what it was given.
func consoleMux(t *testing.T, log *slog.Logger) (*http.ServeMux, *[]string) {
	t.Helper()
	var mu sync.Mutex
	var sent []string
	door, err := operator.New(storeop.New(nil), func(_ context.Context, to, _, body string) error {
		mu.Lock()
		defer mu.Unlock()
		sent = append(sent, to, regexp.MustCompile(`[0-9]{6}`).FindString(body))
		return nil
	}, operator.Settings{RPID: consoleHost, Origin: consoleOrigin, OperatorEmail: "operator@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	transport.Health(mux, func() error { return nil })
	consolehttp.Register(mux, consolehttp.Settings{
		Host: consoleHost, Origin: consoleOrigin, Door: door, Log: log,
		Overview: overviewOf(&packState{}, false, noState, notServed, noDraft, signUpState{}), Write: plantedWriter{},
	})
	return mux, &sent
}

func TestTheHostSplitKeepsThePattern(t *testing.T) {
	var out safeBuffer
	logger := newLogger(&out, slog.LevelDebug)
	console, _ := consoleMux(t, logger)
	app := http.NewServeMux()
	transport.Health(app, func() error { return nil })
	h := transport.AccessLog(split(consoleHost, consoleOrigin, console, app), logger)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+consoleHost+"/", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<title>Console</title>") {
		t.Fatalf("the console's index on its host: %d %q", w.Code, w.Body.String())
	}
	if !strings.Contains(out.String(), `route="GET /{$}"`) {
		t.Fatalf("the access log lost the console's route pattern:\n%s", out.String())
	}
	for _, host := range []string{consoleHost, "app.example.test"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://"+host+"/healthz", nil))
		if w.Code != http.StatusOK {
			t.Errorf("/healthz on %s: %d", host, w.Code)
		}
	}
	// A proxy naming the default port reaches the console too.
	w = httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "https://"+consoleHost+"/", nil)
	r.Host = consoleHost + ":443"
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("the console's index with the default port named: %d", w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://app.example.test/", nil))
	if w.Code != http.StatusNotFound {
		t.Errorf("the console's index on the app host: %d, want 404", w.Code)
	}
}

func TestTheOverviewReadsThePackAndTheVoice(t *testing.T) {
	verified := &packState{pack: core.Pack{Version: "2026-10-04.2", Hash: strings.Repeat("ab", 32), Draft: true}}
	o := overviewOf(verified, false, noState, notServed, noDraft, signUpState{})(context.Background())
	if o.Pack != (consolehttp.Pack{State: "verified", Version: "2026-10-04.2", Hash: strings.Repeat("ab", 32), Draft: true}) {
		t.Errorf("a verified draft pack: %+v", o.Pack)
	}
	if o.GPU.Configured || o.Sessions != "unavailable" {
		t.Errorf("no voice configured: %+v", o)
	}
	refused := &packState{err: errors.Join(pack.ErrAltered)}
	o = overviewOf(refused, true, noState, notServed, noDraft, signUpState{})(context.Background())
	if o.Pack != (consolehttp.Pack{State: "refused", Reason: "pack_altered"}) {
		t.Errorf("a refused pack: %+v", o.Pack)
	}
	if !o.GPU.Configured {
		t.Error("a configured voice reads as no GPU")
	}
	b, _ := json.Marshal(o)
	if strings.Contains(string(b), `"version"`) || strings.Contains(string(b), `"hash"`) {
		t.Errorf("a refused pack's overview carries a version or hash: %s", b)
	}
}

// plantedDoor is a door whose every ceremony succeeds with the planted session value, so
// the success lines are written while a session value is in hand.
type plantedDoor struct{}

func (plantedDoor) State(context.Context) (operator.State, error) { return operator.State{}, nil }
func (plantedDoor) SendCode(context.Context) error                { return nil }
func (plantedDoor) VerifyCode(string) (string, error)             { return planted["nonce"], nil }
func (plantedDoor) TicketLive(string) bool                        { return true }
func (plantedDoor) BeginRegistration(context.Context, string) (json.RawMessage, string, error) {
	return json.RawMessage(`{}`), planted["nonce"], nil
}
func (plantedDoor) FinishRegistration(context.Context, string, string, []byte) (string, error) {
	return planted["cookie"], nil
}
func (plantedDoor) BeginSignIn() (json.RawMessage, string, error) {
	return json.RawMessage(`{}`), planted["nonce"], nil
}
func (plantedDoor) FinishSignIn(context.Context, string, []byte) (string, error) {
	return planted["cookie"], nil
}
func (plantedDoor) Session(string) (string, bool) { return "op0001", true }
func (plantedDoor) SignOut(string)                {}

func TestLogScanPath6TheSuccessLines(t *testing.T) {
	var out safeBuffer
	mux := http.NewServeMux()
	consolehttp.Register(mux, consolehttp.Settings{
		Host: consoleHost, Origin: consoleOrigin, Door: plantedDoor{}, Log: newLogger(&out, slog.LevelDebug),
		Overview: overviewOf(&packState{}, false, noState, notServed, noDraft, signUpState{}), Write: plantedWriter{},
	})
	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://"+consoleHost+path, strings.NewReader(body))
		r.Header.Set("Origin", consoleOrigin)
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: consolehttp.EnrolCookie, Value: planted["nonce"]})
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	finish := post("/v1/console/passkey/finish", `{"ceremony":"`+planted["nonce"]+`","credential":{"id":"`+planted["credential"]+`"}}`)
	signIn := post("/v1/console/sign-in/finish", `{"ceremony":"`+planted["nonce"]+`","credential":{"id":"`+planted["credential"]+`"}}`)
	for _, w := range []*httptest.ResponseRecorder{finish, signIn} {
		if w.Code != http.StatusOK {
			t.Fatalf("the success path answered %d: %s", w.Code, w.Body.String())
		}
		found := false
		for _, c := range w.Result().Cookies() {
			if c.Name == consolehttp.SessionCookie && c.Value == planted["cookie"] {
				found = true
			}
		}
		if !found {
			t.Fatal("path 6 control: no session cookie carries the planted value")
		}
	}
	if !strings.Contains(out.String(), "passkey registered") || !strings.Contains(out.String(), "operator signed in") {
		t.Fatalf("path 6 control: the success lines are missing:\n%s", out.String())
	}
	if secrets := leaked(out.String()); len(secrets) > 0 {
		t.Errorf("path 6: the console's success lines wrote %q:\n%s", secrets, out.String())
	}
}

func TestLogScanPath6TheConsole(t *testing.T) {
	var out safeBuffer
	console, sent := consoleMux(t, newLogger(&out, slog.LevelDebug))
	post := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "https://"+consoleHost+path, strings.NewReader(body))
		r.Header.Set("Origin", consoleOrigin)
		r.Header.Set("Content-Type", "application/json")
		r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
		w := httptest.NewRecorder()
		console.ServeHTTP(w, r)
		return w
	}
	post("/v1/console/enrolment/code", `{}`)
	post("/v1/console/enrolment/code", `{}`) // rate-limited
	post("/v1/console/enrolment/verify", `{"code":"`+planted["code"]+`"}`)
	w := post("/v1/console/enrolment/verify", `{"code":"`+(*sent)[1]+`"}`)
	post("/v1/console/sign-in/finish", `{"ceremony":"`+planted["nonce"]+`","credential":{"id":"`+planted["credential"]+`"}}`)

	if !strings.Contains(out.String(), "enrolment code sent") || !strings.Contains(out.String(), "operator sign-in refused") {
		t.Fatalf("path 6 control: the console's lines are missing:\n%s", out.String())
	}
	secrets := leaked(out.String())
	for _, v := range []string{(*sent)[0], (*sent)[1]} {
		if strings.Contains(out.String(), v) {
			secrets = append(secrets, v)
		}
	}
	for _, c := range w.Result().Cookies() {
		if strings.Contains(out.String(), c.Value) {
			secrets = append(secrets, c.Value)
		}
	}
	if len(secrets) > 0 {
		t.Errorf("path 6: the console's log wrote %q:\n%s", secrets, out.String())
	}
}
