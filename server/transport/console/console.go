// Package console is the operator's route group, served only on the console's own origin.
//
// Every route is registered through guard with its audience: the door (before sign-in) or
// a signed-in operator. No route serves a member, and a request that carries anything a
// member's credential is or will be is refused on every route.
package console

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/operator"
	"mentor.example/server/transport/web"
)

// The console's routes.
const (
	IndexPath                = "GET /{$}"
	AssetsPath               = "GET /assets/{file}"
	LicencesPath             = "GET /licences/{file}"
	StatePath                = "GET /v1/console/state"
	CodePath                 = "POST /v1/console/enrolment/code"
	VerifyPath               = "POST /v1/console/enrolment/verify"
	PasskeyBeginPath         = "POST /v1/console/passkey/begin"
	PasskeyFinishPath        = "POST /v1/console/passkey/finish"
	SignInBeginPath          = "POST /v1/console/sign-in/begin"
	SignInFinishPath         = "POST /v1/console/sign-in/finish"
	SignOutPath              = "POST /v1/console/sign-out"
	OverviewPath             = "GET /v1/console/overview"
	BusinessPath             = "GET /v1/console/business"
	BusinessSavePath         = "POST /v1/console/business"
	ImageSavePath            = "POST /v1/console/business/image"
	ImagePath                = "GET /v1/console/business/image/{file}"
	DraftThemePath           = "GET /v1/console/theme.css"
	KnowledgePath            = "GET /v1/console/knowledge"
	DocumentAddPath          = "POST /v1/console/knowledge"
	DocumentRemovePath       = "POST /v1/console/knowledge/remove"
	DocumentTextPath         = "GET /v1/console/knowledge/{file}"
	PersonaPath              = "GET /v1/console/persona"
	PersonaSavePath          = "POST /v1/console/persona"
	ProcessorsPath           = "GET /v1/console/processors"
	ProcessorsSavePath       = "POST /v1/console/processors"
	MarketsPath              = "GET /v1/console/markets"
	MarketsSavePath          = "POST /v1/console/markets"
	RevisionsPath            = "GET /v1/console/revisions"
	ExportPath               = "GET /v1/console/revisions/export"
	PublishStatePath         = "GET /v1/console/publish"
	PublishPath              = "POST /v1/console/publish"
	GitHubBeginPath          = "POST /v1/console/github/begin"
	GitHubFinishPath         = "POST /v1/console/github/finish"
	SessionCookie            = "__Host-console-session"
	EnrolCookie              = "__Host-console-enrol"
	maxBody            int64 = 64 << 10
	// maxImageBody is the image route's: the larger slot's limit in base64, and room for
	// the rest of the body.
	maxImageBody int64 = 1441792
	// maxMarketsBody is the Markets and safety route's: the longest list there is, in
	// four-byte characters, with room for its keys.
	maxMarketsBody int64 = 512 << 10
	// maxDocumentBody is the upload route's: a file of 10 MiB in base64, and room for the rest.
	maxDocumentBody int64 = 14680064
)

// Audience is who a route serves.
type Audience int

const (
	// Door is anyone at the console's door, before sign-in.
	Door Audience = iota + 1
	// Operator is a signed-in operator.
	Operator
)

// Routes is every console route with its audience, in registration order.
var Routes = []struct {
	Pattern  string
	Audience Audience
}{
	{IndexPath, Door}, {AssetsPath, Door}, {LicencesPath, Door}, {StatePath, Door},
	{CodePath, Door}, {VerifyPath, Door}, {PasskeyBeginPath, Door}, {PasskeyFinishPath, Door},
	{SignInBeginPath, Door}, {SignInFinishPath, Door},
	{SignOutPath, Operator}, {OverviewPath, Operator},
	{BusinessPath, Operator}, {BusinessSavePath, Operator}, {ImageSavePath, Operator},
	{ImagePath, Operator}, {DraftThemePath, Operator},
	{MarketsPath, Operator}, {MarketsSavePath, Operator},
	{KnowledgePath, Operator}, {DocumentAddPath, Operator}, {DocumentRemovePath, Operator},
	{DocumentTextPath, Operator},
	{PersonaPath, Operator}, {PersonaSavePath, Operator},
	{ProcessorsPath, Operator}, {ProcessorsSavePath, Operator},
	{RevisionsPath, Operator}, {ExportPath, Operator}, {PublishStatePath, Operator}, {PublishPath, Operator},
	{GitHubBeginPath, Operator}, {GitHubFinishPath, Operator},
}

// Overview is what the console's Overview shows.
type Overview struct {
	Pack       Pack       `json:"pack"`
	GPU        GPU        `json:"gpu"`
	Sessions   string     `json:"sessions"`
	Publishing Publishing `json:"publishing"`
	Ceiling    Ceiling    `json:"spend_ceiling"`
}

// Ceiling is the instance's spend ceiling in whole US dollars a UTC day: the one in force,
// null when nothing is served, and the draft's, null when the store did not answer.
type Ceiling struct {
	Served *int `json:"served"`
	Draft  *int `json:"draft"`
}

// Publishing is where publishing stands: the word of why it is off, or that a draft is
// ready; the page of the commit the word is about; and which revision is served, or the
// word of why the newest that passed is not. Known is false when the store did not answer.
type Publishing struct {
	Known    bool   `json:"known"`
	Gate     string `json:"gate"`
	Page     string `json:"page"`
	Served   string `json:"served"`
	Unserved string `json:"unserved"`
}

// Pack is the pack's state: verified, with its version and hash, or refused, with the
// reason word.
type Pack struct {
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
	Hash    string `json:"hash,omitempty"`
	Draft   bool   `json:"draft,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

// GPU is whether a GPU is configured.
type GPU struct {
	Configured bool `json:"configured"`
}

// Settings are what the composition root gives the route group.
type Settings struct {
	// Host is the console's host and port as a request names it; Origin its origin.
	Host   string
	Origin string

	Door     door
	Overview func(ctx context.Context) Overview
	Write    writePath
	// Processors is what the Vendors and processors tab reads: the write path's records
	// beside the parties in use and what is served, which the composition root holds.
	Processors func(ctx context.Context) (app.Processors, error)
	Publish    publisher
	Connect    connector
	Log        *slog.Logger

	// Site is the built web site; nil means web.Static().
	Site fs.FS
}

// door is the operator's door, as identity/operator's Service provides it.
type door interface {
	State(ctx context.Context) (operator.State, error)
	SendCode(ctx context.Context) error
	VerifyCode(code string) (string, error)
	TicketLive(ticket string) bool
	BeginRegistration(ctx context.Context, ticket string) (json.RawMessage, string, error)
	FinishRegistration(ctx context.Context, ticket, ceremony string, body []byte) (string, error)
	BeginSignIn() (json.RawMessage, string, error)
	FinishSignIn(ctx context.Context, ceremony string, body []byte) (string, error)
	Session(id string) (string, bool)
	SignOut(id string)
}

// writePath is the checked write path and what the Business, Knowledge base, Persona and
// voice, and Markets and safety tabs read of it, as app's Writer provides them.
type writePath interface {
	Save(ctx context.Context, author app.Author, parent string, change app.Change) (app.Saved, error)
	Business(ctx context.Context) (app.Business, error)
	Image(ctx context.Context, slot string) (contentType string, body []byte, err error)
	DraftStylesheet(ctx context.Context) (string, error)
	Safety(ctx context.Context) (app.Safety, error)
	Knowledge(ctx context.Context) (app.Knowledge, error)
	DocumentText(ctx context.Context, id string) (text string, found bool, err error)
	Persona(ctx context.Context) (app.Persona, error)
}

type group struct{ Settings }

// Register adds the console's routes to mux, each through guard.
func Register(mux *http.ServeMux, s Settings) {
	if s.Site == nil {
		s.Site = web.Static()
	}
	g := &group{s}
	mux.Handle(IndexPath, g.guard(Door, http.HandlerFunc(g.index)))
	mux.Handle(AssetsPath, g.guard(Door, http.HandlerFunc(g.assets)))
	mux.Handle(LicencesPath, g.guard(Door, http.HandlerFunc(g.licences)))
	mux.Handle(StatePath, g.guard(Door, http.HandlerFunc(g.state)))
	mux.Handle(CodePath, g.guard(Door, http.HandlerFunc(g.code)))
	mux.Handle(VerifyPath, g.guard(Door, http.HandlerFunc(g.verify)))
	mux.Handle(PasskeyBeginPath, g.guard(Door, http.HandlerFunc(g.passkeyBegin)))
	mux.Handle(PasskeyFinishPath, g.guard(Door, http.HandlerFunc(g.passkeyFinish)))
	mux.Handle(SignInBeginPath, g.guard(Door, http.HandlerFunc(g.signInBegin)))
	mux.Handle(SignInFinishPath, g.guard(Door, http.HandlerFunc(g.signInFinish)))
	mux.Handle(SignOutPath, g.guard(Operator, http.HandlerFunc(g.signOut)))
	mux.Handle(OverviewPath, g.guard(Operator, http.HandlerFunc(g.overview)))
	mux.Handle(BusinessPath, g.guard(Operator, http.HandlerFunc(g.business)))
	mux.Handle(BusinessSavePath, g.guard(Operator, http.HandlerFunc(g.saveValue)))
	mux.Handle(ImageSavePath, g.guard(Operator, http.HandlerFunc(g.saveImage)))
	mux.Handle(ImagePath, g.guard(Operator, http.HandlerFunc(g.image)))
	mux.Handle(DraftThemePath, g.guard(Operator, http.HandlerFunc(g.draftTheme)))
	mux.Handle(MarketsPath, g.guard(Operator, http.HandlerFunc(g.markets)))
	mux.Handle(MarketsSavePath, g.guard(Operator, http.HandlerFunc(g.saveMarkets)))
	mux.Handle(KnowledgePath, g.guard(Operator, http.HandlerFunc(g.knowledge)))
	mux.Handle(DocumentAddPath, g.guard(Operator, http.HandlerFunc(g.addDocument)))
	mux.Handle(DocumentRemovePath, g.guard(Operator, http.HandlerFunc(g.removeDocument)))
	mux.Handle(DocumentTextPath, g.guard(Operator, http.HandlerFunc(g.documentText)))
	mux.Handle(PersonaPath, g.guard(Operator, http.HandlerFunc(g.persona)))
	mux.Handle(PersonaSavePath, g.guard(Operator, http.HandlerFunc(g.savePersona)))
	mux.Handle(ProcessorsPath, g.guard(Operator, http.HandlerFunc(g.processors)))
	mux.Handle(ProcessorsSavePath, g.guard(Operator, http.HandlerFunc(g.saveProcessor)))
	mux.Handle(RevisionsPath, g.guard(Operator, http.HandlerFunc(g.revisions)))
	mux.Handle(ExportPath, g.guard(Operator, http.HandlerFunc(g.export)))
	mux.Handle(PublishStatePath, g.guard(Operator, http.HandlerFunc(g.publishState)))
	mux.Handle(PublishPath, g.guard(Operator, http.HandlerFunc(g.publish)))
	mux.Handle(GitHubBeginPath, g.guard(Operator, http.HandlerFunc(g.gitHubBegin)))
	mux.Handle(GitHubFinishPath, g.guard(Operator, http.HandlerFunc(g.gitHubFinish)))
}

// policy is every console response's content policy: nothing but the console's own
// origin, no inline script or style, no form, never framed.
const policy = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; " +
	"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// indexPolicy is the page's own, and differs in one word: its one form may be posted to
// GitHub, which is how an App is made from a manifest. No other response opens it.
var indexPolicy = strings.Replace(policy, "form-action 'none'", "form-action https://github.com", 1)

func headers(h http.Header) {
	h.Set("Content-Security-Policy", policy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "publickey-credentials-create=(self), publickey-credentials-get=(self), camera=(), microphone=(), geolocation=()")
}

type operatorKey struct{}

// operatorOf is the signed-in operator's identifier, as guard left it on an operator route.
func operatorOf(ctx context.Context) string {
	op, _ := ctx.Value(operatorKey{}).(string)
	return op
}

// bodyLimit is how much of a request's body a route reads.
func bodyLimit(pattern string) int64 {
	switch pattern {
	case ImageSavePath:
		return maxImageBody
	case MarketsSavePath:
		return maxMarketsBody
	case DocumentAddPath:
		return maxDocumentBody
	}
	return maxBody
}

// HostMatches reports whether a request's host names the console's host: the same name,
// case apart, with the origin's default port (443 for https, 80 for http) counted as
// absent, since a browser sends it that way and a proxy may not.
func HostMatches(requestHost, host, origin string) bool {
	if strings.EqualFold(requestHost, host) {
		return true
	}
	if scheme, _, _ := strings.Cut(origin, "://"); scheme == "https" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":443"), host)
	} else if scheme == "http" {
		return strings.EqualFold(strings.TrimSuffix(requestHost, ":80"), host)
	}
	return false
}

// guard admits a request to its route's audience, or refuses it:
//   - a request for another host is not found;
//   - one carrying a member's credential, or a cookie the console did not set, is refused;
//   - a POST from another origin, or not carrying JSON, is refused;
//   - an operator route without a live session is refused.
func (g *group) guard(aud Audience, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headers(w.Header())
		if !HostMatches(r.Host, g.Host, g.Origin) {
			http.NotFound(w, r)
			return
		}
		if memberCredential(r) {
			refuse(w, http.StatusForbidden, "wrong_audience")
			return
		}
		if r.Method == http.MethodPost {
			if r.Header.Get("Origin") != g.Origin {
				refuse(w, http.StatusForbidden, "bad_origin")
				return
			}
			if ct, _, _ := strings.Cut(r.Header.Get("Content-Type"), ";"); !strings.EqualFold(strings.TrimSpace(ct), "application/json") {
				refuse(w, http.StatusUnsupportedMediaType, "not_json")
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, bodyLimit(r.Pattern))
		}
		if aud == Operator {
			c, err := r.Cookie(SessionCookie)
			if err != nil {
				refuse(w, http.StatusUnauthorized, "signed_out")
				return
			}
			op, ok := g.Door.Session(c.Value)
			if !ok {
				refuse(w, http.StatusUnauthorized, "signed_out")
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), operatorKey{}, op))
		}
		next.ServeHTTP(w, r)
	})
}

// memberCredential reports whether a request carries anything a member's credential is or
// will be: the member header, an authorization header, or a cookie the console never sets.
func memberCredential(r *http.Request) bool {
	if r.Header.Get("X-Member-ID") != "" || r.Header.Get("Authorization") != "" {
		return true
	}
	for _, c := range r.Cookies() {
		if c.Name != SessionCookie && c.Name != EnrolCookie {
			return true
		}
	}
	return false
}

func refuse(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

func reply(w http.ResponseWriter, v any) { replyStatus(w, http.StatusOK, v) }

func replyStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (g *group) setCookie(w http.ResponseWriter, name, value string, life time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: value, Path: "/", MaxAge: int(life / time.Second),
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
}

func (g *group) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name: name, Value: "", Path: "/", MaxAge: -1,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
	})
}

func (g *group) serveFile(w http.ResponseWriter, name, contentType, cache string) {
	b, err := fs.ReadFile(g.Site, name)
	if err != nil {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", cache)
	_, _ = w.Write(b)
}

func (g *group) index(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", indexPolicy)
	g.serveFile(w, "console/index.html", "text/html; charset=utf-8", "no-cache")
}

var assetTypes = map[string]string{
	".js":    "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".woff2": "font/woff2",
}

func (g *group) assets(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	ct, ok := assetTypes[strings.ToLower(path.Ext(file))]
	if !ok {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	g.serveFile(w, "assets/"+file, ct, "public, max-age=31536000, immutable")
}

func (g *group) licences(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if ext := path.Ext(file); ext != ".md" && ext != ".txt" {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	g.serveFile(w, "licences/"+file, "text/plain; charset=utf-8", "no-cache")
}

func (g *group) signedIn(r *http.Request) bool {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return false
	}
	_, ok := g.Door.Session(c.Value)
	return ok
}

func (g *group) ticket(r *http.Request) string {
	if c, err := r.Cookie(EnrolCookie); err == nil && g.Door.TicketLive(c.Value) {
		return c.Value
	}
	return ""
}

func (g *group) state(w http.ResponseWriter, r *http.Request) {
	st, err := g.Door.State(r.Context())
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	reply(w, map[string]bool{"enrolled": st.Enrolled, "signed_in": g.signedIn(r), "ticket": g.ticket(r) != ""})
}

// code sends a code to the configured address. It answers the same whatever happened.
func (g *group) code(w http.ResponseWriter, r *http.Request) {
	if err := g.Door.SendCode(r.Context()); err != nil {
		reason := "relay_failed"
		if errors.Is(err, operator.ErrRateLimited) {
			reason = "rate_limited"
		}
		g.Log.Warn("enrolment code not sent", "reason", reason)
	} else {
		g.Log.Info("enrolment code sent")
	}
	replyStatus(w, http.StatusAccepted, map[string]string{"status": "requested"})
}

func decode(r *http.Request, v any) bool {
	b, err := io.ReadAll(r.Body)
	return err == nil && json.Unmarshal(b, v) == nil
}

func (g *group) verify(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	if !sixDigits.MatchString(strings.TrimSpace(body.Code)) {
		// Not a code at all: refused here, so a stray submit does not spend an attempt.
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	tk, err := g.Door.VerifyCode(body.Code)
	switch {
	case errors.Is(err, operator.ErrCodeWrong):
		refuse(w, http.StatusBadRequest, "code_wrong")
		return
	case err != nil:
		refuse(w, http.StatusBadRequest, "code_spent")
		return
	}
	g.setCookie(w, EnrolCookie, tk, operator.TicketLifetime)
	reply(w, map[string]string{"status": "verified"})
}

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

func (g *group) passkeyBegin(w http.ResponseWriter, r *http.Request) {
	opts, cer, err := g.Door.BeginRegistration(r.Context(), g.ticket(r))
	switch {
	case errors.Is(err, operator.ErrNoTicket):
		refuse(w, http.StatusUnauthorized, "no_ticket")
		return
	case errors.Is(err, operator.ErrEmailChanged):
		refuse(w, http.StatusConflict, "operator_email_changed")
		return
	case errors.Is(err, operator.ErrRateLimited):
		refuse(w, http.StatusTooManyRequests, "rate_limited")
		return
	case errors.Is(err, operator.ErrStore):
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	case err != nil:
		refuse(w, http.StatusServiceUnavailable, "ceremony_failed")
		return
	}
	reply(w, map[string]any{"ceremony": cer, "options": opts})
}

type finishBody struct {
	Ceremony   string          `json:"ceremony"`
	Credential json.RawMessage `json:"credential"`
}

func (g *group) passkeyFinish(w http.ResponseWriter, r *http.Request) {
	var body finishBody
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	sess, err := g.Door.FinishRegistration(r.Context(), g.ticket(r), body.Ceremony, body.Credential)
	switch {
	case errors.Is(err, operator.ErrNoTicket):
		refuse(w, http.StatusUnauthorized, "no_ticket")
		return
	case errors.Is(err, operator.ErrEmailChanged):
		refuse(w, http.StatusConflict, "operator_email_changed")
		return
	case errors.Is(err, operator.ErrStore):
		g.Log.Warn("passkey not registered", "reason", "store_failed")
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	case err != nil:
		g.Log.Warn("passkey not registered", "reason", "ceremony_failed")
		refuse(w, http.StatusBadRequest, "ceremony_failed")
		return
	}
	g.Log.Info("passkey registered")
	g.clearCookie(w, EnrolCookie)
	g.setCookie(w, SessionCookie, sess, operator.SessionLifetime)
	reply(w, map[string]string{"status": "signed_in"})
}

func (g *group) signInBegin(w http.ResponseWriter, r *http.Request) {
	opts, cer, err := g.Door.BeginSignIn()
	switch {
	case errors.Is(err, operator.ErrRateLimited):
		refuse(w, http.StatusTooManyRequests, "rate_limited")
		return
	case err != nil:
		refuse(w, http.StatusServiceUnavailable, "ceremony_failed")
		return
	}
	reply(w, map[string]any{"ceremony": cer, "options": opts})
}

func (g *group) signInFinish(w http.ResponseWriter, r *http.Request) {
	var body finishBody
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	sess, err := g.Door.FinishSignIn(r.Context(), body.Ceremony, body.Credential)
	if errors.Is(err, operator.ErrStore) {
		g.Log.Warn("operator sign-in refused", "reason", "store_failed")
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	if err != nil {
		reason := "ceremony_failed"
		switch {
		case errors.Is(err, operator.ErrUnknownCredential):
			reason = "unknown_credential"
		case errors.Is(err, operator.ErrCloneWarning):
			reason = "clone_warning"
		}
		g.Log.Warn("operator sign-in refused", "reason", reason)
		refuse(w, http.StatusUnauthorized, "sign_in_refused")
		return
	}
	g.Log.Info("operator signed in")
	g.setCookie(w, SessionCookie, sess, operator.SessionLifetime)
	reply(w, map[string]string{"status": "signed_in"})
}

func (g *group) signOut(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(SessionCookie); err == nil {
		g.Door.SignOut(c.Value)
	}
	g.clearCookie(w, SessionCookie)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (g *group) overview(w http.ResponseWriter, r *http.Request) {
	reply(w, g.Overview(r.Context()))
}

// businessBody is the Business tab's read.
type businessBody struct {
	RevisionID      string            `json:"revision_id"`
	Name            string            `json:"name"`
	Tagline         string            `json:"tagline"`
	Domain          string            `json:"domain"`
	IntendedPurpose string            `json:"intended_purpose"`
	Colours         map[string]string `json:"colours"`
	Logo            bool              `json:"logo"`
	Backdrop        bool              `json:"backdrop"`
	Profile         string            `json:"profile"`
	CoursePosition  string            `json:"course_position"`
	Defaults        []roleBody        `json:"defaults"`
	Limits          struct {
		Logo     limitsBody `json:"logo"`
		Backdrop limitsBody `json:"backdrop"`
	} `json:"limits"`
	Host string `json:"host"`
}

type roleBody struct {
	Name   string `json:"role"`
	Ground string `json:"ground"`
	Value  string `json:"value"`
}

type limitsBody struct {
	Bytes int `json:"bytes"`
	Side  int `json:"side"`
}

func (g *group) business(w http.ResponseWriter, r *http.Request) {
	b, err := g.Write.Business(r.Context())
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	body := businessBody{
		RevisionID: b.RevisionID, Name: b.Name, Tagline: b.Tagline, Domain: b.Domain,
		IntendedPurpose: b.IntendedPurpose, Colours: b.Colours, Logo: b.Logo, Backdrop: b.Backdrop,
		Profile: b.Profile, CoursePosition: b.CoursePosition,
		Defaults: make([]roleBody, 0, len(b.Defaults)), Host: g.Host,
	}
	if body.Colours == nil {
		body.Colours = map[string]string{}
	}
	for _, d := range b.Defaults {
		body.Defaults = append(body.Defaults, roleBody(d))
	}
	body.Limits.Logo, body.Limits.Backdrop = limitsBody(b.LogoLimits), limitsBody(b.BackdropLimits)
	reply(w, body)
}

// saveValue saves a text field, the colours, the profile or the course position. The value's JSON type says which member of
// the change it fills, and is told from the raw value: the decoder takes null into a string
// or a map and reports nothing.
func (g *group) saveValue(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent string          `json:"parent"`
		Field  string          `json:"field"`
		Value  json.RawMessage `json:"value"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	change := app.Change{Field: body.Field}
	ok := false
	switch {
	case startsWith(body.Value, '"'):
		ok = json.Unmarshal(body.Value, &change.Text) == nil
	case startsWith(body.Value, '{'):
		ok = json.Unmarshal(body.Value, &change.Colours) == nil
	}
	if !ok {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, change)
}

// saveImage saves an image slot. Only an empty string of data removes the image.
func (g *group) saveImage(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent string          `json:"parent"`
		Field  string          `json:"field"`
		Data   json.RawMessage `json:"data"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	upload, ok := fromBase64(body.Data)
	if !ok {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, app.Change{Field: body.Field, Image: upload})
}

// fromBase64 is the bytes a JSON string carries, and whether raw is such a string.
func fromBase64(raw json.RawMessage) ([]byte, bool) {
	var data string
	if !startsWith(raw, '"') || json.Unmarshal(raw, &data) != nil {
		return nil, false
	}
	b, err := base64.StdEncoding.DecodeString(data)
	return b, err == nil
}

func startsWith(raw json.RawMessage, c byte) bool { return len(raw) > 0 && raw[0] == c }

type findingBody struct {
	Field     string `json:"field"`
	Label     string `json:"label"`
	Passage   string `json:"passage"`
	Rule      string `json:"rule"`
	Statement string `json:"statement"`
	Withheld  bool   `json:"withheld"`
}

// invalidBody names the row of a list the reason is about, counted from one, and leaves the
// key out for a value that is no list. A document that does not fit says its size and the room.
func invalidBody(i *app.Invalid) map[string]any {
	body := map[string]any{"error": "invalid", "field": i.Field, "reason": i.Reason}
	if i.Row > 0 {
		body["row"] = i.Row
	}
	if i.Reason == "over_budget" {
		body["size"], body["room"] = i.Size, i.Room
	}
	return body
}

func refuseFindings(w http.ResponseWriter, refusal *app.Refusal) {
	findings := make([]findingBody, 0, len(refusal.Findings))
	for _, f := range refusal.Findings {
		findings = append(findings, findingBody(f))
	}
	replyStatus(w, http.StatusUnprocessableEntity, map[string]any{"error": "refused", "findings": findings, "more": refusal.More})
}

// save hands the change to the write path as the signed-in operator and answers for it. The
// log gets the field and the count of a refusal, and never a passage, a label or a value.
func (g *group) save(w http.ResponseWriter, r *http.Request, parent string, change app.Change) {
	saved, err := g.Write.Save(r.Context(), app.Author{Kind: "operator", ID: operatorOf(r.Context())}, parent, change)
	var refusal *app.Refusal
	var invalid *app.Invalid
	switch {
	case err == nil:
		body := map[string]any{"revision_id": saved.RevisionID, "unchanged": saved.Unchanged}
		if change.Document != nil {
			body["empty_pages"] = saved.EmptyPages
		}
		reply(w, body)
	case errors.As(err, &refusal):
		// The write path refuses only a field it knows, so its name is not the caller's text.
		g.Log.Info("draft refused", "field", change.Field, "findings", len(refusal.Findings)+refusal.More)
		refuseFindings(w, refusal)
	case errors.As(err, &invalid):
		replyStatus(w, http.StatusUnprocessableEntity, invalidBody(invalid))
	case errors.Is(err, app.ErrDraftMoved):
		refuse(w, http.StatusConflict, "draft_moved")
	case errors.Is(err, app.ErrChecksUnavailable):
		refuse(w, http.StatusServiceUnavailable, "checks_unavailable")
	case errors.Is(err, app.ErrBusy):
		refuse(w, http.StatusServiceUnavailable, "busy")
	case r.Context().Err() != nil:
		// The operator's browser went away while the file was read, which can take two
		// minutes: there is no one to answer, and nothing failed.
		g.Log.Info("draft save abandoned", "field", change.Field)
	default:
		g.Log.Error("draft not saved", "error", err)
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
	}
}

func (g *group) image(w http.ResponseWriter, r *http.Request) {
	contentType, body, err := g.Write.Image(r.Context(), r.PathValue("file"))
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	if contentType == "" {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

// draftTheme is the head draft's colours over the console's own theme.
func (g *group) draftTheme(w http.ResponseWriter, r *http.Request) {
	css, err := g.Write.DraftStylesheet(r.Context())
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, css)
}

// knowledgeBody is the Knowledge base tab's read. The sizes are in words.
type knowledgeBody struct {
	RevisionID  string         `json:"revision_id"`
	Documents   []documentBody `json:"documents"`
	Words       int            `json:"words"`
	BudgetWords int            `json:"budget_words"`
	OverBudget  bool           `json:"over_budget"`
	ModelKnown  bool           `json:"model_known"`
	Limits      struct {
		FileBytes int `json:"file_bytes"`
		Documents int `json:"documents"`
	} `json:"limits"`
}

type documentBody struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Words int    `json:"words"`
}

func (g *group) knowledge(w http.ResponseWriter, r *http.Request) {
	k, err := g.Write.Knowledge(r.Context())
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	body := knowledgeBody{
		RevisionID: k.RevisionID, Documents: make([]documentBody, 0, len(k.Documents)),
		Words: k.Words, BudgetWords: k.BudgetWords, OverBudget: k.OverBudget, ModelKnown: k.ModelKnown,
	}
	for _, d := range k.Documents {
		body.Documents = append(body.Documents, documentBody(d))
	}
	body.Limits.FileBytes, body.Limits.Documents = k.FileBytes, k.MaxDocuments
	reply(w, body)
}

// addDocument saves an uploaded file as a document of the knowledge base.
func (g *group) addDocument(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent string          `json:"parent"`
		Name   string          `json:"name"`
		Data   json.RawMessage `json:"data"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	file, ok := fromBase64(body.Data)
	if !ok {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, app.Change{Field: "document_add", Document: &app.Document{Name: body.Name, Data: file}})
}

func (g *group) removeDocument(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Parent   string `json:"parent"`
		Document string `json:"document"`
	}
	if !decode(r, &body) {
		refuse(w, http.StatusBadRequest, "bad_request")
		return
	}
	g.save(w, r, body.Parent, app.Change{Field: "document_remove", Text: body.Document})
}

// documentText is what was kept of one document, as plain text: the file itself is gone.
func (g *group) documentText(w http.ResponseWriter, r *http.Request) {
	id, isText := strings.CutSuffix(r.PathValue("file"), ".txt")
	if !isText {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	text, found, err := g.Write.DocumentText(r.Context(), id)
	if err != nil {
		refuse(w, http.StatusServiceUnavailable, "store_unavailable")
		return
	}
	if !found {
		refuse(w, http.StatusNotFound, "not_found")
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, text)
}
