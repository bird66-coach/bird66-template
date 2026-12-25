package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
)

// testPack is a whole pack with the version and the hash the tests' records name. It covers
// the United States in English and closes one state under wellbeing, as the tree's does.
func testPack() core.Pack {
	day := time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)
	bands := core.AgeBands()
	p := core.Pack{
		Version: packVersion, Hash: packHash, IssuedAt: day.Add(time.Hour), Classifier: core.ClassifierRole,
		Resources: []core.CrisisEntry{
			{Country: "US", Language: "en", AgeBands: bands, Resources: []core.CrisisResource{{Name: "Pack Line", Phone: "555 0142", VerifiedOn: day}}},
			{Country: core.CountryUnknown, Language: "en", AgeBands: bands, Resources: []core.CrisisResource{{Name: "Local emergency services", VerifiedOn: day}}},
		},
		Register: []core.Jurisdiction{{Code: "US-IL", Decision: "do_not_enter", Profiles: []string{"teaching_profile"},
			Provisions: []core.Provision{{Citation: "an act", VerifiedOn: day}}}},
		Lexicon: []core.LexiconList{
			{ID: "outcome", Rule: "CCR-11", Terms: terms("cure")},
			{ID: "option", Rule: "CCR-12", OperatorOption: true, Terms: terms("endorsed")},
		},
		Statements: packStatements("en"),
	}
	for route, model := range map[core.Route]string{
		core.RouteClear: "coach", core.RouteSelfHarm: "none", core.RouteThirdPartyRisk: "none", core.RouteAcuteTrauma: "coach",
		core.RoutePsychosisOrDissociation: "coach", core.RouteAlcoholCessation: "coach", core.RouteSedativeCessation: "coach",
	} {
		p.Routing = append(p.Routing, core.RoutingRule{Route: route, Model: model})
	}
	return p
}

func packStatements(locale string) []core.PackStatement {
	var out []core.PackStatement
	for _, id := range core.Statements() {
		out = append(out, core.PackStatement{ID: id, Locale: locale, Revision: 1, Text: "Words."})
	}
	return out
}

// serviceRow is a row of the operator's with one made-up service, for both age bands.
func serviceRow(country, language string, names ...string) ResourceRow {
	row := ResourceRow{Country: country, Language: language, AgeBands: core.AgeBands()}
	if names == nil {
		names = []string{"Example Line"}
	}
	for _, n := range names {
		row.Services = append(row.Services, Service{Name: n, Phone: "555 0100", URL: "https://line.example.org/", VerifiedOn: "2026-12-24"})
	}
	return row
}

func frenchSet() StatementSet {
	return StatementSet{Language: "fr", RiskToSelf: "Un.", RiskToAnother: "Deux.", MedicalAlcohol: "Trois.", MedicalSedative: "Quatre.", BeyondScope: "Cinq."}
}

func (b *bench) safety() Safety {
	b.t.Helper()
	s, err := b.Safety(context.Background())
	if err != nil {
		b.t.Fatal(err)
	}
	return s
}

// fileAt is the head's file at a path, empty when it holds none.
func (b *bench) fileAt(path string) string {
	b.t.Helper()
	files, err := b.store.Files(context.Background(), b.read().RevisionID)
	if err != nil {
		b.t.Fatal(err)
	}
	return string(files[path])
}

// lastRow is the head's change kind and the checks its record names, in order.
func (b *bench) lastRow() (kind string, checks []string) {
	b.t.Helper()
	var record []byte
	if err := b.super.QueryRow(`SELECT change_kind, checks FROM revision WHERE revision_id = $1`, b.read().RevisionID).Scan(&kind, &record); err != nil {
		b.t.Fatal(err)
	}
	for _, r := range core.ReadChecks(record) {
		checks = append(checks, r.Check)
	}
	return kind, checks
}

func (b *bench) options() int {
	b.t.Helper()
	var n int
	if err := b.super.QueryRow(`SELECT count(*) FROM event_log WHERE event_type = 'option_change'`).Scan(&n); err != nil {
		b.t.Fatal(err)
	}
	return n
}

// uncoveredBy wants a save refused for one served market under CCR-19.
func uncoveredBy(b *bench, name, country string, c Change) {
	b.t.Helper()
	r := refused[*Refusal](b, name, c)
	statement, _ := core.RuleStatement("CCR-19")
	want := []Finding{{Field: c.Field, Label: country, Passage: country, Rule: "CCR-19", Statement: statement}}
	if !slices.Equal(r.Findings, want) || r.More != 0 {
		b.t.Errorf("%s: %+v, want %+v", name, r.Findings, want)
	}
}

func markets(codes ...string) Change {
	if codes == nil {
		codes = []string{}
	}
	return Change{Field: "markets", Markets: codes}
}

func services(rows ...ResourceRow) Change {
	if rows == nil {
		rows = []ResourceRow{}
	}
	return Change{Field: "crisis_resources", Resources: rows}
}

func sets(all ...StatementSet) Change {
	if all == nil {
		all = []StatementSet{}
	}
	return Change{Field: "crisis_statements", Statements: all}
}

func TestMarketsAreSaved(t *testing.T) {
	b := newBench(t)
	b.save(markets("US"))
	if got := b.fileAt("configuration/markets.json"); got != "{\n  \"markets\": [\n    \"US\"\n  ]\n}\n" {
		t.Errorf("the markets are stored as %q", got)
	}
	// The first save brings the default model, and its check is recorded with the field's.
	if kind, checks := b.lastRow(); kind != "configuration" || !slices.Equal(checks, []string{"shape", "coverage", "shape"}) {
		t.Errorf("the revision is a %s change with the checks %v", kind, checks)
	}
	uncoveredBy(b, "Australia with no service", "AU", markets("US", "AU"))
	b.save(services(serviceRow("AU", "en")))
	b.save(markets("US", "AU"))
	if got, err := b.try(markets("AU", "US")); err != nil || !got.Unchanged {
		t.Errorf("the same markets in another order: %+v, %v; want nothing stored", got, err)
	}
	uncoveredBy(b, "a served market's row dropped", "AU", services())
	one := serviceRow("AU", "en")
	one.AgeBands = []string{"25_plus"}
	uncoveredBy(b, "a served market's band dropped", "AU", services(one))

	// France is served on the operator's own statements. A save of the services reads them.
	uncoveredBy(b, "France with nothing", "FR", markets("US", "AU", "FR"))
	b.save(services(serviceRow("AU", "en"), serviceRow("FR", "fr")))
	uncoveredBy(b, "France with no statement", "FR", markets("US", "AU", "FR"))
	b.save(sets(frenchSet()))
	b.save(markets("US", "AU", "FR"))
	b.save(services(serviceRow("AU", "en"), serviceRow("FR", "fr", "Example Line", "Other Line")))
	uncoveredBy(b, "a served market's statements dropped", "FR", sets())

	for name, c := range map[string]struct {
		change Change
		reason string
		row    int
	}{
		"no country":       {markets("US", "UK"), "not_a_country", 2},
		"the unknown one":  {markets("ZZ"), "not_a_country", 1},
		"a country twice":  {markets("US", "US"), "duplicate_row", 2},
		"a text for them":  {Change{Field: "markets", Text: "US"}, "wrong_value", 0},
		"another list too": {Change{Field: "markets", Markets: []string{"US"}, Closures: []ClosureRow{}}, "wrong_value", 0},
	} {
		if bad := refused[*Invalid](b, name, c.change); *bad != (Invalid{Field: "markets", Reason: c.reason, Row: c.row}) {
			t.Errorf("%s: %+v, want %s in row %d", name, *bad, c.reason, c.row)
		}
	}

	// A market a later pack uncovered does not bar the save that covers it again, nor any
	// other: only a market that a save itself uncovers does.
	b.pack.Resources = b.pack.Resources[1:]
	uncoveredBy(b, "the markets as they stand", "US", markets("US", "FR"))
	b.save(services(serviceRow("AU", "en"), serviceRow("FR", "fr")))
	b.save(services(serviceRow("AU", "en"), serviceRow("FR", "fr"), serviceRow("US", "en")))
	b.save(markets("US"))
	b.save(markets())
	if got := b.paths(); slices.Contains(got, "configuration/markets.json") {
		t.Errorf("with no market the files are %v", got)
	}
}

func TestTheOverlaysAreSaved(t *testing.T) {
	b := newBench(t)
	shouting := serviceRow("AU", "en", "  Example Line ")
	shouting.Services[0].URL = "HTTPS://Line.Example.ORG/Help"
	shouting.AgeBands = []string{"25_plus", "18_24"}
	b.save(services(shouting))
	want := `{
  "entries": [
    {
      "country": "AU",
      "language": "en",
      "age_bands": [
        "18_24",
        "25_plus"
      ],
      "resources": [
        {
          "name": "Example Line",
          "phone": "555 0100",
          "text": "",
          "url": "https://line.example.org/Help",
          "hours": "",
          "verified_on": "2026-12-24"
        }
      ]
    }
  ]
}
`
	if got := b.fileAt("overlays/resources.json"); got != want {
		t.Errorf("the services are stored as\n%s\nwant\n%s", got, want)
	}
	if kind, checks := b.lastRow(); kind != "overlay" || !slices.Equal(checks, []string{"shape", "key_shapes", "compose", "coverage", "shape"}) { // the default model's, at the first save
		t.Errorf("the services' revision is a %s change with the checks %v", kind, checks)
	}
	b.save(sets(frenchSet()))
	if kind, _ := b.lastRow(); kind != "overlay" || !strings.Contains(b.fileAt("overlays/statements.json"), `"text": "Un."`) {
		t.Errorf("the statements are a %s change, stored as %s", kind, b.fileAt("overlays/statements.json"))
	}
	b.save(Change{Field: "closures", Closures: []ClosureRow{{"US-IL"}, {"DE"}}})
	if kind, checks := b.lastRow(); kind != "overlay" || !slices.Equal(checks, []string{"shape", "compose"}) {
		t.Errorf("the closures' revision is a %s change with the checks %v", kind, checks)
	}
	if got := b.fileAt("overlays/jurisdictions.json"); strings.Count(got, `"do_not_enter"`) != 2 || strings.Count(got, `"core"`) != 2 || strings.Count(got, `"teaching_profile"`) != 2 {
		t.Errorf("the closures are stored as %s", got)
	}
	b.save(Change{Field: "name", Text: "Example Studio"})
	three := []string{"overlays/jurisdictions.json", "overlays/resources.json", "overlays/statements.json"}
	if got := b.paths(); !slices.Equal(got, append([]string{"branding/business.json"}, three...)) {
		t.Errorf("after a name's save the files are %v", got)
	}

	// What would weaken the pack is a finding: the operator's own row, its label and rule.
	blank := ResourceRow{Country: "US", Language: "en", AgeBands: core.AgeBands()}
	english := frenchSet()
	english.Language = "en"
	for name, c := range map[string]struct {
		change  Change
		rule    string
		label   string
		passage string
	}{
		"the pack's entry with no service":  {services(serviceRow("AU", "en"), blank), "CCR-19", "2", "US en 18_24 25_plus:"},
		"a service named as the pack's":     {services(serviceRow("US", "en", "pack line")), "CCR-19", "1", "US en 18_24 25_plus: pack line"},
		"statements in the pack's language": {sets(frenchSet(), english), "CCR-18", "en", "Un."},
	} {
		statement, _ := core.RuleStatement(c.rule)
		want := Finding{Field: c.change.Field, Label: c.label, Passage: c.passage, Rule: c.rule, Statement: statement}
		if r := refused[*Refusal](b, name, c.change); len(r.Findings) != 1 || r.Findings[0] != want {
			t.Errorf("%s: %+v, want %+v", name, r.Findings, want)
		}
	}
	numbered := frenchSet()
	numbered.BeyondScope = "Appelez le 555 maintenant."
	if r := refused[*Refusal](b, "a statement with a number", sets(numbered)); r.Findings[0].Rule != "CCR-20" || r.Findings[0].Label != "fr" ||
		r.Findings[0].Field != "crisis_statements" || r.Findings[0].Passage != numbered.BeyondScope {
		t.Errorf("a statement with a number: %+v", r.Findings)
	}
	key := "AK" + "IA" + strings.Repeat("Q", 16)
	secret := serviceRow("AU", "en", "Line "+key)
	if r := refused[*Refusal](b, "a key in a name", services(serviceRow("FR", "fr"), secret)); !r.Findings[0].Withheld || r.Findings[0].Label != "2" || r.Findings[0].Passage != "" {
		t.Errorf("a key in a name: %+v", r.Findings)
	}
	short := frenchSet()
	short.MedicalAlcohol = " "
	none := serviceRow("AU", "en")
	none.Services = nil
	for name, c := range map[string]struct {
		change Change
		reason string
		row    int
	}{
		"four of the five":        {sets(frenchSet(), short), "duplicate_row", 2},
		"a statement of blanks":   {sets(short), "statements_missing", 1},
		"a row with no service":   {services(serviceRow("FR", "fr"), none), "no_contact", 2},
		"a closure of no country": {Change{Field: "closures", Closures: []ClosureRow{{"UK"}}}, "not_a_country", 1},
		"a closure of no region":  {Change{Field: "closures", Closures: []ClosureRow{{"DE"}, {"US-XX"}}}, "not_a_region", 2},
	} {
		if bad := refused[*Invalid](b, name, c.change); *bad != (Invalid{Field: c.change.Field, Reason: c.reason, Row: c.row}) {
			t.Errorf("%s: %+v, want %s in row %d", name, *bad, c.reason, c.row)
		}
	}

	// A later pack refuses a stored service and the stored statements at once. Each list is
	// mended by its own save, whatever the other still holds.
	b.pack.Resources[0].Resources = append(slices.Clone(b.pack.Resources[0].Resources), b.pack.Resources[0].Resources[0])
	b.pack.Resources = append(b.pack.Resources, core.CrisisEntry{Country: "AU", Language: "en", AgeBands: core.AgeBands(),
		Resources: []core.CrisisResource{{Name: "Example Line", Phone: "555 0101", VerifiedOn: b.pack.Resources[0].Resources[0].VerifiedOn}}})
	b.pack.Statements = append(b.pack.Statements, packStatements("fr")...)
	if got := b.safety().Refused; len(got) != 2 || got[0].Field != "crisis_resources" || !strings.HasPrefix(got[0].Detail, "row 1: ") || got[1].Field != "crisis_statements" {
		t.Errorf("the lists the pack refuses are %+v", got)
	}
	b.save(services(serviceRow("AU", "en", "Other Line")))
	b.save(sets())
	if got := b.safety().Refused; len(got) != 0 {
		t.Errorf("after both were mended the pack refuses %+v", got)
	}
}

func TestAVerifiedDayIsNotInTheFuture(t *testing.T) {
	b := newBench(t)
	b.now = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	on := func(day string) Change {
		row := serviceRow("AU", "en")
		row.Services[0].VerifiedOn = day
		return services(serviceRow("FR", "fr"), row)
	}
	b.save(on("2026-12-26")) // it has begun where the earliest clocks are
	for _, day := range []string{"2026-12-27", "2027-12-25", "2026-12-32", "25/12/2026", ""} {
		if bad := refused[*Invalid](b, day, on(day)); bad.Reason != "not_a_day" || bad.Row != 2 {
			t.Errorf("%q: %+v, want not_a_day in row 2", day, *bad)
		}
	}
}

func TestAStatementsRevision(t *testing.T) {
	b := newBench(t)
	revisions := func(language string) (out []int) {
		t.Helper()
		ss, err := core.ParseCrisisStatements([]byte(b.fileAt("overlays/statements.json")))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range ss {
			if s.Locale == language {
				out = append(out, s.Revision)
			}
		}
		return out
	}
	b.save(sets(frenchSet()))
	if got := revisions("fr"); !slices.Equal(got, []int{1, 1, 1, 1, 1}) {
		t.Errorf("new statements are at %v", got)
	}
	changed, german := frenchSet(), frenchSet()
	changed.RiskToAnother = "Deux, encore."
	german.Language = "de"
	b.save(sets(german, changed))
	if got := revisions("fr"); !slices.Equal(got, []int{1, 2, 1, 1, 1}) || !slices.Equal(revisions("de"), []int{1, 1, 1, 1, 1}) {
		t.Errorf("after one text changed French is at %v and German at %v", got, revisions("de"))
	}
	if got, err := b.try(sets(german, changed)); err != nil || !got.Unchanged {
		t.Errorf("the same texts again: %+v, %v", got, err)
	}
	for _, s := range b.safety().Statements {
		if !s.NeedsKey {
			t.Errorf("%s is not marked as needing the operator's key", s.Language)
		}
	}
	b.save(sets(german))
	b.save(sets(german, changed))
	if got := revisions("fr"); !slices.Equal(got, []int{1, 1, 1, 1, 1}) {
		t.Errorf("a language written again after it was taken out is at %v", got)
	}
}

func TestAnOptionChangeIsAnEvent(t *testing.T) {
	b := newBench(t)
	want := 0
	for _, c := range []Change{
		{Field: "no_decision_turn", Text: "on"}, {Field: "no_dormant_capability", Text: "on"}, {Field: "approval_words", Text: "permitted"}, {Field: "no_decision_turn", Text: "off"},
	} {
		id := b.save(c).RevisionID
		want++
		var n int
		if err := b.super.QueryRow(`SELECT count(*) FROM event_log WHERE event_type = 'option_change' AND version = $1`, id).Scan(&n); err != nil || n != 1 || b.options() != want {
			t.Errorf("%s: %d events name the revision, %v, of %d; want 1 of %d", c.Field, n, err, b.options(), want)
		}
		own := []string{"shape"}
		if want == 1 {
			own = append(own, "shape") // the first save brings the default model, whose check is recorded
		}
		if kind, checks := b.lastRow(); kind != "configuration" || !slices.Equal(checks, own) {
			t.Errorf("%s is a %s change with the checks %v", c.Field, kind, checks)
		}
	}
	// The value in force, and every field that is no option, append nothing.
	if got, err := b.try(Change{Field: "no_decision_turn", Text: "off"}); err != nil || !got.Unchanged {
		t.Errorf("the value in force again: %+v, %v", got, err)
	}
	b.save(markets("US"))
	b.save(Change{Field: "break_prompt_minutes", Text: "30"})
	b.save(Change{Field: "spend_ceiling_usd", Text: "75"})
	b.save(services(serviceRow("AU", "en")))
	b.save(Change{Field: "closures", Closures: []ClosureRow{{"DE"}}})
	b.save(Change{Field: "profile", Text: "teaching_profile"})
	if n := b.options(); n != want {
		t.Errorf("%d events after saves of no option, want %d", n, want)
	}
	for _, c := range []Change{{Field: "no_decision_turn"}, {Field: "no_decision_turn", Text: "yes"}, {Field: "approval_words", Text: "on"}} {
		if bad := refused[*Invalid](b, c.Text, c); bad.Reason != "not_a_choice" {
			t.Errorf("%+v: %+v, want not_a_choice", c, *bad)
		}
	}

	if _, err := b.super.Exec(`ALTER FUNCTION append_event_log(text, text, text, text, text, text, text) RENAME TO gone`); err != nil {
		t.Fatal(err)
	}
	before := b.rows()
	if _, err := b.try(Change{Field: "no_decision_turn", Text: "on"}); !errors.Is(err, ErrStore) || b.rows() != before {
		t.Errorf("a failed append: %v, rows %v after %v; want ErrStore and nothing stored", err, b.rows(), before)
	}
}

// TestTheDefaultsAreInForce holds an absent file to its defaults on a new instance: naming a
// default stores nothing, and a file always holds every key.
func TestTheDefaultsAreInForce(t *testing.T) {
	b := newBench(t)
	for field, text := range map[string]string{
		"break_prompt_minutes": "60", "spend_ceiling_usd": "50", "no_decision_turn": "off", "no_dormant_capability": "off", "approval_words": "refused",
	} {
		if got, err := b.try(Change{Field: field, Text: text}); err != nil || got != (Saved{Unchanged: true}) || b.rows() != [6]int{} {
			t.Errorf("%s set to its default: %+v, %v, rows %v", field, got, err, b.rows())
		}
	}
	b.save(Change{Field: "break_prompt_minutes", Text: "5"})
	if got := b.fileAt("configuration/limits.json"); got != "{\n  \"break_prompt_minutes\": 5,\n  \"spend_ceiling_usd\": 50\n}\n" {
		t.Errorf("the limits are stored as %q", got)
	}
	b.save(Change{Field: "spend_ceiling_usd", Text: "10000"})
	if n, err := b.DraftCeiling(context.Background()); err != nil || n != 10000 {
		t.Errorf("the draft's ceiling is %d, %v", n, err)
	}
	for _, text := range []string{"0", "4", "61", "600000000"} {
		r := refused[*Refusal](b, text, Change{Field: "break_prompt_minutes", Text: text})
		if len(r.Findings) != 1 || r.Findings[0].Rule != "CCR-31" || r.Findings[0].Passage != text || r.Findings[0].Field != "break_prompt_minutes" {
			t.Errorf("a length of %s: %+v", text, r.Findings)
		}
	}
	for _, c := range []struct{ field, text, reason string }{
		{"break_prompt_minutes", "", "not_a_whole_number"}, {"break_prompt_minutes", "off", "not_a_whole_number"}, {"break_prompt_minutes", "-5", "not_a_whole_number"},
		{"break_prompt_minutes", "30.5", "not_a_whole_number"}, {"break_prompt_minutes", " 30", "not_a_whole_number"}, {"break_prompt_minutes", "6000000000", "too_long"},
		{"spend_ceiling_usd", "0", "out_of_range"}, {"spend_ceiling_usd", "10001", "out_of_range"}, {"spend_ceiling_usd", "", "not_a_whole_number"},
	} {
		if bad := refused[*Invalid](b, c.text, Change{Field: c.field, Text: c.text}); *bad != (Invalid{Field: c.field, Reason: c.reason}) {
			t.Errorf("%s as %q: %+v, want %s", c.field, c.text, *bad, c.reason)
		}
	}
}

func TestApprovalWordsArePermittedByTheOption(t *testing.T) {
	b := newBench(t)
	const passage = "Our endorsed method."
	tagline := Change{Field: "tagline", Text: passage}
	if r := refused[*Refusal](b, "the word by default", tagline); r.Findings[0].Rule != "CCR-12" {
		t.Errorf("by default: %+v", r.Findings)
	}
	b.save(Change{Field: "approval_words", Text: "permitted"})
	b.save(tagline)
	b.save(Change{Field: "intended_purpose", Text: "An endorsed place to practise."})
	// A publish, a start and CI read the option from the snapshot itself.
	files, err := b.store.Files(context.Background(), b.read().RevisionID)
	if err != nil {
		t.Fatal(err)
	}
	if found, _, err := core.CheckSnapshot(b.lexicon, core.ProfileTeaching, files); err != nil || len(found) != 0 {
		t.Errorf("the stored snapshot: %+v, %v; want it to pass", found, err)
	}
	b.save(Change{Field: "profile", Text: "core"}) // a switch reads it too

	r := refused[*Refusal](b, "back to refused", Change{Field: "approval_words", Text: "refused"})
	if len(r.Findings) != 2 || r.Findings[0].Field != "tagline" || r.Findings[0].Passage != passage || r.Findings[1].Field != "intended_purpose" {
		t.Errorf("back to refused lists %+v, want both passages", r.Findings)
	}
	if got := b.fileAt("configuration/options.json"); !strings.Contains(got, `"approval_words": "permitted"`) {
		t.Errorf("after the refusal the options are %s", got)
	}
	// What the option does not reach is refused whatever it says.
	if r := refused[*Refusal](b, "a claim phrase", Change{Field: "tagline", Text: "Clinically proven to work."}); r.Findings[0].Rule != "CCR-12" {
		t.Errorf("a claim phrase: %+v", r.Findings)
	}
	b.save(Change{Field: "tagline", Text: "A clear method."})
	b.save(Change{Field: "intended_purpose", Text: "A place to practise."})
	b.save(Change{Field: "approval_words", Text: "refused"})
	// The whole draft is checked again, the model file among the rest.
	if kind, checks := b.lastRow(); kind != "configuration" || !slices.Equal(checks, []string{"shape", "lexicon", "contrast", "shape", "shape", "lexicon"}) {
		t.Errorf("back to refused is a %s change with the checks %v", kind, checks)
	}
}

// A document is content like any other: the option reaches its text, and turning the option
// back is refused for it, by the name its operator gave it.
func TestApprovalWordsInADocumentFollowTheOption(t *testing.T) {
	b := newBench(t)
	const line = "Our endorsed method."
	doc := uploading("AU", line)
	if r := refused[*Refusal](b, "by default", doc); r.Findings[0].Rule != "CCR-12" {
		t.Errorf("by default: %+v", r.Findings)
	}
	b.save(Change{Field: "approval_words", Text: "permitted"})
	b.save(doc)
	r := refused[*Refusal](b, "back to refused", Change{Field: "approval_words", Text: "refused"})
	if len(r.Findings) != 1 || r.Findings[0].Field != "document" || r.Findings[0].Label != "AU" || r.Findings[0].Passage != line {
		t.Errorf("back to refused lists %+v, want the document's passage under its name", r.Findings)
	}
	b.save(remove(b.knowledge().Documents[0].ID))
	b.save(Change{Field: "approval_words", Text: "refused"})
}

func TestTheMarketsRead(t *testing.T) {
	b := newBench(t)
	s := b.safety()
	if s.RevisionID != "" || len(s.Markets) != 0 || !slices.Equal(s.Covered, []string{"US"}) || len(s.Countries) != 249 || len(s.Languages) != 183 || len(s.Regions) != 76 {
		t.Errorf("with nothing stored: %q, %v, %v, %d countries, %d languages, %d regions", s.RevisionID, s.Markets, s.Covered, len(s.Countries), len(s.Languages), len(s.Regions))
	}
	if s.BreakPrompt != (Number{60, 5, 60, 60}) || s.SpendCeiling != (Number{50, 1, 10000, 50}) {
		t.Errorf("the limits read %+v and %+v", s.BreakPrompt, s.SpendCeiling)
	}
	type row struct{ id, field, value, def string }
	var options []row
	for _, o := range s.Options {
		options = append(options, row{o.ID, o.Field, o.Value, o.Default})
		if o.Reason == "" || (o.Field == "") != (len(o.Words) == 0) {
			t.Errorf("%s has the reason %q and the words %v", o.ID, o.Reason, o.Words)
		}
	}
	if want := []row{
		{"no_decision_turn", "no_decision_turn", "off", "off"}, {"no_dormant_capability", "no_dormant_capability", "off", "off"}, {"approval_words", "approval_words", "refused", "refused"},
		{"strict_no_emotion_inference", "", "on", "on"}, {"strict_immediate_waveform_deletion", "", "on", "on"}, {"strict_no_voice_identity", "", "on", "on"},
	}; !slices.Equal(options, want) {
		t.Errorf("the options read %+v, want %+v", options, want)
	}
	var floor []string
	for _, f := range s.Floor {
		floor = append(floor, f.ID)
		if f.Reason == "" {
			t.Errorf("%s has no reason", f.ID)
		}
	}
	if want := []string{"pack_services", "pack_statements", "pack_closures", "break_prompt", "strict_options", "stored_fields", "tags"}; !slices.Equal(floor, want) {
		t.Errorf("the fixed blocks are %v, want %v", floor, want)
	}
	if !slices.Equal(s.ApprovalWords, []string{"endorsed"}) || len(s.PackResources) != 2 || len(s.PackStatements) != 1 || s.PackStatements[0].BeyondScope != "Words." ||
		len(s.PackClosures) != 1 || s.PackClosures[0].Code != "US-IL" || !slices.Equal(s.PackClosures[0].Citations, []string{"an act"}) {
		t.Errorf("the pack's rows read %v, %+v, %+v, %+v", s.ApprovalWords, s.PackResources, s.PackStatements, s.PackClosures)
	}

	b.save(services(serviceRow("AU", "en"), serviceRow("FR", "fr")))
	b.save(markets("US", "AU"))
	b.save(Change{Field: "closures", Closures: []ClosureRow{{"US-IL"}, {"US-TX"}, {"AU"}}})
	german := frenchSet()
	german.Language = "de"
	b.save(sets(german))
	s = b.safety()
	if want := []Market{{Country: "AU", Covered: true, Closed: true}, {Country: "US", Covered: true}}; !slices.Equal(s.Markets, want) {
		t.Errorf("the served markets read %+v, want %+v", s.Markets, want)
	}
	if want := []Market{{Country: "FR", Lacks: "18_24", Language: "fr"}}; !slices.Equal(s.Lacking, want) || !slices.Equal(s.Covered, []string{"AU", "US"}) {
		t.Errorf("what can be served reads %v, and what lacks something %+v", s.Covered, s.Lacking)
	}
	already := func() (out []string) {
		for _, c := range b.safety().Closures {
			out = append(out, fmt.Sprintf("%s %v", c.Code, c.AlreadyClosed))
		}
		return out
	}
	if got := already(); !slices.Equal(got, []string{"US-IL false", "US-TX false", "AU false"}) {
		t.Errorf("under teaching the closures read %v", got)
	}
	b.save(Change{Field: "profile", Text: "teaching_profile"}) // the wellbeing profile's own name
	if got := already(); !slices.Equal(got, []string{"US-IL true", "US-TX false", "AU false"}) {
		t.Errorf("under wellbeing the closures read %v", got)
	}
	if len(s.Statements) != 1 || s.Statements[0].Language != "de" || !s.Statements[0].NeedsKey || !reflect.DeepEqual(s.Statements[0].StatementSet, german) {
		t.Errorf("the operator's statements read %+v", s.Statements)
	}
	if !reflect.DeepEqual(s.Resources, []ResourceRow{serviceRow("AU", "en"), serviceRow("FR", "fr")}) {
		t.Errorf("the operator's services read %+v", s.Resources)
	}
	b.Writer.pack = func() *core.Pack { return nil }
	if _, err := b.Safety(context.Background()); !errors.Is(err, ErrChecksUnavailable) {
		t.Errorf("with no pack: %v, want ErrChecksUnavailable", err)
	}
	if _, err := b.Save(context.Background(), operator, s.RevisionID, markets("US")); !errors.Is(err, ErrChecksUnavailable) {
		t.Errorf("a save with no pack: %v, want ErrChecksUnavailable", err)
	}
}
