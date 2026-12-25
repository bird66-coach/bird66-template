package member

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/identity/member/membertest"
)

// hall is the front door's routes over app's own front door and a store in memory, for the
// member m0001 whom the fake door lets in.
type hall struct {
	http.Handler
	t      *testing.T
	store  *membertest.Store
	served *app.Served
	log    bytes.Buffer
	days   int
	writes int // how many more writes a member has
}

func newHall(t *testing.T, days int) *hall {
	h := &hall{t: t, store: membertest.New(), served: &app.Served{}, days: days, writes: 100}
	h.store.Rows["alice@example.test"] = "m0001"
	h.serve(func(*app.Snapshot) {})
	d := &fakeDoor{}
	mux := http.NewServeMux()
	ids := 0
	Register(mux, Settings{
		Host: host, Origin: origin, Door: d, Site: site, Log: slog.New(slog.NewTextHandler(&h.log, nil)),
		Platforms: d, Provider: d, ProviderName: func() string { return "" }, Notice: h.served.PrivacyNotice,
		FrontDoor: app.NewFrontDoor(app.FrontDoorSettings{
			Served: h.served, Store: h.store, RetentionDays: days, Now: time.Now,
			NewID: func() (string, error) { ids++; return fmt.Sprint("planted-consent-", ids), nil },
			Allow: func(app.MemberID, time.Time) bool { h.writes--; return h.writes >= 0 },
		}),
	})
	h.Handler = mux
	return h
}

// serve serves a full snapshot with a change.
func (h *hall) serve(change func(*app.Snapshot)) {
	s := app.Snapshot{HasProfile: true}
	s.Documents.Purpose, s.Documents.Terms = "Practice.", "Be kind."
	s.Documents.PrivacyNotice, s.Documents.Suitability = "We keep little.", "Not for a crisis."
	change(&s)
	h.served.Set(s)
}

func signedIn(pattern, body string) *http.Request {
	return post(pattern, body, &http.Cookie{Name: MemberCookie, Value: live})
}

// gives asks and wants an answer's status and its code or its step; a JSON answer is returned.
func (h *hall) gives(r *http.Request, status int, word string) map[string]any {
	h.t.Helper()
	w := serve(h, r)
	var got map[string]any
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			h.t.Fatalf("%s: %q does not read: %v", r.URL, w.Body.String(), err)
		}
	}
	said := ""
	for _, k := range []string{"error", "step", "status"} {
		if s, ok := got[k].(string); ok && said == "" {
			said = s
		}
	}
	if w.Code != status || said != word {
		h.t.Errorf("%s: %d %s; want %d %s", r.URL, w.Code, w.Body.String(), status, word)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		h.t.Errorf("%s may be kept", r.URL)
	}
	if gone := word == "signed_out"; cleared(w, MemberCookie) != gone {
		h.t.Errorf("%s: the cookie cleared is %v, want %v", r.URL, cleared(w, MemberCookie), gone)
	}
	if strings.Contains(w.Body.String(), "planted") || strings.Contains(w.Body.String(), "m0001") {
		h.t.Errorf("%s names the member or a pseudonym: %s", r.URL, w.Body.String())
	}
	return got
}

func pass(step, version string, attested any) *http.Request {
	body, _ := json.Marshal(map[string]any{"step": step, "version": version, "attested": attested})
	return signedIn(FrontDoorPassPath, string(body))
}

func TestTheFrontDoorRoutes(t *testing.T) {
	read := func() *http.Request { return signedIn(FrontDoorPath, "") }
	// The versions, as a first way through gives them.
	h, version := newHall(t, 30), map[string]string{}
	got := h.gives(read(), 200, "disclosure")
	for _, next := range []string{"terms", "adults_only", "suitability", "passed"} {
		step := got["step"].(string)
		if version[step], _ = got["version"].(string); len(version[step]) != 64 {
			t.Fatalf("the version of %s is %q", step, version[step])
		}
		got = h.gives(pass(step, version[step], true), 200, next)
	}
	disclosure, terms, adults, suitability := version["disclosure"], version["terms"], version["adults_only"], version["suitability"]

	h = newHall(t, 30)
	got = h.gives(read(), 200, "disclosure")
	want := map[string]any{"status": "sheet", "step": "disclosure", "number": 1.0, "total": 4.0, "version": disclosure,
		"heading": "You are talking with an AI", "body": got["body"], "audio": nil}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("the first sheet is %v, want %v", got, want)
	}

	// What does not read is refused before anything is asked.
	calls := h.store.Calls
	for name, r := range map[string]*http.Request{
		"no step":            pass("", disclosure, false),
		"a word of no step":  pass("age", disclosure, false),
		"attested as a word": pass("suitability", suitability, "true"),
		"not attested":       pass("suitability", suitability, false),
		"nothing said of it": signedIn(FrontDoorPassPath, `{"step":"suitability","version":"`+suitability+`"}`),
		"a decline of none":  signedIn(FrontDoorDeclinePath, `{"step":"age"}`),
	} {
		if h.gives(r, 400, "bad_request"); h.store.Calls != calls {
			t.Errorf("%s reached the store", name)
		}
	}

	h.gives(pass("terms", terms, false), 409, "front_door_moved")
	h.gives(pass("disclosure", terms, false), 409, "front_door_moved")
	got = h.gives(pass("disclosure", disclosure, false), 200, "terms")
	if got["purpose"] != "Practice." || got["body"] != "Be kind." || got["heading"] != nil || got["number"] != 2.0 {
		t.Errorf("the terms' sheet is %v", got)
	}
	if audio, there := got["audio"]; !there || audio != nil {
		t.Errorf("the place of the audio is %v, %v; want it there and null", audio, there)
	}
	h.gives(pass("disclosure", disclosure, false), 409, "front_door_moved")
	if got = h.gives(pass("terms", terms, false), 200, "adults_only"); got["purpose"] != nil {
		t.Errorf("the adults-only sheet has a purpose: %v", got)
	}
	h.gives(pass("adults_only", adults, false), 200, "suitability")
	h.gives(read(), 200, "suitability")
	if w := serve(h, signedIn(FrontDoorDeclinePath, `{"step":"suitability"}`)); w.Code != 204 || w.Body.Len() != 0 || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("a decline: %d %q %v", w.Code, w.Body.String(), w.Header())
	}
	h.gives(read(), 200, "disclosure")
	h.gives(pass("suitability", suitability, true), 409, "front_door_moved")
	h.gives(pass("disclosure", disclosure, false), 200, "terms")
	h.gives(pass("terms", terms, false), 200, "adults_only")
	h.gives(pass("adults_only", adults, false), 200, "suitability")
	if got = h.gives(pass("suitability", suitability, true), 200, "passed"); len(got) != 1 {
		t.Errorf("after the last sheet the answer is %v", got)
	}
	h.gives(read(), 200, "passed")
	if n := len(h.store.Consents); n != 2 {
		t.Errorf("%d acceptances, want the two", n)
	}

	h.serve(func(s *app.Snapshot) { s.Documents.Terms = "" })
	h.gives(read(), 503, "front_door_closed")
	h.gives(pass("disclosure", disclosure, false), 503, "front_door_closed")
	if w := serve(h, signedIn(FrontDoorDeclinePath, `{"step":"terms"}`)); w.Code != 204 {
		t.Errorf("a decline with the front door closed: %d", w.Code)
	}
	h.serve(func(*app.Snapshot) {})
	h.store.Err = errPlanted
	h.gives(read(), 503, "unavailable")
	h.gives(pass("disclosure", disclosure, false), 503, "unavailable")
	h.store.Err = nil

	h = newHall(t, 30)
	h.writes = 0
	h.gives(pass("disclosure", disclosure, false), 429, "too_many_requests")
	delete(h.store.Rows, "alice@example.test")
	h.gives(read(), 401, "signed_out")
	h.gives(pass("disclosure", disclosure, false), 401, "signed_out")

	h = newHall(t, 0)
	h.gives(read(), 503, "front_door_closed")
	h.gives(pass("disclosure", disclosure, false), 503, "front_door_closed")
	// A body that does not read is refused first, closed or not, and a decline is taken.
	calls = h.store.Calls
	h.gives(pass("suitability", suitability, false), 400, "bad_request")
	h.gives(pass("age", disclosure, false), 400, "bad_request")
	h.serve(func(s *app.Snapshot) { s.Documents.Suitability = "" })
	h.gives(pass("suitability", suitability, false), 400, "bad_request")
	if h.store.Calls != calls {
		t.Error("a body that does not read reached the store of a closed front door")
	}

	// The one refusal app's own does not come to here, and what the guard refuses first.
	mux, d := server()
	d.front = app.ErrFrontDoorFull
	if w := serve(mux, pass("disclosure", disclosure, false)); w.Code != 503 || errorCode(w) != "busy" {
		t.Errorf("with no place free: %d %s", w.Code, w.Body.String())
	}
	for _, pattern := range []string{FrontDoorPath, FrontDoorPassPath, FrontDoorDeclinePath} {
		mux, d := server()
		r := post(pattern, `{"step":"terms"}`)
		if w := serve(mux, r); w.Code != 401 || errorCode(w) != "signed_out" || d.pressed != "" || d.declined != 0 {
			t.Errorf("%s without a sign-in: %d %s", pattern, w.Code, w.Body.String())
		}
		d.notReady = true
		if w := serve(mux, request(pattern)); w.Code != 503 || errorCode(w) != "not_ready" {
			t.Errorf("%s before the instance is ready: %d %s", pattern, w.Code, w.Body.String())
		}
	}
}

func TestThePrivacyNoticeRoute(t *testing.T) {
	h := newHall(t, 30)
	ask := func() *http.Request { return httptest.NewRequest("GET", origin+"/v1/privacy-notice", nil) }
	got := h.gives(ask(), 200, "")
	text, _ := got["text"].(string)
	version, _ := got["version"].(string)
	if len(got) != 2 || !strings.HasPrefix(text, "We keep little.\n\nWhat this service adds\n\n") || !strings.Contains(text, "its voice is synthetic") || len(version) != 64 {
		t.Errorf("before sign-in the notice is %v; want both its parts, and a version", got)
	}
	h.serve(func(s *app.Snapshot) { s.Documents.PrivacyNotice = "" })
	h.gives(ask(), 404, "not_found")
}
