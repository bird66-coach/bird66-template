package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"mentor.example/server/core"
	"mentor.example/server/infra/extract"
	"mentor.example/server/infra/extract/extracttest"
)

// A term for a condition and a claim about an outcome, each in a sentence of its own.
var (
	conditionPlant = "It helps with " + "depre" + "ssion."
	claimPlant     = "The method " + "reduces " + "anx" + "iety."
)

func uploading(name, text string) Change {
	return Change{Field: core.FieldDocumentAdd, Document: &Document{Name: name, Data: []byte(text)}}
}

func remove(id string) Change { return Change{Field: core.FieldDocumentRemove, Text: id} }

func (b *bench) knowledge() Knowledge {
	b.t.Helper()
	k, err := b.Knowledge(context.Background())
	if err != nil {
		b.t.Fatal(err)
	}
	return k
}

// body is a path's bytes in a revision, or nil.
func (b *bench) body(revisionID, path string) []byte {
	b.t.Helper()
	rows, err := b.super.QueryContext(context.Background(),
		`SELECT body FROM content_file WHERE revision_id = $1 AND path = $2`, revisionID, path)
	if err != nil {
		b.t.Fatal(err)
	}
	defer rows.Close()
	var out []byte
	for rows.Next() {
		if err := rows.Scan(&out); err != nil {
			b.t.Fatal(err)
		}
	}
	if err := rows.Err(); err != nil {
		b.t.Fatal(err)
	}
	return out
}

// formats are one text as each kind of file, a paragraph for each line.
func formats(lines ...string) map[string][]byte {
	text := strings.Join(lines, "\n\n")
	marked := []byte{0xff, 0xfe}
	for _, u := range utf16.Encode([]rune(text)) {
		marked = append(marked, byte(u), byte(u>>8))
	}
	return map[string][]byte{
		"pdf": extracttest.PDF(lines...), "docx": extracttest.Word(lines...),
		"markdown": []byte("# Notes\n\n" + text), "plain": marked,
	}
}

func TestAPlantInAnUploadIsRefused(t *testing.T) {
	b := newBench(t)
	want := func(label string, plants ...[2]string) (out []Finding) {
		for _, p := range plants {
			statement, _ := core.RuleStatement(p[0])
			out = append(out, Finding{Field: core.FieldDocument, Label: label, Passage: p[1], Rule: p[0], Statement: statement})
		}
		return out
	}
	planted := formats("Members read one short page.", conditionPlant, claimPlant)
	for format, clean := range formats("Members read one short page.", "It helps with a plan.", "The method is short.") {
		name := "Course notes " + format
		r := refused[*Refusal](b, format, Change{Field: core.FieldDocumentAdd, Document: &Document{Name: name, Data: planted[format]}})
		got := slices.Clone(r.Findings)
		slices.SortFunc(got, func(a, b Finding) int { return strings.Compare(b.Rule, a.Rule) })
		if w := want(name, [2]string{"CCR-24", conditionPlant}, [2]string{"CCR-11", claimPlant}); !reflect.DeepEqual(got, w) || r.More != 0 {
			t.Errorf("%s: %+v, want %+v", format, r, w)
		}
		if strings.Contains(r.Error(), "method") || strings.Contains(r.Error(), "notes") {
			t.Errorf("%s: the error's text quotes the document: %v", format, r)
		}
		b.save(Change{Field: core.FieldDocumentAdd, Document: &Document{Name: name, Data: clean}})
	}

	typeset, err := os.ReadFile("../infra/extract/testdata/typeset.pdf")
	if err != nil {
		t.Fatal(err)
	}
	r := refused[*Refusal](b, "typeset", Change{Field: core.FieldDocumentAdd, Document: &Document{Name: "Set in type", Data: typeset}})
	if w := want("Set in type", [2]string{"CCR-11", claimPlant}); !reflect.DeepEqual(r.Findings, w) {
		t.Errorf("a claim cut by a hyphen at a line's end: %+v, want %+v", r.Findings, w)
	}
}

func TestAnUploadIsARevision(t *testing.T) {
	b := newBench(t)
	first := b.save(Change{Field: "name", Text: "Example Studio"})
	file := extracttest.PDF("Members read one short page each morning.", "", "Then they write.")
	saved := b.save(Change{Field: core.FieldDocumentAdd, Document: &Document{Name: "Morning pages", Data: file}})
	if saved.EmptyPages != 1 {
		t.Errorf("%d empty pages, want 1", saved.EmptyPages)
	}
	k := b.knowledge()
	if len(k.Documents) != 1 || k.RevisionID != saved.RevisionID {
		t.Fatalf("the tab reads %+v", k)
	}
	path := core.DocumentID(k.Documents[0].ID).Path()
	want := "Morning pages\n\nMembers read one short page each morning.\nThen they write.\n"
	if got := string(b.body(saved.RevisionID, path)); got != want {
		t.Errorf("the stored file is %q, want %q", got, want)
	}
	var parent, kind, checks string
	if err := b.super.QueryRow(`SELECT parent_id, change_kind, checks FROM revision WHERE revision_id = $1`, saved.RevisionID).Scan(&parent, &kind, &checks); err != nil {
		t.Fatal(err)
	}
	if parent != first.RevisionID || kind != "content" {
		t.Errorf("the revision's parent is %s and its kind %q", parent, kind)
	}
	for _, c := range []string{"shape", "key_shapes", "lexicon"} {
		if !strings.Contains(checks, `"check": "`+c+"\",\n      \"kind\": \"knowledge_document\"") {
			t.Errorf("the checks record does not name %s:\n%s", c, checks)
		}
	}
	var held int
	if err := b.super.QueryRow(`SELECT (SELECT count(*) FROM content_file WHERE position('%PDF'::bytea IN body) > 0 OR position('endstream'::bytea IN body) > 0)
		+ (SELECT count(*) FROM configuration_file WHERE position('%PDF'::bytea IN body) > 0)
		+ (SELECT count(*) FROM revision r WHERE position('%PDF' IN r::text) > 0)`).Scan(&held); err != nil {
		t.Fatal(err)
	}
	if held != 0 {
		t.Errorf("%d rows hold bytes of the uploaded file", held)
	}
	later := b.save(Change{Field: "name", Text: "Another Studio"})
	if got := string(b.body(later.RevisionID, path)); got != want {
		t.Errorf("after a save of the name the document is %q", got)
	}
}

func TestAnUploadUsesTheStoredProfile(t *testing.T) {
	b := newBench(t)
	taught := "See your " + "pro" + "gress through the three units."
	b.save(Change{Field: "profile", Text: "core"})
	b.save(uploading("Units", taught))
	b.save(uploading("Other units", taught))
	r := refused[*Refusal](b, "the switch", Change{Field: "profile", Text: "teaching_profile"})
	var labels []string
	for _, f := range r.Findings {
		if f.Field != core.FieldDocument || f.Rule != "CCR-11" || f.Passage != taught {
			t.Errorf("the switch's finding is %+v", f)
		}
		labels = append(labels, f.Label)
	}
	slices.Sort(labels)
	if !slices.Equal(labels, []string{"Other units", "Units"}) {
		t.Errorf("the switch names %q, want each document once", labels)
	}

	b = newBench(t)
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	r = refused[*Refusal](b, "under the other profile", uploading("Units", taught))
	if len(r.Findings) != 1 || r.Findings[0].Label != "Units" || r.Findings[0].Rule != "CCR-11" {
		t.Errorf("the refusal is %+v", r)
	}
}

func TestTheBudgetRefusesAnUpload(t *testing.T) {
	b := newBench(t)
	b.window = func(core.ModelPin) int { return 80 } // a budget of 40 tokens, which is 100 bytes
	// sized is a document of so many bytes as it is stored, with a name of one letter.
	sized := func(name string, n int) Change { return uploading(name, strings.Repeat("a", n-len("n\n\n\n"))) }
	b.save(sized("a", 50))
	over := refused[*Invalid](b, "one token over", sized("b", 51))
	if want := (Invalid{Field: core.FieldDocumentAdd, Reason: "over_budget", Size: core.Words(21), Room: core.Words(20)}); *over != want {
		t.Errorf("one token over: %+v, want %+v", *over, want)
	}
	if got := refused[*Invalid](b, "over, with a plant", uploading("b", strings.Repeat("a ", 20)+conditionPlant)); got.Reason != "over_budget" {
		t.Errorf("over the budget with a plant in it: %+v", *got)
	}
	b.save(sized("b", 50))
	if k := b.knowledge(); k.Words != k.BudgetWords || k.OverBudget {
		t.Errorf("a full draft reads %+v", k)
	}

	b.window = func(core.ModelPin) int { return 40 }
	k := b.knowledge()
	if !k.OverBudget {
		t.Errorf("a draft over its budget reads %+v", k)
	}
	if got := refused[*Invalid](b, "no room at all", sized("c", 5)); got.Reason != "over_budget" || got.Room != 0 {
		t.Errorf("an upload to a draft over its budget: %+v", *got)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	b.save(remove(k.Documents[0].ID))
	if k = b.knowledge(); len(k.Documents) != 1 || k.Documents[0].Name != "b" || k.OverBudget {
		t.Errorf("after the removal the tab reads %+v", k)
	}
}

func TestRemovingADocumentIsARevision(t *testing.T) {
	b := newBench(t)
	b.save(uploading("Kept", "One."))
	before := b.save(uploading("Gone", "Two."))
	k := b.knowledge()
	gone, kept := core.DocumentID(k.Documents[0].ID), core.DocumentID(k.Documents[1].ID)
	after := b.save(remove(string(gone)))
	if b.body(after.RevisionID, gone.Path()) != nil || b.body(after.RevisionID, kept.Path()) == nil {
		t.Errorf("the new head holds %v", b.paths())
	}
	if got := string(b.body(before.RevisionID, gone.Path())); got != "Gone\n\nTwo.\n" {
		t.Errorf("the parent holds %q", got)
	}
	var checks string
	if err := b.super.QueryRow(`SELECT checks FROM revision WHERE revision_id = $1`, after.RevisionID).Scan(&checks); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(checks, `"field": "document_remove"`) || strings.Count(checks, `"check":`) != 1 || !strings.Contains(checks, `"check": "shape"`) {
		t.Errorf("the removal's checks record is\n%s", checks)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	for name, id := range map[string]string{
		"already removed": string(gone), "a path": kept.Path(), "an empty text": "", "another file": core.PathBusiness,
		"a revision's": after.RevisionID, "in capitals": strings.ToUpper(string(kept)),
	} {
		if got := refused[*Invalid](b, name, remove(id)); *got != (Invalid{Field: core.FieldDocumentRemove, Reason: "unknown_document"}) {
			t.Errorf("%s: %+v", name, *got)
		}
	}
}

func TestEveryUploadReasonStoresNothing(t *testing.T) {
	b := newBench(t)
	b.save(uploading("Kept", "One."))
	secretText := "a line of the file"
	answers := func(err error) func(context.Context, []byte, int) (extract.Result, error) {
		return func(context.Context, []byte, int) (extract.Result, error) {
			return extract.Result{}, fmt.Errorf("%w: %s", err, secretText)
		}
	}
	extractText := b.documents.Extract
	check := func(name, reason string, c Change) {
		t.Helper()
		got := refused[*Invalid](b, name, c)
		if got.Field != core.FieldDocumentAdd || got.Reason != reason {
			t.Errorf("%s: %+v, want %s", name, *got, reason)
		}
		if !strings.Contains(got.Error(), reason) || strings.Contains(got.Error(), secretText) || errors.Unwrap(got) != nil {
			t.Errorf("%s: the error reads %q", name, got.Error())
		}
	}
	for _, c := range []struct {
		reason string
		err    error
	}{
		{"unsupported_format", extract.ErrUnsupported}, {"old_word_format", extract.ErrOldWord},
		{"password_needed", extract.ErrLocked}, {"unreadable_file", extract.ErrUnreadable},
		{"took_too_long", extract.ErrTooSlow}, {"too_much_text", extract.ErrTooMuch},
	} {
		b.documents.Extract = answers(c.err)
		check(c.reason, c.reason, uploading("Notes", "x"))
	}
	b.documents.Extract = extractText
	check("no name", "no_name", uploading(" ", "One."))
	check("two lines of name", "not_one_line", uploading("a\nb", "One."))
	check("a long name", "too_long", uploading(strings.Repeat("a", 121), "One."))
	check("a control character", "control_character", uploading("a\tb", "One."))
	check("a name that is not UTF-8", "not_utf8", uploading("a\xff", "One."))
	check("a kept name", "name_in_use", uploading("KEPT", "Two."))
	check("a large file", "file_too_large", uploading("Notes", strings.Repeat("a", maxDocumentFile+1)))
	check("no text", "no_text", uploading("Notes", " \n\t"))
	check("symbols", "unreadable_text", uploading("Notes", "\ue000\ue001\ue002 a"))
	b.window = func(core.ModelPin) int { return 40 }
	check("longer than the budget", "too_much_text", uploading("Notes", strings.Repeat("a", 60)))
	// The text alone fits, and its name and its blank line do not.
	check("longer once it is a file", "too_much_text", uploading("Notes", strings.Repeat("a", 48)))
	check("no room", "over_budget", uploading("Notes", strings.Repeat("a", 40)))
	b.window = func(core.ModelPin) int { return 1_000_000 }

	key := "AK" + "IA" + "QXMWRTKCVBNHJDFG"
	for name, c := range map[string]Change{
		"in the text": uploading("Notes", "Words "+key), "in the name": uploading(key, "Words."),
		// A PDF's width can break a key across two lines; the text is checked unwrapped too.
		"wrapped in the text": uploading("Notes", "Words "+key[:10]+"\n"+key[10:]+" and more."),
	} {
		r := refused[*Refusal](b, "a key "+name, c)
		if len(r.Findings) != 1 || !r.Findings[0].Withheld || r.Findings[0].Field != core.FieldDocumentAdd || r.Findings[0].Passage != "" {
			t.Errorf("a key %s: %+v", name, r)
		}
	}
	for name, c := range map[string]Change{
		"no document":         {Field: core.FieldDocumentAdd},
		"a text for a file":   {Field: core.FieldDocumentAdd, Text: "x"},
		"both":                {Field: core.FieldDocumentAdd, Text: "x", Document: &Document{Name: "a"}},
		"a file for a name":   {Field: "name", Document: &Document{Name: "a"}},
		"a file for an image": {Field: "logo", Image: []byte{}, Document: &Document{Name: "a"}},
	} {
		if got := refused[*Invalid](b, name, c); got.Reason != "wrong_value" {
			t.Errorf("%s: %+v", name, *got)
		}
	}

	// While one file is being read a second is turned away, and a save of another field is not.
	reading, done := make(chan struct{}), make(chan struct{})
	b.documents.Extract = func(ctx context.Context, data []byte, most int) (extract.Result, error) {
		close(reading)
		<-done
		return extractText(ctx, data, most)
	}
	head := b.read().RevisionID
	first := make(chan error, 1)
	go func() {
		_, err := b.Save(context.Background(), operator, head, uploading("Held", "Three."))
		first <- err
	}()
	<-reading
	before := b.rows()
	if _, err := b.try(uploading("Second", "Four.")); !errors.Is(err, ErrBusy) {
		t.Errorf("a second upload: %v, want ErrBusy", err)
	}
	if b.rows() != before {
		t.Error("a second upload stored something")
	}
	close(done)
	if err := <-first; err != nil {
		t.Errorf("the first upload: %v", err)
	}
	b.documents.Extract = extractText
	b.save(uploading("Second", "Four."))

	// The two hundredth is kept and one more is not.
	stub := b.knowledge()
	for n := len(stub.Documents); n < maxDocuments; n++ {
		if _, err := b.try(uploading(fmt.Sprintf("Page %d", n), "Text.")); err != nil {
			t.Fatal(err)
		}
	}
	check("one too many", "too_many_documents", uploading("Last", "Text."))
}

func TestAnUploadListsItsFindings(t *testing.T) {
	b := newBench(t)
	var many strings.Builder
	for i := range 201 {
		fmt.Fprintf(&many, "Page %d is like your harbour.\n", i)
	}
	text := strings.ReplaceAll(many.String(), ".\n", ".\n\n")
	b.save(uploading("Long", text))
	b.lexicon = lists(t, "harbour")
	r := refused[*Refusal](b, "an upload", uploading("Again", text))
	if len(r.Findings) != 200 || r.More != 1 {
		t.Errorf("the upload lists %d and %d more, want 200 and 1", len(r.Findings), r.More)
	}
	r = refused[*Refusal](b, "a switch", Change{Field: "profile", Text: "teaching_profile"})
	if len(r.Findings) != 201 || r.More != 0 {
		t.Errorf("the switch lists %d and %d more, want 201 and none", len(r.Findings), r.More)
	}
}

func TestTheTabsRead(t *testing.T) {
	b := newBench(t)
	empty := b.knowledge()
	if want := (Knowledge{BudgetWords: core.Words(500_000), ModelKnown: true, FileBytes: 10 << 20, MaxDocuments: 200}); !reflect.DeepEqual(empty, want) {
		t.Errorf("an empty draft reads %+v, want %+v", empty, want)
	}
	b.save(uploading("beta", strings.Repeat("word ", 100)))
	b.save(uploading("Alpha", "Two  words.\r\nAnd\u00adthree."))
	last := b.save(uploading("Gamma", "x"))
	k := b.knowledge()
	var names []string
	for _, d := range k.Documents {
		names = append(names, d.Name)
	}
	if !slices.Equal(names, []string{"Alpha", "beta", "Gamma"}) || k.RevisionID != last.RevisionID || !k.ModelKnown {
		t.Errorf("the tab reads %+v", k)
	}
	// 506 bytes for beta, 29 for Alpha and 9 for Gamma, each rounded up to a token on its own.
	if k.Words != core.Words(203+12+4) || k.Documents[1].Words != core.Words(203) {
		t.Errorf("the sizes are %d of all and %d of one, want %d and %d", k.Words, k.Documents[1].Words, core.Words(219), core.Words(203))
	}

	text := func(id string) (string, bool) {
		t.Helper()
		got, found, err := b.DocumentText(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		return got, found
	}
	if got, found := text(k.Documents[0].ID); !found || got != "Two  words.\nAndthree." {
		t.Errorf("Alpha's text is %q, %v", got, found)
	}
	b.save(remove(k.Documents[0].ID))
	for _, id := range []string{k.Documents[0].ID, "", "a.js", core.PathBusiness, strings.Repeat("a", 26)} {
		if got, found := text(id); found || got != "" {
			t.Errorf("%q is found, as %q", id, got)
		}
	}
}

func TestAStoredDocumentThatDoesNotReadIsAStoreFailure(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO revision (revision_id, author, change_kind, content_hash, checks, status, created_at) VALUES ($1, $2, 'content', $1, '{}', 'draft', now())`,
		packHash, "operator:"+operator.ID); err != nil {
		t.Fatal(err)
	}
	id := core.DocumentID(strings.Repeat("a", 26))
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, $2, 'no line of its own', $1)`, packHash, id.Path()); err != nil {
		t.Fatal(err)
	}
	_, readErr := b.Knowledge(ctx)
	_, saveErr := b.Save(ctx, operator, packHash, uploading("Notes", "One."))
	_, _, textErr := b.DocumentText(ctx, string(id))
	for _, err := range []error{readErr, saveErr, textErr} {
		if !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored document" {
			t.Errorf("%v, want ErrStore and the step's word alone", err)
		}
	}
}

// TestADocumentIsPublished holds that a published revision carries its documents: the branch
// holds each one's stored bytes at its path, a removed one leaves the branch, and lists that
// refuse one since it was saved refuse the publish and name it.
func TestADocumentIsPublished(t *testing.T) {
	x := newPress(t)
	x.save(Change{Field: "name", Text: "Example Studio"})
	first := x.save(uploading("Morning pages", "Write three pages.\n")).RevisionID
	held, err := x.store.Snapshot(context.Background(), first)
	if err != nil {
		t.Fatal(err)
	}
	_, commit := x.land("Example Studio Two")
	files := x.hub.Files(commit)
	stored := 0
	for path, body := range held.Bodies {
		if _, ok := core.DocumentAt(path); !ok {
			continue
		}
		stored++
		if files["content/"+path] != string(body) || len(body) == 0 {
			t.Errorf("%s is published as %q, want %q", path, files["content/"+path], body)
		}
		x.save(remove(x.knowledge().Documents[0].ID))
	}
	if stored != 1 {
		t.Fatalf("%d documents stored, want 1", stored)
	}
	_, commit = x.land("Example Studio Three")
	for path := range x.hub.Files(commit) {
		if strings.HasPrefix(path, "content/knowledge/") {
			t.Errorf("%s is still on the branch after its document was removed", path)
		}
	}

	draft := x.save(uploading("Evening pages", "Write three pages at the studio.")).RevisionID
	x.lexicon = lists(t, "at the studio")
	_, err = x.p.Publish(context.Background(), draft)
	var refusal *Refusal
	if !errors.As(err, &refusal) || len(refusal.Findings) != 1 || refusal.Findings[0].Field != core.FieldDocument || refusal.Findings[0].Label != "Evening pages" {
		t.Errorf("a document the lists now refuse: %v, %+v", err, refusal)
	}
}

// TestAnAbandonedUploadIsNotAStoreFailure holds that a caller that goes away while its file
// is read gets its own going-away back and not a store failure, and that nothing is stored.
func TestAnAbandonedUploadIsNotAStoreFailure(t *testing.T) {
	b := newBench(t)
	head := b.read().RevisionID
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	before := b.rows()
	_, err := b.Save(gone, operator, head, Change{Field: core.FieldDocumentAdd, Document: &Document{Name: "Notes", Data: extracttest.Word("One.")}})
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrStore) {
		t.Errorf("an abandoned upload: %v, want context.Canceled and not ErrStore", err)
	}
	if b.rows() != before {
		t.Error("an abandoned upload stored something")
	}
}
