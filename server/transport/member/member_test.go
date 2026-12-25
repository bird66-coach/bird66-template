package member

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/federation"
	door "mentor.example/server/identity/member"
	"mentor.example/server/identity/member/membertest"
	"mentor.example/server/identity/passkey/passkeytest"
	"mentor.example/server/identity/provider"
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
	pass     error // what every passkey call returns
	closed   bool
	notReady bool

	who door.Session // whose passkey the last call was to add

	provider error // what every call to the operator's provider returns
	name     string
	fresh    bool // whether the last begin asked for a new sign-in

	full     bool // nobody new may sign up
	sheet    app.Sheet
	front    error // what every call of the front door returns
	pressed  string
	declined int
	notice   app.Notice
	noNotice bool
}

func (f *fakeDoor) Ready() error {
	f.reached++
	if f.notReady {
		return door.ErrNotReady
	}
	return nil
}
func (f *fakeDoor) Open() bool       { f.reached++; return !f.closed }
func (f *fakeDoor) SignUpOpen() bool { return !f.full }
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
func (f *fakeDoor) BeginPasskey(_ context.Context, se door.Session) (json.RawMessage, string, error) {
	f.reached++
	f.who = se
	return json.RawMessage(`{"publicKey":{"of":"adding"}}`), "ceremony-one", f.pass
}
func (f *fakeDoor) FinishPasskey(_ context.Context, se door.Session, ceremony string, answer []byte) error {
	f.reached++
	f.who = se
	return f.pass
}
func (f *fakeDoor) BeginPasskeySignIn(string) (json.RawMessage, string, error) {
	f.reached++
	return json.RawMessage(`{"publicKey":{"of":"signing in"}}`), "ceremony-two", f.pass
}
func (f *fakeDoor) FinishPasskeySignIn(context.Context, string, []byte) (string, error) {
	f.reached++
	return live, f.pass
}

func (f *fakeDoor) SignInByHost(context.Context, door.HostIdentity, string, string) (string, error) {
	f.reached++
	return live, f.err
}

// The same stand-in is the platforms' door and the provider's.
func (f *fakeDoor) Discovery() []byte { f.reached++; return []byte(`{}`) }
func (f *fakeDoor) KeySet(*http.Request) (provider.Answer, error) {
	f.reached++
	return provider.Answer{Status: 200, Body: []byte(`{}`)}, f.err
}
func (f *fakeDoor) Authorize(*http.Request, string) (provider.Begun, error) {
	f.reached++
	return provider.Begun{Location: provider.ContinuePath, Browser: "browser-one"}, f.err
}
func (f *fakeDoor) Token(*http.Request, url.Values) provider.Answer {
	f.reached++
	return provider.Answer{Status: 200, Body: []byte(`{}`)}
}
func (f *fakeDoor) Userinfo(*http.Request) provider.Answer {
	f.reached++
	return provider.Answer{Status: 200, Body: []byte(`{}`)}
}
func (f *fakeDoor) Waiting(context.Context, string, *door.Session) (provider.Waiting, error) {
	f.reached++
	return provider.Waiting{}, f.err
}
func (f *fakeDoor) Continue(context.Context, string, string, door.Session, bool) (string, error) {
	f.reached++
	return "https://members.example.com/return", f.err
}
func (f *fakeDoor) Cancel(string, string) (string, error) {
	f.reached++
	return "https://members.example.com/return", f.err
}
func (f *fakeDoor) AsksNewSignIn(browser string) bool { return browser == "asks again" }
func (f *fakeDoor) Begin(_ context.Context, _ string, fresh bool) (string, string, error) {
	f.reached++
	f.fresh = fresh
	return "https://login.example.org/authorize", "attempt-one", f.provider
}
func (f *fakeDoor) Next(_ context.Context, id app.MemberID) (app.Sheet, error) {
	f.reached++
	f.who.Member = id
	return f.sheet, f.front
}
func (f *fakeDoor) Press(_ context.Context, id app.MemberID, step app.Step, version string) (app.Sheet, error) {
	f.reached++
	f.who.Member, f.pressed = id, string(step)+" "+version
	return f.sheet, f.front
}
func (f *fakeDoor) Decline(id app.MemberID) { f.reached++; f.who.Member = id; f.declined++ }
func (f *fakeDoor) Finish(context.Context, string, string, string) (federation.Person, error) {
	f.reached++
	return federation.Person{Issuer: "https://login.example.org", Subject: "person-1"}, f.provider
}

var site = fstest.MapFS{
	"app/index.html":      {Data: []byte("<!doctype html><title>App</title>")},
	"assets/a.js":         {Data: []byte("x")},
	"licences/bundled.md": {Data: []byte("x")},
}

func serverOver(d memberDoor) *http.ServeMux {
	f, ok := d.(*fakeDoor)
	if !ok {
		f = &fakeDoor{}
	}
	mux := http.NewServeMux()
	Register(mux, Settings{
		Host: host, Origin: origin, Door: d, Site: site, Log: slog.New(slog.DiscardHandler),
		Platforms: f, Provider: f, ProviderName: func() string { return f.name },
		FrontDoor: f, Notice: func() (app.Notice, bool) { return f.notice, !f.noNotice },
	})
	return mux
}

func server() (*http.ServeMux, *fakeDoor) {
	d := &fakeDoor{}
	return serverOver(d), d
}

// audienceOf is the audience of a listed route, or none.
func audienceOf(pattern string) Audience {
	for _, r := range Routes {
		if r.Pattern == pattern {
			return r.Audience
		}
	}
	return 0
}

// request builds a well-formed request for a route: on the app's host, with its origin and
// a JSON body for a POST, and a live sign-in for a route that serves a member.
func request(pattern string) *http.Request {
	method, p, _ := strings.Cut(pattern, " ")
	p = strings.ReplaceAll(p, "{$}", "")
	if strings.HasPrefix(p, "/licences/") {
		p = strings.ReplaceAll(p, "{file}", "bundled.md")
	}
	p = strings.ReplaceAll(p, "{file}", "a.js")
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader(`{"email":"alice@example.test","code":"123456","step":"terms","version":"v1"}`)
	}
	r := httptest.NewRequest(method, origin+p, body)
	if method == http.MethodPost {
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
	}
	if pattern == TokenPath {
		r = httptest.NewRequest(method, origin+p, strings.NewReader("grant_type=authorization_code"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if audienceOf(pattern) == Member {
		r.AddCookie(&http.Cookie{Name: MemberCookie, Value: live})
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

// memberRoute is a route of the test's own with the member audience. It says whom the guard
// let in.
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
	if len(Routes) != 27 {
		t.Fatalf("%d routes, want twenty-seven", len(Routes))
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
		want := Door
		switch {
		case strings.Contains(route.Pattern, " /v1/member/passkey/"), route.Pattern == "POST /v1/continue",
			strings.Contains(route.Pattern, " /v1/front-door"):
			want = Member
		case strings.Contains(route.Pattern, " /oidc/"), strings.Contains(route.Pattern, " /.well-known/"):
			want = Platform
		}
		if route.Audience != want {
			t.Errorf("%s has the audience %d, want %d", route.Pattern, route.Audience, want)
		}
		if takesAnswer := strings.HasSuffix(route.Pattern, "/passkey/finish"); (route.Body == 64<<10) != takesAnswer || (route.Body == 4<<10) == takesAnswer {
			t.Errorf("%s reads %d bytes of a body", route.Pattern, route.Body)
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
			if route.Audience == Platform {
				continue // it reads no sign-in: TestThePlatformAudience
			}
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
		if !strings.HasPrefix(route.Pattern, "POST ") || route.Audience == Platform {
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
		if route.Pattern == SignOutPath || strings.HasSuffix(route.Pattern, "/begin") {
			continue // it reads no body
		}
		asked := 0
		if route.Audience == Member {
			asked = 1 // the guard asks whether the instance is ready
		}
		for name, body := range map[string]string{
			"no JSON":  "email=alice",
			"too long": `{"email":"alice@example.test","code":"123456","x":"` + strings.Repeat("x", int(route.Body)) + `"}`,
		} {
			mux, d := server()
			r := request(route.Pattern)
			r.Body = io.NopCloser(strings.NewReader(body))
			if w := serve(mux, r); w.Code != http.StatusBadRequest || errorCode(w) != "bad_request" || d.reached != asked {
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
		"Permissions-Policy":           "publickey-credentials-create=(self), publickey-credentials-get=(self), camera=(), microphone=(), geolocation=()",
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
	if want := map[string]int{MemberCookie: 30 * 24 * 60 * 60, ChallengeCookie: 10 * 60, ContinueCookie: 10 * 60, ProviderCookie: 10 * 60}; !reflect.DeepEqual(cookies, want) {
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
		{door.ErrSignUpClosed, 503, "sign_up_closed"},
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
	state("", `{"open":true,"provider":"","sign_up":true,"signed_in":false}`, false)
	if d.checked != 0 {
		t.Error("a browser with no cookie was checked")
	}
	state(live, `{"open":true,"provider":"","sign_up":true,"signed_in":true}`, false)
	state("dead", `{"open":true,"provider":"","sign_up":true,"signed_in":false}`, true)
	// Whether somebody new may sign up is one yes or no, with nothing of why.
	d.full = true
	// Sign-in that is not open leaves whoever is signed in as they are.
	d.closed = true
	state(live, `{"open":false,"provider":"","sign_up":false,"signed_in":true}`, false)
	// A provider people may sign in through is named, whether email is open or not.
	d.name = "Oakfield Login"
	state("", `{"open":false,"provider":"Oakfield Login","sign_up":false,"signed_in":false}`, false)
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
		Origin: origin, RPID: host, Ready: func() error { return *ready }, Open: func() bool { return true }, SignUpOpen: func() bool { return true }, Log: slog.New(slog.DiscardHandler),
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
	r.Header.Del("Cookie") // the caller says which there are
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
	pass := passkeytest.New(t, host, origin)
	added := addPasskey(t, h, pass, member)
	usingBegin, using := usePasskey(t, h, pass)
	again := set(using, MemberCookie)
	if using.Code != http.StatusOK || again == nil || again.Value == "" {
		t.Fatalf("the passkey did not sign in: %d %s", using.Code, using.Body.String())
	}
	answers = append(append(answers, added...), usingBegin, using)
	parts := append(strings.Split(member.Value, "."), append(strings.Split(again.Value, "."), again.Value)...)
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
		if c := set(w, MemberCookie); c != nil && c.Value != "" && i != 1 && w != using {
			t.Errorf("answer %d sets the token again", i)
		}
	}
}

// begun reads a begin's answer.
func begun(t *testing.T, w *httptest.ResponseRecorder) (ceremony string, options json.RawMessage) {
	t.Helper()
	var body struct {
		Ceremony string          `json:"ceremony"`
		Options  json.RawMessage `json:"options"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK || body.Ceremony == "" || len(body.Options) == 0 {
		t.Fatalf("a begin answered %d %s", w.Code, w.Body.String())
	}
	return body.Ceremony, body.Options
}

func finishing(ceremony string, credential []byte) string {
	return `{"ceremony":"` + ceremony + `","credential":` + string(credential) + `}`
}

// addPasskey adds a passkey for whoever the cookie signs in, and returns both answers.
func addPasskey(t *testing.T, h http.Handler, a *passkeytest.Authenticator, member *http.Cookie) []*httptest.ResponseRecorder {
	t.Helper()
	first := serve(h, post(PasskeyBeginPath, `{}`, member))
	ceremony, options := begun(t, first)
	second := serve(h, post(PasskeyFinishPath, finishing(ceremony, a.Create(t, options)), member))
	if second.Code != http.StatusOK || second.Body.String() != "{\"status\":\"added\"}\n" {
		t.Fatalf("adding a passkey: %d %s", second.Code, second.Body.String())
	}
	return []*httptest.ResponseRecorder{first, second}
}

// usePasskey signs in with a passkey, and returns both answers.
func usePasskey(t *testing.T, h http.Handler, a *passkeytest.Authenticator) (first, second *httptest.ResponseRecorder) {
	t.Helper()
	first = serve(h, post(PasskeySignInBeginPath, `{}`))
	ceremony, options := begun(t, first)
	return first, serve(h, post(PasskeySignInFinishPath, finishing(ceremony, a.Get(t, options))))
}

func TestThePasskeyRoutes(t *testing.T) {
	all := []string{PasskeyBeginPath, PasskeyFinishPath, PasskeySignInBeginPath, PasskeySignInFinishPath}

	// Each of the door's errors has its answer, on every route, and only a sign-in that is
	// over takes the cookie with it.
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{door.ErrPasskeyStale, 403, "passkey_stale"}, {door.ErrPasskeyFull, 409, "passkey_full"},
		{door.ErrPasskeyFailed, 400, "passkey_failed"}, {door.ErrPasskeyRefused, 401, "passkey_refused"},
		{door.ErrTooMany, 429, "too_many_requests"}, {door.ErrBusy, 503, "busy"},
		{door.ErrUnavailable, 503, "unavailable"}, {errPlanted, 503, "unavailable"}, {door.ErrSignedOut, 401, "signed_out"},
	} {
		for _, path := range all {
			mux, d := server()
			d.pass = c.err
			w := serve(mux, request(path))
			if w.Code != c.status || errorCode(w) != c.code {
				t.Errorf("%s for %v: %d %q, want %d %s", path, c.err, w.Code, w.Body.String(), c.status, c.code)
			}
			if gone := cleared(w, MemberCookie); gone != (c.err == door.ErrSignedOut && audienceOf(path) == Member) || (!gone && w.Header().Get("Set-Cookie") != "") {
				t.Errorf("%s for %v sets %q", path, c.err, w.Header().Values("Set-Cookie"))
			}
		}
	}
	for _, path := range all {
		mux, d := server()
		d.notReady = true
		if w := serve(mux, request(path)); audienceOf(path) == Member && (w.Code != 503 || errorCode(w) != "not_ready") {
			t.Errorf("%s before the instance is ready: %d %s", path, w.Code, w.Body.String())
		}
	}

	// Adding is a signed-in member's, and is done for whom the token names. Signing in
	// needs no token.
	for _, path := range all {
		mux, d := server()
		signedOut := serve(mux, post(path, `{}`))
		if member := audienceOf(path) == Member; member && (signedOut.Code != 401 || errorCode(signedOut) != "signed_out" || !cleared(signedOut, MemberCookie) || d.who.Member != "") {
			t.Errorf("%s with no sign-in: %d %s", path, signedOut.Code, signedOut.Body.String())
		} else if !member && signedOut.Code != 200 {
			t.Errorf("%s with no sign-in: %d %s", path, signedOut.Code, signedOut.Body.String())
		}
		w := serve(mux, request(path))
		if w.Code != 200 || (audienceOf(path) == Member && d.who.Member != "m0001") {
			t.Errorf("%s: %d %s, for %+v", path, w.Code, w.Body.String(), d.who)
		}
		if strings.HasSuffix(path, "/begin") && len(w.Header().Values("Set-Cookie")) != 0 {
			t.Errorf("%s sets %q", path, w.Header().Values("Set-Cookie"))
		}
	}

	// A passkey's answer is longer than any other body, and has a bound of its own.
	const frame = len(`{"credential":""}`)
	for _, path := range []string{PasskeyFinishPath, PasskeySignInFinishPath, VerifyPath, CodePath} {
		mux, _ := server()
		small := path == VerifyPath || path == CodePath // 4.2's routes keep their 4 KiB
		for _, c := range []struct {
			size int
			ok   bool
		}{{5 << 10, !small}, {6 << 10, !small}, {64<<10 - frame, !small}, {64<<10 - frame + 1, false}} {
			// The body is the frame and the credential: at 64 KiB it is read, and one byte
			// over it is not.
			r := request(path)
			r.Body = io.NopCloser(strings.NewReader(`{"credential":"` + strings.Repeat("x", c.size) + `"}`))
			if w := serve(mux, r); (w.Code == 200) != c.ok || (!c.ok && errorCode(w) != "bad_request") {
				t.Errorf("%s with %d bytes: %d %s", path, c.size, w.Code, w.Body.String())
			}
		}
	}

	// The whole way, over the real door.
	h, m, codes, ready := real(t)
	member, _, _, _ := signIn(t, h, codes)
	pass := passkeytest.New(t, host, origin)
	addPasskey(t, h, pass, member)
	if _, w := usePasskey(t, h, pass); w.Code != 200 || w.Body.String() != "{\"status\":\"signed_in\"}\n" || set(w, MemberCookie) == nil {
		t.Errorf("signing in with the passkey: %d %s %v", w.Code, w.Body.String(), w.Header())
	} else if c := set(w, MemberCookie); !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.MaxAge != int(door.TokenLifetime.Seconds()) {
		t.Errorf("the cookie is %+v", c)
	}
	// Whatever is wrong with a passkey, the answer is one and the same.
	var refused []string
	unknown := passkeytest.New(t, host, origin)
	unknown.UserHandle = pass.UserHandle
	nobody := passkeytest.New(t, host, origin)
	nobody.UserHandle = []byte(strings.Repeat("a", 26))
	elsewhere := *pass
	elsewhere.Origin = "https://elsewhere.example.test"
	for _, a := range []*passkeytest.Authenticator{unknown, nobody, &elsewhere} {
		_, w := usePasskey(t, h, a)
		refused = append(refused, strconv.Itoa(w.Code)+w.Body.String())
	}
	refused = append(refused, func() string {
		w := serve(h, post(PasskeySignInFinishPath, `{"ceremony":"none","credential":{}}`))
		return strconv.Itoa(w.Code) + w.Body.String()
	}())
	for i, got := range refused {
		if got != "401{\"error\":\"passkey_refused\"}\n" {
			t.Errorf("refusal %d is %s", i, got)
		}
	}
	// A body that is not the route's is refused before the door is asked.
	for path, cookies := range map[string][]*http.Cookie{PasskeyFinishPath: {member}, PasskeySignInFinishPath: nil} {
		if w := serve(h, post(path, `{`, cookies...)); w.Code != 400 || errorCode(w) != "bad_request" {
			t.Errorf("%s with half a body: %d %s", path, w.Code, w.Body.String())
		}
	}
	// The member's row is gone between a begin and its finish: signed out, on every page.
	first := serve(h, post(PasskeyBeginPath, `{}`, member))
	ceremony, options := begun(t, first)
	m.Set(func(s *membertest.Store) { clear(s.Rows) })
	if w := serve(h, post(PasskeyFinishPath, finishing(ceremony, passkeytest.New(t, host, origin).Create(t, options)), member)); w.Code != 401 || errorCode(w) != "signed_out" || !cleared(w, MemberCookie) {
		t.Errorf("adding for a member who is gone: %d %s %v", w.Code, w.Body.String(), w.Header())
	}
	*ready = errPlanted
	for _, path := range all {
		if w := serve(h, post(path, `{"ceremony":"x","credential":{}}`, member)); w.Code != 503 || errorCode(w) != "not_ready" || w.Header().Get("Set-Cookie") != "" {
			t.Errorf("%s before the instance is ready: %d %s", path, w.Code, w.Body.String())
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
