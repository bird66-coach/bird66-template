package main

import (
	"context"
	cryptorand "crypto/rand"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/infra/extract"
	"mentor.example/server/infra/github"
	"mentor.example/server/infra/github/githubtest"
	"mentor.example/server/storage/console"
	"mentor.example/server/storage/roles"
	"mentor.example/server/storage/secret"
	consolehttp "mentor.example/server/transport/console"
)

func noState(context.Context) (app.PublishState, error) { return app.PublishState{}, app.ErrStore }

// always is a copy that holds the lock.
func always() error { return nil }

var instanceBuild = strings.Repeat("1b", 32)

// connected is the configuration of an instance with an App, read by config.Load itself
// from the variables a deployment sets.
func connected(t *testing.T, base string, s secret.Secrets, hub *githubtest.GitHub) config.Config {
	t.Helper()
	onlyOwnVariables(t)
	for k, v := range map[string]string{
		"INSTANCE_DATABASE_URL": base, "INSTANCE_SECRET": string(s.Current), "INSTANCE_VENDOR_API_KEY": "placeholder-credential",
		"INSTANCE_GITHUB_REPOSITORY": githubtest.Repository, "INSTANCE_GITHUB_APP_ID": githubtest.AppID, "INSTANCE_GITHUB_APP_PRIVATE_KEY": hub.KeyPEM(),
	} {
		t.Setenv(k, v)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

// draftOf saves a first draft through the write path, as the console would, and returns it.
func draftOf(t *testing.T, base, prefix string, s secret.Secrets, name string) string {
	t.Helper()
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	ps := loadPack(goodPack(t), newLogger(io.Discard, slog.LevelError))
	w := app.NewWriter(console.New(pools.DB(roles.Console)), testLexicon(t), ps.verified, time.Now,
		app.DocumentSettings{Extract: extract.Text, Random: cryptorand.Reader})
	saved, err := w.Save(context.Background(), app.Author{Kind: "operator", ID: "abcdefghijklmnopqrstuvwxyz"}, "", app.Change{Field: "name", Text: name})
	if err != nil {
		t.Fatal(err)
	}
	return saved.RevisionID
}

// testLexicon is lists of the test's own: the tree's pack compiles none until its lists are
// signed.
func testLexicon(t *testing.T) func() *core.CompiledLexicon {
	t.Helper()
	term := func(name string) []core.LexiconTerm {
		return []core.LexiconTerm{{Term: name, Profiles: []string{"core", "teaching_profile"}}}
	}
	l, err := core.NewLexicon([]core.LexiconList{
		{ID: "professional", Rule: "CCR-10", Terms: term("diagnose")}, {ID: "outcome", Rule: "CCR-11", Terms: term("reduce anxiety")},
		{ID: "condition", Rule: "CCR-24", Terms: term("depression")}, {ID: "approval", Rule: "CCR-12", Terms: term("clinically proven")},
		{ID: "option", Rule: "CCR-12", OperatorOption: true, Terms: term("endorsed")},
	})
	if err != nil {
		t.Fatal(err)
	}
	return func() *core.CompiledLexicon { return l }
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(retry) {
		if done() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

// land puts a revision on the hub's branch by a publisher of the test's own, as another
// process did before this one started.
func land(t *testing.T, super *sql.DB, base, prefix string, s secret.Secrets, hub *githubtest.GitHub, id string) string {
	t.Helper()
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	hub.Result(hub.Head(), instanceBuild, "success")
	ps := loadPack(goodPack(t), newLogger(io.Discard, slog.LevelError))
	p := app.NewPublisher(context.Background(), app.PublisherSettings{
		GitHub:     github.New(github.Settings{Base: hub.URL, Repository: githubtest.Repository, AppID: githubtest.AppID, Key: hub.Key, Now: time.Now}),
		Repository: githubtest.Repository, Store: console.New(pools.DB(roles.Console)), Lexicon: testLexicon(t),
		Pack: func() core.Pack { return ps.pack }, Build: instanceBuild, Served: &app.Served{}, Ready: always, Now: time.Now, Log: slog.New(slog.DiscardHandler),
	})
	got, err := p.Publish(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return got.Commit
}

// TestARunningInstanceServesWhatPassed runs the whole of it: the loop, the client, the
// store and the signed pack's own composition, from a commit that passed to the member's
// stylesheet, and a restart of the same build with GitHub silent.
func TestARunningInstanceServesWhatPassed(t *testing.T) {
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	cfg := connected(t, base, s, hub)
	if !slices.Contains(cfg.AllowList, config.GitHubAPIHost) {
		t.Errorf("the allow-list %v does not name GitHub's API", cfg.AllowList)
	}
	id := draftOf(t, base, prefix, s, "Example Studio")
	commit := land(t, super, base, prefix, s, hub, id)
	hub.Result(commit, instanceBuild, "success")

	// One pack for both starts: the fixture signs the second it is made in, and another pack
	// is not what this build has served.
	key, held := rand.Int63(), goodPack(t)
	as := func(o *options) { o.identity, o.gitHub = instanceBuild, hub.URL }
	c := startWith(t, cfg, prefix, key, held, as)
	line := `msg="revision served" revision=` + id + ` commit=` + commit
	waitFor(t, "the revision is served", func() bool { return strings.Contains(c.out.String(), line) })
	if _, message, ok := hub.Tag("revision-" + id); !ok || !strings.HasSuffix(message, "build "+instanceBuild+"\n") {
		t.Errorf("the tag says %q", message)
	}
	c.stop(t)

	hub.Silence(true)
	c = startWith(t, cfg, prefix, key, held, as)
	waitFor(t, "it is served again without GitHub", func() bool { return strings.Contains(c.out.String(), line) })
	if status(t, c.base+"/v1/theme.css") != 200 {
		t.Error("the member stylesheet does not answer")
	}
}

// TestAnUnconnectedInstanceCallsNobody: with no App there is no client, so several looks
// make no request, and the gate says why.
func TestAnUnconnectedInstanceCallsNobody(t *testing.T) {
	_, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	draftOf(t, base, prefix, s, "Example Studio")
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	quiet := newLogger(io.Discard, slog.LevelError)
	// The repository may be named before there is an App.
	cfg := config.Config{GitHub: config.GitHubConfig{Repository: githubtest.Repository}}
	pub := newPublishing(context.Background(), always, cfg, hub.URL, console.New(pools.DB(roles.Console)), loadPack(goodPack(t), quiet), &app.Served{}, testLexicon(t), instanceBuild, time.Now, quiet)
	for range 5 {
		pub.publisher.Pass(context.Background())
	}
	st, err := pub.publisher.State(context.Background())
	if err != nil || st.Gate != "github_not_connected" || st.Draft == nil {
		t.Errorf("the state is %+v, %v", st, err)
	}
	if calls := hub.Calls(""); len(calls) != 0 {
		t.Errorf("an instance with no App called GitHub: %v", calls)
	}
}

// TestTheLoopStopsBeforeTheLock: at a stop the look in hand is ended, and the publishing
// loop is waited for before the server stops and the lock goes.
func TestTheLoopStopsBeforeTheLock(t *testing.T) {
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	cfg := connected(t, base, s, hub)
	id := draftOf(t, base, prefix, s, "Example Studio")
	land(t, super, base, prefix, s, hub, id)

	// GitHub takes a call and says nothing until the test ends.
	asked, release := make(chan struct{}, 1), make(chan struct{})
	defer close(release)
	hub.On("repository", func(http.ResponseWriter, func(http.ResponseWriter)) {
		select {
		case asked <- struct{}{}:
		default:
		}
		<-release
	})
	served := make(chan struct{})
	c := startWith(t, cfg, prefix, rand.Int63(), goodPack(t), func(o *options) {
		o.identity, o.gitHub = instanceBuild, hub.URL
		step := o.step
		o.step = func(name string) {
			step(name)
			if name == "served" {
				close(served)
			}
		}
		// The loop is slow to end, and nothing after it may have gone by then.
		o.looped = func() {
			select {
			case <-served:
				t.Error("the server had stopped before the publishing loop ended")
			case <-time.After(500 * time.Millisecond):
			}
		}
	})
	<-asked
	begun := time.Now()
	c.stop(t)
	if took := time.Since(begun); took > 5*time.Second {
		t.Errorf("the stop took %v: a call in hand was not ended", took)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if want := []string{"not_ready", "maintenance_stopped", "publishing_stopped", "served", "closed"}; !slices.Equal(c.steps, want) {
		t.Errorf("the steps are %v, want %v", c.steps, want)
	}
}

// TestTheLoopIsWaitedFor: the loop's own function returns only when the look in hand has.
func TestTheLoopIsWaitedFor(t *testing.T) {
	_, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	var out safeBuffer
	log := newLogger(&out, slog.LevelDebug)
	id := draftOf(t, base, prefix, s, "Example Studio")
	hub.Result(hub.Head(), instanceBuild, "success")
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	life, stop := context.WithCancel(context.Background())
	defer stop()
	pub := newPublishing(life, always, connected(t, base, s, hub), hub.URL, console.New(pools.DB(roles.Console)), loadPack(goodPack(t), log), &app.Served{}, testLexicon(t), instanceBuild, time.Now, log)

	// A publish is in hand when the stop comes: it ends, and what it left is put right.
	hub.On("move branch", func(http.ResponseWriter, func(http.ResponseWriter)) {
		stop()
		panic(http.ErrAbortHandler)
	})
	if got, err := pub.publisher.Publish(context.Background(), id); err != nil || got.Confirmed {
		t.Errorf("the publish in hand ended as %+v, %v", got, err)
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		publishLoop(life, pub.publisher, func() error { return nil }, retry, nil)
	}()
	select {
	case <-ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the loop did not end with the instance")
	}
	if n := len(hub.Calls("compare")); n != 0 {
		t.Errorf("after the stop the loop asked GitHub %d times", n)
	}
}

// TestLogScanPath7GitHub plants the key, the code, the state, a status's sentence and
// GitHub's own words in every place the publishing half can meet them, and reads what an
// instance wrote.
func TestLogScanPath7GitHub(t *testing.T) {
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	cfg := connected(t, base, s, hub)
	id := draftOf(t, base, prefix, s, planted["words"])
	commit := land(t, super, base, prefix, s, hub, id)
	hub.Post(commit, githubtest.Status{Context: "conformance", State: "failure", Description: planted["transcript"], Login: githubtest.Actions, Type: "Bot"})

	c := startWith(t, cfg, prefix, rand.Int63(), goodPack(t), func(o *options) { o.identity, o.gitHub = instanceBuild, hub.URL })
	waitFor(t, "the revision failed", func() bool {
		return strings.Contains(c.out.String(), `msg="revision failed" revision=`+id+` commit=`+commit+` reason=checks_failed`)
	})
	c.stop(t)

	// The console's own steps, over the same logger.
	pools, err := roles.Open(base, prefix, s)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	log := newLogger(c.out, slog.LevelDebug)
	ps := loadPack(goodPack(t), log)
	cfg.Console = config.ConsoleConfig{Origin: consoleOrigin, Host: consoleHost}
	unconnected := cfg
	unconnected.GitHub = config.GitHubConfig{Repository: githubtest.Repository}
	store := console.New(pools.DB(roles.Console))
	mount := func(cfg config.Config) http.Handler {
		return routes(cfg, draftDoor{}, nil, store, ps, testLexicon(t),
			newPublishing(context.Background(), always, cfg, hub.URL, store, ps, &app.Served{}, testLexicon(t), instanceBuild, time.Now, log), false, func() error { return nil }, time.Now, log)
	}
	on, off := mount(cfg), mount(unconnected)
	begin := consolePost(off, "/v1/console/github/begin", `{}`)
	var form struct{ Address string }
	if err := json.Unmarshal(begin.Body.Bytes(), &form); err != nil {
		t.Fatal(err)
	}
	_, state, _ := strings.Cut(form.Address, "state=")
	code := hub.Code()
	wrong := consolePost(off, "/v1/console/github/finish", `{"code":"`+planted["code"]+`","state":"`+planted["nonce"]+`"}`)
	finish := consolePost(off, "/v1/console/github/finish", `{"code":"`+code+`","state":"`+state+`"}`)
	if wrong.Code != http.StatusConflict || finish.Code != http.StatusOK || !strings.Contains(finish.Body.String(), "PRIVATE KEY") {
		t.Fatalf("path 7 control: the flow answered %d and %d", wrong.Code, finish.Code)
	}
	hub.On("repository", githubtest.Answer(403, planted["output"]))
	if w := consolePost(on, "/v1/console/publish", `{"revision_id":"`+planted["body"]+`"}`); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "github_refused") {
		t.Fatalf("path 7 control: the publish answered %d %s", w.Code, w.Body.String())
	}
	out := c.out.String()
	for _, line := range []string{`msg="github call failed" call=repository status=403`, `msg="publish refused" reason=github_refused`} {
		if !strings.Contains(out, line) {
			t.Errorf("path 7 control: no line %q:\n%s", line, out)
		}
	}
	banned := leaked(out)
	pem := strings.Split(strings.TrimSpace(hub.KeyPEM()), "\n")
	for _, secret := range append([]string{code, state, "INSTALLATION-PLANT", "WEBHOOK-PLANT", "CLIENT-PLANT", "PRIVATE KEY", "eyJ", "state=", hub.Key.D.String()}, pem[1:len(pem)-1]...) {
		if strings.Contains(out, secret) {
			banned = append(banned, secret)
		}
	}
	if len(banned) > 0 {
		t.Errorf("path 7: the publishing half wrote %q:\n%s", banned, out)
	}
	r := httptest.NewRequest(http.MethodGet, "https://"+consoleHost+"/v1/console/publish", nil)
	r.AddCookie(&http.Cookie{Name: consolehttp.SessionCookie, Value: planted["cookie"]})
	later := httptest.NewRecorder()
	off.ServeHTTP(later, r)
	if later.Code != http.StatusOK || strings.Contains(later.Body.String(), "PRIVATE") {
		t.Errorf("a later answer is %d and holds the key, or is no answer", later.Code)
	}
}
