package console

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/core"
)

var testCommit = strings.Repeat("c0", 20)

// history saves n drafts, each with one file more than the one before, and returns their
// identifiers, oldest first.
func history(t *testing.T, store *Store, n int) []string {
	t.Helper()
	parent, all := "", []File(nil)
	var ids []string
	for i := range n {
		f := file("p"+strings.Repeat("x", i), strings.Repeat("b", i+1))
		all = append(all, f)
		d := draftOn(t, parent, all, []File{f}, nil)
		if err := store.SaveDraft(context.Background(), d); err != nil {
			t.Fatal(err)
		}
		parent = d.RevisionID
		ids = append(ids, parent)
	}
	return ids
}

func ids(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.RevisionID)
	}
	return out
}

func TestTheHistoryIsReadInItsOwnOrder(t *testing.T) {
	_, store := setup(t)
	ctx := context.Background()
	if got, err := store.Standing(ctx); err != nil || len(got) != 0 {
		t.Fatalf("an instance with no revision stands at %v, %v", got, err)
	}
	made := history(t, store, 4) // every row holds one time
	if err := store.Move(ctx, made[1], StatusDraft, StatusPublishing, testCommit); err != nil {
		t.Fatal(err)
	}

	standing, err := store.Standing(ctx)
	if err != nil || !slices.Equal(ids(standing), []string{made[3], made[1]}) {
		t.Fatalf("Standing = %v, %v; want the head and the published one, newest first", ids(standing), err)
	}
	if r := standing[1]; r.Position != 2 || r.Status != StatusPublishing || r.Commit != testCommit || r.ParentID != made[0] ||
		r.Author != author || r.ChangeKind != "content" || string(r.Checks) != "{}\n" || !r.CreatedAt.Equal(savedAt) {
		t.Errorf("the published row reads %+v", r)
	}
	newest, err := store.History(ctx, 3)
	if err != nil || !slices.Equal(ids(newest), []string{made[3], made[2], made[1]}) || newest[0].Position != 4 {
		t.Errorf("History = %v, %v", ids(newest), err)
	}

	var seen []string
	if err := store.EachRevision(ctx, func(r Row, files []core.SnapshotFile) error {
		seen = append(seen, r.RevisionID)
		if id, err := core.RevisionID(r.ParentID, files); err != nil || id != r.RevisionID || len(files) != r.Position {
			t.Errorf("row %d: its files make the identifier %s, %v", r.Position, id, err)
		}
		return nil
	}); err != nil || !slices.Equal(seen, made) {
		t.Errorf("EachRevision gave %v, %v; want %v", seen, err, made)
	}
	stop := errors.New("stop")
	if err := store.EachRevision(ctx, func(Row, []core.SnapshotFile) error { return stop }); err != stop {
		t.Errorf("the caller's own error comes back as %v", err)
	}

	snap, err := store.Snapshot(ctx, made[2])
	if err != nil || len(snap.Files) != 3 {
		t.Fatalf("Snapshot = %+v, %v", snap, err)
	}
	if _, err := core.VerifySnapshot(snap); err != nil {
		t.Errorf("a stored snapshot does not verify: %v", err)
	}
	if _, err := store.Snapshot(ctx, strings.Repeat("0", 64)); !errors.Is(err, ErrRevision) {
		t.Errorf("a snapshot of no revision: %v", err)
	}
}

// TestASnapshotIsReadFromEveryFileTable holds Snapshot, and the export's reading, to the four
// tables a snapshot stands in: the profile is a configuration file, the processor terms and
// the overlays have a table each, and a published snapshot carries them with the rest.
func TestASnapshotIsReadFromEveryFileTable(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	business, profile := file("branding/business.json", "{}\n"), file("configuration/profile.json", "{\n  \"schema\": {\n    \"profile\": \"core\"\n  }\n}\n")
	terms, overlay := file("processor-terms/records.json", "{}\n"), file("overlays/resources.json", "[]\n")
	all := []File{business, profile, overlay, terms}
	d := draftOn(t, "", all, all, nil)
	if err := store.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	snap, err := store.Snapshot(ctx, d.RevisionID)
	if err != nil || len(snap.Files) != 4 || !slices.Equal(snap.Bodies[overlay.Path], overlay.Body) || !slices.Equal(snap.Bodies[profile.Path], profile.Body) || !slices.Equal(snap.Bodies[terms.Path], terms.Body) || !slices.Equal(snap.Bodies[business.Path], business.Body) {
		t.Fatalf("Snapshot = %+v, %v; want the four tables' files", snap, err)
	}
	if _, err := core.VerifySnapshot(snap); err != nil {
		t.Errorf("a snapshot of four tables does not verify: %v", err)
	}
	if err := store.EachRevision(ctx, func(r Row, files []core.SnapshotFile) error {
		if id, err := core.RevisionID(r.ParentID, files); err != nil || id != r.RevisionID || len(files) != 4 {
			t.Errorf("the export's files %+v make the identifier %s, %v", files, id, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// A path met in two tables cannot be read whole, so it is not read at all.
	if _, err := super.ExecContext(ctx, `INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, $2, $3, $4)`,
		d.RevisionID, profile.Path, profile.Body, profile.SHA256); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Snapshot(ctx, d.RevisionID); !errors.Is(err, ErrRevision) {
		t.Errorf("a path in two tables: %v, want ErrRevision", err)
	}
}

func TestMoveIsHeldToTheStatusRead(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	id := history(t, store, 1)[0]
	at := func(status, commit string) {
		t.Helper()
		var s string
		var c sql.NullString
		if err := super.QueryRowContext(ctx, `SELECT status, commit_sha FROM revision`).Scan(&s, &c); err != nil || s != status || c.String != commit {
			t.Errorf("the row is at %s %q, %v; want %s %q", s, c.String, err, status, commit)
		}
	}
	for _, m := range []struct {
		from, to, commit string
		want             error
		after, holds     string
	}{
		{StatusFailed, StatusPublishing, testCommit, ErrStatus, StatusDraft, ""},
		{StatusDraft, StatusPublishing, "not a commit", ErrRevision, StatusDraft, ""},
		{StatusDraft, StatusPassed, "", ErrRevision, StatusDraft, ""},
		{StatusDraft, StatusPublishing, testCommit, nil, StatusPublishing, testCommit},
		{StatusPublishing, StatusDraft, "", nil, StatusDraft, ""},
		{StatusDraft, StatusPublishing, testCommit, nil, StatusPublishing, testCommit},
		{StatusPublishing, StatusFailed, "", nil, StatusFailed, testCommit},
	} {
		if err := store.Move(ctx, id, m.from, m.to, m.commit); !errors.Is(err, m.want) {
			t.Errorf("%s to %s: %v, want %v", m.from, m.to, err, m.want)
		}
		at(m.after, m.holds)
	}
}

func TestPassWritesTheStatusAndTheEventOrNeither(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	id := history(t, store, 1)[0]
	prompt, pack := core.HashOf([]byte("prompt")), core.HashOf([]byte("pack"))
	status := func(want string) {
		t.Helper()
		var got string
		if err := super.QueryRowContext(ctx, `SELECT status FROM revision`).Scan(&got); err != nil || got != want {
			t.Errorf("the row is at %q, %v; want %q", got, err, want)
		}
	}
	if err := store.Pass(ctx, Passed{id, StatusPublishing, prompt, pack}); !errors.Is(err, ErrStatus) {
		t.Errorf("a draft passed: %v", err)
	}
	for _, m := range [][2]string{{StatusDraft, StatusPublishing}, {StatusPublishing, StatusFailed}} {
		if err := store.Move(ctx, id, m[0], m[1], testCommit); err != nil {
			t.Fatal(err)
		}
	}
	// The append is refused, and the two moves before it with it.
	if err := store.Pass(ctx, Passed{id, StatusFailed, prompt, "no hash"}); !errors.Is(err, ErrAppend) {
		t.Errorf("a pass whose event is refused: %v", err)
	}
	status(StatusFailed)
	if served, err := store.WasServed(ctx, id, prompt); err != nil || served {
		t.Errorf("WasServed = %v, %v", served, err)
	}

	for i, p := range []Passed{{id, StatusFailed, prompt, pack}, {id, StatusPassed, prompt, pack}, {id, StatusPassed, "", ""}} {
		if err := store.Pass(ctx, p); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
		status(StatusPassed)
		if n := rows(t, super); n != 1 {
			t.Errorf("after pass %d the log holds %d rows, want 1", i, n)
		}
	}
	var version, gotPrompt, gotPack string
	var who, session, modality sql.NullString
	if err := super.QueryRowContext(ctx, `SELECT version, prompt_hash, pack_hash, pseudonym, session_id, modality FROM event_log
		WHERE event_type = 'revision_served'`).Scan(&version, &gotPrompt, &gotPack, &who, &session, &modality); err != nil ||
		version != id || gotPrompt != prompt || gotPack != pack || who.Valid || session.Valid || modality.Valid {
		t.Errorf("the event is %s %s %s %v %v %v, %v", version, gotPrompt, gotPack, who, session, modality, err)
	}
	if served, err := store.WasServed(ctx, id, prompt); err != nil || !served {
		t.Errorf("WasServed = %v, %v", served, err)
	}
	// Another build's hash is another event.
	if err := store.Pass(ctx, Passed{id, StatusPassed, core.HashOf([]byte("other")), pack}); err != nil || rows(t, super) != 2 {
		t.Errorf("a second prompt hash: %v, %d rows", err, rows(t, super))
	}
}
