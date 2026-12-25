package member

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	door "mentor.example/server/identity/member"
	"mentor.example/server/identity/member/membertest"
	consolehttp "mentor.example/server/transport/console"
)

const (
	host   = "app.example.test"
	origin = "https://app.example.test"
	live   = "live-token"
)

var errPlanted = errors.New("planted")

// fakeDoor answers every call and knows one live token. err, when set, is what every call
// that can fail returns. reached counts the calls, and checked the tokens it was asked about.
type fakeDoor struct {
	reached  int
	checked  int
	err      error
	closed   bool
	notReady bool
}

func (f *fakeDoor) Ready() error {
	f.reached++
	if f.notReady {
		return door.ErrNotReady
	}
	return nil
}
func (f *fakeDoor) Open() bool { f.reached++; return !f.closed }
func (f *fakeDoor) AskCode(context.Context, string, string, string) (string, error) {
	f.reached++
	return "challenge", f.err
}
func (f *fakeDoor) VerifyCode(context.Context, string, string, string) (string, error) {
	f.reached++
	return live, f.err
}
func (f *fakeDoor) Check(_ context.Context, token string) (door.Session, error) {
	f.checked++
	if f.err != nil {
		return door.Session{}, f.err
	}
	if token != live {
		return door.Session{}, door.ErrSignedOut
	}
	return door.Session{Member: "m0001", SignedInAt: time.Unix(1, 0)}, nil
}

var site = fstest.MapFS{
	"app/index.html":      {Data: []byte("<!doctype html><title>App</title>")},
	"assets/a.js":         {Data: []byte("x")},
	"licences/bundled.md": {Data: []byte("x")},
}

func serverOver(d memberDoor) *http.ServeMux {
	mux := http.NewServeMux()
	Register(mux, Settings{Host: host, Origin: origin, Door: d, Site: site, Log: slog.New(slog.DiscardHandler)})
	return mux
}

func server() (*http.ServeMux, *fakeDoor) {
	d := &fakeDoor{}
	return serverOver(d), d
}

// request builds a well-formed request for a route: on the app's host, with its origin and
// a JSON body for a POST.
func request(pattern string) *http.Request {
	method, p, _ := strings.Cut(pattern, " ")
	p = strings.ReplaceAll(p, "{$}", "")
	if strings.HasPrefix(p, "/licences/") {
		p = strings.ReplaceAll(p, "{file}", "bundled.md")
	}
	p = strings.ReplaceAll(p, "{file}", "a.js")
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader(`{"email":"alice@example.test","code":"123456"}`)
	}
	r := httptest.NewRequest(method, origin+p, body)
	if method == http.MethodPost {
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
	}
	return r
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func errorCode(w *httptest.ResponseRecorder) string {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	return e.Error
}

// set is the cookie an answer sets under a name, or nil.
func set(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func cleared(w *httptest.ResponseRecorder, name string) bool {
	c := set(w, name)
	return c != nil && c.Value == "" && c.MaxAge < 0
}

// memberRoute is a route of the test's own with the member audience, which none of the
// app's has yet. It says whom the guard let in.
func memberRoute(d memberDoor, got *door.Session) http.Handler {
	g := &group{Settings{Host: host, Origin: origin, Door: d, Log: slog.New(slog.DiscardHandler)}}
	return g.guard(Member, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { *got = sessionOf(r.Context()) }))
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

func TestEveryAppRouteIsGuarded(t *testing.T) {
	if len(Routes) != 7 {
		t.Fatalf("%d routes, want seven", len(Routes))
	}
	if got := unguarded("\tmux.Handle(StatePath, http.HandlerFunc(g.state))\n\tmux.HandleFunc(\"GET /x\", g.state)\n"); len(got) != 2 {
		t.Fatalf("the scan missed an unguarded registration: %q", got)
	}
	src, err := os.ReadFile("member.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := unguarded(string(src)); len(got) > 0 {
		t.Errorf("registered without guard: %q", got)
	}
	mux, _ := server()
	seen := map[string]bool{}
	for _, route := range Routes {
		if _, pattern := mux.Handler(request(route.Pattern)); pattern != route.Pattern {
			t.Errorf("%s resolves to %q", route.Pattern, pattern)
		}
		if seen[route.Pattern] {
			t.Errorf("%s listed twice", route.Pattern)
		}
		seen[route.Pattern] = true
		if route.Audience != Door {
			t.Errorf("%s has the audience %d; Story 4.3's are the first of the member's", route.Pattern, route.Audience)
		}
	}
	if n := strings.Count(string(src), "mux.Handle("); n != len(Routes) {
		t.Errorf("the source registers %d routes and lists %d", n, len(Routes))
	}
	if _, pattern := mux.Handler(httptest.NewRequest("GET", origin+"/v1/turn", nil)); pattern != "" {
		t.Errorf("an unlisted path resolves to %q", pattern)
	}
}

func TestTheAppRefusesAnOperator(t *testing.T) {
	forms := map[string]func(*http.Request){
		"the member header":       func(r *http.Request) { r.Header.Set("X-Member-ID", "m0001") },
		"an authorization header": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+live) },
		"an operator's session":   func(r *http.Request) { r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: "s"}) },
		"an operator's enrolment": func(r *http.Request) { r.AddCookie(&http.Cookie{Name: consolehttp.EnrolCookie, Value: "s"}) },
	}
	refuses := func(t *testing.T, h http.Handler, d *fakeDoor, r *http.Request) {
		t.Helper()
		if w := serve(h, r); w.Code != http.StatusForbidden || errorCode(w) != "wrong_audience" {
			t.Errorf("got %d %q, want 403 wrong_audience", w.Code, w.Body.String())
		}
		if d.reached+d.checked != 0 {
			t.Error("the door was reached")
		}
	}
	for name, add := range forms {
		for _, route := range Routes {
			t.Run(route.Pattern+" with "+name, func(t *testing.T) {
				mux, d := server()
				r := request(route.Pattern)
				r.AddCookie(&http.Cookie{Name: MemberCookie, Value: live})
				add(r)
				refuses(t, mux, d, r)
			})
		}
		t.Run("a member route with "+name, func(t *testing.T) {
			var got door.Session
			d := &fakeDoor{}
			r := request("GET /mine")
			r.AddCookie(&http.Cookie{Name: MemberCookie, Value: live})
			add(r)
			refuses(t, memberRoute(d, &got), d, r)
		})
	}
	// Any other cookie is ignored: the operator's ordinary website may set one for its whole
	// domain.
	for _, route := range Routes {
		mux, _ := server()
		r := request(route.Pattern)
		r.AddCookie(&http.Cookie{Name: "_statistics", Value: "1"})
		if w := serve(mux, r); w.Code >= 400 {
			t.Errorf("%s with a cookie of another website: %d", route.Pattern, w.Code)
		}
	}
}

func TestTheAppAnswersOnlyOnItsHost(t *testing.T) {
	for _, route := range Routes {
		t.Run(route.Pattern, func(t *testing.T) {
			mux, d := server()
			for _, other := range []string{"console.example.test", host + ":8443", host + ".evil.test"} {
				r := request(route.Pattern)
				r.Host = other
				if w := serve(mux, r); w.Code != http.StatusNotFound {
					t.Errorf("on %s: %d, want 404", other, w.Code)
				}
			}
			if d.reached+d.checked != 0 {
				t.Error("the door was reached on another host")
			}
			for _, same := range []string{host + ":443", "App.Example.Test"} {
				r := request(route.Pattern)
				r.Host = same
				if w := serve(mux, r); w.Code >= 400 {
					t.Errorf("on %s: %d, want the route", same, w.Code)
				}
			}
		})
	}
}

func TestPostsNeedTheAppOrigin(t *testing.T) {
	for _, route := range Routes {
		if !strings.HasPrefix(route.Pattern, "POST ") {
			continue
		}
		for _, c := range []struct {
			name   string
			change func(*http.Request)
			status int
			code   string
		}{
			{"no origin", func(r *http.Request) { r.Header.Del("Origin") }, 403, "bad_origin"},
			{"the console's origin", func(r *http.Request) { r.Header.Set("Origin", "https://console.example.test") }, 403, "bad_origin"},
			{"no content type", func(r *http.Request) { r.Header.Del("Content-Type") }, 415, "not_json"},
			{"a form", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415, "not_json"},
		} {
			t.Run(route.Pattern+" with "+c.name, func(t *testing.T) {
				mux, d := server()
				r := request(route.Pattern)
				c.change(r)
				if w := serve(mux, r); w.Code != c.status || errorCode(w) != c.code {
					t.Errorf("%d %q, want %d %s", w.Code, w.Body.String(), c.status, c.code)
				}
				if d.reached != 0 {
					t.Error("the door was reached")
				}
			})
		}
		if route.Pattern == SignOutPath {
			continue // it reads no body
		}
		for name, body := range map[string]string{
			"no JSON":  "email=alice",
			"too long": `{"email":"alice@example.test","code":"123456","x":"` + strings.Repeat("x", int(maxBody)) + `"}`,
		} {
			mux, d := server()
			r := request(route.Pattern)
			r.Body = io.NopCloser(strings.NewReader(body))
			if w := serve(mux, r); w.Code != http.StatusBadRequest || errorCode(w) != "bad_request" || d.reached != 0 {
				t.Errorf("%s with a body that is %s: %d %q", route.Pattern, name, w.Code, w.Body.String())
			}
		}
	}
}

func TestEveryAppResponseCarriesItsHeaders(t *testing.T) {
	want := map[string]string{
		"Content-Security-Policy":      "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'",
		"X-Content-Type-Options":       "nosniff",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
		"Permissions-Policy":           "camera=(), microphone=(), geolocation=()",
	}
	cookies := map[string]int{}
	carries := func(t *testing.T, w *httptest.ResponseRecorder, api bool) {
		t.Helper()
		for k, v := range want {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s = %q, want %q", k, got, v)
			}
		}
		if api && w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", w.Header().Get("Cache-Control"))
		}
		for _, line := range w.Header().Values("Set-Cookie") {
			for _, attr := range []string{"Path=/", "HttpOnly", "Secure", "SameSite=Strict", "Max-Age="} {
				if !strings.Contains(line, "; "+attr) {
					t.Errorf("Set-Cookie %q lacks %s", line, attr)
				}
			}
			if !strings.HasPrefix(line, "__Host-") || strings.Contains(strings.ToLower(line), "domain=") {
				t.Errorf("Set-Cookie %q is not a __Host- cookie", line)
			}
		}
		for _, c := range w.Result().Cookies() {
			if c.Value != "" {
				cookies[c.Name] = c.MaxAge
			}
		}
	}
	for _, route := range Routes {
		t.Run(route.Pattern, func(t *testing.T) {
			api := strings.Contains(route.Pattern, " /v1/")
			mux, _ := server()
			w := serve(mux, request(route.Pattern))
			if w.Code >= 400 {
				t.Errorf("answered %d", w.Code)
			}
			carries(t, w, api)
			// A refusal carries them too.
			r := request(route.Pattern)
			r.Header.Set("X-Member-ID", "m")
			carries(t, serve(mux, r), true)
		})
	}
	if want := map[string]int{MemberCookie: 30 * 24 * 60 * 60, ChallengeCookie: 10 * 60}; !reflect.DeepEqual(cookies, want) {
		t.Errorf("the cookies set, with their lives in seconds, are %v; want %v", cookies, want)
	}
}

func TestTheDoorsRefusalsHaveTheirStatus(t *testing.T) {
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{door.ErrNotReady, 503, "not_ready"}, {door.ErrClosed, 503, "sign_in_closed"},
		{door.ErrBadAddress, 400, "bad_address"}, {door.ErrBadCode, 400, "bad_request"},
		{door.ErrTooMany, 429, "too_many_requests"}, {door.ErrBusy, 503, "busy"},
		{door.ErrCodeWrong, 400, "code_wrong"}, {door.ErrCodeSpent, 400, "code_spent"}, {door.ErrCodeGone, 400, "code_gone"},
		{door.ErrUnavailable, 503, "unavailable"}, {errPlanted, 503, "unavailable"},
	} {
		for _, path := range []string{CodePath, VerifyPath} {
			mux, d := server()
			d.err = c.err
			w := serve(mux, request(path))
			if w.Code != c.status || errorCode(w) != c.code || w.Header().Get("Set-Cookie") != "" {
				t.Errorf("%s for %v: %d %q, cookies %q; want %d %s and none", path, c.err, w.Code, w.Body.String(), w.Header().Values("Set-Cookie"), c.status, c.code)
			}
		}
	}
}

func TestASignedOutTokenClearsItsCookie(t *testing.T) {
	ask := func(h http.Handler, pattern, token string) *httptest.ResponseRecorder {
		r := request(pattern)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: MemberCookie, Value: token})
		}
		return serve(h, r)
	}
	var got door.Session
	d := &fakeDoor{}
	mine := memberRoute(d, &got)
	if w := ask(mine, "GET /mine", live); w.Code != http.StatusOK || got.Member != "m0001" || !got.SignedInAt.Equal(time.Unix(1, 0)) || w.Header().Get("Set-Cookie") != "" {
		t.Errorf("a live sign-in: %d, %+v", w.Code, got)
	}
	got = door.Session{}
	for _, token := range []string{"", "dead"} {
		if w := ask(mine, "GET /mine", token); w.Code != http.StatusUnauthorized || errorCode(w) != "signed_out" || !cleared(w, MemberCookie) {
			t.Errorf("a member route with the token %q: %d %q %v", token, w.Code, w.Body.String(), w.Header())
		}
	}
	d.err = door.ErrUnavailable
	if w := ask(mine, "GET /mine", live); w.Code != http.StatusServiceUnavailable || errorCode(w) != "unavailable" || set(w, MemberCookie) != nil {
		t.Errorf("a member route with the store down: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	if got != (door.Session{}) {
		t.Error("a refused request reached the handler")
	}
	// An instance that is not ready refuses a member route as it refuses the state, before
	// the token is read, and leaves the cookie.
	d = &fakeDoor{notReady: true}
	mine = memberRoute(d, &got)
	if w := ask(mine, "GET /mine", live); w.Code != http.StatusServiceUnavailable || errorCode(w) != "not_ready" || set(w, MemberCookie) != nil || d.checked != 0 || got != (door.Session{}) {
		t.Errorf("a member route before the instance is ready: %d %q %v, %d tokens checked", w.Code, w.Body.String(), w.Header(), d.checked)
	}

	mux, d := server()
	state := func(token, want string, clears bool) {
		t.Helper()
		w := ask(mux, StatePath, token)
		if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != want || cleared(w, MemberCookie) != clears {
			t.Errorf("the state with %q: %d %s, cleared %v; want %s, %v", token, w.Code, w.Body.String(), cleared(w, MemberCookie), want, clears)
		}
	}
	state("", `{"open":true,"signed_in":false}`, false)
	if d.checked != 0 {
		t.Error("a browser with no cookie was checked")
	}
	state(live, `{"open":true,"signed_in":true}`, false)
	state("dead", `{"open":true,"signed_in":false}`, true)
	// Sign-in that is not open leaves whoever is signed in as they are.
	d.closed = true
	state(live, `{"open":false,"signed_in":true}`, false)
	d.err = door.ErrUnavailable
	if w := ask(mux, StatePath, live); w.Code != http.StatusServiceUnavailable || errorCode(w) != "unavailable" || w.Header().Get("Set-Cookie") != "" {
		t.Errorf("the state with the store down: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
}

// real is the app's routes over the real service. codes gives each mail's code.
func real(t *testing.T) (h http.Handler, m *membertest.Store, codes chan string, ready *error) {
	t.Helper()
	m, codes, ready = membertest.New(), make(chan string, 100), new(error)
	s, err := door.New(m, func(_ context.Context, _, _, body string) error {
		codes <- strings.TrimSuffix(strings.Fields(body)[4], ".")
		return nil
	}, door.Settings{
		Origin: origin, Ready: func() error { return *ready }, Open: func() bool { return true }, Log: slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(context.Background()) })
	return serverOver(s), m, codes, ready
}

func post(pattern, body string, cookies ...*http.Cookie) *http.Request {
	r := request(pattern)
	r.Body = io.NopCloser(strings.NewReader(body))
	for _, c := range cookies {
		r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	return r
}

func TestTheSendAnswersAreTheSameOverHTTP(t *testing.T) {
	h, m, _, _ := real(t)
	m.Rows["known@example.test"] = "m0001"
	for range 5 {
		if w := serve(h, post(CodePath, `{"email":"used@example.test"}`)); w.Code != http.StatusAccepted {
			t.Fatalf("asking for a code: %d %s", w.Code, w.Body.String())
		}
	}
	// One browser asks for all of them, and hands back its challenge each time.
	var first http.Header
	var held []*http.Cookie
	seen := map[string]bool{}
	for _, email := range []string{"known@example.test", "unknown@example.test", "used@example.test", "used@example.test", "known@example.test"} {
		w := serve(h, post(CodePath, `{"email":"`+email+`"}`, held...))
		c := set(w, ChallengeCookie)
		if w.Code != http.StatusAccepted || w.Body.String() != "{\"status\":\"requested\"}\n" || c == nil {
			t.Fatalf("%s: %d %q %v", email, w.Code, w.Body.String(), w.Header())
		}
		if len(c.Value) != 26 || seen[c.Value] {
			t.Errorf("%s: the challenge %q is not new", email, c.Value)
		}
		seen[c.Value], held = true, []*http.Cookie{c}
		got := w.Header().Clone()
		got.Set("Set-Cookie", strings.ReplaceAll(strings.Join(got.Values("Set-Cookie"), "\n"), c.Value, "VALUE"))
		if first == nil {
			first = got
		}
		if !reflect.DeepEqual(got, first) {
			t.Errorf("%s: the headers are %v, and were %v for the first", email, got, first)
		}
	}
	if m.Calls != 0 {
		t.Errorf("asking for a code ran %d statements", m.Calls)
	}
}

// signIn signs a browser in through the routes, and returns its token's cookie, its
// challenge's and the code, with every answer on the way.
func signIn(t *testing.T, h http.Handler, codes chan string) (member, challenge *http.Cookie, code string, answers []*httptest.ResponseRecorder) {
	t.Helper()
	asked := serve(h, post(CodePath, `{"email":"alice@example.test"}`))
	if challenge = set(asked, ChallengeCookie); challenge == nil {
		t.Fatalf("no challenge: %d %s", asked.Code, asked.Body.String())
	}
	code = <-codes
	verified := serve(h, post(VerifyPath, `{"code":"`+code+`"}`, challenge))
	if member = set(verified, MemberCookie); member == nil || verified.Code != http.StatusOK || !cleared(verified, ChallengeCookie) {
		t.Fatalf("the code did not sign in: %d %s %v", verified.Code, verified.Body.String(), verified.Header())
	}
	return member, challenge, code, []*httptest.ResponseRecorder{asked, verified}
}

func TestNoTokenLeavesButInItsCookie(t *testing.T) {
	h, _, codes, _ := real(t)
	member, challenge, code, answers := signIn(t, h, codes)
	r := request(StatePath)
	r.AddCookie(&http.Cookie{Name: MemberCookie, Value: member.Value})
	state := serve(h, r)
	if !strings.Contains(state.Body.String(), `"signed_in":true`) {
		t.Fatalf("the state after signing in: %d %s", state.Code, state.Body.String())
	}
	answers = append(answers, state, serve(h, post(SignOutPath, `{}`, member)), serve(h, post(VerifyPath, `{"code":"`+code+`"}`, challenge)))
	parts := strings.Split(member.Value, ".")
	for i, w := range answers {
		for _, secret := range append([]string{member.Value, challenge.Value, code}, parts...) {
			if strings.Contains(w.Body.String(), secret) {
				t.Errorf("answer %d's body holds %q", i, secret)
			}
			for name, values := range w.Header() {
				if name != "Set-Cookie" && strings.Contains(strings.Join(values, "\n"), secret) {
					t.Errorf("answer %d's header %s holds %q", i, name, secret)
				}
			}
		}
		if w.Header().Get("Location") != "" {
			t.Errorf("answer %d sends the browser elsewhere", i)
		}
		if c := set(w, MemberCookie); c != nil && c.Value != "" && i != 1 {
			t.Errorf("answer %d sets the token again", i)
		}
	}
}

func TestSigningOutNeedsNothing(t *testing.T) {
	h, m, codes, ready := real(t)
	member, _, _, _ := signIn(t, h, codes)
	out := func(name string, cookies ...*http.Cookie) {
		t.Helper()
		before := m.Calls
		w := serve(h, post(SignOutPath, `{}`, cookies...))
		if w.Code != http.StatusNoContent || w.Body.Len() != 0 || !cleared(w, MemberCookie) {
			t.Errorf("%s: %d %q %v", name, w.Code, w.Body.String(), w.Header())
		}
		if m.Calls != before {
			t.Errorf("%s: signing out asked the store", name)
		}
	}
	out("a live token", member)
	out("no token")
	out("an unreadable token", &http.Cookie{Name: MemberCookie, Value: "x"})
	expired := strings.Split(member.Value, ".")
	out("a token that is no longer good", &http.Cookie{Name: MemberCookie, Value: expired[0] + "." + expired[1] + ".AAAA"})
	m.Err = errPlanted
	out("the store failing", member)
	*ready = errPlanted
	out("an instance that is not ready", member)
}
