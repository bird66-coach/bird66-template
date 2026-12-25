package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/infra/github"
	"mentor.example/server/storage/console"
)

// Publishing (AD-13; Story 3.4). A draft is committed whole to content/ on the default
// branch of the operator's own repository, the repository's own CI checks that commit, and
// the instance serves the snapshot once it has seen for itself that the commit passed with
// the build that is running. Until then, and whenever a revision fails, what was served
// goes on being served.
//
// The words below are what the console is told. Each has its sentence in the console's
// copy, and only a word is ever logged.

// Why publishing is off: the first that applies, in this order.
const (
	wordNotConnected     = "github_not_connected"
	wordBuildUnknown     = "build_unknown"
	wordNotReadYet       = "not_read_yet"
	wordUnreachable      = "github_unreachable"
	wordRefused          = "github_refused"
	wordRevisionChecking = "revision_checking"
	wordCodeChecking     = "code_checking"
	wordCodeFailed       = "code_failed"
	wordCodeNotDeployed  = "code_not_deployed"
	wordNothingToPublish = "nothing_to_publish"
	wordBranchMoved      = "branch_moved"
	wordRerunNeeded      = "rerun_needed"
	wordOverlayRefused   = "overlay_refused"
	wordMarketUncovered  = "market_uncovered"
	wordColoursRefused   = "colours_refused"
	wordProfileRefused   = "profile_refused"
	wordTermsRefused     = "processor_terms_refused"
	wordModelRefused     = "model_refused"
	wordSnapshotDamaged  = "snapshot_damaged"
	wordNotLanded        = "not_landed"
	wordStopping         = "stopping"
	wordNotReady         = "not_ready"
)

const (
	// publishTime bounds one publish, which goes on when the browser that asked has gone.
	publishTime = time.Minute
	// overdueAfter is how long a revision is waited for before it stops holding up others.
	overdueAfter = time.Hour
	// checkingEvery and idleEvery are how often GitHub is looked at while a revision is
	// being checked, and otherwise.
	checkingEvery = 15 * time.Second
	idleEvery     = time.Minute
	// lineLimit is how far back the branch is searched for a commit that carries a snapshot.
	lineLimit = 20
)

// ErrNotPublished is a publish that failed for a reason of the instance's own.
var ErrNotPublished = errors.New("app: the revision could not be published")

// Blocked is a publish, or a step of connecting, that was refused: the word of why, and the
// address of the commit it is about, if it is about one.
type Blocked struct{ Word, Commit string }

func (b *Blocked) Error() string { return "app: refused: " + b.Word }

// Unavailable reports whether the same may be asked again later and be done, with nothing
// changed by the one who asks.
func (b *Blocked) Unavailable() bool {
	return slices.Contains([]string{wordUnreachable, wordNotReady, wordStopping}, b.Word)
}

// revisions is what the publisher needs of the console role's store.
type revisions interface {
	Standing(ctx context.Context) ([]console.Row, error)
	Snapshot(ctx context.Context, id string) (core.Snapshot, error)
	Move(ctx context.Context, id, from, to, commit string) error
	Pass(ctx context.Context, p console.Passed) error
	WasServed(ctx context.Context, id, promptHash string) (bool, error)
}

// PublisherSettings is what a Publisher is made from.
type PublisherSettings struct {
	GitHub     *github.Client // nil while no App is configured
	Repository string
	Store      *console.Store
	Lexicon    func() *core.CompiledLexicon
	Pack       func() core.Pack
	Build      string // the running binary's identity, or a word that is none
	Served     *Served
	// Ready says why this copy may not write, or nil: it holds the lifetime lock and runs on
	// its own schema. A copy that waits for the lock may be answering a browser.
	Ready func() error
	// Fuller is the identifier a vendor has since published in the place of a model's, or
	// empty. Nil is core's list; a test puts another in its place.
	Fuller func(vendor, model string) string
	Now    func() time.Time
	Log    *slog.Logger
}

// Publisher publishes revisions, judges the commits they were published as, and decides
// what is served. Publish and Pass take turns; State waits for neither.
type Publisher struct {
	PublisherSettings
	store   revisions
	compose compose

	life context.Context // ended by the instance's stop; a publish in hand ends with it
	turn chan struct{}
	wake chan struct{}

	mu       sync.Mutex
	look     look                 // what GitHub last said of the branch
	reasons  map[string]verdict   // by revision, as last judged
	since    map[string]time.Time // when each publishing revision was first waited for
	judged   map[string]time.Time // when each failed revision was last judged
	fault    fault                // why the newest passed revision is not served
	checking bool
	failure  string // the last failure logged, so that one cause is one line
}

// look is GitHub's part of the gate: the word, empty when open, and the commit it is about.
type look struct{ word, commit string }

// fault is a passed revision that this build may not serve, and the word of why.
type fault struct{ revision, word string }

// NewPublisher returns a publisher. It asks nobody anything until Pass is called. A publish
// in hand ends when life does.
func NewPublisher(life context.Context, s PublisherSettings) *Publisher {
	if s.Fuller == nil {
		s.Fuller = core.FullerModel
	}
	return &Publisher{
		PublisherSettings: s, store: s.Store, compose: core.CheckOverlays, life: life,
		turn: make(chan struct{}, 1), wake: make(chan struct{}, 1), look: look{word: wordNotReadYet},
		reasons: map[string]verdict{}, since: map[string]time.Time{}, judged: map[string]time.Time{},
	}
}

// take waits for the publisher's one turn, and returns what gives it back.
func (p *Publisher) take(ctx context.Context) (func(), error) {
	select {
	case p.turn <- struct{}{}:
		return func() { <-p.turn }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Wake receives when a revision has just been published, so that the loop looks sooner.
func (p *Publisher) Wake() <-chan struct{} { return p.wake }

// Every is how long the loop waits before it looks again.
func (p *Publisher) Every() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.checking {
		return checkingEvery
	}
	return idleEvery
}

// locked runs f over what is held in memory.
func (p *Publisher) locked(f func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	f()
}

// overdue reports whether a revision has been waited for too long. It is counted in memory:
// a restart begins the hour again.
func (p *Publisher) overdue(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	at, ok := p.since[id]
	return ok && p.Now().Sub(at) >= overdueAfter
}

// waitFor starts the clock of a publishing revision, if it is not running.
func (p *Publisher) waitFor(id string) {
	p.locked(func() {
		if _, ok := p.since[id]; !ok {
			p.since[id] = p.Now()
		}
	})
}

// beingChecked is the publishing revision that holds up others, if there is one.
func (p *Publisher) beingChecked(rows []console.Row) (console.Row, bool) {
	for _, r := range rows {
		if r.Status == console.StatusPublishing && !p.overdue(r.RevisionID) {
			return r, true
		}
	}
	return console.Row{}, false
}

// word is the word for a failed call of GitHub's. It logs the call and its status, once for
// one cause.
func (p *Publisher) word(err error) string {
	if text := err.Error(); p.newFailure(text) {
		var e *github.Error
		if errors.As(err, &e) {
			p.Log.Warn("github call failed", "call", e.Call, "status", e.Status)
		}
	}
	if errors.Is(err, github.ErrUnreachable) {
		return wordUnreachable
	}
	return wordRefused
}

// closes is word, and closes the gate with it until GitHub is looked at again, so that the
// console says at once what a refused publish was told.
func (p *Publisher) closes(err error) string {
	word := p.word(err)
	p.locked(func() { p.look = look{word: word} })
	return word
}

func (p *Publisher) newFailure(text string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.failure == text {
		return false
	}
	p.failure = text
	return true
}

// gate is why publishing is off, or nothing: the words in the order they are listed above.
// The store is read by the caller, just now; what GitHub said is l.
func (p *Publisher) gate(rows []console.Row, l look) look {
	switch {
	case p.GitHub == nil:
		return look{word: wordNotConnected}
	case !identityOf(p.Build):
		return look{word: wordBuildUnknown}
	case l.word == wordNotReadYet, l.word == wordUnreachable, l.word == wordRefused:
		return l
	}
	if r, ok := p.beingChecked(rows); ok {
		return look{wordRevisionChecking, r.Commit}
	}
	if l.word != "" {
		return l
	}
	if len(rows) == 0 || !publishable(rows[0]) {
		return look{word: wordNothingToPublish}
	}
	return look{}
}

// publishable reports whether the head may be published by its own status.
func publishable(head console.Row) bool {
	return head.Status == console.StatusDraft || head.Status == console.StatusFailed
}

// identityOf reports whether a build carries an identity: 64 hexadecimal characters. A
// plain build says "none", which is no identity and equals none.
func identityOf(build string) bool { return buildForm.MatchString(build) }

// lookAt judges the code of the branch: whether the newest commit that is not an overdue
// revision's passed, with the build that is running. An error is GitHub's.
func (p *Publisher) lookAt(ctx context.Context, head github.Head, rows []console.Row) (look, error) {
	at := head.Commit
	for range lineLimit {
		overdue := slices.ContainsFunc(rows, func(r console.Row) bool {
			return r.Status == console.StatusPublishing && r.Commit == at.SHA && p.overdue(r.RevisionID)
		})
		if !overdue || len(at.Parents) == 0 {
			break
		}
		// A publish changes no code, so the parent answers for it.
		var err error
		if at, err = p.GitHub.Commit(ctx, at.Parents[0]); err != nil {
			return look{}, err
		}
	}
	s, found, err := p.GitHub.NewestStatus(ctx, at.SHA, statusContext)
	if err != nil {
		return look{}, err
	}
	state := waits
	if found {
		state = stateOf(s)
	}
	switch {
	case state == waits:
		return look{wordCodeChecking, at.SHA}, nil
	case buildNamed(s.Description) == p.Build:
		// A failure under the running build is a content commit's: the code is what is
		// running, and the operator must be able to publish the correction.
		return look{}, nil
	case state == fails:
		return look{wordCodeFailed, at.SHA}, nil
	}
	return look{wordCodeNotDeployed, at.SHA}, nil
}

// Published is a publish that was made: the commit, and whether GitHub said that the branch
// is at it. When it did not say, the next Pass finds out.
type Published struct {
	Commit    string
	Confirmed bool
}

// Publish commits the revision to the repository's default branch. A refusal is a *Blocked
// or a *Refusal, or one of this package's errors, and leaves the branch where it is.
func (p *Publisher) Publish(ctx context.Context, revision string) (Published, error) {
	done, err := p.publish(ctx, revision)
	var blocked *Blocked
	var refusal *Refusal
	switch {
	case err == nil:
		p.Log.Info("revision published", "revision", revision, "commit", done.Commit)
	case errors.As(err, &blocked):
		p.Log.Info("publish refused", "reason", blocked.Word)
	case errors.As(err, &refusal):
		p.Log.Info("publish refused", "reason", "findings", "findings", len(refusal.Findings)+refusal.More)
	case errors.Is(err, ErrDraftMoved):
		p.Log.Info("publish refused", "reason", "draft_moved")
	case errors.Is(err, ErrChecksUnavailable):
		p.Log.Info("publish refused", "reason", "checks_unavailable")
	default:
		p.Log.Error("publish failed", "error", err)
	}
	return done, err
}

func (p *Publisher) publish(ctx context.Context, revision string) (Published, error) {
	none := Published{}
	if p.GitHub == nil {
		return none, &Blocked{Word: wordNotConnected}
	}
	give, err := p.take(ctx)
	if err != nil {
		return none, fmt.Errorf("%w: %w", ErrNotPublished, err)
	}
	defer give()
	if p.life.Err() != nil {
		return none, &Blocked{Word: wordStopping}
	}
	if p.Ready() != nil {
		return none, &Blocked{Word: wordNotReady}
	}
	// From here the browser may go away: the work ends in its own time, or at the stop.
	ctx, cancel := context.WithTimeout(p.life, publishTime)
	defer cancel()
	store := func(err error) (Published, error) { return none, fmt.Errorf("%w: %w", ErrNotPublished, err) }
	asked := func(err error) (Published, error) {
		if p.life.Err() != nil {
			return none, &Blocked{Word: wordStopping}
		}
		return none, &Blocked{Word: p.closes(err)}
	}

	// The gate, read now and not from memory.
	rows, err := p.store.Standing(ctx)
	if err != nil {
		return store(err)
	}
	head, err := p.GitHub.Head(ctx)
	if err != nil {
		return asked(err)
	}
	seen, err := p.lookAt(ctx, head, rows)
	if err != nil {
		return asked(err)
	}
	p.locked(func() { p.look = seen })
	if g := p.gate(rows, seen); g.word != "" {
		return none, p.blocked(g)
	}
	row := rows[0]
	if row.RevisionID != revision {
		return none, ErrDraftMoved
	}

	snap, manifest, err := p.whole(ctx, row.RevisionID)
	if err != nil {
		return store(err)
	}
	if err := p.checked(snap); err != nil {
		return none, err
	}

	commit := head.SHA
	same, err := p.carries(ctx, head.Tree, snap, manifest)
	if err != nil {
		return asked(err)
	}
	if same && row.Status == console.StatusFailed && row.Commit == head.SHA {
		// A second commit of the same bytes would show nothing new.
		return none, p.blocked(look{wordRerunNeeded, head.SHA})
	}
	if !same {
		if commit, err = p.commit(ctx, head, snap, manifest); err != nil {
			return asked(err)
		}
	}

	// The lock may have been lost while GitHub was asked. A copy without it writes nothing: the
	// one that has it would take this row for a publish that did not land.
	if p.Ready() != nil {
		return none, &Blocked{Word: wordNotReady}
	}

	// The row first, and then the branch: a stop between the two leaves a row whose commit is
	// not on the branch, which Pass sees and undoes. The other order could leave a commit on
	// the operator's branch that no row names.
	switch err := p.store.Move(ctx, row.RevisionID, row.Status, console.StatusPublishing, commit); {
	case errors.Is(err, console.ErrStatus):
		return none, ErrDraftMoved
	case err != nil:
		return store(err)
	}
	done := Published{Commit: commit, Confirmed: true}
	if !same {
		switch err := p.GitHub.MoveBranch(ctx, head.Branch, commit); {
		case errors.Is(err, github.ErrUnreachable):
			p.word(err)
			done.Confirmed = false
		case err != nil:
			word := wordBranchMoved
			if !errors.Is(err, github.ErrMoved) {
				word = p.closes(err)
			}
			if err := p.store.Move(ctx, row.RevisionID, console.StatusPublishing, console.StatusDraft, ""); err != nil {
				return store(err)
			}
			p.locked(func() { delete(p.reasons, row.RevisionID) })
			return none, &Blocked{Word: word}
		}
	}
	p.locked(func() {
		p.since[row.RevisionID] = p.Now()
		p.reasons[row.RevisionID] = verdict{outcome: waits, reason: reasonNoStatus}
		p.checking = true
	})
	select {
	case p.wake <- struct{}{}:
	default:
	}
	return done, nil
}

func (p *Publisher) blocked(l look) *Blocked {
	return &Blocked{Word: l.word, Commit: p.address(l.commit)}
}

// address is the page of a commit, empty for none.
func (p *Publisher) address(commit string) string {
	if commit == "" {
		return ""
	}
	return github.CommitAddress(p.Repository, commit)
}

// whole reads a revision's snapshot and verifies it, and returns its manifest.
func (p *Publisher) whole(ctx context.Context, id string) (core.Snapshot, []byte, error) {
	snap, err := p.store.Snapshot(ctx, id)
	if err != nil {
		return core.Snapshot{}, nil, err
	}
	manifest, err := core.VerifySnapshot(snap)
	return snap, manifest, err
}

// checked runs every check over every file of a snapshot, and composes it with the pack. A
// list the pack refuses and a market with no cover are findings, as they are at a save.
func (p *Publisher) checked(snap core.Snapshot) error {
	lexicon := p.Lexicon()
	if lexicon == nil {
		return ErrChecksUnavailable
	}
	profile, err := core.CheckedUnder(snap.Bodies)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotPublished, err)
	}
	found, _, err := core.CheckSnapshot(lexicon, profile, snap.Bodies)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotPublished, err)
	}
	if len(found) > 0 {
		var out []Finding
		for _, f := range found {
			out = append(out, finding(f))
		}
		return refusal(out, maxFindings)
	}
	if _, err := p.compose(p.Pack(), snap.Bodies); err != nil {
		if one, ok := composedFinding(err, snap.Bodies); ok {
			return refusal([]Finding{one}, maxFindings)
		}
		return &Blocked{Word: overlayWord(err)}
	}
	if _, word, err := servable(snap, "", p.Pack(), p.compose); err != nil {
		return &Blocked{Word: word}
	}
	return nil
}

// contentDir is the one directory a publish writes.
const contentDir = "content"

// commit makes the commit of a snapshot on the branch's head: the whole of content/, made
// new, in the place of what was there, and every other entry of the root as it was. It
// moves no branch.
func (p *Publisher) commit(ctx context.Context, head github.Head, snap core.Snapshot, manifest []byte) (string, error) {
	var entries []github.Entry
	add := func(path string, body []byte) error {
		sha, err := p.GitHub.CreateBlob(ctx, body)
		entries = append(entries, github.Entry{Path: path, Mode: github.ModeFile, Type: github.TypeBlob, SHA: sha})
		return err
	}
	for _, f := range snap.Files {
		if err := add(f.Path, snap.Bodies[f.Path]); err != nil {
			return "", err
		}
	}
	if err := add(core.ManifestPath, manifest); err != nil {
		return "", err
	}
	content, err := p.GitHub.CreateTree(ctx, "", entries)
	if err != nil {
		return "", err
	}
	before, err := p.GitHub.Tree(ctx, head.Tree, false)
	if err != nil {
		return "", err
	}
	directory := github.Entry{Path: contentDir, Mode: github.ModeDirectory, Type: github.TypeTree, SHA: content.SHA}
	root, err := p.GitHub.CreateTree(ctx, head.Tree, []github.Entry{directory})
	if err != nil {
		return "", err
	}
	want := map[string]github.Entry{contentDir: directory}
	for _, e := range before.Entries {
		if e.Path != contentDir {
			want[e.Path] = e
		}
	}
	same := !before.Truncated && !root.Truncated && len(root.Entries) == len(want)
	for _, e := range root.Entries {
		same = same && want[e.Path] == e
	}
	if !same {
		return "", &github.Error{Class: github.ErrRefused, Call: "compare trees"}
	}
	return p.GitHub.CreateCommit(ctx, "Publish revision "+snap.RevisionID, root.SHA, head.SHA)
}
