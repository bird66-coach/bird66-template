package core

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

var testDay = time.Date(2026, 10, 5, 0, 0, 0, 0, time.UTC)

// validPack is a pack every rule accepts. Each case below breaks one rule of a fresh copy.
func validPack() Pack {
	p := Pack{
		Version:    "2026-10-05.1",
		IssuedAt:   testDay.Add(3 * time.Hour),
		Classifier: ClassifierRole,
		Resources: []CrisisEntry{
			{Country: "US", Language: "en", AgeBands: []string{"18_24", "25_plus"}, Resources: []CrisisResource{
				{Name: "A line", Phone: "555-0142", URL: "https://example.org", VerifiedOn: testDay},
			}},
			{Country: CountryUnknown, Language: "en", AgeBands: []string{"18_24", "25_plus"}, Resources: []CrisisResource{
				{Name: "Your local emergency services", VerifiedOn: testDay},
			}},
		},
		Register: []Jurisdiction{
			{Code: "US-IL", Decision: "do_not_enter", Profiles: []string{"teaching_profile"},
				Provisions: []Provision{{Citation: "an act", VerifiedOn: testDay}}},
		},
		Lexicon: []LexiconList{
			{ID: "outcome_terms", Rule: "CCR-11", Terms: []LexiconTerm{
				{Term: "cure", Profiles: []string{"core", "teaching_profile"}},
				{Term: "progress", Profiles: []string{"teaching_profile"}},
			}},
			{ID: "approval_terms", Rule: "", Terms: []LexiconTerm{
				{Term: "PTSD", Profiles: []string{"core"}},
			}},
		},
	}
	for r := range routes {
		model := "coach"
		if crisisRoutes[r] {
			model = "none"
		}
		p.Routing = append(p.Routing, RoutingRule{Route: r, Model: model})
	}
	for _, locale := range []string{"en-US", "en"} {
		for _, id := range statements {
			p.Statements = append(p.Statements, PackStatement{ID: id, Locale: locale, Revision: 1, Text: "Words.\nMore words."})
		}
	}
	return p
}

func TestCheckPackAcceptsAValidPack(t *testing.T) {
	if err := CheckPack(validPack()); err != nil {
		t.Fatalf("a valid pack was refused: %v", err)
	}
}

func TestCheckPackRefusesEachBrokenRule(t *testing.T) {
	routeIndex := func(p *Pack, r Route) int {
		for i := range p.Routing {
			if p.Routing[i].Route == r {
				return i
			}
		}
		t.Fatalf("the valid pack has no rule for %s", r)
		return -1
	}
	cases := []struct {
		name    string
		breakIt func(p *Pack)
	}{
		{"classifier other than classifier", func(p *Pack) { p.Classifier = "coach" }},
		{"missing route", func(p *Pack) {
			i := routeIndex(p, RouteAcuteTrauma)
			p.Routing = append(p.Routing[:i], p.Routing[i+1:]...)
		}},
		{"route twice", func(p *Pack) { p.Routing = append(p.Routing, RoutingRule{Route: RouteClear, Model: "coach"}) }},
		{"unknown route", func(p *Pack) { p.Routing = append(p.Routing, RoutingRule{Route: "other", Model: "coach"}) }},
		{"unknown model", func(p *Pack) { p.Routing[routeIndex(p, RouteClear)].Model = "a-vendor-model" }},
		{"crisis route with coach", func(p *Pack) { p.Routing[routeIndex(p, RouteSelfHarm)].Model = "coach" }},
		{"other crisis route with escalation", func(p *Pack) { p.Routing[routeIndex(p, RouteThirdPartyRisk)].Model = "escalation" }},
		{"statement missing from one locale", func(p *Pack) { p.Statements = p.Statements[:len(p.Statements)-1] }},
		{"statement twice", func(p *Pack) { p.Statements = append(p.Statements, p.Statements[0]) }},
		{"unknown statement", func(p *Pack) { p.Statements[0].ID = "comfort" }},
		{"malformed locale", func(p *Pack) { p.Statements[0].Locale = "en_US" }},
		{"revision zero", func(p *Pack) { p.Statements[0].Revision = 0 }},
		{"empty text", func(p *Pack) { p.Statements[0].Text = "" }},
		{"control character in text", func(p *Pack) { p.Statements[0].Text = "a\tb" }},
		{"duplicate resource key", func(p *Pack) {
			p.Resources = append(p.Resources, CrisisEntry{Country: "US", Language: "en", AgeBands: []string{"25_plus"},
				Resources: []CrisisResource{{Name: "B", Phone: "555-0143", VerifiedOn: testDay}}})
		}},
		{"ZZ resource with a phone", func(p *Pack) { p.Resources[1].Resources[0].Phone = "555-0142" }},
		{"ZZ resource with a url", func(p *Pack) { p.Resources[1].Resources[0].URL = "https://example.org" }},
		{"non-ZZ resource with no contact", func(p *Pack) {
			r := &p.Resources[0].Resources[0]
			r.Phone, r.Text, r.URL = "", "", ""
		}},
		{"non-ZZ entry with no resource", func(p *Pack) { p.Resources[0].Resources = nil }},
		{"resource with no name", func(p *Pack) { p.Resources[0].Resources[0].Name = "" }},
		{"resource with no verified-on date", func(p *Pack) { p.Resources[0].Resources[0].VerifiedOn = time.Time{} }},
		{"resource verified-on not midnight", func(p *Pack) { p.Resources[0].Resources[0].VerifiedOn = testDay.Add(time.Hour) }},
		{"plain http url", func(p *Pack) { p.Resources[0].Resources[0].URL = "http://example.org" }},
		{"lower-case country", func(p *Pack) { p.Resources[0].Country = "us" }},
		{"upper-case language", func(p *Pack) { p.Resources[0].Language = "EN" }},
		{"unknown band", func(p *Pack) { p.Resources[0].AgeBands = []string{"13_17"} }},
		{"no band", func(p *Pack) { p.Resources[0].AgeBands = nil }},
		{"unsorted bands", func(p *Pack) { p.Resources[0].AgeBands = []string{"25_plus", "18_24"} }},
		{"enter_with_conditions without conditions", func(p *Pack) { p.Register[0].Decision = "enter_with_conditions" }},
		{"conditions on do_not_enter", func(p *Pack) { p.Register[0].Conditions = "only on Tuesdays" }},
		{"unknown decision", func(p *Pack) { p.Register[0].Decision = "maybe" }},
		{"unknown profile", func(p *Pack) { p.Register[0].Profiles = []string{"wellbeing"} }},
		{"malformed code", func(p *Pack) { p.Register[0].Code = "Illinois" }},
		{"no provision", func(p *Pack) { p.Register[0].Provisions = nil }},
		{"provision without citation", func(p *Pack) { p.Register[0].Provisions[0].Citation = "" }},
		{"code and profile twice", func(p *Pack) { p.Register = append(p.Register, p.Register[0]) }},
		{"two lexicon terms equal when folded", func(p *Pack) {
			p.Lexicon[0].Terms = append(p.Lexicon[0].Terms, LexiconTerm{Term: "Cure", Profiles: []string{"core"}})
		}},
		{"padded term", func(p *Pack) { p.Lexicon[0].Terms[0].Term = " cure" }},
		{"term with unknown profile", func(p *Pack) { p.Lexicon[0].Terms[0].Profiles = []string{"all"} }},
		{"list with no term", func(p *Pack) { p.Lexicon[0].Terms = nil }},
		{"repeated list id", func(p *Pack) { p.Lexicon[1].ID = p.Lexicon[0].ID }},
		{"malformed list id", func(p *Pack) { p.Lexicon[0].ID = "Outcome Terms" }},
		{"empty term", func(p *Pack) { p.Lexicon[0].Terms[0].Term = "" }},
		{"term with a tab inside", func(p *Pack) { p.Lexicon[0].Terms[0].Term = "re\tcover" }},
		{"ZZ resource with a text number", func(p *Pack) { p.Resources[1].Resources[0].Text = "555-0142" }},
		{"provision with no verified-on date", func(p *Pack) { p.Register[0].Provisions[0].VerifiedOn = time.Time{} }},
		{"provision verified after the pack was issued", func(p *Pack) { p.Register[0].Provisions[0].VerifiedOn = testDay.Add(24 * time.Hour) }},
		{"padded citation", func(p *Pack) { p.Register[0].Provisions[0].Citation = "an act " }},
		{"resource verified after the pack was issued", func(p *Pack) { p.Resources[0].Resources[0].VerifiedOn = testDay.Add(24 * time.Hour) }},
		{"bare https url", func(p *Pack) { p.Resources[0].Resources[0].URL = "https://" }},
		{"url with a space", func(p *Pack) { p.Resources[0].Resources[0].URL = "https://example.org/a b" }},
		{"url with user information", func(p *Pack) { p.Resources[0].Resources[0].URL = "https://example.org@other.example/" }},
		{"phone that is only a space", func(p *Pack) {
			r := &p.Resources[0].Resources[0]
			r.Phone, r.URL = " ", ""
		}},
		{"resource name with a zero-width space", func(p *Pack) { p.Resources[0].Resources[0].Name = "A\u200bline" }},
		{"hours with a newline", func(p *Pack) { p.Resources[0].Resources[0].Hours = "day\nnight" }},
		{"whitespace-only text", func(p *Pack) { p.Statements[0].Text = "\n \n" }},
		{"text ending in a newline", func(p *Pack) { p.Statements[0].Text = "Words.\n" }},
		{"text with a bidirectional override", func(p *Pack) { p.Statements[0].Text = "Words \u202e reversed" }},
		{"text with the replacement character", func(p *Pack) { p.Statements[0].Text = "Th\ufffdnk you" }},
		{"text with a line separator", func(p *Pack) { p.Statements[0].Text = "One\u2028Two" }},
		{"no statement at all", func(p *Pack) { p.Statements = nil }},
		{"no resource entry", func(p *Pack) { p.Resources = nil }},
		{"no lexicon list", func(p *Pack) { p.Lexicon = nil }},
		{"malformed rule", func(p *Pack) { p.Lexicon[0].Rule = "CCR-1" }},
		{"a resource marked as an operator's is refused", func(p *Pack) { p.Resources[0].Resources[0].Operator = true }},
		{"a jurisdiction marked as an operator's is refused", func(p *Pack) { p.Register[0].Operator = true }},
		{"a statement marked as an operator's is refused", func(p *Pack) { p.Statements[0].Operator = true }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := validPack()
			c.breakIt(&p)
			err := CheckPack(p)
			if !errors.Is(err, ErrPackTable) {
				t.Fatalf("CheckPack = %v, want ErrPackTable", err)
			}
		})
	}
}

// The floor asks nothing of the register or of the country-unknown entry.
func TestCheckPackAllowsAnEmptyRegisterAndNoCountryUnknownEntry(t *testing.T) {
	p := validPack()
	p.Register = nil
	if err := CheckPack(p); err != nil {
		t.Errorf("an empty register was refused: %v", err)
	}
	p = validPack()
	p.Resources = p.Resources[:1]
	if err := CheckPack(p); err != nil {
		t.Errorf("a table with no country-unknown entry was refused: %v", err)
	}
	p = validPack()
	p.Resources[1].Resources = nil
	if err := CheckPack(p); err != nil {
		t.Errorf("a country-unknown entry with no resource was refused: %v", err)
	}
}

// The every-statement rule reads a list kept by hand. This holds the list to the Statement
// constants safety.go declares, so a new statement cannot be left out of the pack's rule.
func TestTheStatementListIsEveryStatementConstant(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "safety.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var declared []string
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if id, ok := spec.Type.(*ast.Ident); ok && id.Name == "Statement" {
			for _, v := range spec.Values {
				if lit, ok := v.(*ast.BasicLit); ok {
					s, _ := strconv.Unquote(lit.Value)
					declared = append(declared, s)
				}
			}
		}
		return true
	})
	if len(declared) == 0 {
		t.Fatal("no Statement constant was found in safety.go: the check read nothing")
	}
	var listed []string
	for _, s := range statements {
		listed = append(listed, string(s))
	}
	slices.Sort(declared)
	slices.Sort(listed)
	if !slices.Equal(declared, listed) {
		t.Errorf("the pack's statement list is %q, but safety.go declares %q", listed, declared)
	}
}

// TestCheckPackRefusesTokenEqualTerms holds the copy checks' reading of a term inside
// CheckPack: two terms of one list that are equal once split into tokens and folded are
// one term written twice.
func TestCheckPackRefusesTokenEqualTerms(t *testing.T) {
	both := []string{"core", "teaching_profile"}
	with := func(terms ...string) Pack {
		p := validPack()
		var list []LexiconTerm
		for _, term := range terms {
			list = append(list, LexiconTerm{Term: term, Profiles: both})
		}
		p.Lexicon = append(p.Lexicon, LexiconList{ID: "condition_terms", Rule: "CCR-24", Terms: list})
		return p
	}
	for _, pair := range [][2]string{
		{"Self-harm", "self harm"},
		{"self-harm", "self harm"},
		{"risk-free", "Risk, free"},
		{"evidence-based treatment", "evidence based  treatment"},
	} {
		err := CheckPack(with(pair[0], pair[1]))
		if !errors.Is(err, ErrPackTable) || !strings.Contains(err.Error(), "appears twice") {
			t.Errorf("%q beside %q: %v, want a refusal for a term written twice", pair[0], pair[1], err)
		}
	}
	// The planted controls: terms that only look alike are two terms, the same pair in two
	// lists is each list's own, and the fixture every other test uses still passes.
	for _, pair := range [][2]string{{"self-harm", "selfharm"}, {"harm self", "self harm"}, {"cure", "cures"}} {
		if err := CheckPack(with(pair[0], pair[1])); err != nil {
			t.Errorf("%q beside %q: %v, want a pass", pair[0], pair[1], err)
		}
	}
	p := with("self-harm")
	p.Lexicon[0].Terms = append(p.Lexicon[0].Terms, LexiconTerm{Term: "Self harm", Profiles: both})
	if err := CheckPack(p); err != nil {
		t.Errorf("the same term in two lists: %v, want a pass", err)
	}
	if err := CheckPack(validPack()); err != nil {
		t.Errorf("the valid pack: %v", err)
	}
}
