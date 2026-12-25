package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/infra/github"
	"mentor.example/server/infra/github/githubtest"
	"mentor.example/server/storage/console"
)

var (
	testBuild  = strings.Repeat("b1", 32)
	otherBuild = strings.Repeat("b2", 32)
)

// press is a Publisher over a bench's own database and a GitHub of its own, on a clock the
// test sets. Its repository's newest commit passed with the running build.
type press struct {
	*bench
	p      *Publisher
	hub    *githubtest.GitHub
	served *Served
	now    time.Time
	log    bytes.Buffer
	stop   context.CancelFunc
	ready  error // why this copy may not write
}

func newPress(t *testing.T) *press {
	t.Helper()
	x := &press{bench: newBench(t), hub: githubtest.Start(), now: time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)}
	t.Cleanup(x.hub.Close)
	x.hub.Now = func() time.Time { return x.now }
	x.start(testBuild)
	x.hub.Result(x.hub.Head(), testBuild, "success")
	return x
}

// start makes the publisher of a new process of a build, which holds nothing in memory.
func (x *press) start(build string) {
	life, stop := context.WithCancel(context.Background())
	x.t.Cleanup(stop)
	clock := func() time.Time { return x.now }
	x.stop, x.served = stop, &Served{}
	x.p = NewPublisher(life, PublisherSettings{
		GitHub:     github.New(github.Settings{Base: x.hub.URL, Repository: githubtest.Repository, AppID: githubtest.AppID, Key: x.hub.Key, Now: clock}),
		Repository: githubtest.Repository, Store: x.store, Build: build, Served: x.served, Now: clock, Ready: func() error { return x.ready },
		Lexicon: func() *core.CompiledLexicon { return x.lexicon },
		Pack:    func() core.Pack { return x.pack },
		Log:     slog.New(slog.NewTextHandler(&x.log, nil)),
	})
}

func (x *press) pass() {
	x.t.Helper()
	x.p.Pass(context.Background())
}

func (x *press) publish(id string) string {
	x.t.Helper()
	got, err := x.p.Publish(context.Background(), id)
	if err != nil || !got.Confirmed || got.Commit != x.hub.Head() {
		x.t.Fatalf("Publish = %+v, %v; the branch is at %s", got, err, x.hub.Head())
	}
	return got.Commit
}

// land saves a name, publishes it, and has CI pass it.
func (x *press) land(name string) (id, commit string) {
	x.t.Helper()
	id = x.save(Change{Field: "name", Text: name}).RevisionID
	commit = x.publish(id)
	x.hub.Result(commit, testBuild, "success")
	x.pass()
	x.serves(id)
	return id, commit
}

func (x *press) serves(id string) {
	x.t.Helper()
	if now, _ := x.served.Current(); now.RevisionID != id {
		x.t.Errorf("the revision served is %.12s, want %.12s\n%s", now.RevisionID, id, x.log.String())
	}
}

// row is a revision's status and commit, as stored.
func (x *press) row(id string) (status, commit string) {
	x.t.Helper()
	if err := x.super.QueryRow(`SELECT status, coalesce(commit_sha, '') FROM revision WHERE revision_id = $1`, id).Scan(&status, &commit); err != nil {
		x.t.Fatal(err)
	}
	return status, commit
}

func (x *press) at(id, status string) {
	x.t.Helper()
	if got, _ := x.row(id); got != status {
		x.t.Errorf("the revision is %s, want %s\n%s", got, status, x.log.String())
	}
}

// events is how many times the log says that a revision was served.
func (x *press) events(id string) int {
	x.t.Helper()
	var n int
	if err := x.super.QueryRow(`SELECT count(*) FROM event_log WHERE event_type = 'revision_served' AND version = $1`, id).Scan(&n); err != nil {
		x.t.Fatal(err)
	}
	return n
}

// shown is a revision as the tab shows it.
func (x *press) shown(id string) Revision {
	x.t.Helper()
	list, _, err := x.p.History(context.Background())
	if err != nil {
		x.t.Fatal(err)
	}
	for _, r := range list {
		if r.ID == id {
			return r
		}
	}
	x.t.Fatalf("the history does not hold %s", id)
	return Revision{}
}

func (x *press) state() PublishState {
	x.t.Helper()
	st, err := x.p.State(context.Background())
	if err != nil {
		x.t.Fatal(err)
	}
	return st
}

func TestPublishCommitsTheWholeSnapshot(t *testing.T) {
	x := newPress(t)
	x.hub.Push("somebody's file", map[string][]byte{"content/stray.txt": []byte("x"), "docs/a/b.md": []byte("kept")})
	x.hub.Result(x.hub.Head(), testBuild, "success")
	x.save(Change{Field: "name", Text: "Example Studio"})
	x.save(Change{Field: "intended_purpose", Text: "A place to practise."})
	id := x.save(Change{Field: "logo", Image: encoded(t, "png")}).RevisionID

	check := func(id string, files int) {
		t.Helper()
		head := x.hub.Head()
		before := x.hub.Files(head)
		commit := x.publish(id)
		c := x.hub.Commit(commit)
		if !slices.Equal(c.Parents, []string{head}) || c.Message != "Publish revision "+id || c.Named {
			t.Errorf("the commit is %+v, want one parent %s, the fixed message and no author named", c, head)
		}
		if at, held := x.row(id); at != "publishing" || held != commit {
			t.Errorf("the row is %s %s", at, held)
		}
		snap, err := x.store.Snapshot(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		manifest, err := core.VerifySnapshot(snap)
		if err != nil || len(snap.Files) != files {
			t.Fatalf("%d files, %v", len(snap.Files), err)
		}
		want := map[string]string{"content/manifest.json": string(manifest)}
		for path, body := range snap.Bodies {
			want["content/"+path] = string(body)
		}
		for path, body := range before {
			if !strings.HasPrefix(path, "content/") {
				want[path] = body
			}
		}
		after := x.hub.Files(commit)
		for path := range want {
			if after[path] != want[path] {
				t.Errorf("%s is %.40q, want %.40q", path, after[path], want[path])
			}
		}
		if len(after) != len(want) {
			t.Errorf("the commit holds %d files, want %d", len(after), len(want))
		}
		x.hub.Result(commit, testBuild, "success")
		x.pass()
		x.serves(id)
	}
	check(id, 4) // the model's file is one
	// A file dropped from the snapshot is dropped from the branch.
	check(x.save(Change{Field: "intended_purpose", Text: ""}).RevisionID, 3)

	// A branch that already holds the snapshot is not given a second commit of it.
	again := x.save(Change{Field: "name", Text: "Another"}).RevisionID
	commit := x.publish(again)
	if _, err := x.super.Exec(`ALTER TABLE revision DISABLE TRIGGER guard`); err != nil {
		t.Fatal(err)
	}
	if _, err := x.super.Exec(`UPDATE revision SET status = 'draft', commit_sha = NULL WHERE revision_id = $1`, again); err != nil {
		t.Fatal(err)
	}
	if _, err := x.super.Exec(`ALTER TABLE revision ENABLE TRIGGER guard`); err != nil {
		t.Fatal(err)
	}
	x.hub.Result(commit, testBuild, "success")
	objects := x.hub.Objects()
	if got := x.publish(again); got != commit || x.hub.Objects() != objects {
		t.Errorf("published as %s with %d new objects, want %s and none", got, x.hub.Objects()-objects, commit)
	}
}

func TestPublishRefuses(t *testing.T) {
	const name = "Example Studio"
	ctx := context.Background()
	// Each case leaves a draft that may not be published, and says why.
	for _, c := range []struct {
		word string
		set  func(x *press, draft string) string
	}{
		{wordNotConnected, func(x *press, d string) string { x.p.GitHub = nil; return d }},
		{wordBuildUnknown, func(x *press, d string) string { x.p.Build = "none"; return d }},
		{wordUnreachable, func(x *press, d string) string { x.hub.Silence(true); return d }},
		{wordRefused, func(x *press, d string) string {
			x.hub.On("installation", githubtest.Answer(404, "Not Found"))
			return d
		}},
		{wordRevisionChecking, func(x *press, d string) string {
			x.publish(d)
			return x.save(Change{Field: "tagline", Text: "Clear words."}).RevisionID
		}},
		{wordCodeChecking, func(x *press, d string) string { x.hub.Push("code", map[string][]byte{"a": []byte("b")}); return d }},
		{wordCodeChecking, func(x *press, d string) string {
			x.hub.Post(x.hub.Head(), githubtest.Status{Context: "conformance", State: "success", Description: "ok; build " + testBuild, Login: "somebody", Type: "User"})
			return d
		}},
		{wordCodeFailed, func(x *press, d string) string {
			x.hub.Result(x.hub.Push("code", map[string][]byte{"a": []byte("b")}), otherBuild, "failure")
			return d
		}},
		{wordCodeFailed, func(x *press, d string) string {
			x.hub.Post(x.hub.Head(), githubtest.Status{Context: "conformance", State: "error", Description: "no verdict", Login: githubtest.Actions, Type: "Bot"})
			return d
		}},
		{wordCodeNotDeployed, func(x *press, d string) string {
			x.hub.Result(x.hub.Push("code", map[string][]byte{"a": []byte("b")}), otherBuild, "success")
			return d
		}},
		{wordCodeFailed, func(x *press, d string) string {
			// Under a revision that never reported lies a code commit that failed: the parent
			// answers.
			x.publish(d)
			d = x.save(Change{Field: "tagline", Text: "Clear words."}).RevisionID
			x.now = x.now.Add(overdueAfter)
			x.hub.Result(x.hub.Commit(x.hub.Head()).Parents[0], otherBuild, "failure")
			return d
		}},
		{wordNothingToPublish, func(x *press, d string) string {
			x.hub.Result(x.publish(d), testBuild, "success")
			x.pass()
			return d
		}},
		{"moved", func(*press, string) string { return packHash }},
		{"finding", func(x *press, d string) string { x.lexicon = lists(x.t, "studio"); return d }},
		{"unchecked", func(x *press, d string) string { x.lexicon = nil; return d }},
		{"damaged", func(x *press, d string) string {
			for _, stmt := range []string{`ALTER TABLE content_file DISABLE TRIGGER ALL`, `UPDATE content_file SET body = body || ' '`} {
				if _, err := x.super.Exec(stmt); err != nil {
					x.t.Fatal(err)
				}
			}
			return d
		}},
		{wordRerunNeeded, func(x *press, d string) string {
			x.hub.Result(x.publish(d), testBuild, "failure")
			x.pass()
			x.at(d, "failed")
			return d
		}},
	} {
		t.Run(c.word, func(t *testing.T) {
			x := newPress(t)
			id := c.set(x, x.save(Change{Field: "name", Text: name}).RevisionID)
			objects, head := x.hub.Objects(), x.hub.Head()
			var before string
			_ = x.super.QueryRow(`SELECT string_agg(status || coalesce(commit_sha, ''), ',' ORDER BY revision_id) FROM revision`).Scan(&before)
			_, err := x.p.Publish(ctx, id)
			var blocked *Blocked
			var refusal *Refusal
			switch c.word {
			case "moved":
				if !errors.Is(err, ErrDraftMoved) {
					t.Errorf("another revision: %v", err)
				}
			case "finding":
				if !errors.As(err, &refusal) || len(refusal.Findings) != 1 || refusal.Findings[0].Field != "name" ||
					refusal.Findings[0].Passage != "Example Studio" || refusal.Findings[0].Statement == "" {
					t.Errorf("a snapshot the lists now refuse: %v, %+v", err, refusal.Findings)
				}
			case "unchecked":
				if !errors.Is(err, ErrChecksUnavailable) {
					t.Errorf("no lexicon: %v", err)
				}
			case "damaged":
				if !errors.Is(err, ErrNotPublished) || !errors.Is(err, core.ErrSnapshotIntegrity) || !strings.Contains(x.log.String(), "publish failed") {
					t.Errorf("a stored byte that does not match: %v", err)
				}
			default:
				if !errors.As(err, &blocked) || blocked.Word != c.word {
					t.Fatalf("%v, want %s", err, c.word)
				}
				if blocked.Unavailable() != (c.word == wordUnreachable) {
					t.Errorf("Unavailable is %v", blocked.Unavailable())
				}
			}
			var after string
			_ = x.super.QueryRow(`SELECT string_agg(status || coalesce(commit_sha, ''), ',' ORDER BY revision_id) FROM revision`).Scan(&after)
			if x.hub.Objects() != objects || x.hub.Head() != head || after != before {
				t.Errorf("a refusal left %d objects, the branch at %s and the rows %s; before: %d, %s, %s",
					x.hub.Objects(), x.hub.Head(), after, objects, head, before)
			}
			// What the tab says before anybody presses the button is the same word.
			if blocked != nil && c.word != wordRerunNeeded {
				x.pass()
				if g := x.state().Gate; g != c.word {
					t.Errorf("the gate shown is %q, want %q", g, c.word)
				}
			}
		})
	}

	t.Run("open after a content commit failed", func(t *testing.T) {
		x := newPress(t)
		bad := x.save(Change{Field: "name", Text: name}).RevisionID
		x.hub.Result(x.publish(bad), testBuild, "failure")
		x.pass()
		x.at(bad, "failed")
		x.publish(x.save(Change{Field: "name", Text: "Example Room"}).RevisionID)
	})
	t.Run("open over an overdue revision", func(t *testing.T) {
		x := newPress(t)
		stuck := x.save(Change{Field: "name", Text: name}).RevisionID
		x.publish(stuck)
		next := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
		x.now = x.now.Add(overdueAfter - time.Second)
		x.pass()
		if g := x.state().Gate; g != wordRevisionChecking || x.shown(stuck).Overdue || x.p.Every() != checkingEvery {
			t.Errorf("a second before the hour the gate is %q, every %v", g, x.p.Every())
		}
		x.now = x.now.Add(time.Second)
		x.pass()
		if g := x.state().Gate; g != "" || !x.shown(stuck).Overdue || x.p.Every() != idleEvery {
			t.Errorf("at the hour the gate is %q, every %v", g, x.p.Every())
		}
		x.publish(next)
	})
	t.Run("before GitHub is read", func(t *testing.T) {
		x := newPress(t)
		if g := x.state().Gate; g != wordNotReadYet {
			t.Errorf("the gate is %q", g)
		}
		x.pass()
		if g := x.state().Gate; g != wordNothingToPublish {
			t.Errorf("with no revision the gate is %q", g)
		}
	})
}

func TestAPublishThatDoesNotLand(t *testing.T) {
	ctx := context.Background()
	draft := func(x *press) string { return x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID }

	t.Run("another commit landed first", func(t *testing.T) {
		x := newPress(t)
		id := draft(x)
		var other string
		x.hub.On("create commit", func(w http.ResponseWriter, next func(http.ResponseWriter)) {
			next(w)
			other = x.hub.Push("a merge", map[string][]byte{"a": []byte("b")})
		})
		_, err := x.p.Publish(ctx, id)
		var blocked *Blocked
		if !errors.As(err, &blocked) || blocked.Word != wordBranchMoved {
			t.Errorf("%v, want %s", err, wordBranchMoved)
		}
		if x.hub.Head() != other {
			t.Error("the other commit is no longer the branch's")
		}
		x.at(id, "draft")
	})
	t.Run("a rule refuses the move", func(t *testing.T) {
		x := newPress(t)
		id := draft(x)
		x.hub.Result(x.publish(id), testBuild, "failure")
		x.pass()
		x.at(id, "failed")
		x.hub.Result(x.hub.Push("undo", map[string][]byte{"content/manifest.json": nil, "content/branding/business.json": nil}), testBuild, "success")
		x.hub.On("move branch", githubtest.Answer(422, "Repository rule violations found"))
		_, err := x.p.Publish(ctx, id)
		var blocked *Blocked
		if !errors.As(err, &blocked) || blocked.Word != wordRefused {
			t.Errorf("%v, want %s", err, wordRefused)
		}
		x.at(id, "draft")
		if r := x.shown(id); r.Label != "draft" || r.Reason != "" || r.Commit != "" {
			t.Errorf("it is shown as %+v", r)
		}
	})
	t.Run("no answer, and it did not land", func(t *testing.T) {
		x := newPress(t)
		id, head := draft(x), x.hub.Head()
		x.hub.On("move branch", githubtest.HangUp)
		got, err := x.p.Publish(ctx, id)
		if err != nil || got.Confirmed {
			t.Fatalf("Publish = %+v, %v", got, err)
		}
		x.at(id, "publishing")
		x.hub.On("move branch", nil)
		x.pass()
		x.at(id, "draft")
		if x.hub.Head() != head {
			t.Error("the branch moved")
		}
		x.publish(id)
	})
	t.Run("no answer, and it landed", func(t *testing.T) {
		x := newPress(t)
		id := draft(x)
		x.hub.On("move branch", githubtest.HangUpAfter)
		got, err := x.p.Publish(ctx, id)
		if err != nil || got.Confirmed || x.hub.Head() != got.Commit {
			t.Fatalf("Publish = %+v, %v; the branch is at %s", got, err, x.hub.Head())
		}
		x.pass()
		x.at(id, "publishing")
		x.hub.Result(got.Commit, testBuild, "success")
		x.pass()
		x.serves(id)
	})
	t.Run("a stop between the row and the branch", func(t *testing.T) {
		x := newPress(t)
		id, head := draft(x), x.hub.Head()
		x.hub.On("move branch", func(http.ResponseWriter, func(http.ResponseWriter)) {
			x.at(id, "publishing")
			x.stop()
			panic(http.ErrAbortHandler)
		})
		if got, err := x.p.Publish(ctx, id); err != nil || got.Confirmed {
			t.Errorf("Publish = %+v, %v", got, err)
		}
		_, err := x.p.Publish(ctx, id)
		var blocked *Blocked
		if !errors.As(err, &blocked) || blocked.Word != wordStopping || !blocked.Unavailable() {
			t.Errorf("a publish after the stop: %v", err)
		}
		x.start(testBuild)
		x.pass()
		x.at(id, "draft")
		if x.hub.Head() != head {
			t.Error("the branch moved")
		}
	})
	t.Run("the browser went away", func(t *testing.T) {
		x := newPress(t)
		id := draft(x)
		gone, leave := context.WithCancel(ctx)
		x.hub.On("create commit", func(w http.ResponseWriter, next func(http.ResponseWriter)) { leave(); next(w) })
		if got, err := x.p.Publish(gone, id); err != nil || !got.Confirmed {
			t.Errorf("Publish = %+v, %v", got, err)
		}
	})
}

func TestOnlyAPassedCommitIsServed(t *testing.T) {
	x := newPress(t)
	older, _ := x.land("Example Studio")
	id := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
	commit := x.publish(id)

	post := func(state, description string) {
		x.hub.Post(commit, githubtest.Status{Context: "conformance", State: state, Description: description, Login: githubtest.Actions, Type: "Bot"})
	}
	good := map[string]any{"schema": 1, "commit": commit, "build_identity": testBuild, "state": "success", "later": "a key of a later story"}
	put := func(key string, value any) {
		r := map[string]any{}
		for k, v := range good {
			r[k] = v
		}
		if key != "" {
			r[key] = value
		}
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		x.hub.PutReport(commit, b)
	}
	const says = "every check passed; build "
	// Each leaves one condition unmet, and what is met stays so. None of them is a failure.
	for _, c := range []struct {
		name, reason string
		set          func()
	}{
		{"no status", reasonNoStatus, func() { put("", nil) }},
		{"a pending one", reasonPending, func() { post("pending", says+testBuild) }},
		{"a word GitHub does not document", reasonPending, func() { post("skipped", says+testBuild) }},
		{"another build", reasonOtherBuild, func() { post("success", says+otherBuild) }},
		{"no build", reasonOtherBuild, func() { post("success", "every check passed") }},
		{"a build that is not at the end", reasonOtherBuild, func() { post("success", says+testBuild+" or so") }},
		{"no report", reasonReportMissing, func() { post("success", says+testBuild); x.hub.PutReport(commit, nil) }},
		{"a report of another commit", reasonReportDiffers, func() { put("commit", strings.Repeat("0", 40)) }},
		{"a report of another build", reasonReportDiffers, func() { put("build_identity", otherBuild) }},
		{"a report of no success", reasonReportDiffers, func() { put("state", "failure") }},
		{"a report in another form", reasonReportDiffers, func() { put("schema", 2) }},
		{"a report that is not JSON", reasonReportDiffers, func() { x.hub.PutReport(commit, []byte("success")) }},
	} {
		c.set()
		x.pass()
		x.serves(older)
		x.at(id, "publishing")
		if r := x.shown(id); r.Label != "checking" || r.Reason != c.reason {
			t.Errorf("%s: shown as %s %s, want checking %s", c.name, r.Label, r.Reason, c.reason)
		}
	}

	// A later commit that passed is no evidence unless it carries exactly the snapshot. The
	// revision's own commit has no report, so nothing but these could pass it.
	x.hub.PutReport(commit, nil)
	const file = "content/branding/business.json"
	body := []byte(x.hub.Files(commit)[file])
	for name, change := range map[string]func() string{
		"a file more":     func() string { return x.hub.Push("c", map[string][]byte{"content/extra.txt": []byte("x")}) },
		"a file less":     func() string { return x.hub.Push("c", map[string][]byte{"content/extra.txt": nil, file: nil}) },
		"another byte":    func() string { return x.hub.Push("c", map[string][]byte{file: append([]byte(" "), body...)}) },
		"a link":          func() string { return x.hub.PushMode("c", map[string][]byte{file: body}, "120000") },
		"an executable":   func() string { return x.hub.PushMode("c", map[string][]byte{file: body}, "100755") },
		"no content":      func() string { return x.hub.Push("c", map[string][]byte{file: nil, "content/manifest.json": nil}) },
		"no manifest":     func() string { return x.hub.Push("c", map[string][]byte{file: body, "content/manifest.json": nil}) },
		"a manifest else": func() string { return x.hub.Push("c", map[string][]byte{"content/manifest.json": []byte("{}")}) },
	} {
		x.hub.Rewind(commit)
		x.hub.Result(change(), testBuild, "success")
		x.pass()
		x.serves(older)
		if s, _ := x.row(id); s != "publishing" {
			t.Fatalf("%s: the revision is %s", name, s)
		}
	}
	x.hub.Rewind(commit)

	// A build with no identity matches nothing, not even its own word.
	x.start("none")
	post("success", says+"none")
	put("build_identity", "none")
	x.pass()
	if _, ok := x.served.Current(); ok {
		t.Error("a build with no identity serves")
	}
	x.at(id, "publishing")
	if r := x.shown(id); r.Reason != reasonOtherBuild {
		t.Errorf("a build with no identity waits for %s, want %s", r.Reason, reasonOtherBuild)
	}

	// The files differ from what was stored: a failure, by the judgement's own word.
	x.start(testBuild)
	post("success", says+testBuild)
	put("", nil)
	x.hub.On("blob", func(w http.ResponseWriter, _ func(http.ResponseWriter)) { _, _ = w.Write([]byte("other bytes")) })
	x.pass()
	x.serves(older)
	x.at(id, "failed")
	if r := x.shown(id); r.Label != "failed" || r.Reason != reasonCommitDiffers {
		t.Errorf("shown as %s %s", r.Label, r.Reason)
	}
	// And with every condition met it passes: nothing above was held back by another fault.
	x.hub.On("blob", nil)
	x.now = x.now.Add(idleEvery)
	x.pass()
	x.serves(id)

	// A failure goes on serving what was served.
	bad := x.save(Change{Field: "name", Text: "Example Hall"}).RevisionID
	x.hub.Result(x.publish(bad), testBuild, "failure")
	x.pass()
	x.at(bad, "failed")
	x.serves(id)
}

func TestTheStatusIsReadStrictly(t *testing.T) {
	x := newPress(t)
	id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	commit := x.publish(id)
	x.hub.Result(commit, testBuild, "success")
	x.hub.On("statuses", githubtest.HangUp) // so that no pass reads the good one alone
	x.pass()
	x.hub.On("statuses", nil)
	says := "ok; build " + testBuild
	add := func(context, state, login, kind string) {
		x.hub.Post(commit, githubtest.Status{Context: context, State: state, Description: says, Login: login, Type: kind})
	}
	for _, c := range []struct {
		name, reason string
		set          func()
	}{
		{"a newer pending one over a success", reasonPending, func() { add("conformance", "pending", githubtest.Actions, "Bot") }},
		{"a success of another context", reasonPending, func() { add("conformance/server", "success", githubtest.Actions, "Bot") }},
		{"a person's success", reasonNotCI, func() { add("conformance", "success", "github-actions", "User") }},
		{"another App's success", reasonNotCI, func() { add("conformance", "success", "example-mentor-console[bot]", "Bot") }},
		{"a person of the same name", reasonNotCI, func() { add("conformance", "success", githubtest.Actions, "User") }},
	} {
		c.set()
		x.pass()
		x.at(id, "publishing")
		if r := x.shown(id); r.Reason != c.reason {
			t.Errorf("%s: %s, want %s", c.name, r.Reason, c.reason)
		}
	}
	if _, ok := x.served.Current(); ok {
		t.Error("something is served")
	}
	add("conformance", "success", githubtest.Actions, "Bot")
	for range 120 {
		add("another", "failure", githubtest.Actions, "Bot")
	}
	x.pass()
	x.serves(id)
}

func TestAPassWritesTheTagTheEventAndTheStatus(t *testing.T) {
	x := newPress(t)
	id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	commit := x.publish(id)
	x.hub.Result(commit, testBuild, "success")
	nothing := func(what string) {
		t.Helper()
		if _, ok := x.served.Current(); ok || x.events(id) != 0 {
			t.Errorf("%s: served %v, %d events", what, ok, x.events(id))
		}
	}

	// The tag comes first, and a refused one is waited for.
	x.hub.On("create ref", githubtest.Answer(422, "Repository rule violations found"))
	x.pass()
	x.at(id, "publishing")
	nothing("a refused tag")
	if r := x.shown(id); r.Reason != reasonTagRefused {
		t.Errorf("the reason is %s", r.Reason)
	}
	x.hub.On("create ref", githubtest.HangUp)
	x.pass()
	nothing("no answer to the tag")

	// Somebody moves the row while the tag is made: the event is not written without it.
	name := "revision-" + id
	x.hub.On("create ref", func(w http.ResponseWriter, next func(http.ResponseWriter)) {
		x.at(id, "publishing")
		nothing("while the tag is made")
		if _, err := x.super.Exec(`UPDATE revision SET status = 'failed' WHERE revision_id = $1`, id); err != nil {
			t.Error(err)
		}
		next(w)
	})
	x.pass()
	x.at(id, "failed")
	nothing("the status could not move")
	x.hub.On("create ref", nil)

	// The tag that is there is on the commit, and is taken as made.
	x.now = x.now.Add(idleEvery)
	made := len(x.hub.Calls("create tag"))
	x.pass()
	x.at(id, "passed")
	x.serves(id)
	at, message, ok := x.hub.Tag(name)
	now, _ := x.served.Current()
	want := fmt.Sprintf("assembled-prompt %s\ncontent %s\npack %s\nbuild %s\n", now.PromptHash, now.ContentHash, packHash, testBuild)
	if !ok || at != commit || message != want || len(x.hub.Calls("create tag")) != made || x.events(id) != 1 {
		t.Errorf("the tag is on %s with %q; %d events", at, message, x.events(id))
	}
	if _, held := x.row(id); held != commit {
		t.Errorf("the row's commit is %s", held)
	}

	// A second pass writes nothing, and nor does a new process.
	x.start(testBuild)
	x.pass()
	x.pass()
	if x.events(id) != 1 || len(x.hub.Tags()) != 1 {
		t.Errorf("%d events, the tags %v", x.events(id), x.hub.Tags())
	}

	// A tag of the name on another commit is not moved, and nothing passes over it.
	next := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
	x.hub.PlantTag("revision-"+next, commit)
	x.hub.Result(x.publish(next), testBuild, "success")
	x.pass()
	x.at(next, "publishing")
	x.serves(id)
	if at, _, _ := x.hub.Tag("revision-" + next); at != commit || x.shown(next).Reason != reasonTagRefused {
		t.Errorf("the planted tag is on %s, and the reason is %s", at, x.shown(next).Reason)
	}
}

// TestTheServedPromptTracesToTheTag walks from the hash a session would record to the
// commit whose files made the prompt.
func TestTheServedPromptTracesToTheTag(t *testing.T) {
	x := newPress(t)
	x.land("Example Studio")
	id, _ := x.land("Example Room")
	now, _ := x.served.Current()

	var version, pack string
	if err := x.super.QueryRow(`SELECT version, pack_hash FROM event_log WHERE event_type = 'revision_served' AND prompt_hash = $1`, now.PromptHash).
		Scan(&version, &pack); err != nil || version != id || pack != packHash {
		t.Fatalf("the hash leads to %s %s, %v", version, pack, err)
	}
	commit, message, ok := x.hub.Tag("revision-" + version)
	if !ok || !strings.Contains(message, "assembled-prompt "+now.PromptHash+"\n") {
		t.Fatalf("the revision's tag says %q", message)
	}
	manifest := x.hub.Files(commit)["content/manifest.json"]
	if core.HashOf([]byte(manifest)) != version {
		t.Error("the tagged commit's manifest is not the revision's")
	}
	_, files, err := core.ParseManifest([]byte(manifest))
	if err != nil {
		t.Fatal(err)
	}
	if hash, err := core.ContentHash(files); err != nil || hash != now.ContentHash {
		t.Errorf("its files make the content hash %s, %v", hash, err)
	}
	if hash, err := core.AssembledPromptHash(now.ContentHash, packHash, core.PromptBlockVersions(), testBuild); err != nil || hash != now.PromptHash {
		t.Errorf("the hash made again is %s, %v", hash, err)
	}
}

func TestARestartServesWithoutGitHub(t *testing.T) {
	x := newPress(t)
	id, _ := x.land("Example Studio")
	other := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
	x.publish(other)
	x.hub.Silence(true)

	x.start(testBuild)
	if _, ok := x.served.Current(); ok {
		t.Fatal("a new process serves before it has looked")
	}
	x.pass()
	x.serves(id)
	x.at(other, "publishing")
	if css, _ := x.served.Current(); css.Pack.Hash != packHash {
		t.Error("what is served holds no pack")
	}

	x.start(otherBuild)
	x.pass()
	if _, ok := x.served.Current(); ok {
		t.Error("another build serves what no run of it tested")
	}
	x.hub.Silence(false)
	x.pass()
	if _, ok := x.served.Current(); ok || x.state().Unserved != reasonOtherBuild {
		t.Errorf("served %v, and the reason is %q", ok, x.state().Unserved)
	}
}

func TestACodeDeployCarriesTheSnapshot(t *testing.T) {
	x := newPress(t)
	id, commit := x.land("Example Studio")
	code := x.hub.Push("code", map[string][]byte{"server/main.go": []byte("package main // two\n")})
	x.start(otherBuild)
	x.pass()
	if _, ok := x.served.Current(); ok {
		t.Error("served before the code commit's run")
	}
	x.hub.Result(code, otherBuild, "success")
	x.pass()
	x.serves(id)
	if s, held := x.row(id); s != "passed" || held != commit {
		t.Errorf("the row is %s %s, want it as it was", s, held)
	}
	if at, _, ok := x.hub.Tag("revision-" + id + "-" + code[:12]); !ok || at != code {
		t.Errorf("the tags are %v", x.hub.Tags())
	}
	if n := x.events(id); n != 2 {
		t.Errorf("%d events, want one for each build", n)
	}
	x.pass()
	if n := x.events(id); n != 2 || len(x.hub.Tags()) != 2 {
		t.Errorf("a second pass made %d events, %v", n, x.hub.Tags())
	}
}

func TestAReRun(t *testing.T) {
	t.Run("the same files are another revision", func(t *testing.T) {
		x := newPress(t)
		x.land("Example Studio")
		second, _ := x.land("Example Room")
		third := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
		commit := x.publish(third)
		x.pass()
		x.at(third, "publishing")
		x.serves(second)
		// Nor when a later commit has the instance look along the branch: the first revision's
		// commit has the same files, passed under this build, and lies further back.
		x.hub.Push("code", map[string][]byte{"main.go": []byte("package main")})
		x.pass()
		x.at(third, "publishing")
		x.serves(second)
		x.hub.Result(commit, testBuild, "success")
		x.pass()
		x.serves(third)
	})
	t.Run("failed and then passed, passed and then failed", func(t *testing.T) {
		x := newPress(t)
		first, _ := x.land("Example Studio")
		id := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
		commit := x.publish(id)
		x.hub.Result(commit, testBuild, "failure")
		x.pass()
		x.at(id, "failed")
		// While the run goes again, the reason it failed for is still the reason.
		x.now = x.now.Add(idleEvery)
		x.hub.Post(commit, githubtest.Status{Context: "conformance", State: "pending", Login: githubtest.Actions, Type: "Bot"})
		x.pass()
		if r := x.shown(id); r.Reason != reasonChecksFailed {
			t.Errorf("the reason is %s", r.Reason)
		}
		x.hub.Result(commit, testBuild, "success")
		x.pass()
		x.serves(first) // once a minute, and the minute has not gone
		x.now = x.now.Add(idleEvery)
		x.pass()
		x.at(id, "passed")
		x.serves(id)
		x.hub.Result(commit, testBuild, "failure")
		x.now = x.now.Add(idleEvery)
		x.pass()
		x.at(id, "passed")
		x.serves(id)
		x.start(testBuild)
		x.pass()
		x.serves(id)
	})
	t.Run("an older one that passes late", func(t *testing.T) {
		x := newPress(t)
		old := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
		commit := x.publish(old)
		x.now = x.now.Add(overdueAfter)
		id, _ := x.land("Example Room")
		x.hub.Result(commit, testBuild, "success")
		x.pass()
		x.at(old, "passed")
		x.serves(id)
		if n := x.events(old); n != 0 || !slices.Equal(x.hub.Tags(), []string{"revision-" + id}) {
			t.Errorf("%d events, the tags %v", n, x.hub.Tags())
		}
	})
	t.Run("a failed one that a later code commit carried through", func(t *testing.T) {
		x := newPress(t)
		id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
		commit := x.publish(id)
		x.hub.Result(commit, testBuild, "failure")
		x.pass()
		x.at(id, "failed")
		code := x.hub.Push("code", map[string][]byte{"a": []byte("b")})
		x.hub.Result(code, otherBuild, "success")
		x.start(otherBuild)
		x.pass()
		x.serves(id)
		if s, held := x.row(id); s != "passed" || held != commit {
			t.Errorf("the row is %s %s", s, held)
		}
		if at, _, _ := x.hub.Tag("revision-" + id + "-" + code[:12]); at != code {
			t.Errorf("the tags are %v", x.hub.Tags())
		}
	})
}

// TestACopyWithoutTheLockPublishesNothing: a copy that does not hold the lock, or loses it
// while GitHub is asked, moves neither the row nor the branch.
func TestACopyWithoutTheLockPublishesNothing(t *testing.T) {
	another := errors.New("the lock is another's")
	for name, lose := range map[string]func(x *press){
		"before it is asked": func(x *press) { x.ready = another },
		"while GitHub is asked": func(x *press) {
			x.hub.On("create commit", func(w http.ResponseWriter, next func(http.ResponseWriter)) {
				x.ready = another
				next(w)
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			x := newPress(t)
			id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
			head, calls := x.hub.Head(), len(x.hub.Calls(""))
			lose(x)
			_, err := x.p.Publish(context.Background(), id)
			var blocked *Blocked
			if !errors.As(err, &blocked) || blocked.Word != wordNotReady || !blocked.Unavailable() {
				t.Errorf("Publish = %v, want %s", err, wordNotReady)
			}
			x.at(id, "draft")
			if x.hub.Head() != head {
				t.Error("the branch moved")
			}
			if n := len(x.hub.Calls("")) - calls; name == "before it is asked" && n != 0 {
				t.Errorf("GitHub was called %d times by a copy that may not publish", n)
			}
		})
	}
}

// TestACopyWithoutTheLockPassesNothing: a pass that loses the lock while GitHub is asked
// writes nothing after that, as a publish does not: not the tag, not the status, not the
// event, and nothing is served. The copy that holds the lock finishes the work on its own.
func TestACopyWithoutTheLockPassesNothing(t *testing.T) {
	another := errors.New("the lock is another's")
	x := newPress(t)
	first := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	x.hub.Result(x.publish(first), testBuild, "success")
	x.hub.On("statuses", func(w http.ResponseWriter, next func(http.ResponseWriter)) {
		x.ready = another
		next(w)
	})
	x.pass()
	x.at(first, "publishing")
	if _, ok := x.served.Current(); ok {
		t.Error("a copy without the lock served")
	}
	if n, tags := x.events(first), x.hub.Tags(); n != 0 || len(tags) != 0 {
		t.Errorf("a copy without the lock wrote %d events and the tags %v", n, tags)
	}
	x.hub.On("statuses", nil)
	x.ready = nil
	x.pass()
	x.serves(first)

	// Nor does it put back a publish that did not land.
	second := x.save(Change{Field: "intended_purpose", Text: "A place to practise."}).RevisionID
	x.hub.On("move branch", githubtest.HangUp)
	if got, err := x.p.Publish(context.Background(), second); err != nil || got.Confirmed {
		t.Fatalf("Publish = %+v, %v", got, err)
	}
	x.hub.On("move branch", nil)
	x.ready = another
	x.pass()
	x.at(second, "publishing")
	x.ready = nil
	x.pass()
	x.at(second, "draft")

	// Nor does it write that a revision failed.
	third := x.save(Change{Field: "intended_purpose", Text: "A place to practise, daily."}).RevisionID
	x.hub.Result(x.publish(third), testBuild, "failure")
	x.ready = another
	x.pass()
	x.at(third, "publishing")
	x.ready = nil
	x.pass()
	x.at(third, "failed")
	x.serves(first)
}

// TestARefusedPublishClosesTheGate: what a publish was told by GitHub is what the tab says
// from then on, and not only after the next look.
func TestARefusedPublishClosesTheGate(t *testing.T) {
	x := newPress(t)
	id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	x.pass()
	if g := x.state().Gate; g != "" {
		t.Fatalf("the gate is %s before", g)
	}
	x.hub.Silence(true)
	if _, err := x.p.Publish(context.Background(), id); err == nil {
		t.Fatal("published to a silent GitHub")
	}
	if g := x.state().Gate; g != wordUnreachable {
		t.Errorf("the gate is %q, want %s", g, wordUnreachable)
	}
	x.hub.Silence(false)
	x.pass()
	if g := x.state().Gate; g != "" {
		t.Errorf("the gate is %s after GitHub answered", g)
	}
}

// TestAnOverlayThePackRefuses serves a snapshot with an overlay, and then runs the same
// instance on a later pack that has the operator's language, and on one that no longer covers
// a market the operator serves.
func TestAnOverlayThePackRefuses(t *testing.T) {
	x := newPress(t)
	french := testPack()
	french.Statements = append(french.Statements, packStatements("fr")...)
	bare := testPack()
	bare.Resources = bare.Resources[1:]

	older, _ := x.land("Example Workshop")
	x.save(Change{Field: "crisis_statements", Statements: []StatementSet{frenchSet()}})
	x.save(Change{Field: "crisis_resources", Resources: []ResourceRow{serviceRow("FR", "fr")}})
	x.save(Change{Field: "markets", Markets: []string{"FR", "US"}})
	x.save(Change{Field: "break_prompt_minutes", Text: "45"})
	x.save(Change{Field: "no_decision_turn", Text: "on"})
	id, _ := x.land("Example Studio")
	now, _ := x.served.Current()
	if n := len(now.Pack.Resources); n != 3 || !now.Pack.Resources[2].Resources[0].Operator || len(now.Pack.Statements) != 10 || !now.Pack.Statements[9].Operator {
		t.Errorf("the pack served is not the composed one: %d entries, %d statements", n, len(now.Pack.Statements))
	}
	if !slices.Equal(now.Markets, core.Markets{"FR", "US"}) || now.Limits != (core.Limits{BreakPromptMinutes: 45, SpendCeilingUSD: 50}) || now.Options.NoDecisionTurn != "on" {
		t.Errorf("served beside it: %v, %+v, %+v", now.Markets, now.Limits, now.Options)
	}
	draft := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID

	for _, c := range []struct {
		name  string
		pack  core.Pack
		want  Finding
		words string
	}{
		{"a pack that covers French", french, Finding{Field: "crisis_statements", Label: "fr", Rule: "CCR-18", Passage: frenchSet().RiskToSelf}, wordOverlayRefused},
		{"a pack that covers no market", bare, Finding{Field: "markets", Label: "US", Rule: "CCR-19", Passage: "US"}, wordMarketUncovered},
	} {
		x.pack = c.pack
		objects := x.hub.Objects()
		_, err := x.p.Publish(context.Background(), draft)
		var refusal *Refusal
		c.want.Statement, _ = core.RuleStatement(c.want.Rule)
		if !errors.As(err, &refusal) || !slices.Equal(refusal.Findings, []Finding{c.want}) || x.hub.Objects() != objects {
			t.Errorf("%s: at a publish %v, %+v, with %d objects made; want %+v", c.name, err, refusal, x.hub.Objects()-objects, c.want)
		}
		x.at(draft, "draft")
		x.serves(id)

		// At a start, by the log alone and by GitHub.
		for _, build := range []string{testBuild, otherBuild} {
			x.start(build)
			x.hub.Result(x.hub.Head(), build, "success")
			x.pass()
			x.pass()
			if _, ok := x.served.Current(); ok {
				t.Errorf("%s: a composition that was refused is served", c.name)
			}
			if st := x.state(); st.Unserved != c.words || st.Served != "" || x.shown(id).Reason != c.words {
				t.Errorf("%s: the state is %+v, want %s", c.name, st, c.words)
			}
			if r := x.shown(older); r.Reason != "" {
				t.Errorf("%s: an older revision is given the newest's fault: %s", c.name, r.Reason)
			}
		}
		x.at(id, "passed")
		x.pack = testPack()
		x.start(testBuild)
		x.hub.Result(x.hub.Head(), testBuild, "success")
		x.pass()
		x.serves(id)
	}

	// One that passes while the pack refuses it is recorded as passed, and is not served.
	commit := x.publish(draft)
	x.pack = french
	x.hub.Result(commit, testBuild, "success")
	x.pass()
	x.at(draft, "passed")
	x.serves(id)
	if x.events(draft) != 0 || x.state().Unserved != wordOverlayRefused {
		t.Errorf("%d events, %+v", x.events(draft), x.state())
	}
}

func TestWhatTheRevisionsTabIsTold(t *testing.T) {
	x := newPress(t)
	id, commit := x.land("Example Studio")
	if r := x.shown(id); r.Label != "passed" || !r.Served || r.Reason != "" || r.Author != "operator" || r.Commit != commit ||
		r.CommitPage != "https://github.com/"+githubtest.Repository+"/commit/"+commit || len(r.Checks) != 4 || r.Checks[0].Result != "passed" ||
		!r.CreatedAt.Equal(savedAt) || len(r.ContentHash) != 64 {
		t.Errorf("a served revision is shown as %+v", r)
	}

	next := x.save(Change{Field: "name", Text: "Example Room"}).RevisionID
	x.pass()
	if st := x.state(); st.Gate != "" || st.Draft == nil || st.Draft.ID != next || st.Draft.Label != "draft" || st.Checking != nil || st.Served != id || st.Unserved != "" {
		t.Errorf("with a draft the state is %+v", st)
	}
	commit = x.publish(next)
	if st := x.state(); st.Gate != wordRevisionChecking || st.Draft != nil || st.Checking == nil || st.Checking.Label != "checking" ||
		st.Checking.Reason != reasonNoStatus || !strings.HasSuffix(st.GatePage, commit) || x.p.Every() != checkingEvery {
		t.Errorf("while it is checked the state is %+v", st)
	}
	select {
	case <-x.p.Wake():
	default:
		t.Error("a publish does not wake the loop")
	}

	// GitHub's sentence is text of its own: no control character, no identity, and bounded.
	x.hub.Post(commit, githubtest.Status{Context: "conformance", State: "failure", Login: githubtest.Actions, Type: "Bot",
		Description: "lexicon: \x1b[31mfailure\u202e\n" + strings.Repeat("x", 200) + "; build " + testBuild})
	x.pass()
	if r := x.shown(next); r.Label != "failed" || r.Reason != reasonChecksFailed || r.Detail != "lexicon: [31mfailure"+strings.Repeat("x", 120) {
		t.Errorf("a failed revision is shown as %s %s %q", r.Label, r.Reason, r.Detail)
	}
	if st := x.state(); st.Gate != "" || st.Draft == nil || st.Draft.ID != next || x.p.Every() != idleEvery {
		t.Errorf("after a failure the state is %+v", st)
	}

	// After a restart the reason is not known until it is read.
	x.start(testBuild)
	if r := x.shown(next); r.Label != "failed" || r.Reason != reasonNotRead {
		t.Errorf("before the first look it is shown as %s %s", r.Label, r.Reason)
	}
	x.hub.Result(commit, testBuild, "skipped")
	x.pass()
	if r := x.shown(next); r.Label != "skipped" || r.Reason != reasonChecksFailed {
		t.Errorf("a skipped check is shown as %s %s", r.Label, r.Reason)
	}
	x.at(next, "failed")
}

func TestTheExport(t *testing.T) {
	x := newPress(t)
	ctx := context.Background()
	var empty bytes.Buffer
	if err := x.p.Export(ctx, &empty); err != nil || empty.String() != "{\"schema\":1,\"revisions\":[\n]}\n" {
		t.Errorf("an empty history is %q, %v", empty.String(), err)
	}
	first, commit := x.land("Example Studio")
	second := x.save(Change{Field: "intended_purpose", Text: "A place to practise."}).RevisionID
	third := x.save(Change{Field: "closures", Closures: []ClosureRow{{Code: "US-TX"}}}).RevisionID
	fourth := x.save(Change{Field: "spend_ceiling_usd", Text: "75"}).RevisionID
	var out bytes.Buffer
	if err := x.p.Export(ctx, &out); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Schema    int
		Revisions []map[string]any
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || got.Schema != 1 || len(got.Revisions) != 4 {
		t.Fatalf("%v: %s", err, out.String())
	}
	for i, want := range []struct {
		id     string
		parent any
		commit any
		status string
		kind   string
		files  int // of every file table; the model's file is one of each
	}{
		{first, nil, commit, "passed", "content", 2}, {second, first, nil, "draft", "content", 3},
		{third, second, nil, "draft", "overlay", 4}, {fourth, third, nil, "draft", "configuration", 5},
	} {
		r := got.Revisions[i]
		files, _ := r["files"].([]any)
		if len(r) != 10 || r["revision_id"] != want.id || r["parent_id"] != want.parent || r["commit_sha"] != want.commit || r["status"] != want.status ||
			r["author"] != "operator:"+operator.ID || r["change_kind"] != want.kind || r["created_at"] != "2026-12-25T01:02:03.456Z" || len(files) != want.files {
			t.Errorf("row %d is %v", i, r)
		}
		if checks, ok := r["checks"].(map[string]any); !ok || checks["pack_hash"] != packHash {
			t.Errorf("row %d's checks are %v", i, r["checks"])
		}
	}
	if strings.Contains(out.String(), "Example Studio") || strings.Contains(out.String(), "practise") {
		t.Error("the export holds a file's words")
	}
	// A reader that stops taking the export is told of in words that name nothing of it: the
	// error a connection gives holds the peer's address, which no log line may.
	gone := &net.OpError{Op: "write", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(203, 0, 113, 7), Port: 51234}, Err: errors.New("broken pipe")}
	if err := x.p.Export(ctx, failingWriter{gone}); !errors.Is(err, ErrExportCut) ||
		strings.Contains(err.Error(), "203.0.113.7") || strings.Contains(err.Error(), "broken pipe") {
		t.Errorf("a writer that fails is told of as %v", err)
	}
}

// failingWriter is a reader that has gone, in the words a connection says it in.
type failingWriter struct{ err error }

func (f failingWriter) Write([]byte) (int, error) { return 0, f.err }

// brokenStore fails the calls it is told to.
type brokenStore struct {
	revisions
	moves, passes error
}

func (b brokenStore) Move(ctx context.Context, id, from, to, commit string) error {
	if b.moves != nil {
		return b.moves
	}
	return b.revisions.Move(ctx, id, from, to, commit)
}

func (b brokenStore) Pass(ctx context.Context, p console.Passed) error {
	if b.passes != nil {
		return b.passes
	}
	return b.revisions.Pass(ctx, p)
}

// TestAStoreThatFailsServesNothingNew: the status and the event are the store's one act, and
// what is in memory follows it and never goes before.
func TestAStoreThatFailsServesNothingNew(t *testing.T) {
	x := newPress(t)
	id := x.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	head := x.hub.Head()
	real := x.p.store
	x.p.store = brokenStore{revisions: real, moves: console.ErrRevision}
	if _, err := x.p.Publish(context.Background(), id); !errors.Is(err, ErrNotPublished) || x.hub.Head() != head {
		t.Errorf("a row that would not move: %v", err)
	}
	x.p.store = real
	x.hub.Result(x.publish(id), testBuild, "success")
	x.p.store = brokenStore{revisions: real, passes: console.ErrRevision}
	x.pass()
	if _, ok := x.served.Current(); ok {
		t.Error("served though the store would not say so")
	}
	if n := strings.Count(x.log.String(), "publish pass failed"); n != 1 {
		t.Errorf("the failure is logged %d times", n)
	}
	x.p.store = real
	x.pass()
	x.serves(id)
}

func TestTheConnectFlow(t *testing.T) {
	hub := githubtest.Start()
	defer hub.Close()
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	settings := ConnectorSettings{API: hub.URL, Repository: "an-owner/a-repository", Host: "console.example", Origin: "https://console.example", Now: func() time.Time { return now }, Log: slog.New(slog.DiscardHandler)}
	word := func(err error) string {
		var b *Blocked
		if errors.As(err, &b) {
			return b.Word
		}
		return fmt.Sprint(err)
	}
	none, connected := settings, settings
	none.Repository, connected.Connected = "", true
	for want, s := range map[string]ConnectorSettings{wordNoRepository: none, wordConnected: connected} {
		if _, err := NewConnector(s).Begin("op", false); word(err) != want {
			t.Errorf("Begin: %v, want %s", err, want)
		}
	}

	c := NewConnector(settings)
	begin := func(operator string) string {
		t.Helper()
		r, err := c.Begin(operator, false)
		address, state, ok := strings.Cut(r.Address, "?state=")
		if err != nil || !ok || address != "https://github.com/settings/apps/new" || len(state) < 26 {
			t.Fatalf("Begin = %+v, %v", r, err)
		}
		var manifest map[string]any
		if err := json.Unmarshal([]byte(r.Manifest), &manifest); err != nil {
			t.Fatal(err)
		}
		permissions, _ := manifest["default_permissions"].(map[string]any)
		if len(manifest) != 7 || len(permissions) != 2 || permissions["contents"] != "write" || permissions["statuses"] != "read" ||
			manifest["redirect_url"] != "https://console.example/" || manifest["public"] != false {
			t.Errorf("the manifest is %s", r.Manifest)
		}
		return state
	}
	if r, err := c.Begin("op", true); err != nil || !strings.HasPrefix(r.Address, "https://github.com/organizations/an-owner/settings/apps/new?state=") {
		t.Errorf("for an organisation: %+v, %v", r, err)
	}
	refusedState := func(name, operator, state string) {
		t.Helper()
		calls := len(hub.Calls("conversion"))
		if got, err := c.Finish(ctx, operator, hub.Code(), state); word(err) != wordStateRefused || got != (Registered{}) || len(hub.Calls("conversion")) != calls {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
	state := begin("op")
	refusedState("a wrong state", "op", "x"+state[1:])
	refusedState("no state", "op", "")
	refusedState("another operator's", "other", state)
	got, err := c.Finish(ctx, "op", hub.Code(), state)
	if err != nil || got.AppID != githubtest.AppID || got.Key != hub.KeyPEM() || got.InstallPage != "https://github.com/apps/"+githubtest.AppSlug+"/installations/new" {
		t.Errorf("Finish = %s %s, %v", got.AppID, got.InstallPage, err)
	}
	refusedState("a state used twice", "op", state)
	old := begin("op")
	state = begin("op")
	refusedState("a replaced state", "op", old)
	now = now.Add(stateLife)
	refusedState("a stale state", "op", state)

	state = begin("op")
	if _, err := c.Finish(ctx, "op", "a code GitHub never sent", state); word(err) != wordNotConverted {
		t.Errorf("a wrong code: %v", err)
	}
	state = begin("op")
	hub.Silence(true)
	if _, err := c.Finish(ctx, "op", hub.Code(), state); word(err) != wordUnreachable {
		t.Errorf("no answer: %v", err)
	}
	// What is held is a state for each operator, and nothing of any App.
	if text := fmt.Sprintf("%+v", c.states); strings.Contains(text, "PRIVATE") || len(c.states) != 0 {
		t.Errorf("the connector holds %s", text)
	}
}
