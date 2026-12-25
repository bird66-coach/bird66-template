package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"mentor.example/server/core"
)

// The sentence of course wording SM-4 plants: a teaching instance may say it and a wellbeing
// one may not. Courses are Story 7.1's, so it stands in the texts there are.
var lesson = "See your " + "pro" + "gress through the three units."

// stored is the head's profile file, and the row that brought the head.
func (b *bench) stored() (file, parent, changeKind string) {
	b.t.Helper()
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT coalesce((SELECT convert_from(body, 'UTF8') FROM configuration_file f WHERE f.revision_id = r.revision_id AND path = 'configuration/profile.json'), ''),
			coalesce(parent_id, ''), change_kind FROM revision r WHERE revision_id = $1`, b.read().RevisionID).Scan(&file, &parent, &changeKind); err != nil {
		b.t.Fatal(err)
	}
	return file, parent, changeKind
}

const (
	teachingFile = "{\n  \"schema\": {\n    \"profile\": \"core\"\n  }\n}\n"
	hiddenFile   = "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  },\n  \"course_position\": \"hidden\"\n}\n"
	shownFile    = "{\n  \"schema\": {\n    \"profile\": \"teaching_profile\"\n  },\n  \"course_position\": \"shown\"\n}\n"
)

func TestTheProfileIsARevision(t *testing.T) {
	b := newBench(t)
	parent := ""
	for _, step := range []struct {
		change     Change
		file, kind string
	}{
		{Change{Field: "profile", Text: "core"}, teachingFile, "configuration"},
		{Change{Field: "name", Text: "Example Studio"}, teachingFile, "content"},
		{Change{Field: "profile", Text: "teaching_profile"}, hiddenFile, "configuration"},
		{Change{Field: "course_position", Text: "shown"}, shownFile, "configuration"},
		{Change{Field: "logo", Image: encoded(t, "png")}, shownFile, "content"},
		{Change{Field: "name"}, shownFile, "content"},
	} {
		saved := b.save(step.change)
		file, gotParent, kind := b.stored()
		if file != step.file || gotParent != parent || kind != step.kind {
			t.Errorf("after %s %q the head holds %q on %q as %s, want %q on %q as %s",
				step.change.Field, step.change.Text, file, gotParent, kind, step.file, parent, step.kind)
		}
		parent = saved.RevisionID
	}
	if got := b.paths(); strings.Join(got, " ") != "branding/logo.png configuration/profile.json" {
		t.Errorf("the head's files are %v", got)
	}
}

func TestLaterSavesUseTheStoredProfile(t *testing.T) {
	b := newBench(t)
	// With no profile chosen, and under teaching, the sentence is saved.
	b.save(Change{Field: "tagline", Text: lesson})
	b.save(Change{Field: "profile", Text: "core"})
	b.save(Change{Field: "intended_purpose", Text: lesson})
	b.save(Change{Field: "tagline"})
	b.save(Change{Field: "intended_purpose"})

	b.save(Change{Field: "profile", Text: "teaching_profile"})
	b.save(Change{Field: "name", Text: "Example Studio"}) // the profile must outlive another field's save
	for field, rule := range map[string]string{"tagline": "CCR-11", "intended_purpose": "CCR-09"} {
		r := refused[*Refusal](b, field, Change{Field: field, Text: "Clear words. " + lesson})
		statement, _ := core.RuleStatement(rule)
		if want := (Finding{Field: field, Passage: lesson, Rule: rule, Statement: statement}); len(r.Findings) != 1 || r.Findings[0] != want || r.More != 0 {
			t.Errorf("%s: %+v, want %+v alone", field, r, want)
		}
	}
	saved := b.save(Change{Field: "tagline", Text: "Clear words."})
	var record string
	if err := b.super.QueryRowContext(context.Background(), `SELECT checks FROM revision WHERE revision_id = $1`, saved.RevisionID).Scan(&record); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(record, "\n  \"profile\": \"teaching_profile\",\n") {
		t.Errorf("the record of a later save names another profile:\n%s", record)
	}
}

func TestASwitchListsEveryFailingPassage(t *testing.T) {
	b := newBench(t)
	word := "pro" + "gress"
	var want []Finding
	add := func(field, passage, rule string) {
		statement, _ := core.RuleStatement(rule)
		want = append(want, Finding{Field: field, Passage: passage, Rule: rule, Statement: statement})
	}
	name, tagline := "The "+word+" studio", "Your "+word+", and more "+word+"."
	add("name", name, "CCR-11")
	add("tagline", tagline, "CCR-11") // one sentence that breaks one rule twice is one entry
	var purpose []string
	for i := range 13 {
		sentence := fmt.Sprintf("Unit %d shows %s.", i+1, word)
		purpose = append(purpose, sentence)
		add("intended_purpose", sentence, "CCR-09")
	}
	b.save(Change{Field: "name", Text: name})
	b.save(Change{Field: "tagline", Text: tagline})
	b.save(Change{Field: "intended_purpose", Text: strings.Join(purpose, " ")})
	b.save(Change{Field: "logo", Image: encoded(t, "png")})

	// From no profile, and from teaching: refused, every passage once, and no row stored.
	for _, from := range []string{"", "core"} {
		if from != "" {
			b.save(Change{Field: "profile", Text: from})
		}
		r := refused[*Refusal](b, "from "+from, Change{Field: "profile", Text: "teaching_profile"})
		if len(r.Findings) != len(want) || r.More != 0 {
			t.Fatalf("from %q: %d findings and %d more, want %d and none:\n%+v", from, len(r.Findings), r.More, len(want), r.Findings)
		}
		for i := range want {
			if r.Findings[i] != want[i] {
				t.Errorf("from %q: finding %d is %+v, want %+v", from, i, r.Findings[i], want[i])
			}
		}
		if got := b.read().Profile; got != from {
			t.Errorf("after the refusal the profile is %q, want %q", got, from)
		}
	}

	// One passage left is still a refusal; none left, and the same switch is stored.
	b.save(Change{Field: "name", Text: "Example Studio"})
	b.save(Change{Field: "intended_purpose", Text: "A place to practise."})
	if r := refused[*Refusal](b, "one left", Change{Field: "profile", Text: "teaching_profile"}); len(r.Findings) != 1 || r.Findings[0] != want[1] {
		t.Errorf("with one passage left the refusal is %+v", r)
	}
	b.save(Change{Field: "tagline", Text: "Clear words."})
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	if got := b.read(); got.Profile != "teaching_profile" || got.Name != "Example Studio" || !got.Logo {
		t.Errorf("after the switch the read is %+v", got)
	}
}

func TestASwitchChecksUnderTheNewProfile(t *testing.T) {
	b := newBench(t)
	b.save(Change{Field: "name", Text: "Example Studio"})
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	refused[*Refusal](b, "under wellbeing", Change{Field: "tagline", Text: lesson})
	b.save(Change{Field: "profile", Text: "core"})
	b.save(Change{Field: "tagline", Text: lesson})
	refused[*Refusal](b, "back to wellbeing", Change{Field: "profile", Text: "teaching_profile"})
}

func TestTheCoursePositionStartsHidden(t *testing.T) {
	b := newBench(t)
	none := func(name string) {
		t.Helper()
		for _, word := range []string{"hidden", "shown"} {
			if got := refused[*Invalid](b, name, Change{Field: "course_position", Text: word}); *got != (Invalid{Field: "course_position", Reason: "not_in_this_profile"}) {
				t.Errorf("%s: %+v, want not_in_this_profile", name, *got)
			}
		}
	}
	holds := func(name, file, position string) {
		t.Helper()
		if got, _, _ := b.stored(); got != file || b.read().CoursePosition != position {
			t.Errorf("%s: the file is %q and the read %q, want %q and %q", name, got, b.read().CoursePosition, file, position)
		}
	}
	none("with nothing stored")
	b.save(Change{Field: "name", Text: "Example Studio"})
	none("with no profile chosen")
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	holds("wellbeing chosen", hiddenFile, "hidden")
	b.save(Change{Field: "course_position", Text: "shown"})
	holds("the position shown", shownFile, "shown")
	b.save(Change{Field: "course_position", Text: "hidden"})
	holds("and hidden again", hiddenFile, "hidden")
	b.save(Change{Field: "course_position", Text: "shown"})
	b.save(Change{Field: "profile", Text: "core"})
	holds("teaching chosen", teachingFile, "")
	none("under teaching")
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	holds("back to wellbeing", hiddenFile, "hidden")
}

func TestAnUnreadableProfileIsNotTeaching(t *testing.T) {
	b := newBench(t)
	ctx := context.Background()
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO revision (revision_id, author, change_kind, content_hash, checks, status, created_at) VALUES ($1, $2, 'configuration', $1, '{}', 'draft', now())`,
		packHash, "operator:"+operator.ID); err != nil {
		t.Fatal(err)
	}
	// The wellbeing file on one line: every word is right, and it is not the canonical form.
	if _, err := b.super.ExecContext(ctx,
		`INSERT INTO configuration_file (revision_id, path, body, sha256) VALUES ($1, 'configuration/profile.json', '{"schema":{"profile":"teaching_profile"},"course_position":"hidden"}', $1)`, packHash); err != nil {
		t.Fatal(err)
	}
	before := b.rows()
	_, readErr := b.Business(ctx)
	errs := []error{readErr}
	for _, c := range []Change{{Field: "tagline", Text: lesson}, {Field: "tagline", Text: "Clear words."}, {Field: "profile", Text: "core"}} {
		_, err := b.Save(ctx, operator, packHash, c)
		errs = append(errs, err)
	}
	for i, err := range errs {
		if !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored profile file" {
			t.Errorf("%d: %v, want ErrStore and the step's word alone", i, err)
		}
	}
	if after := b.rows(); after != before {
		t.Errorf("the rows went from %v to %v", before, after)
	}
}

// TestASwitchFailsOnAFileNoKindOwns holds that a file a switch cannot check stops it, and is
// not passed over.
func TestASwitchFailsOnAFileNoKindOwns(t *testing.T) {
	b := newBench(t)
	head := b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	if _, err := b.super.ExecContext(context.Background(),
		`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, 'courses/one.json', '{}', $2)`, head, packHash); err != nil {
		t.Fatal(err)
	}
	before := b.rows()
	if _, err := b.try(Change{Field: "profile", Text: "teaching_profile"}); !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored files" {
		t.Errorf("%v, want ErrStore and the step's word alone", err)
	}
	if after := b.rows(); after != before {
		t.Errorf("the rows went from %v to %v", before, after)
	}
}

func TestServedHoldsColoursAndProfileTogether(t *testing.T) {
	var s Served
	holds := func(name, css string, setting core.ProfileSetting, chosen bool) {
		t.Helper()
		if got, ok := s.Profile(); s.Stylesheet() != css || got != setting || ok != chosen {
			t.Errorf("%s: %q, %+v, %v; want %q, %+v, %v", name, s.Stylesheet(), got, ok, css, setting, chosen)
		}
	}
	none := core.ProfileSetting{}
	wellbeing := core.ProfileSetting{Profile: core.ProfileWellbeing, CoursePosition: core.PositionShown}
	teaching := core.ProfileSetting{Profile: core.ProfileTeaching}
	const white, dark = "html:root{--bg:#ffffff;}\n", "html:root{--fg-1:#000000;}\n"
	holds("before anything is served", "", none, false)

	// serve makes what is served from a snapshot of the colours and the profile file, as the
	// publisher does, and serves it when it may be. On a refusal nothing is set, so what was
	// served stays, all of it.
	serve := func(want error, word string, business map[string]any, profile []byte) {
		t.Helper()
		body, err := json.Marshal(business)
		if err != nil {
			t.Fatal(err)
		}
		bodies := map[string][]byte{core.PathBusiness: body}
		if profile != nil {
			bodies[core.PathProfile] = profile
		}
		next, got, err := servable(core.Snapshot{Bodies: bodies}, "", core.Pack{}, func(p core.Pack, _ map[string][]byte) (core.Pack, error) { return p, nil })
		if !errors.Is(err, want) || got != word {
			t.Errorf("servable: %v, %q; want %v, %q", err, got, want, word)
		}
		if err == nil {
			s.Set(next)
		}
	}
	file := func(setting core.ProfileSetting) []byte {
		t.Helper()
		body, err := core.Canonical(core.KindProfile, setting)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	colours := func(role, value string) map[string]any {
		return map[string]any{"name": "Example Studio", "colours": map[string]string{role: value}}
	}
	serve(nil, "", colours("bg", "#FFFFFF"), file(wellbeing))
	holds("after", white, wellbeing, true)
	serve(ErrServedColours, wordColoursRefused, colours("link", "#e0e0e0"), file(teaching))
	holds("a failing pair", white, wellbeing, true)
	serve(ErrServedColours, wordColoursRefused, colours("bg", "white"), file(teaching))
	holds("no colour", white, wellbeing, true)
	serve(ErrServedProfile, wordProfileRefused, colours("fg-1", "#000000"), []byte("{\n  \"schema\": {\n    \"profile\": \"wellbeing\"\n  }\n}\n"))
	holds("half a setting", white, wellbeing, true)
	serve(ErrServedProfile, wordProfileRefused, colours("fg-1", "#000000"), []byte("{}\n"))
	holds("a profile file that does not read", white, wellbeing, true)
	serve(nil, "", colours("fg-1", "#000000"), file(teaching))
	holds("another snapshot", dark, teaching, true)
	serve(nil, "", colours("bg", "#FFFFFF"), nil)
	holds("a snapshot with no profile", white, none, false)
}
