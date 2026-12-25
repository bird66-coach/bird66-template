package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/roles"
	consolehttp "mentor.example/server/transport/console"
	memberhttp "mentor.example/server/transport/member"
)

const returnTo = "https://members.example.com/return"

// hosting is an instance with a console whose operator is signed in, and its own hosts on the
// outbound list.
type hosting struct {
	*members
	t      *testing.T
	parent string
}

func openHosting(t *testing.T, log *slog.Logger, appOrigin string, change ...func(*config.Config)) *hosting {
	t.Helper()
	u, err := url.Parse(appOrigin)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		Console:   config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost, RPID: consoleHost, OperatorEmail: operatorAddress, Mail: config.MailConfig{Host: relayHost}},
		App:       config.AppConfig{Origin: appOrigin, Host: u.Host, RPID: u.Hostname(), ClientIPHeader: "X-Real-IP"},
		AllowList: []string{"api.anthropic.com", relayHost},

		ConsentRetentionDays: retentionDays,
	}
	for _, c := range change {
		c(&cfg)
	}
	return &hosting{members: openWith(t, log, cfg, draftDoor{}), t: t}
}

func (h *hosting) read(into any) {
	h.t.Helper()
	r := httptest.NewRequest(http.MethodGet, consoleOrigin+"/v1/console/hosts", nil)
	r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, r)
	if err := json.Unmarshal(w.Body.Bytes(), into); err != nil || w.Code != http.StatusOK {
		h.t.Fatalf("the tab: %d %s, %v", w.Code, w.Body.String(), err)
	}
}

// saved is a save's answer.
type saved struct {
	RevisionID string `json:"revision_id"`
	ClientID   string `json:"client_id"`
	Secret     string `json:"secret"`
}

func (h *hosting) save(path, field string, value any) saved {
	h.t.Helper()
	body, err := json.Marshal(map[string]any{"parent": h.parent, "field": field, "value": value})
	if err != nil {
		h.t.Fatal(err)
	}
	var out saved
	w := consolePost(h.h, path, string(body))
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil {
		h.t.Fatalf("saving %s: %d %s", body, w.Code, w.Body.String())
	}
	h.parent = out.RevisionID
	return out
}

func (h *hosting) platform(act, id, name string, addresses ...string) saved {
	h.t.Helper()
	return h.save("/v1/console/hosts", "oidc_clients", map[string]any{"act": act, "client_id": id, "name": name, "addresses": append([]string{}, addresses...)})
}

func (h *hosting) provider(act, issuer, client string) {
	h.t.Helper()
	h.save("/v1/console/hosts", "federation", map[string]any{"act": act, "issuer": issuer, "client_id": client})
}

// terms records a party's terms, or with an empty name takes them back.
func (h *hosting) terms(role, host, name string) {
	h.t.Helper()
	var record any
	if name != "" {
		record = map[string]any{"name": name, "terms_version": "v1", "training": "off", "human_access": "none", "dpa": "2026-01-01", "retention": ""}
	}
	h.save("/v1/console/processors", "processor_terms", map[string]any{"role": role, "vendor": "", "host": host, "record": record})
}

// serve puts the head draft in service, as a publish that passed does.
func (h *hosting) serve() {
	h.t.Helper()
	files := map[string][]byte{}
	for path, table := range map[string]string{core.PathOIDCClients: "configuration_file", core.PathFederation: "configuration_file", core.PathProcessorTerms: "processor_terms_file"} {
		var body []byte
		if err := h.super.QueryRow(`SELECT coalesce((SELECT body FROM `+table+` WHERE revision_id = $1 AND path = $2), '')`, h.parent, path).Scan(&body); err != nil {
			h.t.Fatal(err)
		}
		if len(body) > 0 {
			files[path] = body
		}
	}
	platforms, err := core.SnapshotOIDCClients(files)
	if err != nil {
		h.t.Fatal(err)
	}
	provider, _, err := core.SnapshotFederation(files)
	if err != nil {
		h.t.Fatal(err)
	}
	records, err := core.SnapshotProcessorTerms(files)
	if err != nil {
		h.t.Fatal(err)
	}
	h.served.Set(forMembers(app.Snapshot{RevisionID: h.parent, ProcessorTerms: records, Platforms: platforms, Provider: provider}))
	h.side.follow(h.t.Context())
}

// RoundTrip lets a platform's server call the instance as any client would.
func (h *hosting) RoundTrip(r *http.Request) (*http.Response, error) {
	in := r.Clone(r.Context())
	in.Host, in.RequestURI, in.RemoteAddr = r.URL.Host, r.URL.RequestURI(), proxy+":4000"
	if in.Body == nil {
		in.Body = http.NoBody
	}
	w := httptest.NewRecorder()
	h.h.ServeHTTP(w, in)
	res := w.Result()
	res.Request = r
	return res, nil
}

// relying is a platform, built on the libraries a real one may use.
type relying struct {
	h        *hosting
	ctx      context.Context
	config   oauth2.Config
	verifier *gooidc.IDTokenVerifier
	provider *gooidc.Provider
	pkce     string
}

func (h *hosting) relying(of saved, address string) *relying {
	h.t.Helper()
	ctx := gooidc.ClientContext(h.t.Context(), &http.Client{Transport: h})
	p, err := gooidc.NewProvider(ctx, h.cfg.App.Origin)
	if err != nil {
		h.t.Fatal(err)
	}
	return &relying{h: h, ctx: ctx, provider: p, pkce: oauth2.GenerateVerifier(), verifier: p.Verifier(&gooidc.Config{ClientID: of.ClientID}),
		config: oauth2.Config{ClientID: of.ClientID, ClientSecret: of.Secret, Endpoint: p.Endpoint(), RedirectURL: address, Scopes: []string{"openid", "email"}}}
}

// send is a browser arriving from the platform.
func (r *relying) send(b *browser, options ...oauth2.AuthCodeOption) string {
	r.h.t.Helper()
	at := r.config.AuthCodeURL("the-platforms-state", append([]oauth2.AuthCodeOption{oauth2.S256ChallengeOption(r.pkce), gooidc.Nonce("the-platforms-nonce")}, options...)...)
	w := b.do("GET "+strings.TrimPrefix(at, r.h.cfg.App.Origin), "")
	if w.Code != http.StatusFound {
		r.h.t.Fatalf("the authorise route: %d %s", w.Code, w.Body.String())
	}
	return w.Header().Get("Location")
}

type waitingFor struct {
	Waiting  bool   `json:"waiting"`
	Request  string `json:"request"`
	Platform string `json:"platform"`
	Open     bool   `json:"open"`
	SignedIn bool   `json:"signed_in"`
	HasEmail bool   `json:"has_email"`
}

func (b *browser) waiting() (w waitingFor) {
	b.m.t.Helper()
	if err := json.Unmarshal(b.do(memberhttp.WaitingPath, "").Body.Bytes(), &w); err != nil {
		b.m.t.Fatal(err)
	}
	return w
}

// goOn presses "Continue" and returns the answer, with the address it sends the browser to.
func (b *browser) goOn(share bool) (*httptest.ResponseRecorder, url.Values) {
	b.m.t.Helper()
	body, _ := json.Marshal(map[string]any{"request": b.waiting().Request, "share_email": share})
	w := b.do(memberhttp.ContinuePath, string(body))
	var to struct{ Location string }
	_ = json.Unmarshal(w.Body.Bytes(), &to)
	u, err := url.Parse(to.Location)
	if err != nil {
		b.m.t.Fatal(err)
	}
	return w, u.Query()
}

func (r *relying) exchange(code string) (*oauth2.Token, error) {
	return r.config.Exchange(r.ctx, code, oauth2.VerifierOption(r.pkce))
}

// refusedAs reports whether a token exchange was refused with a code.
func refusedAs(err error, code string) bool {
	var said *oauth2.RetrieveError
	return errors.As(err, &said) && said.ErrorCode == code
}

func TestAPlatformSignsAMemberIn(t *testing.T) {
	h := openHosting(t, slog.New(slog.DiscardHandler), appOrigin)
	h.terms("mail_relay", "mail.example", "Example Mail")
	of := h.platform("add", "", "Oakfield Community", returnTo)
	if len(of.Secret) != 43 || of.ClientID == "" {
		t.Fatalf("the platform is %+v", of)
	}
	h.terms("oidc_client", "members.example.com", "Oakfield Platform")
	h.serve()

	p := h.relying(of, returnTo)
	b := h.browser("192.0.2.1")
	if at := p.send(b); at != "/continue" {
		t.Fatalf("a member arriving is sent to %q", at)
	}
	if got := b.waiting(); !got.Waiting || got.Platform != "Oakfield Community" || !got.Open || got.SignedIn {
		t.Fatalf("what waits is %+v", got)
	}
	b.signIn("alice@example.test")
	if got := b.waiting(); !got.SignedIn || !got.HasEmail {
		t.Fatalf("signed in, what waits is %+v", got)
	}
	_, back := b.goOn(true)
	if back.Get("state") != "the-platforms-state" || back.Get("code") == "" {
		t.Fatalf("the member goes back with %v", back)
	}
	token, err := p.exchange(back.Get("code"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := token.Extra("id_token").(string)
	id, err := p.verifier.Verify(p.ctx, raw)
	if err != nil {
		t.Fatal(err)
	}
	want := core.PairwiseSubject(of.ClientID, core.MemberID(b.subject()))
	var claims struct {
		Email    string
		Verified bool `json:"email_verified"`
	}
	if err := id.Claims(&claims); err != nil || id.Issuer != appOrigin || id.Subject != want || id.Nonce != "the-platforms-nonce" || claims.Email != "alice@example.test" || !claims.Verified {
		t.Errorf("the ID token says %s, %s (want %s), %+v, %v", id.Issuer, id.Subject, want, claims, err)
	}
	info, err := p.provider.UserInfo(p.ctx, oauth2.StaticTokenSource(token))
	if err != nil || info.Subject != want || info.Email != "alice@example.test" {
		t.Errorf("userinfo says %+v, %v", info, err)
	}
	// The member's own identifier goes to no platform.
	if strings.Contains(raw, b.subject()) || id.Subject == b.subject() {
		t.Error("the platform is told the member's identifier")
	}

	// A code used again.
	if _, err := p.exchange(back.Get("code")); !refusedAs(err, "invalid_grant") {
		t.Errorf("a code used again: %v", err)
	}
	// A missing verifier.
	p.send(b)
	_, back = b.goOn(false)
	if _, err := p.config.Exchange(p.ctx, back.Get("code")); !refusedAs(err, "invalid_request") {
		t.Errorf("a missing verifier: %v", err)
	}
	// A wrong redirect address, at the start and at the exchange.
	wrong := *p
	wrong.config.RedirectURL = returnTo + "/"
	if at := wrong.send(b); at != "/continue" || b.waiting().Waiting {
		t.Errorf("a wrong redirect address goes to %q, and something waits", at)
	}
	p.send(b)
	_, back = b.goOn(false)
	if _, err := wrong.exchange(back.Get("code")); !refusedAs(err, "invalid_grant") {
		t.Errorf("a wrong redirect address at the exchange: %v", err)
	}
	// Without PKCE the platform hears so.
	if at := b.do("GET "+strings.TrimPrefix(p.config.AuthCodeURL("s"), appOrigin), "").Header().Get("Location"); !strings.HasPrefix(at, returnTo+"?") || !strings.Contains(at, "error=invalid_request") {
		t.Errorf("a platform that sends no PKCE is sent to %q", at)
	}
}

func TestAPlatformNeedsItsRecord(t *testing.T) {
	h := openHosting(t, slog.New(slog.DiscardHandler), appOrigin)
	h.terms("mail_relay", "mail.example", "Example Mail")
	of := h.platform("add", "", "Two Hosts", "https://one.example.com/cb", "https://two.example.org/cb")
	h.serve()
	p := h.relying(of, "https://one.example.com/cb")
	b := h.browser("192.0.2.1")
	b.signIn("alice@example.test")
	shut := func(name string) {
		t.Helper()
		if at := p.send(b); !strings.HasPrefix(at, "https://one.example.com/cb?") || !strings.Contains(at, "error=temporarily_unavailable") || b.waiting().Waiting {
			t.Errorf("%s: the member is sent to %q", name, at)
		}
	}
	shut("no record")
	h.terms("oidc_client", "one.example.com", "One")
	h.serve()
	shut("the first host alone")
	h.terms("oidc_client", "one.example.com", "")
	h.terms("oidc_client", "two.example.org", "Two")
	h.serve()
	shut("the second host alone")
	h.terms("oidc_client", "one.example.com", "One")
	h.serve()
	complete, _ := h.served.Current()
	without := complete
	without.ProcessorTerms = slices.DeleteFunc(slices.Clone(complete.ProcessorTerms), func(r core.ProcessorTerms) bool { return r.Host == "two.example.org" })
	if len(without.ProcessorTerms) != len(complete.ProcessorTerms)-1 {
		t.Fatal("nothing was withdrawn")
	}

	p.send(b)
	h.served.Set(without)
	if w, _ := b.goOn(true); w.Code != 409 || strings.TrimSpace(w.Body.String()) != errorIs("platform_closed") {
		t.Errorf("withdrawn before the member goes on: %d %s", w.Code, w.Body.String())
	}
	h.served.Set(complete)
	p.send(b)
	_, back := b.goOn(true)
	h.served.Set(without)
	if _, err := p.exchange(back.Get("code")); !refusedAs(err, "invalid_grant") {
		t.Errorf("withdrawn before the token: %v", err)
	}
	h.served.Set(complete)
	p.send(b)
	_, back = b.goOn(true)
	if _, err := p.exchange(back.Get("code")); err != nil {
		t.Errorf("complete: %v", err)
	}
}

// second is another instance on a port of this machine, whose platform the first one is.
type second struct {
	*hosting
	srv    *httptest.Server
	origin string
	of     saved
}

func openSecond(t *testing.T, returnAddress string) *second {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	s := &second{origin: "http://localhost:" + port}
	s.hosting = openHosting(t, slog.New(slog.DiscardHandler), s.origin)
	s.srv = httptest.NewUnstartedServer(s.h)
	s.srv.Listener.Close()
	s.srv.Listener = ln
	s.srv.Start()
	t.Cleanup(s.srv.Close)
	s.terms("mail_relay", "mail.example", "Example Mail")
	s.of = s.platform("add", "", "The First Instance", returnAddress)
	u, _ := url.Parse(returnAddress)
	s.terms("oidc_client", u.Hostname(), "The First Instance")
	s.serve()
	return s
}

// through is a person at the second instance's own screens: they answer the request the first
// one sent them with, and go back with what the address then holds.
func (s *second) through(b *browser, location string, share bool) url.Values {
	s.t.Helper()
	if !strings.HasPrefix(location, s.origin+"/oidc/authorize?") {
		s.t.Fatalf("the person is sent to %q", location)
	}
	if w := b.do("GET "+strings.TrimPrefix(location, s.origin), ""); w.Header().Get("Location") != "/continue" {
		s.t.Fatalf("the second instance: %d %v", w.Code, w.Header())
	}
	w, back := b.goOn(share)
	if w.Code != 200 {
		s.t.Fatalf("going on at the second instance: %d %s", w.Code, w.Body.String())
	}
	return back
}

// begins presses the provider's button, and returns the address.
func (b *browser) begins() string {
	b.m.t.Helper()
	w := b.do(memberhttp.ProviderBeginPath, `{}`)
	var to struct{ Location string }
	if json.Unmarshal(w.Body.Bytes(), &to) != nil || w.Code != 200 {
		b.m.t.Fatalf("the provider's button: %d %s", w.Code, w.Body.String())
	}
	return to.Location
}

func (b *browser) finishes(back url.Values) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"code": back.Get("code"), "state": back.Get("state")})
	return b.do(memberhttp.ProviderFinishPath, string(body))
}

const localApp = "http://app.localhost"

func TestTheProviderSignsAMemberIn(t *testing.T) {
	theirs := openSecond(t, localApp+memberhttp.ReturnPath)
	h := openHosting(t, slog.New(slog.DiscardHandler), localApp, func(c *config.Config) { c.FederationClientSecret = theirs.of.Secret })
	h.terms("mail_relay", "mail.example", "Example Mail")
	h.provider("set", theirs.origin, theirs.of.ClientID)
	h.serve()
	b := h.browser("192.0.2.1")
	state := func(b *browser, provider string, in bool) {
		t.Helper()
		want, _ := json.Marshal(map[string]any{"open": true, "provider": provider, "sign_up": true, "signed_in": in})
		b.want(memberhttp.StatePath, "", 200, string(want))
	}
	state(b, "", false)
	b.want(memberhttp.ProviderBeginPath, `{}`, 409, errorIs("provider_closed"))
	h.terms("identity_provider", "localhost", "Their Login")
	h.serve()
	state(b, "Their Login", false)
	var tab json.RawMessage
	if h.read(&tab); bytes.Contains(tab, []byte(theirs.of.Secret)) || !bytes.Contains(tab, []byte(`"secret_set":true`)) {
		t.Errorf("the console's tab holds the provider's secret, or does not say it is set: %s", tab)
	}

	person := theirs.browser("192.0.2.50")
	person.signIn("carol@example.test")
	before := h.counts()
	if w := b.finishes(theirs.through(person, b.begins(), true)); w.Code != 200 || strings.TrimSpace(w.Body.String()) != signedIn {
		t.Fatalf("the first time: %d %s", w.Code, w.Body.String())
	}
	state(b, "Their Login", true)
	first := b.subject()
	want := before
	want["member"]++
	want["host_link"]++
	want["sealed_key"]++
	if got := h.counts(); !equalCounts(got, want) {
		t.Errorf("the tables hold %v, want %v", got, want)
	}
	var issuer, subject, login string
	if err := h.super.QueryRow(`SELECT l.host_issuer, l.host_member_id, coalesce(m.login_identifier, '') FROM host_link l JOIN member m USING (member_id) WHERE member_id = $1`, first).Scan(&issuer, &subject, &login); err != nil {
		t.Fatal(err)
	}
	if issuer != theirs.origin || subject != core.PairwiseSubject(theirs.of.ClientID, core.MemberID(person.subject())) || login != "" {
		t.Errorf("the link is %q, %q, and the member's row has the address %q", issuer, subject, login)
	}
	again := h.browser("192.0.2.2")
	if w := again.finishes(theirs.through(person, again.begins(), false)); w.Code != 200 || again.subject() != first {
		t.Errorf("the second time: %d %s", w.Code, w.Body.String())
	}

	// A member who came by code, and the provider naming their address, which it has verified.
	coded := h.browser("192.0.2.3")
	coded.signIn("dave@example.test")
	other := theirs.browser("192.0.2.51")
	other.signIn("dave@example.test")
	taken := h.browser("192.0.2.4")
	before = h.counts()
	if w := taken.finishes(theirs.through(other, taken.begins(), true)); w.Code != 409 || strings.TrimSpace(w.Body.String()) != errorIs("provider_taken") || taken.cookies[memberhttp.MemberCookie] != "" {
		t.Errorf("an address that is a member's: %d %s", w.Code, w.Body.String())
	}
	if got := h.counts(); !equalCounts(got, before) {
		t.Errorf("a person turned away left %v, want %v", got, before)
	}

	// Its record withdrawn while the person is away, and then the provider down.
	complete, _ := h.served.Current()
	without := complete
	without.ProcessorTerms = slices.DeleteFunc(slices.Clone(complete.ProcessorTerms), func(r core.ProcessorTerms) bool { return r.Role == "identity_provider" })
	late := h.browser("192.0.2.5")
	back := theirs.through(person, late.begins(), false)
	h.served.Set(without)
	if w := late.finishes(back); w.Code != 409 || strings.TrimSpace(w.Body.String()) != errorIs("provider_closed") {
		t.Errorf("its record withdrawn: %d %s", w.Code, w.Body.String())
	}
	h.served.Set(complete)
	back = theirs.through(person, late.begins(), false)
	theirs.srv.Close()
	if w := late.finishes(back); w.Code != 503 || strings.TrimSpace(w.Body.String()) != errorIs("provider_unavailable") {
		t.Errorf("the provider down: %d %s", w.Code, w.Body.String())
	}
	late.signIn("erin@example.test") // codes still work
}

func equalCounts(a, b map[string]int) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func TestTheOutboundListFollowsTheServedSnapshot(t *testing.T) {
	var out safeBuffer
	theirs := openSecond(t, localApp+memberhttp.ReturnPath)
	h := openHosting(t, newLogger(&out, slog.LevelInfo), localApp)
	list := func(name string, want ...string) {
		t.Helper()
		want = append([]string{"api.anthropic.com", relayHost}, want...)
		slices.Sort(want)
		if got := h.side.outbound(); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	lines := func() int { return strings.Count(out.String(), `msg="outbound hosts"`) }
	list("at start")
	if lines() != 0 {
		t.Error("the list of the configuration is logged twice")
	}
	of := h.platform("add", "", "Oakfield", returnTo, "https://other.example.org/cb")
	list("a draft")
	h.serve()
	list("a snapshot with a platform", "members.example.com", "other.example.org")
	if lines() != 1 || !strings.Contains(out.String(), `hosts="[api.anthropic.com members.example.com other.example.org smtp.mail.example]"`) {
		t.Errorf("the log does not say the new list once:\n%s", out.String())
	}
	h.platform("change", of.ClientID, "Oakfield", returnTo)
	h.serve()
	list("a snapshot with one host less", "members.example.com")
	h.provider("set", theirs.origin, theirs.of.ClientID)
	h.serve()
	list("one with a provider", "localhost", "members.example.com")

	// The provider's document names a host of its own.
	theirs.srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"issuer": theirs.origin + "/x", "authorization_endpoint": theirs.origin + "/a",
			"token_endpoint": "http://tokens.localhost/t", "jwks_uri": theirs.origin + "/k", "id_token_signing_alg_values_supported": []string{"RS256"}})
	})
	h.provider("set", theirs.origin+"/x", theirs.of.ClientID)
	h.serve()
	list("one whose provider has no complete record, and is not asked", "localhost", "members.example.com")
	h.terms("identity_provider", "localhost", "Their Provider")
	h.serve()
	list("one whose provider's document was read", "localhost", "members.example.com", "tokens.localhost")
	h.platform("remove", of.ClientID, "")
	h.provider("remove", "", "")
	h.serve()
	list("one with neither")
	if got := lines(); got != 5 {
		t.Errorf("five lists were told %d times:\n%s", got, out.String())
	}
}

// TestTheLoopFollowsWhatIsServed: the list and the provider's document are looked at after
// each look at the store.
func TestTheProvidersAddressesAreHeld(t *testing.T) {
	cfg := config.Config{App: config.AppConfig{Origin: appOrigin}, Console: config.ConsoleConfig{Origin: consoleOrigin}}
	may := providerAddress(cfg)
	for uri, want := range map[string]bool{
		"https://login.example.com/token": true, appOrigin + "/token": false, consoleOrigin + "/keys": false,
		"https://" + strings.ToUpper(appHost) + ":8443/": false,
		"http://login.example.com/token":                 false, "http://localhost/token": false, "https://192.0.2.1/token": false,
	} {
		if may(uri) != want {
			t.Errorf("%q: %v, want %v", uri, !want, want)
		}
	}
	cfg.App.Origin = "http://app.localhost"
	if !providerAddress(cfg)("http://login.localhost/token") {
		t.Error("a local instance takes no local provider")
	}
}

func TestTheLoopFollowsWhatIsServed(t *testing.T) {
	h := openHosting(t, slog.New(slog.DiscardHandler), appOrigin)
	pub := newPublishing(t.Context(), always, h.cfg, "", console.New(h.pools.DB(roles.Console)), &packState{}, h.served, testLexicon(t), noIdentity, time.Now, slog.New(slog.DiscardHandler))
	life, stop := context.WithCancel(t.Context())
	followed := make(chan struct{}, 1)
	done := make(chan struct{})
	ready := make(chan error, 1)
	ready <- errors.New("not yet")
	go func() {
		defer close(done)
		publishLoop(life, pub.publisher, func() error {
			select {
			case err := <-ready:
				return err
			default:
				return nil
			}
		}, time.Millisecond, func(context.Context) { followed <- struct{}{}; stop() })
	}()
	select {
	case <-followed:
	case <-time.After(5 * time.Second):
		t.Error("nothing looked at what is served")
	}
	stop()
	<-done
}

func TestOnlyTheListedEndpointsAnswer(t *testing.T) {
	h := openHosting(t, slog.New(slog.DiscardHandler), appOrigin)
	b := h.browser("192.0.2.1")
	for _, path := range []string{"/oauth/introspect", "/oidc/introspect", "/revoke", "/oidc/revoke", "/end_session", "/oidc/end_session", "/device_authorization", "/oidc/device",
		"/healthz/oidc", "/ready", "/authorize", "/authorize/callback", "/oauth/token", "/userinfo", "/keys", "/oidc", "/oidc/"} {
		for _, method := range []string{"GET ", "POST "} {
			if w := b.do(method+path, `{}`); w.Code != http.StatusNotFound {
				t.Errorf("%s%s: %d %s", method, path, w.Code, w.Body.String())
			}
		}
	}
	for path, status := range map[string]int{"/.well-known/openid-configuration": 200, "/oidc/keys": 200, "/oidc/userinfo": 401, "/oidc/authorize": 302} {
		if w := b.do("GET "+path, ""); w.Code != status {
			t.Errorf("%s: %d %s, want %d", path, w.Code, w.Body.String(), status)
		}
	}
	if w := b.do("POST /oidc/authorize", ""); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("the POST form of authorise: %d", w.Code)
	}
	// Each address the document gives a platform is a route of this instance.
	var said map[string]any
	if err := json.Unmarshal(b.do("GET /.well-known/openid-configuration", "").Body.Bytes(), &said); err != nil || said["issuer"] != appOrigin {
		t.Fatalf("the document: %v, %v", said["issuer"], err)
	}
	for _, name := range []string{"authorization_endpoint", "token_endpoint", "userinfo_endpoint", "jwks_uri"} {
		at, _ := said[name].(string)
		path, own := strings.CutPrefix(at, appOrigin+"/")
		if w := b.do("GET /"+path, ""); !own || w.Code == http.StatusNotFound {
			t.Errorf("the document's %s is %q, which answers %d", name, at, w.Code)
		}
	}
}

// TestTheHostPartiesAreInUse: a platform and the provider ask for their terms from the draft
// that registers them, and a served one until it is served no more.
func TestTheHostPartiesAreInUse(t *testing.T) {
	h := openHosting(t, slog.New(slog.DiscardHandler), appOrigin)
	inUse := func() (out []string) {
		t.Helper()
		var tab struct {
			Parties []struct {
				Role, Host string
				InUse      bool `json:"in_use"`
			}
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, consoleOrigin+"/v1/console/processors", nil)
		r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
		h.h.ServeHTTP(w, r)
		if err := json.Unmarshal(w.Body.Bytes(), &tab); err != nil {
			t.Fatal(err)
		}
		for _, p := range tab.Parties {
			if p.InUse && (p.Role == "oidc_client" || p.Role == "identity_provider") {
				out = append(out, p.Role+" "+p.Host)
			}
		}
		return out
	}
	of := h.platform("add", "", "Oakfield", returnTo)
	h.provider("set", "https://login.example.org", "mentor")
	want := []string{"oidc_client members.example.com", "identity_provider login.example.org"}
	if got := inUse(); !slices.Equal(got, want) {
		t.Errorf("of the draft: %v, want %v", got, want)
	}
	h.served.Set(app.Snapshot{Platforms: []core.OIDCClient{{ClientID: of.ClientID, RedirectURIs: []string{returnTo}}}, Provider: core.Federation{Issuer: "https://login.example.org", ClientID: "mentor"}})
	h.platform("remove", of.ClientID, "")
	h.provider("remove", "", "")
	if got := inUse(); !slices.Equal(got, want) {
		t.Errorf("of what is served: %v, want %v", got, want)
	}
}

func TestLogScanThePlatformsAndTheProvider(t *testing.T) {
	var out safeBuffer
	logger := newLogger(&out, slog.LevelDebug)
	was, writer, flags := slog.Default(), log.Writer(), log.Flags()
	redirectStandardLog(logger)
	t.Cleanup(func() { slog.SetDefault(was); log.SetOutput(writer); log.SetFlags(flags) })

	theirs := openSecond(t, localApp+memberhttp.ReturnPath)
	h := openHosting(t, logger, localApp, func(c *config.Config) { c.FederationClientSecret = theirs.of.Secret })
	secrets := []string{theirs.of.Secret, "192.0.2.1", "the-platforms-state", "the-platforms-nonce", "members.example.com/return", "alice", "carol", "sign-in/return"}
	h.terms("mail_relay", "mail.example", "Example Mail")
	of := h.platform("add", "", "Oakfield Community", returnTo)
	secrets = append(secrets, of.Secret, of.ClientID)
	h.provider("set", theirs.origin, theirs.of.ClientID)
	h.serve()
	p, b := h.relying(of, returnTo), h.browser("192.0.2.1")
	b.signIn("alice@example.test")
	p.send(b) // no_record
	h.terms("oidc_client", "members.example.com", "Oakfield")
	h.serve()
	b.want(memberhttp.ProviderBeginPath, `{}`, 409, errorIs("provider_closed"))
	h.terms("identity_provider", "localhost", "Their Login")
	h.serve()

	p.send(b)
	secrets = append(secrets, b.cookies[memberhttp.ContinueCookie], b.waiting().Request, b.subject(), p.pkce)
	_, back := b.goOn(true)
	secrets = append(secrets, back.Get("code"))
	token, err := p.exchange(back.Get("code"))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := token.Extra("id_token").(string)
	secrets = append(append(secrets, token.AccessToken, core.PairwiseSubject(of.ClientID, core.MemberID(b.subject()))), strings.Split(raw, ".")...)
	_, _ = p.exchange(back.Get("code"))                                                        // invalid_grant
	p.send(b, oauth2.SetAuthURLParam("prompt", "none"))                                        // prompt_none
	b.do("GET "+strings.TrimPrefix(p.config.AuthCodeURL("the-platforms-state"), localApp), "") // no_pkce
	p.send(b, oauth2.SetAuthURLParam("redirect_uri", returnTo+"/x"))                           // redirect_uri
	p.send(b, oauth2.SetAuthURLParam("client_id", "zzzz"))                                     // unknown_platform
	p.send(b, oauth2.SetAuthURLParam("response_mode", "fragment"))                             // bad_request
	b.want(memberhttp.ContinuePath, `{"request":"x","share_email":false}`, 400, errorIs("continue_gone"))

	person := theirs.browser("192.0.2.50")
	person.signIn("carol@example.test")
	secrets = append(secrets, person.subject(), core.PairwiseSubject(theirs.of.ClientID, core.MemberID(person.subject())))
	at := b.begins()
	u, _ := url.Parse(at)
	secrets = append(secrets, u.Query().Get("state"), u.Query().Get("nonce"), b.cookies[memberhttp.ProviderCookie])
	back = theirs.through(person, at, true)
	secrets = append(secrets, back.Get("code"))
	if w := b.finishes(back); w.Code != 200 {
		t.Fatalf("the provider: %d %s", w.Code, w.Body.String())
	}
	secrets = append(secrets, strings.Split(b.cookies[memberhttp.MemberCookie], ".")...)
	if w := b.finishes(back); w.Code != 400 {
		t.Errorf("a return used again: %d", w.Code)
	}
	for _, key := range []string{"id_token", "sign_in_token"} {
		for _, act := range []string{"rotate", "retire"} {
			if w := consolePost(h.h, "/v1/console/keys/"+act, `{"key":"`+key+`"}`); w.Code != 200 {
				t.Errorf("%s %s: %d %s", act, key, w.Code, w.Body.String())
			}
		}
	}
	theirs.srv.Close()
	h.provider("set", theirs.origin+"/other", theirs.of.ClientID)
	h.serve()

	text := out.String()
	for _, line := range []string{
		`msg="platform sign-in completed"`, `msg="identity key created"`, `msg="provider not answering"`, `msg="outbound hosts" hosts=`,
		`msg="signing key rotated" purpose=id_token`, `msg="signing key rotated" purpose=sign_in_token`,
		`msg="signing key retired" purpose=id_token`, `msg="signing key retired" purpose=sign_in_token`,
		`msg="platform sign-in refused" reason=no_record`, `msg="platform sign-in refused" reason=invalid_grant`, `msg="platform sign-in refused" reason=prompt_none`,
		`msg="platform sign-in refused" reason=no_pkce`, `msg="platform sign-in refused" reason=redirect_uri`, `msg="platform sign-in refused" reason=unknown_platform`,
		`msg="platform sign-in refused" reason=bad_request`, `msg="platform sign-in refused" reason=continue_gone`,
		`msg="provider sign-in refused" reason=provider_closed`, `msg="provider sign-in refused" reason=provider_refused`,
	} {
		if !strings.Contains(text, line) {
			t.Errorf("control: no line holds %s", line)
		}
	}
	for _, bad := range []string{"message withheld", "standard log output dropped", "auth request", "request error", "oidc_error"} {
		if strings.Contains(text, bad) {
			t.Errorf("the log holds %q", bad)
		}
	}
	for _, v := range secrets {
		if v == "" {
			t.Error("a value to look for is empty")
		} else if regexp.MustCompile(`(^|[^0-9A-Za-z.])` + regexp.QuoteMeta(v) + `($|[^0-9A-Za-z])`).MatchString(text) {
			t.Errorf("the log holds %q", v)
		}
	}
	if t.Failed() {
		t.Log(text)
	}
}
