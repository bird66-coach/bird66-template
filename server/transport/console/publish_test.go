package console

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
)

type fakePublisher struct {
	reached  *int
	err      error
	state    app.PublishState
	list     []app.Revision
	written  string
	revision string
}

func (f *fakePublisher) State(context.Context) (app.PublishState, error) {
	*f.reached++
	return f.state, f.err
}
func (f *fakePublisher) Publish(_ context.Context, revision string) (app.Published, error) {
	*f.reached++
	f.revision = revision
	return app.Published{Commit: "c1", Confirmed: true}, f.err
}
func (f *fakePublisher) History(context.Context) ([]app.Revision, int, error) {
	*f.reached++
	return f.list, 3, f.err
}
func (f *fakePublisher) Export(_ context.Context, w io.Writer) error {
	*f.reached++
	if f.written != "" {
		_, _ = io.WriteString(w, f.written)
	}
	return f.err
}

type fakeConnector struct {
	reached      *int
	err          error
	operator     string
	organisation bool
	code, state  string
}

func (f *fakeConnector) Begin(operator string, organisation bool) (app.Registration, error) {
	*f.reached++
	f.operator, f.organisation = operator, organisation
	return app.Registration{Address: "https://github.com/settings/apps/new?state=s", Manifest: `{"name":"x"}`}, f.err
}
func (f *fakeConnector) Finish(_ context.Context, operator, code, state string) (app.Registered, error) {
	*f.reached++
	f.operator, f.code, f.state = operator, code, state
	if f.err != nil {
		return app.Registered{}, f.err
	}
	return app.Registered{AppID: "7", InstallPage: "https://github.com/apps/x/installations/new", Key: "THE-KEY-PLANT"}, nil
}

// publishServer is the console over a publisher and a connector the test holds.
func publishServer(t *testing.T) (http.Handler, *fakePublisher, *fakeConnector) {
	t.Helper()
	n := new(int)
	p, c := &fakePublisher{reached: n}, &fakeConnector{reached: n}
	mux := http.NewServeMux()
	Register(mux, Settings{Host: host, Origin: origin, Door: &fakeDoor{}, Site: site, Write: &fakeWriter{reached: n}, Publish: p, Connect: c,
		Log: slog.New(slog.DiscardHandler), Overview: func(context.Context) Overview { return Overview{} },
		Processors: func(context.Context) (app.Processors, error) { return app.Processors{}, nil },
		Hosts:      func(context.Context) (app.Hosts, error) { return app.Hosts{}, nil }})
	return mux, p, c
}

// TestTheIndexAloneMayPostToGitHub: one response opens the policy, by one host.
func TestTheIndexAloneMayPostToGitHub(t *testing.T) {
	mux, _, _ := publishServer(t)
	for _, route := range Routes {
		r := request(route.Pattern)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
		got := serve(mux, r).Header().Get("Content-Security-Policy")
		want := "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
		if route.Pattern == IndexPath {
			want = "default-src 'none'; script-src 'self'; style-src 'self'; font-src 'self'; img-src 'self'; connect-src 'self'; base-uri 'none'; form-action https://github.com; frame-ancestors 'none'"
		}
		if got != want {
			t.Errorf("%s answers %q, want %q", route.Pattern, got, want)
		}
	}
	// The index refused, for another host, is not the index.
	r := httptest.NewRequest(http.MethodGet, "https://another.example/", nil)
	if got := serve(mux, r).Header().Get("Content-Security-Policy"); !strings.Contains(got, "form-action 'none'") {
		t.Errorf("a refused index answers %q", got)
	}
}

func TestThePublishAnswers(t *testing.T) {
	mux, p, _ := publishServer(t)
	for _, c := range []struct {
		err    error
		status int
		body   string
	}{
		{nil, 200, `{"commit":"c1","confirmed":true}`},
		{&app.Refusal{More: 1, Findings: []app.Finding{{Field: "document", Label: "Course notes", Passage: "p", Rule: "CCR-10", Statement: "s"}}}, 422,
			`{"error":"refused","findings":[{"field":"document","label":"Course notes","passage":"p","rule":"CCR-10","statement":"s","withheld":false}],"more":1}`},
		{app.ErrDraftMoved, 409, `{"error":"draft_moved"}`},
		{app.ErrChecksUnavailable, 503, `{"error":"checks_unavailable"}`},
		{&app.Blocked{Word: "code_failed", Commit: "https://github.com/o/n/commit/c"}, 409, `{"error":"code_failed","page":"https://github.com/o/n/commit/c"}`},
		{&app.Blocked{Word: "github_unreachable"}, 503, `{"error":"github_unreachable","page":""}`},
		{app.ErrNotPublished, 500, `{"error":"not_published"}`},
	} {
		p.err = c.err
		w := serve(mux, signedIn(PublishPath, `{"revision_id":"r1"}`))
		if w.Code != c.status || strings.TrimSpace(w.Body.String()) != c.body || p.revision != "r1" || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%v: %d %s, want %d %s", c.err, w.Code, w.Body.String(), c.status, c.body)
		}
	}
}

func TestWhatTheRevisionsTabIsTold(t *testing.T) {
	mux, p, _ := publishServer(t)
	at := time.Date(2026, 12, 25, 1, 2, 3, 0, time.UTC)
	one := app.Revision{ID: "r1", Author: "operator", CreatedAt: at, ContentHash: "h", Checks: []app.CheckResult{{Check: "lexicon", Result: "passed"}},
		Commit: "c", CommitPage: "https://github.com/o/n/commit/c", Label: "failed", Reason: "checks_failed", Detail: "lexicon: failure", Overdue: true, Served: true}
	const row = `{"revision_id":"r1","author":"operator","created_at":"2026-12-25T01:02:03Z","content_hash":"h","checks":[{"check":"lexicon","result":"passed"}],` +
		`"commit":"c","commit_page":"https://github.com/o/n/commit/c","status":"failed","reason":"checks_failed","detail":"lexicon: failure","overdue":true,"served":true}`
	p.list = []app.Revision{one}
	p.state = app.PublishState{Repository: "o/n", Connected: true, Gate: "code_failed", GatePage: "g", Draft: &one, Served: "r0", Unserved: "other_build"}
	for pattern, want := range map[string]string{
		RevisionsPath:    `{"older":3,"revisions":[` + row + `]}`,
		PublishStatePath: `{"checking":null,"connected":true,"draft":` + row + `,"gate":"code_failed","gate_page":"g","repository":"o/n","served":"r0","unserved":"other_build"}`,
	} {
		if w := serve(mux, signedIn(pattern, "")); w.Code != 200 || strings.TrimSpace(w.Body.String()) != want {
			t.Errorf("%s: %d\n%s\nwant\n%s", pattern, w.Code, w.Body.String(), want)
		}
	}
	p.err, p.list = app.ErrStore, nil
	for _, pattern := range []string{RevisionsPath, PublishStatePath, ExportPath} {
		if w := serve(mux, signedIn(pattern, "")); w.Code != 503 || errorCode(t, w) != "store_unavailable" {
			t.Errorf("%s with the store away: %d %s", pattern, w.Code, w.Body.String())
		}
	}
}

func TestTheExport(t *testing.T) {
	mux, p, _ := publishServer(t)
	p.written = `{"schema":1,"revisions":[]}`
	w := serve(mux, signedIn(ExportPath, ""))
	if w.Code != 200 || w.Body.String() != p.written || w.Header().Get("Content-Disposition") != `attachment; filename="revisions.json"` ||
		w.Header().Get("Content-Type") != "application/json" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("%d %v %s", w.Code, w.Header(), w.Body.String())
	}
	// Cut short, the browser is not left with a file that looks whole.
	p.err = app.ErrStore
	srv := httptest.NewUnstartedServer(mux)
	srv.Config.ErrorLog = slog.NewLogLogger(slog.DiscardHandler, slog.LevelError)
	srv.Start()
	defer srv.Close()
	r := signedIn(ExportPath, "")
	req, err := http.NewRequest(http.MethodGet, srv.URL+r.URL.Path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host, req.Header = host, r.Header
	res, err := http.DefaultClient.Do(req)
	if err == nil {
		_, err = io.ReadAll(res.Body)
		res.Body.Close()
	}
	if err == nil {
		t.Error("an export cut short arrived as a whole one")
	}
}

func TestTheConnectFlow(t *testing.T) {
	mux, _, c := publishServer(t)
	w := serve(mux, signedIn(GitHubBeginPath, `{"organisation":true}`))
	if w.Code != 200 || c.operator != "op0001" || !c.organisation ||
		strings.TrimSpace(w.Body.String()) != `{"address":"https://github.com/settings/apps/new?state=s","manifest":"{\"name\":\"x\"}"}` {
		t.Errorf("begin: %d %s, as %s", w.Code, w.Body.String(), c.operator)
	}
	w = serve(mux, signedIn(GitHubFinishPath, `{"code":"a-code","state":"s"}`))
	var got map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 || len(got) != 3 || got["private_key"] != "THE-KEY-PLANT" ||
		got["app_id"] != "7" || c.code != "a-code" || c.state != "s" || w.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("finish: %d %s", w.Code, w.Body.String())
	}
	// No other answer holds it.
	for _, route := range Routes {
		if route.Pattern == GitHubFinishPath {
			continue
		}
		r := request(route.Pattern)
		r.AddCookie(&http.Cookie{Name: SessionCookie, Value: live})
		if strings.Contains(serve(mux, r).Body.String(), "THE-KEY-PLANT") {
			t.Errorf("%s answers with the key", route.Pattern)
		}
	}
	for pattern, code := range map[string]string{GitHubBeginPath: "not_begun", GitHubFinishPath: "not_finished"} {
		for _, e := range []struct {
			err    error
			status int
			word   string
		}{{&app.Blocked{Word: "state_refused"}, 409, "state_refused"}, {&app.Blocked{Word: "github_unreachable"}, 503, "github_unreachable"}, {errors.New("x"), 503, code}} {
			c.err = e.err
			if w := serve(mux, signedIn(pattern, `{}`)); w.Code != e.status || errorCode(t, w) != e.word {
				t.Errorf("%s with %v: %d %s", pattern, e.err, w.Code, w.Body.String())
			}
		}
		c.err = nil
		if w := serve(mux, signedIn(pattern, `not JSON`)); w.Code != 400 {
			t.Errorf("%s with no JSON: %d", pattern, w.Code)
		}
	}
}
