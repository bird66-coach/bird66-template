package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/infra/github/githubtest"
)

// start gives the test a GitHub and a client of its App, on one set clock.
func start(t *testing.T) (*githubtest.GitHub, *Client, *time.Time) {
	t.Helper()
	g := githubtest.Start()
	t.Cleanup(g.Close)
	at := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return at }
	g.Now = clock
	return g, New(Settings{Base: g.URL, Repository: githubtest.Repository, AppID: githubtest.AppID, Key: g.Key, Now: clock}), &at
}

func TestTheAppToken(t *testing.T) {
	g, c, now := start(t)
	ctx := context.Background()
	// The App was given more than it may use: the token is asked for with the two.
	g.Granted["administration"] = "write"
	var asked struct {
		Repositories []string
		Permissions  map[string]string
	}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := new(bytes.Buffer)
		_, _ = body.ReadFrom(r.Body)
		if strings.HasSuffix(r.URL.Path, "/access_tokens") {
			_ = json.Unmarshal(body.Bytes(), &asked)
		}
		out, _ := http.NewRequest(r.Method, g.URL+r.URL.RequestURI(), body)
		out.Header = r.Header
		res, err := http.DefaultClient.Do(out)
		if err != nil {
			t.Error(err)
			return
		}
		defer res.Body.Close()
		w.WriteHeader(res.StatusCode)
		b := new(bytes.Buffer)
		_, _ = b.ReadFrom(res.Body)
		_, _ = w.Write(b.Bytes())
	}))
	defer proxy.Close()
	c.s.Base = proxy.URL

	head := func() {
		t.Helper()
		if h, err := c.Head(ctx); err != nil || h.SHA != g.Head() || h.Branch != "main" {
			t.Fatalf("Head = %+v, %v", h, err)
		}
	}
	head()
	if !slices.Equal(asked.Repositories, []string{"example-mentor"}) || len(asked.Permissions) != 2 ||
		asked.Permissions["contents"] != "write" || asked.Permissions["statuses"] != "read" {
		t.Errorf("the token was asked for with %+v", asked)
	}
	for _, step := range []struct {
		on    time.Duration
		mints int
	}{{54 * time.Minute, 1}, {time.Minute + time.Second, 2}} {
		*now = now.Add(step.on)
		head()
		if n := len(g.Calls("token")); n != step.mints {
			t.Errorf("after %v more, %d tokens were made, want %d", step.on, n, step.mints)
		}
	}

	// The claims are good on a clock a minute from GitHub's, either way, and are not good
	// for longer than GitHub takes.
	for _, skew := range []time.Duration{-59 * time.Second, 59 * time.Second} {
		fresh := New(c.s)
		fresh.s.Now = func() time.Time { return now.Add(skew) }
		if _, err := fresh.Head(ctx); err != nil {
			t.Errorf("a clock %v from GitHub's: %v", skew, err)
		}
	}

	// A token GitHub no longer takes is replaced on the call after.
	g.On("repository", githubtest.Answer(401, "Bad credentials"))
	if _, err := c.Head(ctx); !errors.Is(err, ErrRefused) {
		t.Errorf("a 401: %v", err)
	}
	g.On("repository", nil)
	before := len(g.Calls("token"))
	head()
	if len(g.Calls("token")) != before+1 {
		t.Error("a refused token was used again")
	}

	// An App that was given less is refused.
	g.Granted["contents"] = "read"
	if _, err := New(c.s).Head(ctx); !errors.Is(err, ErrRefused) || status(err) != 422 {
		t.Errorf("an App with less: %v", err)
	}
}

func TestTheErrorClasses(t *testing.T) {
	g, c, _ := start(t)
	ctx := context.Background()
	if _, err := c.Head(ctx); err != nil { // the token is in hand
		t.Fatal(err)
	}
	const plant = "BODY-PLANT-0001"
	with := func(status int, message string, headers ...string) githubtest.Hook {
		return func(w http.ResponseWriter, next func(http.ResponseWriter)) {
			for i := 0; i < len(headers); i += 2 {
				w.Header().Set(headers[i], headers[i+1])
			}
			githubtest.Answer(status, message+plant)(w, next)
		}
	}
	raw := func(body string) githubtest.Hook {
		return func(w http.ResponseWriter, _ func(http.ResponseWriter)) { _, _ = w.Write([]byte(body)) }
	}
	for _, s := range []struct {
		name   string
		hook   githubtest.Hook
		class  error
		status int
	}{
		{"cut", githubtest.HangUp, ErrUnreachable, 0},
		{"500", with(500, ""), ErrUnreachable, 500},
		{"503", with(503, ""), ErrUnreachable, 503},
		{"429", with(429, ""), ErrUnreachable, 429},
		{"403 with a time to wait", with(403, "", "Retry-After", "60"), ErrUnreachable, 403},
		{"403 with nothing remaining", with(403, "", "X-RateLimit-Remaining", "0"), ErrUnreachable, 403},
		{"403 that names a limit", with(403, "You have exceeded a secondary rate limit. "), ErrUnreachable, 403},
		{"403", with(403, "Resource not accessible by integration", "X-RateLimit-Remaining", "4999"), ErrRefused, 403},
		{"401", with(401, ""), ErrRefused, 401},
		{"404", with(404, ""), ErrRefused, 404},
		{"422", with(422, ""), ErrRefused, 422},
		{"a redirect", with(301, "", "Location", "/elsewhere"), ErrRefused, 301},
		{"no JSON", raw(plant), ErrRefused, 200},
		{"another shape", raw(`{"message":"` + plant + `"}`), ErrRefused, 200},
		{"an answer with no end", raw(strings.Repeat(plant, maxAnswer/len(plant)+1)), ErrRefused, 200},
	} {
		if _, err := c.Head(ctx); err != nil {
			t.Fatalf("before %s: %v", s.name, err)
		}
		g.On("repository", s.hook)
		_, err := c.Head(ctx)
		g.On("repository", nil)
		var e *Error
		if !errors.As(err, &e) || !errors.Is(err, s.class) || e.Status != s.status || e.Call != "repository" {
			t.Errorf("%s: %v (%+v), want %v with %d", s.name, err, e, s.class, s.status)
			continue
		}
		for _, secret := range []string{plant, g.URL, "127.0.0.1", "example", "INSTALLATION-PLANT", "Bearer"} {
			if strings.Contains(err.Error(), secret) {
				t.Errorf("%s: the error's text holds %q: %s", s.name, secret, err)
			}
		}
	}

	// A branch that will not move is its own class, and only that refusal is.
	head := g.Head()
	side, err := c.CreateCommit(ctx, "side", g.Commit(head).Tree, head)
	if err != nil {
		t.Fatal(err)
	}
	landed := g.Push("another", map[string][]byte{"a": []byte("b")})
	if err := c.MoveBranch(ctx, "main", side); !errors.Is(err, ErrMoved) || g.Head() != landed {
		t.Errorf("a branch that moved: %v, and main is at %s", err, g.Head())
	}
	for status, class := range map[int]error{409: ErrMoved, 422: ErrRefused, 403: ErrRefused, 502: ErrUnreachable} {
		g.On("move branch", with(status, "Repository rule violations found. "))
		if err := c.MoveBranch(ctx, "main", landed); !errors.Is(err, class) {
			t.Errorf("%d to a move: %v, want %v", status, err, class)
		}
	}
	// It moved, and what came back says nothing: not a refusal.
	g.On("move branch", raw(`{}`))
	if err := c.MoveBranch(ctx, "main", landed); !errors.Is(err, ErrUnreachable) {
		t.Errorf("an answer in no shape to a move: %v", err)
	}
	g.On("move branch", nil)

	// A request the caller ends has no answer.
	ended, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.Head(ended); !errors.Is(err, ErrUnreachable) {
		t.Errorf("an ended context: %v", err)
	}
}

func TestNoRedirectIsFollowed(t *testing.T) {
	var reached int
	second := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }))
	defer second.Close()
	g, c, _ := start(t)
	to := func(w http.ResponseWriter, _ func(http.ResponseWriter)) {
		w.Header().Set("Location", second.URL)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}
	for _, call := range []string{"conversion", "installation", "token", "repository"} {
		g.On(call, to)
		var err error
		if call == "conversion" {
			_, err = Convert(context.Background(), g.URL, g.Code())
		} else {
			_, err = c.Head(context.Background())
		}
		if !errors.Is(err, ErrRefused) || status(err) != http.StatusTemporaryRedirect {
			t.Errorf("%s: %v", call, err)
		}
		g.On(call, nil)
	}
	if reached != 0 {
		t.Errorf("the second host was called %d times", reached)
	}
}

func TestTheRepositorysCalls(t *testing.T) {
	g, c, _ := start(t)
	ctx := context.Background()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	first := g.Head()

	// A tree in the place of one entry, a commit on it, and the branch moved to it.
	blob, err := c.CreateBlob(ctx, []byte("some\x00bytes"))
	must(err)
	inner, err := c.CreateTree(ctx, "", []Entry{{"deep/file.txt", ModeFile, TypeBlob, blob}, {"manifest.json", ModeFile, TypeBlob, blob}})
	must(err)
	root, err := c.CreateTree(ctx, g.Commit(first).Tree, []Entry{{"content", ModeDirectory, TypeTree, inner.SHA}})
	must(err)
	sha, err := c.CreateCommit(ctx, "a message", root.SHA, first)
	must(err)
	if on, err := c.Contains(ctx, "main", sha); err != nil || on {
		t.Errorf("a commit on no branch: %v, %v", on, err)
	}
	must(c.MoveBranch(ctx, "main", sha))
	files := g.Files(sha)
	if len(files) != 4 || files["content/deep/file.txt"] != "some\x00bytes" || files["README.md"] == "" || g.Commit(sha).Named {
		t.Errorf("the commit holds %q, %+v", files, g.Commit(sha))
	}
	whole, err := c.Tree(ctx, inner.SHA, true)
	must(err)
	if len(whole.Entries) != 3 || !slices.ContainsFunc(whole.Entries, func(e Entry) bool { return e == Entry{"deep/file.txt", ModeFile, TypeBlob, blob} }) {
		t.Errorf("the tree read whole is %+v", whole)
	}
	body, err := c.Blob(ctx, blob)
	must(err)
	if string(body) != "some\x00bytes" {
		t.Errorf("the blob is %q", body)
	}

	for _, at := range []string{first, sha} {
		if on, err := c.Contains(ctx, "main", at); err != nil || !on {
			t.Errorf("%s is on main: %v, %v", at, on, err)
		}
	}
	if on, err := c.Contains(ctx, "main", strings.Repeat("0", 40)); err != nil || on {
		t.Errorf("a commit that is nowhere: %v, %v", on, err)
	}
	g.On("repository", githubtest.Answer(404, "Not Found"))
	if _, err := c.Contains(ctx, "main", strings.Repeat("0", 40)); !errors.Is(err, ErrRefused) {
		t.Errorf("a repository that is not there was read as a commit that is not: %v", err)
	}
	g.On("repository", nil)

	for range 3 {
		g.Push("more", map[string][]byte{"n": []byte(g.Head())})
	}
	line, err := c.Line(ctx, g.Head(), 4)
	must(err)
	if len(line) != 4 || line[0].SHA != g.Head() || line[3].SHA != sha || line[3].Tree != root.SHA {
		t.Errorf("the line is %+v", line)
	}
	if line, err = c.Line(ctx, g.Head(), 20); err != nil || len(line) != 5 || line[4].SHA != first {
		t.Errorf("the whole line is %+v, %v", line, err)
	}

	// The newest status of the one context, on whatever page it is.
	if _, ok, err := c.NewestStatus(ctx, sha, "conformance"); err != nil || ok {
		t.Errorf("a commit with no status: %v, %v", ok, err)
	}
	g.Post(sha, githubtest.Status{Context: "conformance", State: "pending", Login: "older"})
	g.Post(sha, githubtest.Status{Context: "conformance", State: "success", Login: "newer", Type: "Bot"})
	for range 150 {
		g.Post(sha, githubtest.Status{Context: "conformance/other", State: "failure"})
	}
	if s, ok, err := c.NewestStatus(ctx, sha, "conformance"); err != nil || !ok || s.State != "success" || s.Creator.Login != "newer" || s.Creator.Type != "Bot" {
		t.Errorf("NewestStatus = %+v, %v, %v", s, ok, err)
	}

	if _, ok, err := c.Report(ctx, sha); err != nil || ok {
		t.Errorf("a report that is not there: %v, %v", ok, err)
	}
	g.PutReport(sha, []byte(`{"schema":1}`))
	if body, ok, err := c.Report(ctx, sha); err != nil || !ok || string(body) != `{"schema":1}` {
		t.Errorf("Report = %q, %v, %v", body, ok, err)
	}
	g.PutReport(sha, bytes.Repeat([]byte("x"), maxReport+1))
	if _, _, err := c.Report(ctx, sha); !errors.Is(err, ErrRefused) {
		t.Errorf("a report past its bound: %v", err)
	}

	if _, ok, err := c.Tag(ctx, "revision-a"); err != nil || ok {
		t.Errorf("a tag that is not there: %v, %v", ok, err)
	}
	must(c.CreateTag(ctx, "revision-a", sha, "one\ntwo\n"))
	if at, ok, err := c.Tag(ctx, "revision-a"); err != nil || !ok || at != sha {
		t.Errorf("Tag = %s, %v, %v", at, ok, err)
	}
	if at, message, ok := g.Tag("revision-a"); !ok || at != sha || message != "one\ntwo\n" {
		t.Errorf("the tag holds %s %q", at, message)
	}
	if err := c.CreateTag(ctx, "revision-a", first, "again"); !errors.Is(err, ErrRefused) {
		t.Errorf("a tag made twice: %v", err)
	}
}

func TestTheManifest(t *testing.T) {
	text, err := Manifest("console.a-very-long-host-name-indeed.example", "https://console.a.example")
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"name":"console.a-very-long-host-name-inde","url":"https://console.a.example",` +
		`"hook_attributes":{"active":false,"url":"https://console.a.example"},"redirect_url":"https://console.a.example/",` +
		`"public":false,"default_permissions":{"contents":"write","statuses":"read"},"default_events":[]}`
	if text != want {
		t.Errorf("the manifest is\n%s\nwant\n%s", text, want)
	}
	for _, c := range []struct{ got, want string }{
		{RegisterAddress("an-owner", false, "a b"), "https://github.com/settings/apps/new?state=a+b"},
		{RegisterAddress("an-owner", true, "s"), "https://github.com/organizations/an-owner/settings/apps/new?state=s"},
		{InstallAddress("the-app"), "https://github.com/apps/the-app/installations/new"},
		{CommitAddress("o/n", "abc"), "https://github.com/o/n/commit/abc"},
	} {
		if c.got != c.want {
			t.Errorf("%s, want %s", c.got, c.want)
		}
	}

	g, _, _ := start(t)
	code := g.Code()
	a, err := Convert(context.Background(), g.URL, code)
	if err != nil || a.AppID != githubtest.AppID || a.Slug != githubtest.AppSlug || a.Key != g.KeyPEM() {
		t.Errorf("Convert = %s %s, %v", a.AppID, a.Slug, err)
	}
	if _, err := Convert(context.Background(), g.URL, code); !errors.Is(err, ErrRefused) {
		t.Errorf("a code used twice: %v", err)
	}
}
