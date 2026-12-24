package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/storage/console"
)

// What the Revisions tab shows: where publishing stands, the history, and the export.

// The labels of a revision that are not its stored status.
const (
	labelChecking = "checking" // the stored word is publishing
	labelSkipped  = "skipped"  // the stored word is failed
)

// historyLimit is how many revisions the tab lists.
const historyLimit = 200

// ErrExportCut is an export whose reader stopped taking it. It says nothing of the reader:
// the error a connection gives names the peer, and no log line may.
var ErrExportCut = errors.New("app: the export was cut short by its reader")

// Revision is one revision as the console shows it.
type Revision struct {
	ID          string
	Author      string // the kind of author, never who
	CreatedAt   time.Time
	ContentHash string
	Checks      []CheckResult
	Commit      string
	CommitPage  string
	Label       string // draft, checking, passed, failed or skipped
	Reason      string // the word of why it waits, failed, or passed and is not served
	Detail      string // GitHub's own sentence, where the checks failed
	Overdue     bool
	Served      bool
}

// CheckResult is one check a save ran, and what came of it.
type CheckResult struct{ Check, Result string }

// PublishState is where publishing stands.
type PublishState struct {
	Repository string
	Connected  bool
	Gate       string // the word of why publishing is off, empty when it is on
	GatePage   string // the page of the commit the word is about
	Draft      *Revision
	Checking   *Revision
	Served     string // the revision being served, empty for none
	Unserved   string // the word of why the newest passed revision is not served
}

// State reads where publishing stands: the store as it is now, and of GitHub what the last
// look brought back. It calls nobody and waits for no publish.
func (p *Publisher) State(ctx context.Context) (PublishState, error) {
	rows, err := p.store.Standing(ctx)
	if err != nil {
		return PublishState{}, fmt.Errorf("%w: %w", ErrStore, err)
	}
	var seen look
	p.locked(func() { seen = p.look })
	g := p.gate(rows, seen)
	st := PublishState{Repository: p.Repository, Connected: p.GitHub != nil, Gate: g.word, GatePage: p.address(g.commit)}
	if len(rows) > 0 && publishable(rows[0]) {
		draft := p.view(rows[0])
		st.Draft = &draft
	}
	for _, r := range rows {
		if r.Status == console.StatusPublishing {
			v := p.view(r)
			st.Checking = &v
			break
		}
	}
	if now, ok := p.Served.Current(); ok {
		st.Served = now.RevisionID
	}
	if r, ok := newestPassed(rows); ok && r.RevisionID != st.Served {
		st.Unserved = p.view(r).Reason
	}
	return st, nil
}

// view is a row as the console shows it.
func (p *Publisher) view(r console.Row) Revision {
	kind, _, _ := strings.Cut(r.Author, ":")
	out := Revision{
		ID: r.RevisionID, Author: kind, CreatedAt: r.CreatedAt, ContentHash: r.ContentHash,
		Commit: r.Commit, CommitPage: p.address(r.Commit), Label: r.Status,
		Served: p.serving(r.RevisionID),
	}
	for _, c := range core.ReadChecks(r.Checks) {
		out.Checks = append(out.Checks, CheckResult{c.Check, c.Result})
	}
	var v verdict
	var known bool
	var refused fault
	p.locked(func() { v, known = p.reasons[r.RevisionID]; refused = p.fault })
	switch r.Status {
	case console.StatusPublishing:
		out.Label, out.Overdue = labelChecking, p.overdue(r.RevisionID)
	case console.StatusFailed:
		if v.skipped {
			out.Label = labelSkipped
		}
	case console.StatusPassed:
		switch {
		case out.Served:
			return out
		case refused.revision == r.RevisionID:
			v = verdict{reason: refused.word}
		case !known:
			return out
		}
	default:
		return out
	}
	out.Reason, out.Detail = v.reason, v.detail
	if out.Reason == "" {
		out.Reason = reasonNotRead
	}
	return out
}

// History is the newest revisions, newest first, and how many older ones there are.
func (p *Publisher) History(ctx context.Context) ([]Revision, int, error) {
	rows, err := p.Store.History(ctx, historyLimit)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrStore, err)
	}
	var out []Revision
	for _, r := range rows {
		out = append(out, p.view(r))
	}
	if len(rows) == 0 {
		return nil, 0, nil
	}
	return out, rows[0].Position - len(rows), nil
}

// exported is one revision in the export: its row's nine columns under the schedule's own
// names, and the path and hash of each of its files. It holds no file's bytes.
type exported struct {
	RevisionID  string              `json:"revision_id"`
	ParentID    *string             `json:"parent_id"`
	Author      string              `json:"author"`
	ChangeKind  string              `json:"change_kind"`
	ContentHash string              `json:"content_hash"`
	Checks      any                 `json:"checks"`
	CommitSHA   *string             `json:"commit_sha"`
	Status      string              `json:"status"`
	CreatedAt   time.Time           `json:"created_at"`
	Files       []core.SnapshotFile `json:"files"`
}

// cutWriter writes to the reader's writer and keeps of a failure only that there was one.
type cutWriter struct {
	w   io.Writer
	cut bool
}

func (c *cutWriter) Write(b []byte) (int, error) {
	n, err := c.w.Write(b)
	if err != nil {
		c.cut = true
		return n, ErrExportCut
	}
	return n, nil
}

// Export writes the whole history as one JSON document, oldest first, as it reads it.
// Nothing is written when the history cannot be read at all; a failure after that leaves
// the document without its end. A reader that stops taking it is ErrExportCut, whatever
// the writer said of it.
func (p *Publisher) Export(ctx context.Context, w io.Writer) error {
	cut := &cutWriter{w: w}
	out := bufio.NewWriter(cut)
	orNull := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	begin := `{"schema":1,"revisions":[`
	between := begin
	err := p.Store.EachRevision(ctx, func(r console.Row, files []core.SnapshotFile) error {
		e := exported{
			RevisionID: r.RevisionID, ParentID: orNull(r.ParentID), Author: r.Author, ChangeKind: r.ChangeKind,
			ContentHash: r.ContentHash, Checks: string(r.Checks), CommitSHA: orNull(r.Commit), Status: r.Status,
			CreatedAt: r.CreatedAt.UTC(), Files: files,
		}
		if json.Valid(r.Checks) {
			e.Checks = json.RawMessage(r.Checks)
		}
		if e.Files == nil {
			e.Files = []core.SnapshotFile{}
		}
		row, err := json.Marshal(e)
		if err != nil {
			return err
		}
		_, _ = out.WriteString(between + "\n")
		between = ","
		_, err = out.Write(row)
		return err
	})
	switch {
	case cut.cut:
		return ErrExportCut
	case err != nil:
		return fmt.Errorf("%w: %w", ErrStore, err)
	}
	if between == begin {
		_, _ = out.WriteString(begin)
	}
	_, _ = out.WriteString("\n]}\n")
	return out.Flush()
}
