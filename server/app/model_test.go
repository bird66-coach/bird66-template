package app

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/core"
	"mentor.example/server/storage/console"
)

const (
	opusFile   = "{\n  \"model\": \"claude-opus-5-5\",\n  \"vendor\": \"anthropic\"\n}\n"
	sonnetFile = "{\n  \"model\": \"claude-sonnet-5-5\",\n  \"vendor\": \"anthropic\"\n}\n"
	haikuFile  = "{\n  \"model\": \"claude-haiku-4-5-20251001\",\n  \"vendor\": \"anthropic\"\n}\n"
)

func choosing(model string) Change {
	return Change{Field: core.FieldModel, Model: &core.ModelPin{Vendor: "anthropic", Model: model}}
}

// modelRow is the head's model file as its table holds it, and the head's kind and record.
func (b *bench) modelRow() (file, changeKind, checks string) {
	b.t.Helper()
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT coalesce((SELECT convert_from(body, 'UTF8') FROM configuration_file f WHERE f.revision_id = r.revision_id AND path = 'configuration/model.json'), ''),
			change_kind, checks FROM revision r WHERE revision_id = $1`, b.read().RevisionID).Scan(&file, &changeKind, &checks); err != nil {
		b.t.Fatal(err)
	}
	return file, changeKind, checks
}

// whole holds the head's content hash to the files that are stored under it.
func (b *bench) whole() {
	b.t.Helper()
	snap, err := b.store.Snapshot(context.Background(), b.read().RevisionID)
	if err != nil {
		b.t.Fatalf("the head does not read as a whole snapshot: %v", err)
	}
	var files []core.SnapshotFile
	for path, body := range snap.Bodies {
		files = append(files, core.SnapshotFile{Path: path, SHA256: core.HashOf(body)})
	}
	if hash, err := core.ContentHash(files); err != nil || hash != snap.ContentHash {
		b.t.Errorf("the stored content hash is %s, and its files make %s, %v", snap.ContentHash, hash, err)
	}
}

// unnamed stores a revision with no model file on the head, as a release before Story 5.3 did.
func (b *bench) unnamed(name string) string {
	b.t.Helper()
	body, err := core.Canonical(core.KindBusiness, core.Business{Name: name})
	if err != nil {
		b.t.Fatal(err)
	}
	file := console.File{SnapshotFile: core.SnapshotFile{Path: core.PathBusiness, SHA256: core.HashOf(body)}, Table: core.TableContent, Body: body}
	d := console.Draft{ParentID: b.read().RevisionID, Written: []console.File{file}, NotCarried: []string{core.PathBusiness, core.PathModel},
		Author: operator.Kind + ":" + operator.ID, ChangeKind: "content", CreatedAt: savedAt}
	files := []core.SnapshotFile{file.SnapshotFile}
	if d.ContentHash, err = core.ContentHash(files); err != nil {
		b.t.Fatal(err)
	}
	if d.RevisionID, err = core.RevisionID(d.ParentID, files); err != nil {
		b.t.Fatal(err)
	}
	if d.Checks, err = core.ChecksRecord(core.ProfileTeaching, packVersion, packHash, core.FieldName, core.Passed(core.KindBusiness, core.CheckShape)); err != nil {
		b.t.Fatal(err)
	}
	if err := b.store.SaveDraft(context.Background(), d); err != nil {
		b.t.Fatal(err)
	}
	return d.RevisionID
}

func TestAModelIsSaved(t *testing.T) {
	b := newBench(t)
	record := func(profile string) string {
		return "{\n  \"checks_version\": 1,\n  \"profile\": \"" + profile + "\",\n  \"pack_version\": \"" + packVersion + "\",\n  \"pack_hash\": \"" + packHash +
			"\",\n  \"field\": \"model\",\n  \"results\": [\n    {\n      \"check\": \"shape\",\n      \"kind\": \"model\",\n      \"result\": \"passed\"\n    }\n  ]\n}\n"
	}
	for _, c := range []struct{ model, file string }{
		{"claude-sonnet-5-5", sonnetFile}, {"claude-haiku-4-5-20251001", haikuFile}, {"claude-opus-5-5", opusFile},
	} {
		b.save(choosing(c.model))
		if file, kind, checks := b.modelRow(); file != c.file || kind != "configuration" || checks != record("core") {
			t.Errorf("%s is stored as %q, %s, with the record\n%s", c.model, file, kind, checks)
		}
		b.whole()
	}
	if got, err := b.try(choosing("claude-opus-5-5")); err != nil || !got.Unchanged {
		t.Errorf("the same model again: %+v, %v; want it unchanged", got, err)
	}

	for _, c := range []struct{ vendor, model, reason string }{
		{"anthropic", "claude-fable-5-2", "model_retention"},
		{"anthropic", "claude-haiku-4-5", "model_alias"},
		{"anthropic", "claude-opus-latest", "model_moving"},
		{"anthropic", "claude-next", "model_unknown"},
		{"anthropic", " claude-sonnet-5-5", "model_unknown"},
		{"openai", "claude-sonnet-5-5", "model_unknown"},
		{"anthropic", "", "model_unknown"},
		{"", "claude-sonnet-5-5", "model_unknown"},
		{"", "", "model_unknown"},
	} {
		got := refused[*Invalid](b, c.model, Change{Field: "model", Model: &core.ModelPin{Vendor: c.vendor, Model: c.model}})
		if *got != (Invalid{Field: "model", Reason: c.reason}) {
			t.Errorf("%q of %q is refused as %+v, want %s", c.model, c.vendor, *got, c.reason)
		}
	}
	for name, change := range map[string]Change{
		"no pin":             {Field: "model"},
		"a text":             {Field: "model", Text: "claude-sonnet-5-5"},
		"a pin and a text":   {Field: "model", Text: "x", Model: &core.ModelPin{Vendor: "anthropic", Model: "claude-sonnet-5-5"}},
		"a pin for a name":   {Field: "name", Model: &core.ModelPin{Vendor: "anthropic", Model: "claude-sonnet-5-5"}},
		"a pin for an image": {Field: "logo", Image: []byte{}, Model: &core.ModelPin{}},
	} {
		if got := refused[*Invalid](b, name, change); got.Reason != "wrong_value" {
			t.Errorf("%s is refused as %+v, want wrong_value", name, *got)
		}
	}
	if file, _, _ := b.modelRow(); file != opusFile {
		t.Errorf("after the refusals the model is %q", file)
	}
}

func TestARevisionNamesItsModel(t *testing.T) {
	b := newBench(t)
	holds := func(name, want string) {
		t.Helper()
		if file, _, _ := b.modelRow(); file != want {
			t.Errorf("%s: the model file is %q, want %q", name, file, want)
		}
		b.whole()
	}

	// A save that would store nothing stores no model either.
	if got, err := b.try(Change{Field: "name"}); err != nil || !got.Unchanged || got.RevisionID != "" {
		t.Errorf("clearing a name on an empty instance: %+v, %v", got, err)
	}
	if n := b.rows(); n != [6]int{} {
		t.Errorf("an unchanged save stored %v rows", n)
	}

	b.save(Change{Field: "name", Text: "Example Studio"})
	holds("the first save", opusFile)
	if _, kind, checks := b.modelRow(); kind != "content" || !strings.Contains(checks, "\"kind\": \"model\"") {
		t.Errorf("a name's save that brought the default is recorded as %s, with the checks\n%s", kind, checks)
	}
	before := b.rows()
	b.save(Change{Field: "tagline", Text: "Clear words."})
	holds("the second save", opusFile)
	if after := b.rows(); after[2] != before[2]+1 {
		t.Errorf("the second save wrote %d configuration files, want the one that is carried", after[2]-before[2])
	}

	// A stored model that is not the default is kept by every later save.
	b.save(choosing("claude-sonnet-5-5"))
	b.save(Change{Field: "name", Text: "Another Studio"})
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	b.save(uploading("Notes", "One."))
	b.save(Change{Field: "tagline"})
	holds("after later saves", sonnetFile)

	// A revision of an earlier release names none. It is left as it is by a save that changes
	// nothing, and the next that changes something gives it the default.
	old := b.unnamed("Older Studio")
	if got, err := b.try(Change{Field: "name", Text: "Older Studio"}); err != nil || !got.Unchanged || got.RevisionID != old {
		t.Errorf("an unchanged save on a revision with no model: %+v, %v", got, err)
	}
	b.save(Change{Field: "tagline", Text: "Clear words."})
	holds("the next save", opusFile)
	b.unnamed("Oldest Studio")
	b.save(choosing("claude-haiku-4-5-20251001"))
	holds("a model chosen where there was none", haikuFile)
}

func TestTheServedModel(t *testing.T) {
	b := newBench(t)
	var s Served
	holds := func(name, model string) {
		t.Helper()
		want := core.ModelPin{}
		if model != "" {
			want = core.ModelPin{Vendor: "anthropic", Model: model}
		}
		if got, ok := s.Model(); got != want || ok != (model != "") {
			t.Errorf("%s: the served model is %+v, %v; want %+v", name, got, ok, want)
		}
	}
	holds("before anything is served", "")
	b.unnamed("Older Studio")
	b.serve(&s)
	holds("a snapshot of an earlier release", "")
	b.save(choosing("claude-sonnet-5-5"))
	holds("a draft", "")
	b.serve(&s)
	holds("served", "claude-sonnet-5-5")
	for name, body := range map[string]string{"no model": "{}\n", "no row": "{\n  \"model\": \"claude-next\",\n  \"vendor\": \"anthropic\"\n}\n"} {
		next, word, err := b.servable(b.read().RevisionID, map[string][]byte{core.PathModel: []byte(body)})
		if !errors.Is(err, ErrServedModel) || word != "model_refused" || next.RevisionID != "" {
			t.Errorf("a model file with %s: %+v, %q, %v", name, next, word, err)
		}
	}
}

// TestTheBudgetFollowsTheModel holds the room of the knowledge base to the model the draft
// names: half its context.
func TestTheBudgetFollowsTheModel(t *testing.T) {
	b := newBench(t)
	var asked []core.ModelPin
	room := b.window
	b.window = func(pin core.ModelPin) int { asked = append(asked, pin); return room(pin) }
	reads := func(name string, tokens int) {
		t.Helper()
		if k := b.knowledge(); k.BudgetWords != core.Words(tokens) || !k.ModelKnown {
			t.Errorf("%s: the tab reads %+v, want a budget of %d tokens", name, k, tokens)
		}
	}
	reads("an empty draft has the default's", 500_000)
	b.save(choosing("claude-haiku-4-5-20251001"))
	reads("a smaller model", 100_000)

	asked = nil
	haiku := core.ModelPin{Vendor: "anthropic", Model: "claude-haiku-4-5-20251001"}
	b.save(uploading("Notes", "One."))
	if len(asked) < 2 || slices.ContainsFunc(asked, func(p core.ModelPin) bool { return p != haiku }) {
		t.Errorf("an upload asked for the room of %+v, want the draft's model at the reading and at the count", asked)
	}
	b.save(choosing("claude-sonnet-5-5"))
	reads("a larger one", 500_000)
	b.unnamed("Older Studio")
	reads("a draft that names none", 500_000)
}
