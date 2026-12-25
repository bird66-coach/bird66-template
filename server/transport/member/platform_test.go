package member

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"mentor.example/server/identity/federation"
	door "mentor.example/server/identity/member"
	"mentor.example/server/identity/member/membertest"
	"mentor.example/server/identity/provider"
)

const (
	verifier  = "a-verifier-of-forty-three-characters-or-more-1"
	back      = "https://members.example.com/return"
	elsewhere = "https://other.example.org/cb"
)

// platforms is the app's routes over the real services, with two platforms by hand.
type platforms struct {
	http.Handler
	t      *testing.T
	store  *membertest.Store
	codes  chan string
	ready  error
	served []provider.Platform
	ahead  time.Duration
	log    bytes.Buffer
	d      *fakeDoor
}

func hashOf(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }

func newPlatforms(t *testing.T) *platforms {
	t.Helper()
	p := &platforms{t: t, store: membertest.New(), codes: make(chan string, 100), d: &fakeDoor{}, served: []provider.Platform{
		{ClientID: strings.Repeat("a", 26), Name: "Oakfield Community", SecretSHA256: hashOf("secret-a"), RedirectURIs: []string{back}, Open: true},
		{ClientID: strings.Repeat("b", 26), Name: "Willow Circle", SecretSHA256: hashOf("secret-b"), RedirectURIs: []string{elsewhere}, Open: true},
	}}
	log := slog.New(slog.NewTextHandler(&p.log, nil))
	was := slog.Default()
	slog.SetDefault(slog.New(slog.DiscardHandler)) // the library's own lines, as cmd/instance does
	t.Cleanup(func() { slog.SetDefault(was) })
	ready, now := func() error { return p.ready }, func() time.Time { return time.Now().Add(p.ahead) }
	s, err := door.New(p.store, func(_ context.Context, _, _, body string) error {
		p.codes <- strings.TrimSuffix(strings.Fields(body)[4], ".")
		return nil
	}, door.Settings{Origin: origin, RPID: host, Ready: ready, Open: func() bool { return true }, SignUpOpen: func() bool { return true }, Log: log, Now: now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(context.Background()) })
	of, err := provider.New(p.store, provider.NewKeys(p.store, log, now), provider.Settings{
		Origin: origin, Ready: ready, Platforms: func() []provider.Platform { return p.served }, Subject: membertest.Subject, Log: log, Now: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, Settings{Host: host, Origin: origin, Door: s, Site: site, Log: log, Platforms: of, Provider: p.d, ProviderName: func() string { return "" }})
	p.Handler = mux
	return p
}

// asks is the address a platform sends a browser to.
func asks(client, address string, change url.Values) string {
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"client_id": {strings.Repeat(client, 26)}, "redirect_uri": {address}, "response_type": {"code"}, "scope": {"openid email"},
		"state": {"the-state"}, "nonce": {"n"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"},
	}
	for k, v := range change {
		q[k] = v
	}
	return origin + provider.AuthorizePath + "?" + q.Encode()
}

// begin is a browser sent here by a platform. It returns the cookie it leaves with.
func (p *platforms) begin(client, address string, change url.Values) *http.Cookie {
	p.t.Helper()
	w := serve(p, httptest.NewRequest("GET", asks(client, address, change), nil))
	c := set(w, ContinueCookie)
	if w.Code != http.StatusFound || w.Header().Get("Location") != "/continue" || c == nil || w.Header().Get("Cache-Control") != "no-store" {
		p.t.Fatalf("a good request: %d %v", w.Code, w.Header())
	}
	if len(c.Value) != 26 || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.MaxAge != 600 {
		p.t.Errorf("the cookie is %+v", c)
	}
	return c
}

func (p *platforms) waiting(cookies ...*http.Cookie) map[string]any {
	p.t.Helper()
	r := httptest.NewRequest("GET", origin+"/v1/continue", nil)
	for _, c := range cookies {
		r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}
	w := serve(p, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 {
		p.t.Fatalf("what waits: %d %s", w.Code, w.Body.String())
	}
	return out
}

func (p *platforms) signIn() *http.Cookie {
	member, _, _, _ := signIn(p.t, p, p.codes)
	return member
}

func location(w *httptest.ResponseRecorder) string {
	var out struct {
		Location string `json:"location"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out.Location
}

func TestTheContinueRoutes(t *testing.T) {
	p := newPlatforms(t)
	nothing := map[string]any{"waiting": false}
	if got := p.waiting(); !reflect.DeepEqual(got, nothing) {
		t.Errorf("with no cookie: %v", got)
	}
	if got := p.waiting(&http.Cookie{Name: ContinueCookie, Value: "x"}); !reflect.DeepEqual(got, nothing) {
		t.Errorf("with an unknown one: %v", got)
	}
	held := p.begin("a", back, nil)
	got := p.waiting(held)
	id, _ := got["request"].(string)
	want := map[string]any{"waiting": true, "request": id, "platform": "Oakfield Community", "open": true, "signed_in": false, "again": false, "asks_email": true, "has_email": false}
	if !reflect.DeepEqual(got, want) || len(id) != 26 || id == held.Value {
		t.Errorf("before signing in: %v", got)
	}
	// What the browser holds is in no address and no body.
	if strings.Contains(asks("a", back, nil), held.Value) || got["request"] == held.Value {
		t.Error("the cookie's value is elsewhere")
	}
	member := p.signIn()
	want["signed_in"], want["has_email"] = true, true
	if got := p.waiting(held, member); !reflect.DeepEqual(got, want) {
		t.Errorf("signed in: %v", got)
	}

	press := func(path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		return serve(p, post(path, body, cookies...))
	}
	refused := func(name string, w *httptest.ResponseRecorder, status int, code string) {
		t.Helper()
		if w.Code != status || errorCode(w) != code || location(w) != "" || set(w, ContinueCookie) != nil {
			t.Errorf("%s: %d %s %v, want %d %s", name, w.Code, w.Body.String(), w.Header(), status, code)
		}
	}
	yes := func(id string) string { return `{"request":"` + id + `","share_email":true}` }
	refused("with no sign-in", press(ContinuePath, yes(id), held), 401, "signed_out")
	refused("half a body", press(ContinuePath, `{`, held, member), 400, "bad_request")
	refused("a yes to nothing", press(ContinuePath, yes(id), member), 400, "continue_gone")
	refused("a yes to another request", press(ContinuePath, yes(strings.Repeat("a", 26)), held, member), 400, "continue_gone")
	refused("a no to another request", press(CancelPath, yes(strings.Repeat("a", 26)), held), 400, "continue_gone")
	refused("half a no", press(CancelPath, `{`, held), 400, "bad_request")
	w := press(ContinuePath, yes(id), held, member)
	if at := location(w); w.Code != 200 || !strings.HasPrefix(at, back+"?") || !strings.Contains(at, "code=") || !strings.Contains(at, "state=the-state") || !cleared(w, ContinueCookie) || set(w, MemberCookie) != nil {
		t.Errorf("a yes: %d %s %v", w.Code, w.Body.String(), w.Header())
	}
	refused("a second yes", press(ContinuePath, yes(id), held, member), 400, "continue_gone")
	refused("a no after it", press(CancelPath, yes(id), held, member), 400, "continue_gone")

	// Another platform begins in another tab while the first screen is open.
	first := p.begin("a", back, nil)
	firstID := p.waiting(first)["request"].(string)
	second := p.begin("b", elsewhere, nil)
	refused("the first screen's yes", press(ContinuePath, yes(firstID), second, member), 400, "continue_gone")
	refused("the first screen's no", press(CancelPath, yes(firstID), second), 400, "continue_gone")
	secondID := p.waiting(second)["request"].(string)
	w = press(CancelPath, yes(secondID), second) // nobody need be signed in
	if at := location(w); w.Code != 200 || !strings.HasPrefix(at, elsewhere+"?") || !strings.Contains(at, "error=access_denied") || strings.Contains(at, "code=") || !cleared(w, ContinueCookie) {
		t.Errorf("a no: %d %s", w.Code, w.Body.String())
	}

	// The operator withdraws the address, or the platform, or its record.
	served := p.served
	withdraw := func(name, code string, status int, change func(p *provider.Platform) bool) {
		t.Helper()
		for _, path := range []string{ContinuePath, CancelPath} {
			held := p.begin("a", back, nil)
			id := p.waiting(held)["request"].(string)
			now := []provider.Platform{served[0], served[1]}
			if !change(&now[0]) {
				now = now[1:]
			}
			p.served = now
			w := press(path, yes(id), held, member)
			if path == CancelPath && code == "platform_closed" {
				if location(w) == "" {
					t.Errorf("%s, a no: %d %s", name, w.Code, w.Body.String())
				}
			} else {
				refused(name+", "+path, w, status, code)
			}
			p.served = served
		}
	}
	withdraw("the address withdrawn", "continue_gone", 400, func(p *provider.Platform) bool { p.RedirectURIs = []string{back + "/2"}; return true })
	withdraw("the platform withdrawn", "continue_gone", 400, func(*provider.Platform) bool { return false })
	withdraw("its record withdrawn", "platform_closed", 409, func(p *provider.Platform) bool { p.Open = false; return true })

	held = p.begin("a", back, url.Values{"scope": {"openid"}})
	id = p.waiting(held, member)["request"].(string)
	refused("an address nobody asked for", press(ContinuePath, yes(id), held, member), 400, "bad_request")
	p.ahead += 2 * time.Second
	held = p.begin("a", back, url.Values{"prompt": {"login"}})
	got = p.waiting(held, member)
	refused("an old sign-in", press(ContinuePath, yes(got["request"].(string)), held, member), 403, "sign_in_again")
	if got["again"] != true {
		t.Errorf("a new sign-in asked for: %v", got)
	}
	p.store.Set(func(s *membertest.Store) { s.ErrOf = errPlanted })
	held = p.begin("a", back, nil)
	id = p.waiting(held)["request"].(string)
	refused("the database failing", press(ContinuePath, yes(id), held, member), 503, "unavailable")
	p.store.Set(func(s *membertest.Store) { s.ErrOf = nil })
	p.ready = errPlanted
	refused("an instance that is not ready", press(ContinuePath, yes(id), held, member), 503, "not_ready")
	if w := serve(p, request(WaitingPath)); w.Code != 503 || errorCode(w) != "not_ready" {
		t.Errorf("what waits, before the instance is ready: %d %s", w.Code, w.Body.String())
	}
	for _, private := range []string{"code=", "alice", member.Value, held.Value, "the-state", id} {
		if strings.Contains(p.log.String(), private) {
			t.Errorf("the log holds %q", private)
		}
	}
	for _, code := range []string{"continue_gone", "platform_closed", "sign_in_again", "bad_request", "unavailable"} {
		if !strings.Contains(p.log.String(), `msg="platform sign-in refused" reason=`+code) {
			t.Errorf("the log has no refusal for %s", code)
		}
	}
}

func TestTheProviderRoutes(t *testing.T) {
	mux, d := server()
	w := serve(mux, post(ProviderBeginPath, `{}`))
	c := set(w, ProviderCookie)
	if w.Code != 200 || location(w) != "https://login.example.org/authorize" || c == nil || d.fresh {
		t.Fatalf("a begin: %d %s, fresh %v", w.Code, w.Body.String(), d.fresh)
	}
	if c.Value != "attempt-one" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.MaxAge != 600 {
		t.Errorf("the cookie is %+v", c)
	}
	serve(mux, post(ProviderBeginPath, `{}`, &http.Cookie{Name: ContinueCookie, Value: "asks again"}))
	if !d.fresh {
		t.Error("a waiting request that asks for a new sign-in does not reach the provider")
	}
	w = serve(mux, post(ProviderFinishPath, `{"code":"c","state":"s"}`, c))
	if m := set(w, MemberCookie); w.Code != 200 || w.Body.String() != "{\"status\":\"signed_in\"}\n" || m == nil || m.MaxAge != int(door.TokenLifetime.Seconds()) || !cleared(w, ProviderCookie) {
		t.Errorf("a finish: %d %s %v", w.Code, w.Body.String(), w.Header())
	}
	if w := serve(mux, post(ProviderFinishPath, `{`, c)); w.Code != 400 || errorCode(w) != "bad_request" {
		t.Errorf("half a body: %d %s", w.Code, w.Body.String())
	}
	for _, c := range []struct {
		err    error
		status int
		code   string
	}{
		{federation.ErrNotReady, 503, "not_ready"}, {federation.ErrTooMany, 429, "too_many_requests"}, {federation.ErrClosed, 409, "provider_closed"},
		{federation.ErrUnavailable, 503, "provider_unavailable"}, {federation.ErrBusy, 503, "busy"}, {federation.ErrRefused, 400, "provider_refused"},
	} {
		for _, path := range []string{ProviderBeginPath, ProviderFinishPath} {
			mux, d := server()
			d.provider = c.err
			if w := serve(mux, request(path)); w.Code != c.status || errorCode(w) != c.code || w.Header().Get("Set-Cookie") != "" {
				t.Errorf("%s for %v: %d %s %v", path, c.err, w.Code, w.Body.String(), w.Header())
			}
		}
	}
	for err, want := range map[error]string{door.ErrTaken: "409 provider_taken", door.ErrTooMany: "429 too_many_requests", door.ErrUnavailable: "503 unavailable"} {
		mux, d := server()
		d.err = err
		w := serve(mux, request(ProviderFinishPath))
		if got := http.StatusText(w.Code); !strings.HasPrefix(want, strings.TrimSpace(w.Result().Status[:3])) || !strings.HasSuffix(want, errorCode(w)) || w.Header().Get("Set-Cookie") != "" {
			t.Errorf("%v: %d %s %s", err, w.Code, got, w.Body.String())
		}
	}
	// Over the real door: the person is linked by the issuer and the subject, in that order.
	p := newPlatforms(t)
	if w := serve(p, post(ProviderFinishPath, `{"code":"c","state":"s"}`)); w.Code != 200 || set(w, MemberCookie) == nil {
		t.Fatalf("over the real door: %d %s", w.Code, w.Body.String())
	}
	if p.store.Linked("https://login.example.org", "person-1") == "" {
		t.Error("nobody is linked to the person the provider named")
	}
}

func TestThePlatformAudience(t *testing.T) {
	// The discovery document and the library name the same addresses as the routes.
	for pattern, path := range map[string]string{
		ContinuePagePath: provider.ContinuePath, ReturnPagePath: ReturnPath, DiscoveryPath: provider.DiscoveryPath, KeysPath: provider.KeysPath,
		AuthorizePath: provider.AuthorizePath, TokenPath: provider.TokenPath, UserinfoPath: provider.UserinfoPath,
	} {
		if _, at, _ := strings.Cut(pattern, " "); at != path {
			t.Errorf("the route is %s and the address given is %s", at, path)
		}
	}
	five := map[string]bool{DiscoveryPath: true, KeysPath: true, AuthorizePath: true, TokenPath: true, UserinfoPath: true}
	for _, route := range Routes {
		if five[route.Pattern] != (route.Audience == Platform) {
			t.Errorf("%s has the audience %d", route.Pattern, route.Audience)
		}
		// From a platform's server: Authorization, no origin, and a form on a POST.
		mux, d := server()
		r := request(route.Pattern)
		r.Header.Del("Origin")
		r.Header.Set("Authorization", "Bearer x")
		if w := serve(mux, r); five[route.Pattern] != (w.Code < 400) || five[route.Pattern] != (d.reached > 0) {
			t.Errorf("%s from a platform's server: %d %s", route.Pattern, w.Code, w.Body.String())
		}
		if !five[route.Pattern] {
			continue
		}
		// No sign-in of any kind changes anything on its routes.
		plain := serve(mux, request(route.Pattern))
		r = request(route.Pattern)
		r.AddCookie(&http.Cookie{Name: MemberCookie, Value: "dead"})
		r.AddCookie(&http.Cookie{Name: "__Host-console-session", Value: "s"})
		r.Header.Set("X-Member-ID", "m0001")
		with := serve(mux, r)
		if with.Code != plain.Code || with.Body.String() != plain.Body.String() || !reflect.DeepEqual(with.Header(), plain.Header()) || d.checked != 0 {
			t.Errorf("%s with a member's cookie: %d %v, and without %d %v; %d tokens checked", route.Pattern, with.Code, with.Header(), plain.Code, plain.Header(), d.checked)
		}
	}

	p := newPlatforms(t)
	ask := func(name, contentType, body string, status int, code string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", origin+provider.TokenPath, io.NopCloser(strings.NewReader(body)))
		r.Header.Set("Content-Type", contentType)
		r.SetBasicAuth(strings.Repeat("a", 26), "secret-a")
		w := serve(p, r)
		if w.Code != status || errorCode(w) != code || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s: %d %s %v, want %d %s", name, w.Code, w.Body.String(), w.Header(), status, code)
		}
		return w
	}
	const form = "application/x-www-form-urlencoded"
	good := "grant_type=authorization_code&code=x&redirect_uri=" + url.QueryEscape(back) + "&code_verifier=" + verifier + "&pad="
	ask("JSON", "application/json", `{"grant_type":"authorization_code"}`, 400, "invalid_request")
	ask("no type", "", good, 400, "invalid_request")
	ask("a form that does not read", form, "code=%zz", 400, "invalid_request")
	ask("4 KiB", form+"; charset=utf-8", good+strings.Repeat("x", 4096-len(good)), 400, "invalid_grant")
	ask("a byte more", form, good+strings.Repeat("x", 4097-len(good)), 400, "invalid_request")
	member := p.signIn()
	fresh := func() string {
		t.Helper()
		held := p.begin("a", back, nil)
		id := p.waiting(held)["request"].(string)
		at, err := url.Parse(location(serve(p, post(ContinuePath, `{"request":"`+id+`","share_email":true}`, held, member))))
		if err != nil {
			t.Fatal(err)
		}
		return "grant_type=authorization_code&code=" + url.QueryEscape(at.Query().Get("code")) + "&redirect_uri=" + url.QueryEscape(back) + "&code_verifier=" + verifier
	}
	r := httptest.NewRequest("POST", origin+provider.TokenPath, strings.NewReader(fresh()))
	r.Header.Set("Content-Type", form)
	r.SetBasicAuth(strings.Repeat("a", 26), "wrong")
	if w := serve(p, r); w.Code != 401 || !strings.HasPrefix(w.Header().Get("WWW-Authenticate"), "Basic") {
		t.Errorf("a wrong secret: %d %s %v", w.Code, w.Body.String(), w.Header())
	}

	// The whole of it, with a platform's own calls.
	w := ask("a good code", form, fresh(), 200, "")
	var tokens struct {
		Access string `json:"access_token"`
		ID     string `json:"id_token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &tokens); err != nil || tokens.ID == "" {
		t.Fatal(errors.Join(err, errors.New(w.Body.String())))
	}
	r = httptest.NewRequest("GET", origin+provider.UserinfoPath, nil)
	r.Header.Set("Authorization", "Bearer "+tokens.Access)
	if w := serve(p, r); w.Code != 200 || !strings.Contains(w.Body.String(), "alice@example.test") {
		t.Errorf("userinfo: %d %s", w.Code, w.Body.String())
	}
	if w := serve(p, httptest.NewRequest("GET", origin+provider.UserinfoPath, nil)); w.Code != 401 || w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Errorf("userinfo with nothing: %d %v", w.Code, w.Header())
	}
	if w := serve(p, httptest.NewRequest("GET", asks("z", back, nil), nil)); w.Code != 302 || w.Header().Get("Location") != "/continue" || !cleared(w, ContinueCookie) {
		t.Errorf("a platform nobody registered: %d %v", w.Code, w.Header())
	}
	if w := serve(p, httptest.NewRequest("GET", asks("a", back, url.Values{"prompt": {"none"}}), nil)); w.Code != 302 || !strings.HasPrefix(w.Header().Get("Location"), back+"?") || set(w, ContinueCookie) != nil {
		t.Errorf("a refusal that goes back: %d %v", w.Code, w.Header())
	}
	p.ready = errPlanted
	if w := serve(p, httptest.NewRequest("GET", asks("a", back, nil), nil)); w.Code != 503 || errorCode(w) != "not_ready" {
		t.Errorf("before the instance is ready: %d %s", w.Code, w.Body.String())
	}
}
