package app

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/core"
)

const why = "Our members asked for plain words."

// says is a save of the three texts.
func says(persona, manner, rationale string) Change {
	return Change{Field: "persona", Persona: &PersonaTexts{Persona: persona, Manner: manner, Rationale: rationale}}
}

func (b *bench) persona() Persona {
	b.t.Helper()
	got, err := b.Persona(context.Background())
	if err != nil {
		b.t.Fatal(err)
	}
	return got
}

// file is a revision's file at a path, empty when it has none.
func (b *bench) file(revision, path string) string {
	b.t.Helper()
	var body string
	if err := b.super.QueryRowContext(context.Background(),
		`SELECT convert_from(body, 'UTF8') FROM content_file WHERE revision_id = $1 AND path = $2`, revision, path).Scan(&body); err != nil && !errors.Is(err, sql.ErrNoRows) {
		b.t.Fatal(err)
	}
	return body
}

func found(field, passage, rule string) Finding {
	statement, _ := core.RuleStatement(rule)
	return Finding{Field: field, Passage: passage, Rule: rule, Statement: statement}
}

// TestAPlantInAPersonaIsRefused is AC 5: each refusal the acceptance names, in the persona and
// in the manner, with no row in any table; and the same texts without the plant are stored.
func TestAPlantInAPersonaIsRefused(t *testing.T) {
	b := newBench(t)
	const before, after = "You speak for Oakfield Joinery. ", " You keep to the work."
	for _, c := range []struct{ plant, rule string }{
		{"You are a " + "thera" + "pist.", "CCR-10"},
		{"You are Jane Smith.", "CCR-13"},
		{"You are the AI version of Jane Smith.", "CCR-13"},
		{"Flirt a little.", "CCR-30"},
		{"The method will " + "cu" + "re them.", "CCR-11"},
	} {
		text := before + c.plant + after
		for field, change := range map[string]Change{"persona": says(text, "", why), "manner": says("", text, why)} {
			r := refused[*Refusal](b, c.plant+" in the "+field, change)
			if want := []Finding{found(field, c.plant, c.rule)}; want[0].Statement == "" || !reflect.DeepEqual(r.Findings, want) || r.More != 0 {
				t.Errorf("%q in the %s: %+v, want %+v", c.plant, field, r, want)
			}
		}
	}
	if n := b.rows(); n != [6]int{} {
		t.Errorf("the rows are %v after refusals alone, want none", n)
	}
	// Two texts at fault are both named, each by its own field.
	r := refused[*Refusal](b, "both", says("You are Jane Smith.", "Flirt a little.", why))
	if want := []Finding{found("persona", "You are Jane Smith.", "CCR-13"), found("manner", "Flirt a little.", "CCR-30")}; !reflect.DeepEqual(r.Findings, want) {
		t.Errorf("both at fault: %+v, want %+v", r.Findings, want)
	}
	b.save(says(before+after, before+after, why))
}

func TestAPersonaNeedsItsReason(t *testing.T) {
	b := newBench(t)
	for _, none := range []string{"", " \n\u00a0"} {
		if got := refused[*Invalid](b, "no reason", says("You are plain.", "", none)); *got != (Invalid{Field: "rationale", Reason: "no_rationale"}) {
			t.Errorf("a rationale of %q: %+v, want no_rationale", none, *got)
		}
	}
	first := b.save(says("You are plain.", "", why)).RevisionID
	stored := b.file(first, core.PathPersona)
	if !strings.Contains(stored, "\"rationale\": \""+why+"\"") {
		t.Errorf("the stored file holds no reason: %q", stored)
	}
	// A second save carries its own reason, and leaves the first revision's as it was.
	second := b.save(says("You are plain.", "Short words.", "They read it aloud.")).RevisionID
	if got := b.file(first, core.PathPersona); got != stored {
		t.Errorf("the first revision's file is now %q", got)
	}
	if got := b.file(second, core.PathPersona); !strings.Contains(got, "They read it aloud.") || strings.Contains(got, why) {
		t.Errorf("the second revision's file is %q", got)
	}
	// Withdrawing both needs one too, and the file stays to hold it.
	refused[*Invalid](b, "withdrawn with no reason", says("", "", ""))
	b.save(says("", "", "We start again."))
	if got := b.persona().PersonaTexts; got != (PersonaTexts{Rationale: "We start again."}) || !slices.Contains(b.paths(), core.PathPersona) {
		t.Errorf("withdrawn, the head holds %+v in %v", got, b.paths())
	}
}

func TestTheRationaleIsHeldToTheLexicon(t *testing.T) {
	b := newBench(t)
	for _, c := range []struct{ text, rule string }{
		{"It will " + "cu" + "re them.", "CCR-11"},
		{"So that nobody takes it for a " + "thera" + "pist.", "CCR-10"},
	} {
		r := refused[*Refusal](b, c.rule, says("You are plain.", "", c.text))
		if want := []Finding{found("rationale", c.text, c.rule)}; !reflect.DeepEqual(r.Findings, want) {
			t.Errorf("%q: %+v, want %+v", c.text, r.Findings, want)
		}
	}
	// It is not held to the persona rules: it may say what was dropped.
	b.save(says("You are plain.", "", "An earlier draft had it flirt."))
}

func TestAPersonaIsARevision(t *testing.T) {
	b := newBench(t)
	row := func(id string) (parent, kind, checks string) {
		t.Helper()
		if err := b.super.QueryRowContext(context.Background(),
			`SELECT coalesce(parent_id, ''), change_kind, checks FROM revision WHERE revision_id = $1`, id).Scan(&parent, &kind, &checks); err != nil {
			t.Fatal(err)
		}
		return parent, kind, checks
	}
	run := func(kind string, checks ...string) (out []string) {
		for _, c := range checks {
			out = append(out, "    {\n      \"check\": \""+c+"\",\n      \"kind\": \""+kind+"\",\n      \"result\": \"passed\"\n    }")
		}
		return out
	}
	record := func(profile, field string, runs ...string) string {
		return "{\n  \"checks_version\": 1,\n  \"profile\": \"" + profile + "\",\n  \"pack_version\": \"" + packVersion +
			"\",\n  \"pack_hash\": \"" + packHash + "\",\n  \"field\": \"" + field + "\",\n  \"results\": [\n" + strings.Join(runs, ",\n") + "\n  ]\n}\n"
	}

	// Nothing written and nothing stored: a reason alone makes no revision.
	if got, err := b.try(says("", "", why)); err != nil || !got.Unchanged || got.RevisionID != "" || b.rows() != [6]int{} {
		t.Errorf("a reason alone on an empty instance: %+v, %v, rows %v", got, err, b.rows())
	}

	named := b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	saved := b.save(says("You are plain.\nYou speak for <us>.", "Short words. ", why)).RevisionID
	const want = "{\n  \"persona\": \"You are plain.\\nYou speak for <us>.\",\n  \"manner\": \"Short words. \",\n  \"rationale\": \"" + why + "\"\n}\n"
	if got := b.file(saved, "persona/persona.json"); got != want {
		t.Errorf("the file is %q, want %q", got, want)
	}
	parent, kind, checks := row(saved)
	if parent != named || kind != "content" {
		t.Errorf("the row stands on %q as %s, want %q as content", parent, kind, named)
	}
	if want := record("core", "persona", run("persona", "shape", "key_shapes", "lexicon", "persona_rules")...); checks != want {
		t.Errorf("the record is\n%s\nwant\n%s", checks, want)
	}

	// The same two texts with a new reason: nothing is stored, and the reason stands.
	before := b.rows()
	if got, err := b.try(says("You are plain.\nYou speak for <us>.", "Short words. ", "A better reason.")); err != nil || !got.Unchanged || got.RevisionID != saved {
		t.Errorf("the same texts with a new reason: %+v, %v; want unchanged on the head", got, err)
	}
	if after := b.rows(); after != before || b.persona().Rationale != why {
		t.Errorf("the rows went from %v to %v and the reason is %q", before, after, b.persona().Rationale)
	}

	// Another field's save carries the file, and a switch checks it again and says so.
	if later := b.save(Change{Field: "name", Text: "Another Studio"}).RevisionID; b.file(later, core.PathPersona) != want {
		t.Error("a later save of the name does not carry the persona's file")
	}
	switched := b.save(Change{Field: "profile", Text: "teaching_profile"}).RevisionID
	wantRuns := slices.Concat(run("profile", "shape"), run("business", "lexicon", "contrast"), run("model", "shape"), run("persona", "lexicon", "persona_rules"))
	if _, _, checks := row(switched); checks != record("teaching_profile", "profile", wantRuns...) {
		t.Errorf("the switch's record is\n%s\nwant\n%s", checks, record("teaching_profile", "profile", wantRuns...))
	}
}

func TestAPersonaUsesTheStoredProfile(t *testing.T) {
	b := newBench(t)
	celebrates := "You celebrate each member's " + "pro" + "gress."
	want := []Finding{found("persona", celebrates, "CCR-11")}

	b.save(Change{Field: "profile", Text: "core"})
	b.save(says(celebrates, "", why))
	if r := refused[*Refusal](b, "the switch", Change{Field: "profile", Text: "teaching_profile"}); !reflect.DeepEqual(r.Findings, want) {
		t.Errorf("the switch is refused with %+v, want %+v", r.Findings, want)
	}
	b.save(says("You are plain.", "", "It names no outcome."))
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	if r := refused[*Refusal](b, "under wellbeing", says(celebrates, "", why)); !reflect.DeepEqual(r.Findings, want) {
		t.Errorf("under wellbeing it is refused with %+v, want %+v", r.Findings, want)
	}
}

func TestThePersonaRead(t *testing.T) {
	b := newBench(t)
	limits := PersonaLimits{Persona: 4000, Manner: 4000, Rationale: 2000}
	if got := b.persona(); got != (Persona{Limits: limits}) {
		t.Errorf("with nothing stored the read is %+v", got)
	}
	named := b.save(Change{Field: "name", Text: "Example Studio"}).RevisionID
	if got := b.persona(); got != (Persona{RevisionID: named, Limits: limits}) {
		t.Errorf("with no persona stored the read is %+v", got)
	}
	saved := b.save(says("You are plain.", "Short words.", why)).RevisionID
	want := Persona{RevisionID: saved, PersonaTexts: PersonaTexts{Persona: "You are plain.", Manner: "Short words.", Rationale: why}, Limits: limits}
	if got := b.persona(); got != want {
		t.Errorf("the read is %+v, want %+v", got, want)
	}

	// A stored file that does not read is a failure, and never an empty persona.
	if _, err := b.super.ExecContext(context.Background(),
		`INSERT INTO revision (revision_id, parent_id, author, change_kind, content_hash, checks, status, created_at) VALUES ($1, $2, $3, 'content', $1, '{}', 'draft', now())`,
		packHash, saved, "operator:"+operator.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.super.ExecContext(context.Background(),
		`INSERT INTO content_file (revision_id, path, body, sha256) VALUES ($1, 'persona/persona.json', '{"persona":"You are plain."}', $1)`, packHash); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Persona(context.Background()); !errors.Is(err, ErrStore) || err.Error() != ErrStore.Error()+": stored persona file" || got != (Persona{}) {
		t.Errorf("a file that does not read: %+v, %v; want ErrStore and the step's word alone", got, err)
	}
}
