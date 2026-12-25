package console

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"mentor.example/server/app"
	"mentor.example/server/identity/member"
	"mentor.example/server/identity/member/membertest"
	"mentor.example/server/identity/operator"
	memberhttp "mentor.example/server/transport/member"
)

const (
	host   = "console.example.test"
	origin = "https://console.example.test"
	live   = "live-session"
)

// fakeDoor answers every call, records that it was reached, and knows one live session.
// err, when set, is what every ceremony call returns.
type fakeDoor struct {
	reached int
	err     error
}

func (f *fakeDoor) State(context.Context) (operator.State, error) {
	f.reached++
	return operator.State{}, nil
}
func (f *fakeDoor) SendCode(context.Context) error    { f.reached++; return nil }
func (f *fakeDoor) VerifyCode(string) (string, error) { f.reached++; return "ticket", nil }
func (f *fakeDoor) TicketLive(t string) bool          { return t == "ticket" }
func (f *fakeDoor) BeginRegistration(context.Context, string) (json.RawMessage, string, error) {
	f.reached++
	return json.RawMessage(`{}`), "c", f.err
}
func (f *fakeDoor) FinishRegistration(context.Context, string, string, []byte) (string, error) {
	f.reached++
	return "s", f.err
}
func (f *fakeDoor) BeginSignIn() (json.RawMessage, string, error) {
	f.reached++
	return json.RawMessage(`{}`), "c", f.err
}
func (f *fakeDoor) FinishSignIn(context.Context, string, []byte) (string, error) {
	f.reached++
	return "s", f.err
}
func (f *fakeDoor) Session(id string) (string, bool) { return "op0001", id == live }
func (f *fakeDoor) SignOut(string)                   { f.reached++ }

// fakeWriter is the write path. It counts its calls with the overview's, holds a logo, and
// answers a save with err, or with a new revision. It keeps what the last save handed it.
type fakeWriter struct {
	reached *int
	err     error
	read    app.Business
	safety  app.Safety
	tab     app.Knowledge
	pages   int
	persona app.Persona
	author  app.Author
	parent  string
	change  app.Change

	processors app.Processors
	hosts      app.Hosts
	saved      app.Saved // added to a save's answer
	ring       fakeRing
}

// fakeRing is both purposes' keys.
type fakeRing struct {
	state member.KeyState
	err   error
	did   []string
}

type namedRing struct {
	*fakeRing
	name    string
	reached *int
}

func (r namedRing) State(context.Context) (member.KeyState, error) {
	*r.reached++
	return r.state, r.err
}
func (r namedRing) act(what string) error {
	*r.reached++
	r.did = append(r.did, what+" "+r.name)
	return r.err
}
func (r namedRing) Rotate(context.Context) error { return r.act("rotate") }
func (r namedRing) Retire(context.Context) error { return r.act("retire") }

func (f *fakeWriter) Save(_ context.Context, author app.Author, parent string, change app.Change) (app.Saved, error) {
	*f.reached++
	f.author, f.parent, f.change = author, parent, change
	if f.err != nil {
		return app.Saved{}, f.err
	}
	return app.Saved{RevisionID: "r2", EmptyPages: f.pages, ClientID: f.saved.ClientID, Secret: f.saved.Secret}, nil
}
func (f *fakeWriter) Business(context.Context) (app.Business, error) {
	*f.reached++
	return f.read, f.err
}
func (f *fakeWriter) Persona(context.Context) (app.Persona, error) {
	*f.reached++
	return f.persona, f.err
}
func (f *fakeWriter) Image(_ context.Context, slot string) (string, []byte, error) {
	*f.reached++
	if slot != "logo" || f.err != nil {
		return "", nil, f.err
	}
	return "image/png", []byte("a png"), nil
}
func (f *fakeWriter) Safety(context.Context) (app.Safety, error) {
	*f.reached++
	return f.safety, f.err
}
func (f *fakeWriter) DraftStylesheet(context.Context) (string, error) {
	*f.reached++
	return "html:root{--bg:#ffffff;}\n", f.err
}
func (f *fakeWriter) Knowledge(context.Context) (app.Knowledge, error) {
	*f.reached++
	return f.tab, f.err
}
func (f *fakeWriter) DocumentText(_ context.Context, id string) (string, bool, error) {
	*f.reached++
	if id != kept || f.err != nil {
		return "", false, f.err
	}
	return "A <b>text</b>, kept.", true, nil
}

// kept is the identifier of the one document the fake holds.
const kept = "abcdefghijklmnopqrstuvwxyz"

var site = fstest.MapFS{
	"console/index.html":  {Data: []byte("<!doctype html><title>Console</title>")},
	"assets/a.js":         {Data: []byte("x")},
	"licences/bundled.md": {Data: []byte("x")},
}

// server returns the console's mux and its door, and a count of the calls that reached the
// overview or the write path.
func server(t *testing.T) (*http.ServeMux, *fakeDoor, *int) {
	t.Helper()
	mux, d, f := serverWith(t)
	return mux, d, f.reached
}

// serverWith is server, with the write path itself.
func serverWith(t *testing.T) (*http.ServeMux, *fakeDoor, *fakeWriter) {
	t.Helper()
	d, f := &fakeDoor{}, &fakeWriter{reached: new(int)}
	mux := http.NewServeMux()
	Register(mux, Settings{
		Host: host, Origin: origin, Door: d, Site: site, Write: f,
		Publish: &fakePublisher{reached: f.reached, written: "{}"}, Connect: &fakeConnector{reached: f.reached},
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Overview: func(context.Context) Overview { *f.reached++; return Overview{} },
		Processors: func(context.Context) (app.Processors, error) {
			*f.reached++
			return f.processors, f.err
		},
		Hosts: func(context.Context) (app.Hosts, error) { *f.reached++; return f.hosts, f.err },
		SignIn: &SignIn{
			IDToken: namedRing{&f.ring, "id_token", f.reached}, Members: namedRing{&f.ring, "sign_in_token", f.reached},
			Document:      func() (bool, bool, []string) { return true, true, []string{"tokens.example.net"} },
			ReturnAddress: "https://app.example.test/sign-in/return", SecretSet: true,
		},
	})
	return mux, d, f
}

// request builds a well-formed request for a route: on the console's host, with its
// origin and a JSON body for a POST.
func request(pattern string) *http.Request {
	method, p, _ := strings.Cut(pattern, " ")
	p = strings.ReplaceAll(p, "{$}", "")
	if pattern == ImagePath {
		p = strings.ReplaceAll(p, "{file}", "logo")
	}
	if pattern == DocumentTextPath {
		p = strings.ReplaceAll(p, "{file}", kept+".txt")
	}
	p = strings.ReplaceAll(p, "{file}", "a.js")
	if strings.HasPrefix(p, "/licences/") {
		p = "/licences/bundled.md"
	}
	var body io.Reader
	if method == http.MethodPost {
		// Every POST's handler can parse it: each reads its own members, and two routes take no
		// other.
		text := `{"code":"123456","parent":"","field":"name","value":"x","data":"","persona":"x","manner":"x","rationale":"x","revision_id":"r1","organisation":false,"state":"s"}`
		switch pattern {
		case MarketsSavePath:
			text = `{"parent":"","field":"no_decision_turn","value":"on"}`
		case ProcessorsSavePath:
			text = `{"parent":"","field":"processor_terms","value":{"role":"mail_relay","vendor":"","host":"mail.example","record":null}}`
		case HostsSavePath:
			text = `{"parent":"","field":"federation","value":{"act":"remove","issuer":"","client_id":""}}`
		case KeyRotatePath, KeyRetirePath:
			text = `{"key":"id_token"}`
		}
		body = strings.NewReader(text)
	}
	r := httptest.NewRequest(method, "https://"+host+p, body)
	if method == http.MethodPost {
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func serve(mux http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func errorCode(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	return e.Error
}

// memberToken signs a member in through the members' own door, and returns the token.
func memberToken(t *testing.T) string {
	t.Helper()
	mails := make(chan string, 1)
	members, err := member.New(membertest.New(), func(_ context.Context, _, _, body string) error { mails <- body; return nil }, member.Settings{
		Origin: "https://app.example.test", RPID: "app.example.test", Ready: func() error { return nil }, Open: func() bool { return true }, SignUpOpen: func() bool { return true }, Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	held, err := members.AskCode(t.Context(), "alice@example.test", "192.0.2.1", "")
	if err != nil {
		t.Fatal(err)
	}
	token, err := members.VerifyCode(t.Context(), held, regexp.MustCompile(`[0-9]{6}`).FindString(<-mails), "192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// TestTheRetentionPeriodIsLabelledProvisional holds the words beside the period, which the
// story gives exactly, to the console's copy table, and the Overview to showing that row.
func TestTheRetentionPeriodIsLabelledProvisional(t *testing.T) {
	raw, err := os.ReadFile("../../../web/console/copy.json")
	if err != nil {
		t.Fatal(err)
	}
	var copy map[string]string
	if err := json.Unmarshal(raw, &copy); err != nil {
		t.Fatal(err)
	}
	const key = "console.overview.retention.provisional"
	if got, want := copy[key], "provisional \u2014 counsel sets this period (G-7)"; got != want {
		t.Errorf("the label is %q, want %q", got, want)
	}
	page, err := os.ReadFile("../../../web/console/Overview.svelte")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), "provisional: copy['"+key+"']") || !strings.Contains(string(page), "<dd>{t.provisional}</dd>") {
		t.Error("the Overview does not show the label")
	}
}

func TestEveryConsoleRouteRefusesAMemberCredential(t *testing.T) {
	token := memberToken(t)
	forms := map[string]func(*http.Request){
		"the member header":       func(r *http.Request) { r.Header.Set("X-Member-ID", "m0001") },
		"an authorization header": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) },
		"a member's sign-in":      func(r *http.Request) { r.AddCookie(&http.Cookie{Name: memberhttp.MemberCookie, Value: token}) },
		"a member's challenge": func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: memberhttp.ChallengeCookie, Value: "abcdefghijklmnopqrstuvwxyz"})
		},
	}
	for _, route := range Routes {
		for name, add := range forms {
			t.Run(route.Pattern+" with "+name, func(t *testing.T) {
				mux, d, others := server(t)
				r := request(route.Pattern)
				r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
				add(r)
				w := serve(mux, r)
				if w.Code != http.StatusForbidden || errorCode(t, w) != "wrong_audience" {
					t.Fatalf("got %d %q, want 403 wrong_audience", w.Code, w.Body.String())
				}
				if d.reached != 0 || *others != 0 {
					t.Fatal("the handler was reached")
				}
			})
		}
	}
}

func TestTheConsoleAnswersOnlyOnItsHost(t *testing.T) {
	for _, route := range Routes {
		t.Run(route.Pattern, func(t *testing.T) {
			mux, d, others := server(t)
			for _, other := range []string{"app.example.test", host + ":8443", "console.example.test.evil.test"} {
				r := request(route.Pattern)
				r.Host = other
				r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
				if w := serve(mux, r); w.Code != http.StatusNotFound {
					t.Fatalf("on %s: %d, want 404", other, w.Code)
				}
			}
			if d.reached != 0 || *others != 0 {
				t.Fatal("the handler was reached on another host")
			}
			// A proxy that names the origin's default port, or the host in another case,
			// names the same host.
			for _, same := range []string{host + ":443", "Console.Example.Test"} {
				r := request(route.Pattern)
				r.Host = same
				r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
				if w := serve(mux, r); w.Code == http.StatusNotFound {
					t.Fatalf("on %s: 404, want the route", same)
				}
			}
		})
	}
}

func TestOperatorRoutesNeedASession(t *testing.T) {
	for _, route := range Routes {
		if route.Audience != Operator {
			continue
		}
		t.Run(route.Pattern, func(t *testing.T) {
			mux, d, others := server(t)
			for _, c := range []*http.Cookie{nil, {Name: SessionCookie, Value: "stale"}} {
				r := request(route.Pattern)
				if c != nil {
					r.AddCookie(c)
				}
				if w := serve(mux, r); w.Code != http.StatusUnauthorized || errorCode(t, w) != "signed_out" {
					t.Fatalf("with cookie %v: %d, want 401 signed_out", c, w.Code)
				}
			}
			if d.reached != 0 || *others != 0 {
				t.Fatal("the handler was reached without a session")
			}
			r := request(route.Pattern)
			r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
			if w := serve(mux, r); w.Code >= 400 {
				t.Fatalf("with a session: %d", w.Code)
			}
			if d.reached+*others == 0 {
				t.Fatal("the handler was not reached with a session")
			}
		})
	}
}

func TestPostsNeedTheConsoleOrigin(t *testing.T) {
	for _, route := range Routes {
		if !strings.HasPrefix(route.Pattern, "POST ") {
			continue
		}
		t.Run(route.Pattern, func(t *testing.T) {
			mux, d, others := server(t)
			for name, change := range map[string]func(*http.Request){
				"no origin":       func(r *http.Request) { r.Header.Del("Origin") },
				"another origin":  func(r *http.Request) { r.Header.Set("Origin", "https://app.example.test") },
				"a null origin":   func(r *http.Request) { r.Header.Set("Origin", "null") },
				"a form body":     func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") },
				"no content type": func(r *http.Request) { r.Header.Del("Content-Type") },
			} {
				r := request(route.Pattern)
				r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
				change(r)
				if w := serve(mux, r); w.Code != http.StatusForbidden && w.Code != http.StatusUnsupportedMediaType {
					t.Errorf("%s: %d, want a refusal", name, w.Code)
				}
			}
			if d.reached != 0 || *others != 0 {
				t.Fatal("the handler was reached")
			}
		})
	}
}

func TestTheContentTypeIsReadCaseInsensitively(t *testing.T) {
	mux, d, _ := server(t)
	r := request(CodePath)
	r.Header.Set("Content-Type", "Application/JSON; charset=utf-8")
	if w := serve(mux, r); w.Code != http.StatusAccepted || d.reached != 1 {
		t.Fatalf("a JSON content type in another case: %d, reached %d", w.Code, d.reached)
	}
}

func TestACodeThatIsNotSixDigitsSpendsNoAttempt(t *testing.T) {
	for _, body := range []string{`{}`, `{"code":""}`, `{"code":"12345"}`, `{"code":"1234567"}`, `{"code":"12345a"}`, `{"code":"123 456"}`} {
		mux, d, _ := server(t)
		r := request(VerifyPath)
		r.Body = io.NopCloser(strings.NewReader(body))
		if w := serve(mux, r); w.Code != http.StatusBadRequest || errorCode(t, w) != "bad_request" || d.reached != 0 {
			t.Errorf("%s: %d %q, reached %d; want 400 bad_request and the door not reached", body, w.Code, w.Body.String(), d.reached)
		}
	}
	mux, d, _ := server(t)
	r := request(VerifyPath)
	r.Body = io.NopCloser(strings.NewReader(`{"code":" 123456 "}`))
	if w := serve(mux, r); w.Code != http.StatusOK || d.reached != 1 {
		t.Fatalf("a six-digit code with spaces around it: %d, reached %d", w.Code, d.reached)
	}
}

func TestTheDoorsRefusalsHaveTheirStatus(t *testing.T) {
	cases := []struct {
		err      error
		status   int
		code     string
		patterns []string
	}{
		// A begin is where the ceremonies are bounded; a finish is bounded by its begin.
		{operator.ErrRateLimited, http.StatusTooManyRequests, "rate_limited", []string{PasskeyBeginPath, SignInBeginPath}},
		// A registration's begin reads the store; a sign-in's begin does not.
		{operator.ErrStore, http.StatusServiceUnavailable, "store_unavailable", []string{PasskeyBeginPath, PasskeyFinishPath, SignInFinishPath}},
	}
	for _, c := range cases {
		for _, pattern := range c.patterns {
			mux, d, _ := server(t)
			d.err = c.err
			r := request(pattern)
			r.AddCookie(&http.Cookie{Name: EnrolCookie, Value: "ticket"})
			if w := serve(mux, r); w.Code != c.status || errorCode(t, w) != c.code {
				t.Errorf("%s with %v: %d %q, want %d %s", pattern, c.err, w.Code, w.Body.String(), c.status, c.code)
			}
		}
	}
	mux, d, _ := server(t)
	d.err = operator.ErrUnknownCredential
	if w := serve(mux, request(SignInFinishPath)); w.Code != http.StatusUnauthorized || errorCode(t, w) != "sign_in_refused" {
		t.Errorf("an unknown credential: %d %q, want 401 sign_in_refused", w.Code, w.Body.String())
	}
}

func TestEveryConsoleResponseCarriesItsHeaders(t *testing.T) {
	want := map[string]string{
		"Content-Security-Policy":      "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Permissions-Policy":           "publickey-credentials-create=(self), publickey-credentials-get=(self), camera=(), microphone=(), geolocation=()",
	}
	for _, route := range Routes {
		t.Run(route.Pattern, func(t *testing.T) {
			mux, _, _ := server(t)
			for _, r := range []*http.Request{request(route.Pattern), request(route.Pattern)} {
				r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
				w := serve(mux, r)
				for k, v := range want {
					if k == "Content-Security-Policy" && route.Pattern == IndexPath {
						continue // TestTheIndexAloneMayPostToGitHub
					}
					if got := w.Header().Get(k); got != v {
						t.Errorf("%s = %q, want %q", k, got, v)
					}
				}
				if strings.Contains(route.Pattern, " /v1/") && w.Header().Get("Cache-Control") != "no-store" {
					t.Errorf("Cache-Control = %q, want no-store", w.Header().Get("Cache-Control"))
				}
				for _, line := range w.Header().Values("Set-Cookie") {
					for _, attr := range []string{"Path=/", "HttpOnly", "Secure", "SameSite=Strict"} {
						if !strings.Contains(line, attr) {
							t.Errorf("Set-Cookie %q lacks %s", line, attr)
						}
					}
					if !strings.HasPrefix(line, "__Host-") || strings.Contains(strings.ToLower(line), "domain=") {
						t.Errorf("Set-Cookie %q is not a __Host- cookie", line)
					}
				}
			}
		})
	}
	// A refusal carries them too.
	mux, _, _ := server(t)
	r := request(OverviewPath)
	w := serve(mux, r)
	if w.Header().Get("Content-Security-Policy") != want["Content-Security-Policy"] {
		t.Error("a refusal lacks the policy")
	}
}

// unguarded returns every registration in src that does not pass its handler through guard.
func unguarded(src string) []string {
	var found []string
	for _, line := range strings.Split(src, "\n") {
		if strings.Contains(line, "mux.Handle") && !strings.Contains(line, "g.guard(") {
			found = append(found, strings.TrimSpace(line))
		}
	}
	return found
}

func TestEveryRouteIsGuarded(t *testing.T) {
	if len(Routes) != 37 {
		t.Fatalf("%d routes, want thirty-seven", len(Routes))
	}
	// Every registration in the source passes through guard; a plant without it is found.
	if got := unguarded("\tmux.Handle(StatePath, http.HandlerFunc(g.state))\n\tmux.HandleFunc(\"GET /x\", g.state)\n"); len(got) != 2 {
		t.Fatalf("the scan missed an unguarded registration: %q", got)
	}
	src, err := os.ReadFile("console.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := unguarded(string(src)); len(got) > 0 {
		t.Errorf("registered without guard: %q", got)
	}
	mux, _, _ := server(t)
	seen := map[string]bool{}
	for _, route := range Routes {
		_, pattern := mux.Handler(request(route.Pattern))
		if pattern != route.Pattern {
			t.Errorf("%s resolves to %q", route.Pattern, pattern)
		}
		if seen[route.Pattern] {
			t.Errorf("%s listed twice", route.Pattern)
		}
		seen[route.Pattern] = true
	}
	// Nothing else is registered: a path the table does not hold is not found.
	if _, pattern := mux.Handler(httptest.NewRequest("GET", "https://"+host+"/v1/turn", nil)); pattern != "" {
		t.Errorf("an unlisted path resolves to %q", pattern)
	}
}

// TestTheOverviewsSignUpRowsOnTheWire holds the names the Overview's two rows of sign-up travel
// under to the names the page reads them by: both states of each row.
func TestTheOverviewsSignUpRowsOnTheWire(t *testing.T) {
	for want, o := range map[string]Overview{
		`"consent_retention_days":0,"sign_up":{"open":false,"missing":["retention","terms"]}}`: {SignUp: &SignUp{Missing: []string{"retention", "terms"}}},
		`"consent_retention_days":30,"sign_up":{"open":true,"missing":[]}}`:                    {ConsentRetentionDays: 30, SignUp: &SignUp{Open: true, Missing: []string{}}},
		`"consent_retention_days":30,"sign_up":null}`:                                          {ConsentRetentionDays: 30},
	} {
		raw, err := json.Marshal(o)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(raw), want) {
			t.Errorf("the Overview travels as %s, want it to end %s", raw, want)
		}
	}
	page, err := os.ReadFile("../../../web/console/api.ts")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"consent_retention_days: number", "sign_up: { open: boolean; missing: string[] } | null"} {
		if !strings.Contains(string(page), name) {
			t.Errorf("the page does not read %q", name)
		}
	}
}
