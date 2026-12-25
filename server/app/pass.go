package app

import (
	"context"
	"errors"
	"slices"
	"strings"

	"mentor.example/server/core"
	"mentor.example/server/infra/github"
	"mentor.example/server/storage/console"
)

// Pass is one look at the store and at GitHub. It serves what this build has served before,
// which asks GitHub nothing; it settles the publishes that did not land; it judges the
// revisions that wait, and the ones that may yet pass; and it reads the gate again. A step
// that GitHub fails ends that step alone. It writes only while this copy may: the lock can
// be lost while GitHub is asked.
func (p *Publisher) Pass(ctx context.Context) {
	give, err := p.take(ctx)
	if err != nil {
		return
	}
	defer give()
	rows, ok := p.standing(ctx)
	if !ok {
		return
	}
	p.serveKnown(ctx, rows)
	if p.GitHub != nil {
		p.askGitHub(ctx, rows)
	}
}

// mayWrite reports whether this copy may still write: it is not stopping, and it holds the
// lock. A pass that began ready may have lost the lock while GitHub was asked, and a copy
// without it writes nothing, as a publish does not (decision 6).
func (p *Publisher) mayWrite() bool { return p.life.Err() == nil && p.Ready() == nil }

func (p *Publisher) standing(ctx context.Context) ([]console.Row, bool) {
	rows, err := p.store.Standing(ctx)
	if err != nil {
		p.storeFailed(ctx, err)
		return nil, false
	}
	return rows, true
}

// storeFailed logs a failure of the store's, once for one cause, and not one that the stop
// made.
func (p *Publisher) storeFailed(ctx context.Context, err error) {
	if ctx.Err() == nil && p.newFailure(err.Error()) {
		p.Log.Warn("publish pass failed", "error", err)
	}
}

func (p *Publisher) askGitHub(ctx context.Context, rows []console.Row) {
	head, err := p.GitHub.Head(ctx)
	if err != nil {
		p.failedCall(ctx, err)
		return
	}
	p.unreached(ctx, head, rows)
	if rows, ok := p.standing(ctx); ok {
		seen, err := p.lookAt(ctx, head, rows)
		if err != nil {
			p.failedCall(ctx, err)
			return
		}
		_, checking := p.beingChecked(rows)
		p.locked(func() { p.look, p.checking, p.failure = seen, checking, "" })
	}
}

// failedCall keeps the word of a failed call for the gate. A call the stop ended says
// nothing of GitHub.
func (p *Publisher) failedCall(ctx context.Context, err error) {
	if ctx.Err() == nil {
		p.closes(err)
	}
}

// unreached works through the revisions that are not yet where they may get to.
func (p *Publisher) unreached(ctx context.Context, head github.Head, rows []console.Row) {
	for _, r := range rows {
		if r.Status != console.StatusPublishing {
			continue
		}
		p.waitFor(r.RevisionID)
		on, err := p.GitHub.Contains(ctx, head.Branch, r.Commit)
		switch {
		case err != nil:
			p.stepFailed(ctx, err)
		case !on:
			p.notLanded(ctx, r)
		default:
			p.settle(ctx, head, r)
		}
	}

	// The newest that was published, once a minute if it failed: its checks may have been run
	// again, or a later commit may carry it. And, after a restart, one more a pass whose
	// reason nobody has read yet.
	newest := slices.IndexFunc(rows, func(r console.Row) bool { return r.Status != console.StatusDraft })
	for i, r := range rows {
		if r.Status != console.StatusFailed {
			continue
		}
		var known, due bool
		p.locked(func() {
			_, known = p.reasons[r.RevisionID]
			due = p.Now().Sub(p.judged[r.RevisionID]) >= idleEvery
		})
		if known && (i != newest || !due) {
			continue
		}
		p.locked(func() { p.judged[r.RevisionID] = p.Now() })
		p.settle(ctx, head, r)
		if !known {
			break
		}
	}

	// The newest that passed, when this build has not served it.
	if rows, ok := p.standing(ctx); ok {
		if r, ok := newestPassed(rows); ok && !p.serving(r.RevisionID) && !p.faulty(r.RevisionID) {
			p.settle(ctx, head, r)
		}
	}
}

// stepFailed logs a failed call of a step's; the gate is read by its own calls.
func (p *Publisher) stepFailed(ctx context.Context, err error) {
	var called *github.Error
	switch {
	case ctx.Err() != nil:
	case errors.As(err, &called):
		p.word(err)
	default:
		p.storeFailed(ctx, err)
	}
}

// faulty reports whether a revision is the one this build may not serve.
func (p *Publisher) faulty(id string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.fault.revision == id
}

func (p *Publisher) serving(id string) bool {
	now, ok := p.Served.Current()
	return ok && now.RevisionID == id
}

func newestPassed(rows []console.Row) (console.Row, bool) {
	i := slices.IndexFunc(rows, func(r console.Row) bool { return r.Status == console.StatusPassed })
	if i < 0 {
		return console.Row{}, false
	}
	return rows[i], true
}

// promptHash is the assembled prompt hash of a snapshot on this instance.
func (p *Publisher) promptHash(contentHash string) (string, error) {
	return core.AssembledPromptHash(contentHash, p.Pack().Hash, core.PromptBlockVersions(), p.Build)
}

// serveKnown serves the newest passed revision if the log says that this build has served
// it, which includes the build in the hash it asks by. Nobody is called: a restart while
// GitHub is down serves what was served.
func (p *Publisher) serveKnown(ctx context.Context, rows []console.Row) {
	r, ok := newestPassed(rows)
	if !ok || p.serving(r.RevisionID) || p.faulty(r.RevisionID) {
		return
	}
	hash, err := p.promptHash(r.ContentHash)
	if err != nil {
		return // no identity: this build has served nothing
	}
	served, err := p.store.WasServed(ctx, r.RevisionID, hash)
	if err != nil {
		p.storeFailed(ctx, err)
		return
	}
	if !served {
		return
	}
	snap, _, err := p.whole(ctx, r.RevisionID)
	switch {
	case errors.Is(err, core.ErrSnapshotIntegrity):
		p.unservable(r, wordSnapshotDamaged)
		return
	case err != nil:
		p.storeFailed(ctx, err)
		return
	}
	next, word, err := servable(snap, hash, p.Pack(), p.compose)
	if err != nil {
		p.unservable(r, word)
		return
	}
	p.serve(next, r.Commit)
}

// serve puts a snapshot in the place of what is served. One whose model the vendor has since
// given a fuller identifier is served all the same, and the log says so each time serving
// begins: the operator is to choose the fuller one.
func (p *Publisher) serve(next Snapshot, commit string) {
	p.Served.Set(next)
	p.locked(func() { p.fault = fault{} })
	p.Log.Info("revision served", "revision", next.RevisionID, "commit", commit)
	if next.HasModel && p.Fuller(next.Model.Vendor, next.Model.Model) != "" {
		p.Log.Warn("model_pin_superseded", "model", next.Model.Model)
	}
}

// unservable is a passed revision that this build may not serve. It is not tried again
// until another passes: nothing it is made of can change while the process runs.
func (p *Publisher) unservable(r console.Row, word string) {
	p.locked(func() { p.fault = fault{r.RevisionID, word} })
	p.Log.Error("revision not served", "revision", r.RevisionID, "reason", word)
}

// notLanded puts back a revision whose commit is not on the branch: the publish was cut
// between the row and the branch, or the branch was moved from under it.
func (p *Publisher) notLanded(ctx context.Context, r console.Row) {
	if !p.mayWrite() {
		return
	}
	if err := p.store.Move(ctx, r.RevisionID, console.StatusPublishing, console.StatusDraft, ""); err != nil {
		p.storeFailed(ctx, err)
		return
	}
	p.locked(func() {
		delete(p.since, r.RevisionID)
		delete(p.reasons, r.RevisionID)
	})
	p.Log.Info("publish refused", "reason", wordNotLanded)
}

// evidence finds the commit that vouches for a revision: its own; and when that does not,
// the newest one after it on the branch that carries the same snapshot and passed. It never
// looks further back than the revision's own commit: an older commit is no evidence for a
// newer revision, even one with the same files. A revision fails only by its own commit, so
// the verdict returned is that one's unless another passed.
func (p *Publisher) evidence(ctx context.Context, head github.Head, r console.Row, snap core.Snapshot, manifest []byte) (verdict, string, error) {
	own, err := p.GitHub.Commit(ctx, r.Commit)
	if err != nil {
		return verdict{}, "", err
	}
	v, err := p.judge(ctx, own, snap, manifest)
	if err != nil || v.outcome == passes || head.SHA == r.Commit {
		return v, r.Commit, err
	}
	line, err := p.GitHub.Line(ctx, head.SHA, lineLimit)
	if err != nil {
		return verdict{}, "", err
	}
	for _, c := range line {
		if c.SHA == r.Commit {
			break
		}
		other, err := p.judge(ctx, c, snap, manifest)
		if err != nil {
			return verdict{}, "", err
		}
		if other.outcome == passes {
			return other, c.SHA, nil
		}
	}
	return v, r.Commit, nil
}

// settle judges a published revision and writes what follows.
func (p *Publisher) settle(ctx context.Context, head github.Head, r console.Row) {
	snap, manifest, err := p.whole(ctx, r.RevisionID)
	if errors.Is(err, core.ErrSnapshotIntegrity) && r.Status == console.StatusPassed {
		p.unservable(r, wordSnapshotDamaged)
		return
	}
	if err != nil {
		p.storeFailed(ctx, err)
		return
	}
	v, commit, err := p.evidence(ctx, head, r, snap, manifest)
	if err != nil {
		p.stepFailed(ctx, err)
		return
	}
	switch v.outcome {
	case waits:
		p.locked(func() {
			// A failed revision whose checks are running again failed for the reason known.
			if had, ok := p.reasons[r.RevisionID]; r.Status != console.StatusFailed || !ok || had.outcome != fails {
				p.reasons[r.RevisionID] = v
			}
		})
	case fails:
		if r.Status == console.StatusPublishing {
			if !p.mayWrite() {
				return
			}
			if err := p.store.Move(ctx, r.RevisionID, r.Status, console.StatusFailed, ""); err != nil {
				p.storeFailed(ctx, err)
				return
			}
			p.Log.Info("revision failed", "revision", r.RevisionID, "commit", r.Commit, "reason", v.reason)
		}
		p.locked(func() { p.reasons[r.RevisionID] = v; p.judged[r.RevisionID] = p.Now(); delete(p.since, r.RevisionID) })
	case passes:
		p.pass(ctx, r, snap, commit)
	}
}

// pass writes a revision that passed and serves it if it is the newest to: the tag, then
// the status and the event together, then the swap.
func (p *Publisher) pass(ctx context.Context, r console.Row, snap core.Snapshot, commit string) {
	rows, ok := p.standing(ctx)
	if !ok {
		return
	}
	if !p.mayWrite() {
		return
	}
	write := console.Passed{RevisionID: r.RevisionID, From: r.Status}
	newest, any := newestPassed(rows)
	late := any && newest.Position > r.Position

	var next Snapshot
	var refused string
	if !late {
		hash, err := p.promptHash(r.ContentHash)
		if err != nil {
			return // no identity: judge passes nothing
		}
		if next, refused, err = servable(snap, hash, p.Pack(), p.compose); err == nil {
			if !p.tagged(ctx, r, next, commit) {
				return
			}
			write.PromptHash, write.PackHash = hash, p.Pack().Hash
		}
	}
	if refused != "" && r.Status == console.StatusPassed {
		p.unservable(r, refused)
		return
	}
	// One that passed late, or that this build may not serve, is recorded as passed: it is
	// not tagged, no event says that it was served, and what was served goes on.
	if !p.mayWrite() {
		return
	}
	if err := p.store.Pass(ctx, write); err != nil {
		p.storeFailed(ctx, err)
		return
	}
	p.locked(func() { delete(p.reasons, r.RevisionID); delete(p.since, r.RevisionID) })
	if r.Status != console.StatusPassed {
		p.Log.Info("revision passed", "revision", r.RevisionID, "commit", commit)
	}
	switch {
	case late:
	case refused != "":
		p.unservable(r, refused)
	default:
		p.serve(next, commit)
	}
}

// tagged puts the revision's tag on the commit it passed on, with what the served prompt
// is made of as its message. One that is already there and on the same commit is taken as
// made. A tag that is refused is waited for, and nothing else is written before it.
func (p *Publisher) tagged(ctx context.Context, r console.Row, next Snapshot, commit string) bool {
	name := "revision-" + r.RevisionID
	if commit != r.Commit {
		name += "-" + commit[:12]
	}
	at, found, err := p.GitHub.Tag(ctx, name)
	if err == nil && !found {
		message := strings.Join([]string{
			"assembled-prompt " + next.PromptHash, "content " + next.ContentHash,
			"pack " + p.Pack().Hash, "build " + p.Build,
		}, "\n") + "\n"
		at, err = commit, p.GitHub.CreateTag(ctx, name, commit, message)
	}
	if err != nil {
		p.stepFailed(ctx, err)
	}
	if errors.Is(err, github.ErrUnreachable) {
		return false
	}
	if err != nil || at != commit {
		p.locked(func() { p.reasons[r.RevisionID] = verdict{outcome: waits, reason: reasonTagRefused} })
		return false
	}
	return true
}
