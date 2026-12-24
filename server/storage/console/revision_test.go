package console

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"mentor.example/server/core"
)

const author = "operator:abcdefghijklmnopqrstuvwxyz"

var savedAt = time.Date(2026, 12, 25, 1, 2, 3, 456000000, time.UTC)

func file(path, body string) File {
	table := core.TableContent
	switch {
	case strings.HasPrefix(path, "configuration/"):
		table = core.TableConfiguration
	case strings.HasPrefix(path, "processor-terms/"):
		table = core.TableProcessorTerms
	case strings.HasPrefix(path, "overlays/"):
		table = core.TableOverlay
	}
	return File{core.SnapshotFile{Path: path, SHA256: core.HashOf([]byte(body))}, table, []byte(body)}
}

// draftOn makes a save on a parent that holds the files after, writing written.
func draftOn(t *testing.T, parent string, after []File, written []File, notCarried []string) Draft {
	t.Helper()
	var files []core.SnapshotFile
	for _, f := range after {
		files = append(files, f.SnapshotFile)
	}
	id, err := core.RevisionID(parent, files)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := core.ContentHash(files)
	if err != nil {
		t.Fatal(err)
	}
	return Draft{RevisionID: id, ParentID: parent, Author: author, ChangeKind: "content", ContentHash: hash,
		Checks: []byte("{}\n"), CreatedAt: savedAt, Written: written, NotCarried: notCarried}
}

// filesOf reads a revision's file rows in the three tables as the superuser.
func filesOf(t *testing.T, super *sql.DB, id string) map[string]string {
	t.Helper()
	rows, err := super.QueryContext(context.Background(), `SELECT path, body, sha256 FROM content_file WHERE revision_id = $1
		UNION ALL SELECT path, body, sha256 FROM configuration_file WHERE revision_id = $1
		UNION ALL SELECT path, body, sha256 FROM overlay_file WHERE revision_id = $1
		UNION ALL SELECT path, body, sha256 FROM processor_terms_file WHERE revision_id = $1`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var path, sum string
		var body []byte
		if err := rows.Scan(&path, &body, &sum); err != nil {
			t.Fatal(err)
		}
		if core.HashOf(body) != sum {
			t.Errorf("%s: the stored hash is not the stored bytes'", path)
		}
		out[path] = string(body)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func count(t *testing.T, super *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := super.QueryRowContext(context.Background(), `SELECT count(*) FROM `+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestSaveDraftWritesOneSnapshot(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	name, name2 := file("branding/business.json", "one"), file("branding/business.json", "two")
	purpose := file("intended-purpose.txt", "a purpose\n")
	png, jpg := file("branding/logo.png", "a png"), file("branding/logo.jpg", "a jpeg")

	parent := ""
	for _, step := range []struct {
		name       string
		after      []File
		written    []File
		notCarried []string
	}{
		{"the first file", []File{name}, []File{name}, []string{name.Path}},
		{"a second file, the first carried", []File{name, purpose}, []File{purpose}, []string{purpose.Path}},
		{"a logo", []File{name, purpose, png}, []File{png}, []string{png.Path, jpg.Path}},
		{"a logo in the other format", []File{name, purpose, jpg}, []File{jpg}, []string{png.Path, jpg.Path}},
		{"a changed file", []File{name2, purpose, jpg}, []File{name2}, []string{name2.Path}},
		{"a cleared file", []File{name2, jpg}, nil, []string{purpose.Path}},
		{"everything carried", []File{name2, jpg}, nil, nil},
		{"every file cleared", nil, nil, []string{name2.Path, jpg.Path}},
	} {
		d := draftOn(t, parent, step.after, step.written, step.notCarried)
		if err := store.SaveDraft(ctx, d); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		var gotParent, commit sql.NullString
		var gotAuthor, kind, hash, checks, status string
		var at time.Time
		if err := super.QueryRowContext(ctx, `SELECT parent_id, author, change_kind, content_hash, checks, commit_sha, status, created_at
			FROM revision WHERE revision_id = $1`, d.RevisionID).Scan(&gotParent, &gotAuthor, &kind, &hash, &checks, &commit, &status, &at); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if gotParent.String != parent || gotParent.Valid != (parent != "") || gotAuthor != author || kind != "content" ||
			hash != d.ContentHash || checks != "{}\n" || commit.Valid || status != "draft" || !at.Equal(savedAt) {
			t.Errorf("%s: the row is %v %s %s %s %q %v %s %v", step.name, gotParent, gotAuthor, kind, hash, checks, commit, status, at)
		}

		// The file rows are exactly the snapshot's, and the identifier can be made again
		// from them.
		got, want := filesOf(t, super, d.RevisionID), map[string]string{}
		var rebuilt []core.SnapshotFile
		for _, f := range step.after {
			want[f.Path] = string(f.Body)
		}
		for path, body := range got {
			rebuilt = append(rebuilt, core.SnapshotFile{Path: path, SHA256: core.HashOf([]byte(body))})
			if want[path] != body {
				t.Errorf("%s: %s holds %q, want %q", step.name, path, body, want[path])
			}
		}
		if len(got) != len(want) {
			t.Errorf("%s: the files are %v, want %v", step.name, got, want)
		}
		if id, err := core.RevisionID(parent, rebuilt); err != nil || id != d.RevisionID {
			t.Errorf("%s: the manifest rebuilt from the rows gives %s, %v; the row's identifier is %s", step.name, id, err, d.RevisionID)
		}
		parent = d.RevisionID
	}
}

func TestTheHeadIsTheLeaf(t *testing.T) {
	_, store := setup(t)
	ctx := context.Background()
	h, err := store.Head(ctx, nil)
	if err != nil || h.RevisionID != "" || len(h.Files) != 0 {
		t.Fatalf("with no revision the head is %+v, %v", h, err)
	}
	if path, body, err := store.HeadFile(ctx, []string{"a.txt"}); err != nil || path != "" || body != nil {
		t.Fatalf("with no revision a file is %q, %q, %v", path, body, err)
	}
	parent := ""
	var after []File
	for i, f := range []File{file("a_b", "1"), file("a0", "2"), file("a-b/x", "")} {
		after = append(after, f)
		d := draftOn(t, parent, after, []File{f}, []string{f.Path})
		if err := store.SaveDraft(ctx, d); err != nil {
			t.Fatal(err)
		}
		parent = d.RevisionID
		h, err := store.Head(ctx, []string{"a0", "a-b/x", "absent"})
		if err != nil || h.RevisionID != d.RevisionID || h.ContentHash != d.ContentHash || len(h.Files) != i+1 {
			t.Fatalf("after %d saves the head is %+v, %v", i+1, h, err)
		}
	}
	h, err = store.Head(ctx, []string{"a0", "a-b/x", "absent"})
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range h.Files {
		paths = append(paths, f.Path)
	}
	if !slices.Equal(paths, []string{"a-b/x", "a0", "a_b"}) {
		t.Errorf("the head's files are %v, want byte order", paths)
	}
	if string(h.Bodies["a0"]) != "2" || h.Bodies["a-b/x"] == nil || len(h.Bodies) != 2 {
		t.Errorf("the bodies are %v, want the two named files' and an empty file's as empty", h.Bodies)
	}
	if path, body, err := store.HeadFile(ctx, []string{"absent", "a0"}); err != nil || path != "a0" || string(body) != "2" {
		t.Errorf("the head's file is %q, %q, %v", path, body, err)
	}
	if path, _, err := store.HeadFile(ctx, []string{"absent"}); err != nil || path != "" {
		t.Errorf("a file the head does not hold is %q, %v", path, err)
	}
}

func TestASecondChildIsRefused(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	first := file("a.txt", "1")
	root := draftOn(t, "", []File{first}, []File{first}, []string{first.Path})
	if err := store.SaveDraft(ctx, root); err != nil {
		t.Fatal(err)
	}
	// The same save sent twice.
	if err := store.SaveDraft(ctx, root); !errors.Is(err, ErrParentTaken) || strings.Contains(err.Error(), root.RevisionID) {
		t.Errorf("the same save again: %v, want ErrParentTaken and no value quoted", err)
	}
	// Two saves on one parent, at once: one lands.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i, body := range []string{"2", "3"} {
		f := file("a.txt", body)
		d := draftOn(t, root.RevisionID, []File{f}, []File{f}, []string{f.Path})
		wg.Go(func() { errs[i] = store.SaveDraft(ctx, d) })
	}
	wg.Wait()
	landed, taken := 0, 0
	for _, err := range errs {
		if err == nil {
			landed++
		} else if errors.Is(err, ErrParentTaken) {
			taken++
		}
	}
	if landed != 1 || taken != 1 {
		t.Errorf("two saves on one parent gave %v, want one stored and one ErrParentTaken", errs)
	}
	if r, f := count(t, super, "revision"), count(t, super, "content_file"); r != 2 || f != 2 {
		t.Errorf("%d revisions and %d files, want two of each: a refused save left a row", r, f)
	}

	// Every other failure is the store's own: a file written twice, and an author the
	// schema refuses.
	h, err := store.Head(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := file("a.txt", "4")
	twice := draftOn(t, h.RevisionID, []File{f}, []File{f}, nil) // the parent's own a.txt is carried over it
	named := draftOn(t, h.RevisionID, []File{f}, []File{f}, []string{f.Path})
	named.Author = "operator:someone@mentor.example"
	for name, c := range map[string]struct {
		draft Draft
		state string
	}{"a file twice": {twice, "23505"}, "a bad author": {named, "23514"}} {
		err := store.SaveDraft(ctx, c.draft)
		if !errors.Is(err, ErrRevision) || errors.Is(err, ErrParentTaken) || !strings.Contains(err.Error(), c.state) {
			t.Errorf("%s: %v, want ErrRevision with SQLSTATE %s", name, err, c.state)
		}
		if err != nil && strings.Contains(err.Error(), "mentor.example") {
			t.Errorf("%s: the error quotes the value: %v", name, err)
		}
	}
	if r := count(t, super, "revision"); r != 2 {
		t.Errorf("%d revisions after refused saves, want two", r)
	}
	ended, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := store.Head(ended, nil); !errors.Is(err, ErrRevision) || !errors.Is(err, context.Canceled) {
		t.Errorf("an ended request: %v", err)
	}
}

// TestASnapshotSpansBothTables saves a profile, a file of processor terms records and then a
// name, and holds that the name's revision still has the other two: nothing else would say
// that one was dropped.
func TestASnapshotSpansBothTables(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	const at, records = "configuration/profile.json", "processor-terms/records.json"
	one, two := file(at, "one"), file(at, "two")
	terms, terms2 := file(records, "some records"), file(records, "other records")
	name, purpose := file("branding/business.json", "a name"), file("intended-purpose.txt", "a purpose\n")

	parent := ""
	for _, step := range []struct {
		name          string
		after         []File
		written       []File
		notCarried    []string
		configuration int // configuration rows in the whole table after it
		terms         int // and processor terms rows
	}{
		{"a profile", []File{one}, []File{one}, []string{at}, 1, 0},
		{"records, the profile carried", []File{one, terms}, []File{terms}, []string{records}, 2, 1},
		{"a name, both carried", []File{name, one, terms}, []File{name}, []string{name.Path}, 3, 2},
		{"the profile changed", []File{name, two, terms}, []File{two}, []string{at}, 4, 3},
		{"the records changed", []File{name, two, terms2}, []File{terms2}, []string{records}, 5, 4},
		{"a statement, all carried", []File{name, two, purpose, terms2}, []File{purpose}, []string{purpose.Path}, 6, 5},
		{"the records cleared", []File{name, two, purpose}, nil, []string{records}, 7, 5},
	} {
		d := draftOn(t, parent, step.after, step.written, step.notCarried)
		if err := store.SaveDraft(ctx, d); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		h, err := store.Head(ctx, []string{at, records})
		if err != nil || h.RevisionID != d.RevisionID {
			t.Fatalf("%s: the head is %+v, %v", step.name, h, err)
		}
		want := map[string]string{}
		var wantPaths, paths []string
		for _, f := range step.after { // each in byte order of the paths
			want[f.Path] = string(f.Body)
			wantPaths = append(wantPaths, f.Path)
		}
		for _, f := range h.Files {
			paths = append(paths, f.Path)
		}
		if !slices.Equal(paths, wantPaths) || string(h.Bodies[at]) != want[at] || string(h.Bodies[records]) != want[records] {
			t.Errorf("%s: the head holds %v and the bodies %q, want %v", step.name, paths, h.Bodies, wantPaths)
		}
		if id, err := core.RevisionID(parent, h.Files); err != nil || id != d.RevisionID {
			t.Errorf("%s: the manifest rebuilt from the head gives %s, %v; the identifier is %s", step.name, id, err, d.RevisionID)
		}
		rows := filesOf(t, super, d.RevisionID)
		all, err := store.Files(ctx, d.RevisionID)
		if err != nil || len(all) != len(want) || len(rows) != len(want) {
			t.Errorf("%s: %d files read and %d rows, %v; want %d", step.name, len(all), len(rows), err, len(want))
		}
		for path, body := range want {
			if string(all[path]) != body || rows[path] != body {
				t.Errorf("%s: %s holds %q and is read as %q, want %q", step.name, path, rows[path], all[path], body)
			}
		}
		if n := count(t, super, "configuration_file"); n != step.configuration {
			t.Errorf("%s: %d configuration rows, want %d: one for each revision", step.name, n, step.configuration)
		}
		if n := count(t, super, "processor_terms_file"); n != step.terms {
			t.Errorf("%s: %d processor terms rows, want %d: one for each revision that holds them", step.name, n, step.terms)
		}
		parent = d.RevisionID
	}

	// A file that names no table is refused, and so is one sent to the wrong table; nothing
	// is stored.
	before := count(t, super, "revision")
	lost, astray, crossed := one, name, one
	lost.Table, astray.Table, crossed.Table = "", core.TableConfiguration, core.TableProcessorTerms
	for what, f := range map[string]File{"no table": lost, "the wrong table": astray, "another's table": crossed} {
		if err := store.SaveDraft(ctx, draftOn(t, parent, []File{f}, []File{f}, []string{f.Path})); !errors.Is(err, ErrRevision) {
			t.Errorf("%s: %v, want ErrRevision", what, err)
		}
	}
	if n := count(t, super, "revision"); n != before {
		t.Errorf("%d revisions after the refused saves, want %d", n, before)
	}
	if files, err := store.Files(ctx, core.HashOf(nil)); err != nil || len(files) != 0 {
		t.Errorf("a revision that is not there has the files %v, %v", files, err)
	}
}

// TestAPathInBothTablesIsRefused holds that a path standing in both file tables of one
// revision is not read as either: the head and the files both fail, and name the path.
func TestAPathInBothTablesIsRefused(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	const at = "configuration/profile.json"
	profile, name := file(at, "a profile"), file("branding/business.json", "a name")
	d := draftOn(t, "", []File{name, profile}, []File{name, profile}, nil)
	if err := store.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	if h, err := store.Head(ctx, []string{at}); err != nil || len(h.Files) != 2 {
		t.Fatalf("before the stray: %+v, %v", h, err)
	}
	// The stray: the same path in content_file, which 0005's bound admits. Only the
	// superuser can write it; the store never does.
	if _, err := super.ExecContext(ctx,
		`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, $2, 'astray', $3)`,
		d.RevisionID, at, core.HashOf([]byte("astray"))); err != nil {
		t.Fatal(err)
	}
	if h, err := store.Head(ctx, []string{at}); !errors.Is(err, ErrRevision) || !strings.Contains(err.Error(), at) || h.RevisionID != "" {
		t.Errorf("the head over a path in both tables: %+v, %v; want ErrRevision naming the path and no head", h, err)
	}
	if files, err := store.Files(ctx, d.RevisionID); !errors.Is(err, ErrRevision) || !strings.Contains(err.Error(), at) || files != nil {
		t.Errorf("the files over a path in both tables: %v, %v; want ErrRevision naming the path and no files", files, err)
	}
	// Another revision's rows are not read as this one's.
	if files, err := store.Files(ctx, core.HashOf(nil)); err != nil || len(files) != 0 {
		t.Errorf("a revision that is not there: %v, %v", files, err)
	}
}

// TestASnapshotSpansTheOverlayTable saves a file in each table and then changes each in turn,
// and holds that every reading of the last revision still has the other two.
func TestASnapshotSpansTheOverlayTable(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	overlay, profile, name := file("overlays/resources.json", "a list"), file("configuration/profile.json", "a profile"), file("branding/business.json", "a name")
	again, other := file(overlay.Path, "another list"), file(name.Path, "another name")
	parent := ""
	for _, step := range []struct {
		name     string
		after    []File // in byte order of the paths
		written  File
		overlays int
	}{
		{"an overlay", []File{overlay}, overlay, 1},
		{"a profile, the overlay carried", []File{profile, overlay}, profile, 2},
		{"a name, both carried", []File{name, profile, overlay}, name, 3},
		{"the overlay changed", []File{name, profile, again}, again, 4},
		{"the name changed", []File{other, profile, again}, other, 5},
	} {
		d := draftOn(t, parent, step.after, []File{step.written}, []string{step.written.Path})
		if err := store.SaveDraft(ctx, d); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if n := count(t, super, "overlay_file"); n != step.overlays {
			t.Errorf("%s: %d overlay rows, want %d: one for each revision", step.name, n, step.overlays)
		}
		h, err := store.Head(ctx, []string{overlay.Path})
		if err != nil || h.RevisionID != d.RevisionID || len(h.Files) != len(step.after) {
			t.Fatalf("%s: the head is %+v, %v", step.name, h, err)
		}
		last := step.after[len(step.after)-1]
		if string(h.Bodies[overlay.Path]) != string(last.Body) {
			t.Errorf("%s: the head's list is %q, want %q", step.name, h.Bodies[overlay.Path], last.Body)
		}
		all, err := store.Files(ctx, d.RevisionID)
		if err != nil || len(all) != len(step.after) {
			t.Errorf("%s: Files = %q, %v", step.name, all, err)
		}
		snap, err := store.Snapshot(ctx, d.RevisionID)
		if err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if _, err := core.VerifySnapshot(snap); err != nil {
			t.Errorf("%s: the snapshot does not verify: %v", step.name, err)
		}
		for _, f := range step.after {
			if string(all[f.Path]) != string(f.Body) || string(snap.Bodies[f.Path]) != string(f.Body) {
				t.Errorf("%s: %s reads %q and %q, want %q", step.name, f.Path, all[f.Path], snap.Bodies[f.Path], f.Body)
			}
		}
		parent = d.RevisionID
	}
	// The export lists the files of every table, so that each identifier can be made again.
	n := 0
	if err := store.EachRevision(ctx, func(r Row, files []core.SnapshotFile) error {
		n++
		if id, err := core.RevisionID(r.ParentID, files); err != nil || id != r.RevisionID {
			t.Errorf("the export's row %d lists %v, which make %s, %v", r.Position, files, id, err)
		}
		return nil
	}); err != nil || n != 5 {
		t.Errorf("the export holds %d revisions, %v; want five", n, err)
	}
	// A list taken out is carried on by nothing.
	d := draftOn(t, parent, []File{other, profile}, nil, []string{overlay.Path})
	if err := store.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	if rows := filesOf(t, super, d.RevisionID); len(rows) != 2 || rows[overlay.Path] != "" {
		t.Errorf("after the list was taken out the rows are %q", rows)
	}
	// The same path in two tables is read as neither.
	if _, err := super.ExecContext(ctx, `INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, 'overlays/a.json', 'x', $1)`, d.RevisionID); err != nil {
		t.Fatal(err)
	}
	if _, err := super.ExecContext(ctx, `INSERT INTO overlay_file (revision_id, path, body, sha256) VALUES ($1, 'overlays/a.json', 'x', $1)`, d.RevisionID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Head(ctx, nil); !errors.Is(err, ErrRevision) {
		t.Errorf("a path in two tables: %v, want ErrRevision", err)
	}
}

// TestAnOptionChangeIsAppendedWithItsRevision holds the event to the save it belongs to: one
// row that names the revision and nothing else, none for another save, and no revision where
// the append fails.
func TestAnOptionChangeIsAppendedWithItsRevision(t *testing.T) {
	super, store := setup(t)
	ctx := context.Background()
	at := file("configuration/options.json", "options")
	d := draftOn(t, "", []File{at}, []File{at}, []string{at.Path})
	d.OptionChange = true
	if err := store.SaveDraft(ctx, d); err != nil {
		t.Fatal(err)
	}
	var version string
	var bare bool
	if err := super.QueryRowContext(ctx, `SELECT version, num_nulls(pseudonym, session_id, modality, prompt_hash, pack_hash) = 5
		FROM event_log WHERE event_type = 'option_change'`).Scan(&version, &bare); err != nil || version != d.RevisionID || !bare {
		t.Errorf("the event names %s and is bare %v, %v; want %s alone", version, bare, err, d.RevisionID)
	}
	name := file("branding/business.json", "a name")
	second := draftOn(t, d.RevisionID, []File{name, at}, []File{name}, []string{name.Path})
	if err := store.SaveDraft(ctx, second); err != nil {
		t.Fatal(err)
	}
	if n := count(t, super, "event_log"); n != 1 {
		t.Errorf("%d events after a name's save, want the option's one", n)
	}

	if _, err := super.ExecContext(ctx, `ALTER FUNCTION append_event_log(text, text, text, text, text, text, text) RENAME TO gone`); err != nil {
		t.Fatal(err)
	}
	third := draftOn(t, second.RevisionID, []File{name, file(at.Path, "others")}, []File{file(at.Path, "others")}, []string{at.Path})
	third.OptionChange = true
	if err := store.SaveDraft(ctx, third); !errors.Is(err, ErrAppend) {
		t.Errorf("with no append function: %v, want ErrAppend", err)
	}
	if r, e := count(t, super, "revision"), count(t, super, "event_log"); r != 2 || e != 1 {
		t.Errorf("%d revisions and %d events after the failed append, want 2 and 1", r, e)
	}
}

func TestTheHeadsDocuments(t *testing.T) {
	_, store := setup(t)
	ctx := context.Background()
	if got, err := store.Documents(ctx, ""); err != nil || got != nil {
		t.Errorf("with no revision: %+v, %v", got, err)
	}
	one, two := file("knowledge/bbbbbbbbbbbbbbbbbbbbbbbbbb.txt", "One\n\nRowing.\n"), file("knowledge/aaaaaaaaaaaaaaaaaaaaaaaaaa.txt", "Two\n\n"+strings.Repeat("é", 1000)+"\n")
	purpose := file("intended-purpose.txt", "a purpose\n")
	first := draftOn(t, "", []File{one, purpose}, []File{one, purpose}, nil)
	second := draftOn(t, first.RevisionID, []File{one, two, purpose}, []File{two}, []string{two.Path})
	third := draftOn(t, second.RevisionID, []File{two, purpose}, nil, []string{one.Path})
	for _, d := range []Draft{first, second, third} {
		if err := store.SaveDraft(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
	listed := func(f File) Document {
		return Document{Path: f.Path, Size: len(f.Body), Opening: f.Body[:min(len(f.Body), 512)]}
	}
	for name, c := range map[string]struct {
		revision string
		want     []Document
	}{
		"the first": {first.RevisionID, []Document{listed(one)}}, "both, by path": {second.RevisionID, []Document{listed(two), listed(one)}},
		"the head": {third.RevisionID, []Document{listed(two)}}, "no such revision": {strings.Repeat("0", 64), nil},
	} {
		if got, err := store.Documents(ctx, c.revision); err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, %v; want %+v", name, got, err, c.want)
		}
	}
}
