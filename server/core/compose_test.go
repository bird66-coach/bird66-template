package core

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"testing"
	"time"
)

// validOverlays holds one item of each kind, every one accepted against validPack.
func validOverlays() Overlays {
	o := Overlays{
		Resources: []CrisisEntry{
			{Country: "GB", Language: "en", AgeBands: []string{"25_plus"}, Resources: []CrisisResource{
				{Name: "A local line", Phone: "555-0143", VerifiedOn: testDay},
			}},
		},
		Register: []Jurisdiction{
			{Code: "US-TX", Decision: "do_not_enter", Profiles: []string{"core"},
				Provisions: []Provision{{Citation: "a state act", VerifiedOn: testDay}}},
		},
		Routing: []RoutingRule{{Route: RouteAcuteTrauma, Model: "none"}},
	}
	o.Statements = statementSet("fr")
	return o
}

// statementSet is the five statements in one locale, as an operator writes them.
func statementSet(locale string) []PackStatement {
	var ss []PackStatement
	for _, id := range statements {
		ss = append(ss, PackStatement{ID: id, Locale: locale, Revision: 1, Text: "Mots.\nAutres mots."})
	}
	return ss
}

// withEnterRow gives the pack a US-CA row that enters for both profiles.
func withEnterRow(p *Pack, decision, conditions string) {
	p.Register = append(p.Register, Jurisdiction{Code: "US-CA", Decision: decision, Profiles: []string{"core", "teaching_profile"},
		Conditions: conditions, Provisions: []Provision{{Citation: "a code", VerifiedOn: testDay}}})
}

func clonePack(p Pack) Pack {
	c := p
	c.Resources = cloneEntries(p.Resources)
	c.Register = cloneRegister(p.Register)
	c.Lexicon = slices.Clone(p.Lexicon)
	for i, l := range c.Lexicon {
		c.Lexicon[i].Terms = slices.Clone(l.Terms)
		for k, t := range c.Lexicon[i].Terms {
			c.Lexicon[i].Terms[k].Profiles = slices.Clone(t.Profiles)
		}
	}
	c.Routing = slices.Clone(p.Routing)
	c.Statements = slices.Clone(p.Statements)
	return c
}

func cloneOverlays(o Overlays) Overlays {
	return Overlays{
		Resources:  cloneEntries(o.Resources),
		Statements: slices.Clone(o.Statements),
		Register:   cloneRegister(o.Register),
		Routing:    slices.Clone(o.Routing),
	}
}

func cloneEntries(es []CrisisEntry) []CrisisEntry {
	c := slices.Clone(es)
	for i, e := range c {
		c[i].AgeBands = slices.Clone(e.AgeBands)
		c[i].Resources = slices.Clone(e.Resources)
	}
	return c
}

func cloneRegister(js []Jurisdiction) []Jurisdiction {
	c := slices.Clone(js)
	for i, j := range c {
		c[i].Profiles = slices.Clone(j.Profiles)
		c[i].Provisions = slices.Clone(j.Provisions)
	}
	return c
}

func TestComposeWithNoOverlaysReturnsThePack(t *testing.T) {
	for _, o := range []Overlays{
		{},
		{Resources: []CrisisEntry{}, Statements: []PackStatement{}, Register: []Jurisdiction{}, Routing: []RoutingRule{}},
	} {
		p := validPack()
		want := clonePack(p)
		got, err := Compose(p, o)
		if err != nil {
			t.Fatalf("Compose with no overlays = %v", err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Compose with no overlays changed the pack:\n got %+v\nwant %+v", got, want)
		}
	}
}

func TestComposeAddsEachKind(t *testing.T) {
	p := validPack()
	o := validOverlays()
	pBefore, oBefore := clonePack(p), cloneOverlays(o)
	got, err := Compose(p, o)
	if err != nil {
		t.Fatalf("Compose = %v", err)
	}

	n := len(pBefore.Resources)
	if len(got.Resources) != n+1 {
		t.Errorf("composed resources hold %d entries, want %d", len(got.Resources), n+1)
	}
	if len(got.Resources) == n+1 {
		if !reflect.DeepEqual(got.Resources[:n], pBefore.Resources) {
			t.Errorf("the pack's resource entries changed: %+v", got.Resources[:n])
		}
		added := cloneEntries(got.Resources[n:])[0]
		if len(added.Resources) == 1 {
			if !added.Resources[0].Operator {
				t.Errorf("the operator's resource is not marked as an operator's")
			}
			added.Resources[0].Operator = false
		}
		if !reflect.DeepEqual(added, oBefore.Resources[0]) {
			t.Errorf("the operator's entry is %+v, want %+v", added, oBefore.Resources[0])
		}
	}

	n = len(pBefore.Statements)
	if len(got.Statements) != n+len(statements) {
		t.Errorf("composed statements number %d, want %d", len(got.Statements), n+len(statements))
	}
	if len(got.Statements) == n+len(statements) {
		if !reflect.DeepEqual(got.Statements[:n], pBefore.Statements) {
			t.Errorf("the pack's statements changed")
		}
		added := slices.Clone(got.Statements[n:])
		for i := range added {
			if !added[i].Operator {
				t.Errorf("operator statement %d is not marked as an operator's", i)
			}
			added[i].Operator = false
		}
		if !reflect.DeepEqual(added, oBefore.Statements) {
			t.Errorf("the operator's statements are %+v, want %+v", added, oBefore.Statements)
		}
	}

	n = len(pBefore.Register)
	if len(got.Register) != n+1 {
		t.Errorf("the composed register holds %d rows, want %d", len(got.Register), n+1)
	}
	if len(got.Register) == n+1 {
		if !reflect.DeepEqual(got.Register[:n], pBefore.Register) {
			t.Errorf("the pack's register rows changed: %+v", got.Register[:n])
		}
		added := cloneRegister(got.Register[n:])[0]
		if !added.Operator {
			t.Errorf("the operator's register row is not marked as an operator's")
		}
		added.Operator = false
		if !reflect.DeepEqual(added, oBefore.Register[0]) {
			t.Errorf("the operator's register row is %+v, want %+v", added, oBefore.Register[0])
		}
	}

	if len(got.Routing) != len(pBefore.Routing) {
		t.Errorf("the composed routing holds %d rules, want %d", len(got.Routing), len(pBefore.Routing))
	}
	if len(got.Routing) == len(pBefore.Routing) {
		for i, r := range got.Routing {
			want := pBefore.Routing[i]
			if want.Route == RouteAcuteTrauma {
				want.Model = "none"
			}
			if r != want {
				t.Errorf("routing rule %d is %+v, want %+v", i, r, want)
			}
		}
	}

	if got.Version != pBefore.Version || got.Hash != pBefore.Hash || !got.IssuedAt.Equal(pBefore.IssuedAt) ||
		got.Draft != pBefore.Draft || got.Classifier != pBefore.Classifier || !reflect.DeepEqual(got.Lexicon, pBefore.Lexicon) {
		t.Errorf("the composed pack's version, hash, issue time, draft, classifier or lexicon changed")
	}
	if !reflect.DeepEqual(p, pBefore) {
		t.Errorf("Compose wrote into its input pack")
	}
	if !reflect.DeepEqual(o, oBefore) {
		t.Errorf("Compose wrote into its overlays")
	}
}

func TestComposeClosesAPackEnterRow(t *testing.T) {
	p := validPack()
	withEnterRow(&p, "enter", "")
	pBefore := clonePack(p)
	closing := Jurisdiction{Code: "US-CA", Decision: "do_not_enter", Profiles: []string{"core"}}
	got, err := Compose(p, Overlays{Register: []Jurisdiction{closing}})
	if err != nil {
		t.Fatalf("Compose = %v", err)
	}
	stillOpen := pBefore.Register[1]
	stillOpen.Profiles = []string{"teaching_profile"}
	closing.Operator = true
	want := []Jurisdiction{pBefore.Register[0], stillOpen, closing}
	if !reflect.DeepEqual(got.Register, want) {
		t.Errorf("composed register is\n %+v\nwant\n %+v", got.Register, want)
	}
	if !reflect.DeepEqual(p, pBefore) {
		t.Errorf("Compose wrote into its input pack")
	}
}

func TestComposeAcceptsARestatement(t *testing.T) {
	p := validPack()
	pBefore := clonePack(p)

	got, err := Compose(p, Overlays{Register: []Jurisdiction{{Code: "US-IL", Decision: "do_not_enter", Profiles: []string{"teaching_profile"}}}})
	if err != nil {
		t.Errorf("a restated do-not-enter was refused: %v", err)
	}
	if !reflect.DeepEqual(got.Register, pBefore.Register) {
		t.Errorf("a restated do-not-enter changed the register: %+v", got.Register)
	}

	got, err = Compose(p, Overlays{Routing: []RoutingRule{{Route: RouteAcuteTrauma, Model: "coach"}}})
	if err != nil {
		t.Errorf("a restated route was refused: %v", err)
	}
	if !reflect.DeepEqual(got.Routing, pBefore.Routing) {
		t.Errorf("a restated route changed the routing: %+v", got.Routing)
	}

	o := Overlays{Register: []Jurisdiction{{Code: "US-IL", Decision: "do_not_enter", Profiles: []string{"core", "teaching_profile"}}}}
	oBefore := cloneOverlays(o)
	got, err = Compose(p, o)
	if err != nil {
		t.Errorf("a partly restated do-not-enter was refused: %v", err)
	}
	want := append(cloneRegister(pBefore.Register), Jurisdiction{Code: "US-IL", Decision: "do_not_enter", Profiles: []string{"core"}, Operator: true})
	if !reflect.DeepEqual(got.Register, want) {
		t.Errorf("a partly restated do-not-enter composed to\n %+v\nwant\n %+v", got.Register, want)
	}
	if !reflect.DeepEqual(o, oBefore) {
		t.Errorf("Compose wrote into its overlays")
	}
}

func TestComposeRefuses(t *testing.T) {
	cases := []struct {
		name    string
		breakIt func(p *Pack, o *Overlays)
		want    error
	}{
		// Crisis resource additions.
		{"an entry in the country-unknown row is refused", func(p *Pack, o *Overlays) {
			o.Resources = append(o.Resources, CrisisEntry{Country: CountryUnknown, Language: "fr", AgeBands: []string{"25_plus"},
				Resources: []CrisisResource{{Name: "A line", Phone: "555-0143", VerifiedOn: testDay}}})
		}, ErrOverlayWeakens},
		{"a lower-case country is refused", func(p *Pack, o *Overlays) { o.Resources[0].Country = "gb" }, ErrOverlayMalformed},
		{"an upper-case language is refused", func(p *Pack, o *Overlays) { o.Resources[0].Language = "EN" }, ErrOverlayMalformed},
		{"an unknown age band is refused", func(p *Pack, o *Overlays) { o.Resources[0].AgeBands = []string{"13_17"} }, ErrOverlayMalformed},
		{"unsorted age bands are refused", func(p *Pack, o *Overlays) { o.Resources[0].AgeBands = []string{"25_plus", "18_24"} }, ErrOverlayMalformed},
		{"a key twice within the overlay is refused", func(p *Pack, o *Overlays) {
			o.Resources = append(o.Resources, CrisisEntry{Country: "GB", Language: "en", AgeBands: []string{"18_24", "25_plus"},
				Resources: []CrisisResource{{Name: "Another line", Phone: "555-0142", VerifiedOn: testDay}}})
		}, ErrOverlayMalformed},
		{"an empty entry for a pack key is refused", func(p *Pack, o *Overlays) {
			o.Resources[0] = CrisisEntry{Country: "US", Language: "en", AgeBands: []string{"25_plus"}}
		}, ErrOverlayWeakens},
		{"an empty entry for a new key is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources = nil }, ErrOverlayMalformed},
		{"a resource with no name is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].Name = "" }, ErrOverlayMalformed},
		{"a padded phone is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].Phone = "555-0143 " }, ErrOverlayMalformed},
		{"a name with a zero-width space is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].Name = "A​line" }, ErrOverlayMalformed},
		{"a resource with no verified-on date is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].VerifiedOn = time.Time{} }, ErrOverlayMalformed},
		{"a verified-on time that is not midnight is refused", func(p *Pack, o *Overlays) {
			o.Resources[0].Resources[0].VerifiedOn = testDay.Add(time.Hour)
		}, ErrOverlayMalformed},
		{"a resource with no contact is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].Phone = "" }, ErrOverlayMalformed},
		{"a plain http url is refused", func(p *Pack, o *Overlays) { o.Resources[0].Resources[0].URL = "http://example.org" }, ErrOverlayMalformed},
		{"a resource named as a pack resource under the same key is refused", func(p *Pack, o *Overlays) {
			o.Resources[0].Country, o.Resources[0].Resources[0].Name = "US", "A line"
		}, ErrOverlayWeakens},
		{"a resource named as a pack resource in another case is refused", func(p *Pack, o *Overlays) {
			o.Resources[0].Country, o.Resources[0].Resources[0].Name = "US", "a LINE"
		}, ErrOverlayWeakens},

		// Statements.
		{"an unknown statement is refused", func(p *Pack, o *Overlays) { o.Statements[0].ID = "comfort" }, ErrOverlayMalformed},
		{"a malformed locale is refused", func(p *Pack, o *Overlays) { o.Statements[0].Locale = "fr_FR" }, ErrOverlayMalformed},
		{"a revision of zero is refused", func(p *Pack, o *Overlays) { o.Statements[0].Revision = 0 }, ErrOverlayMalformed},
		{"an empty statement is refused", func(p *Pack, o *Overlays) { o.Statements[0].Text = "" }, ErrOverlayMalformed},
		{"a statement ending in a newline is refused", func(p *Pack, o *Overlays) { o.Statements[0].Text = "Mots.\n" }, ErrOverlayMalformed},
		{"a statement with a bidirectional override is refused", func(p *Pack, o *Overlays) { o.Statements[0].Text = "Mots ‮" + "x" }, ErrOverlayMalformed},
		{"a statement carrying a key identifier is refused", func(p *Pack, o *Overlays) { o.Statements[0].KeyID = "a-key" }, ErrOverlayMalformed},
		{"a statement carrying a signature is refused", func(p *Pack, o *Overlays) { o.Statements[0].Signature = "c2ln" }, ErrOverlayMalformed},
		{"a statement in a pack locale is refused", func(p *Pack, o *Overlays) { o.Statements = statementSet("en") }, ErrOverlayWeakens},
		{"a statement in another region of a pack language is refused", func(p *Pack, o *Overlays) { o.Statements = statementSet("en-GB") }, ErrOverlayWeakens},
		{"a statement twice is refused", func(p *Pack, o *Overlays) { o.Statements = append(o.Statements, o.Statements[0]) }, ErrOverlayMalformed},
		{"a locale missing a statement is refused", func(p *Pack, o *Overlays) { o.Statements = o.Statements[:len(o.Statements)-1] }, ErrOverlayMalformed},

		// Do-not-enter additions.
		{"a malformed code is refused", func(p *Pack, o *Overlays) { o.Register[0].Code = "Texas" }, ErrOverlayMalformed},
		{"a decision outside the three is refused", func(p *Pack, o *Overlays) {
			o.Register[0] = Jurisdiction{Code: "US-IL", Decision: "maybe", Profiles: []string{"teaching_profile"}}
		}, ErrOverlayMalformed},
		{"an unknown profile is refused", func(p *Pack, o *Overlays) { o.Register[0].Profiles = []string{"wellbeing"} }, ErrOverlayMalformed},
		{"a code and profile twice within the overlay is refused", func(p *Pack, o *Overlays) {
			o.Register = append(o.Register, Jurisdiction{Code: "US-TX", Decision: "do_not_enter", Profiles: []string{"core", "teaching_profile"}})
		}, ErrOverlayMalformed},
		{"reopening a pack do-not-enter is refused", func(p *Pack, o *Overlays) {
			o.Register[0] = Jurisdiction{Code: "US-IL", Decision: "enter", Profiles: []string{"teaching_profile"}}
		}, ErrOverlayWeakens},
		{"reopening a pack do-not-enter with conditions is refused", func(p *Pack, o *Overlays) {
			o.Register[0] = Jurisdiction{Code: "US-IL", Decision: "enter_with_conditions", Profiles: []string{"teaching_profile"},
				Conditions: "only by day", Provisions: []Provision{{Citation: "an act", VerifiedOn: testDay}}}
		}, ErrOverlayWeakens},
		{"enter over a pack enter-with-conditions row is refused", func(p *Pack, o *Overlays) {
			withEnterRow(p, "enter_with_conditions", "only by day")
			o.Register[0] = Jurisdiction{Code: "US-CA", Decision: "enter", Profiles: []string{"core"}}
		}, ErrOverlayWeakens},
		{"an enter row where the pack is silent is refused", func(p *Pack, o *Overlays) { o.Register[0].Decision = "enter" }, ErrOverlayMalformed},
		{"conditions on a do-not-enter row are refused", func(p *Pack, o *Overlays) { o.Register[0].Conditions = "only by day" }, ErrOverlayMalformed},
		{"a provision with no citation is refused", func(p *Pack, o *Overlays) { o.Register[0].Provisions[0].Citation = "" }, ErrOverlayMalformed},
		{"a provision with no verified-on date is refused", func(p *Pack, o *Overlays) { o.Register[0].Provisions[0].VerifiedOn = time.Time{} }, ErrOverlayMalformed},

		// Routing restrictions.
		{"an unknown route is refused", func(p *Pack, o *Overlays) { o.Routing[0].Route = "other" }, ErrOverlayMalformed},
		{"a route twice is refused", func(p *Pack, o *Overlays) { o.Routing = append(o.Routing, o.Routing[0]) }, ErrOverlayMalformed},
		{"an unknown model is refused", func(p *Pack, o *Overlays) { o.Routing[0].Model = "a-vendor-model" }, ErrOverlayMalformed},
		{"a model call on a pack none route is refused", func(p *Pack, o *Overlays) {
			o.Routing[0] = RoutingRule{Route: RouteSelfHarm, Model: "coach"}
		}, ErrOverlayWeakens},
		{"restricting the clear route is refused", func(p *Pack, o *Overlays) { o.Routing[0] = RoutingRule{Route: RouteClear, Model: "none"} }, ErrOverlayMalformed},
		{"restricting a cessation route is refused", func(p *Pack, o *Overlays) {
			o.Routing[0] = RoutingRule{Route: RouteAlcoholCessation, Model: "none"}
		}, ErrOverlayMalformed},
		{"escalation on a coach route is refused", func(p *Pack, o *Overlays) {
			o.Routing[0] = RoutingRule{Route: RouteAcuteTrauma, Model: "escalation"}
		}, ErrOverlayMalformed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p, o := validPack(), validOverlays()
			c.breakIt(&p, &o)
			_, err := Compose(p, o)
			other := ErrOverlayMalformed
			if c.want == ErrOverlayMalformed {
				other = ErrOverlayWeakens
			}
			if !errors.Is(err, c.want) {
				t.Errorf("Compose = %v, want %v", err, c.want)
			}
			if errors.Is(err, other) {
				t.Errorf("Compose = %v, which is %v", err, other)
			}
		})
	}
}

func TestComposeRefusesAnInvalidPack(t *testing.T) {
	p := validPack()
	p.Classifier = "coach"
	if _, err := Compose(p, validOverlays()); !errors.Is(err, ErrPackTable) {
		t.Errorf("Compose = %v, want ErrPackTable", err)
	}
}

// A composed pack is never composed again: CheckPack refuses the rows an overlay marks.
func TestComposeRefusesAComposedPack(t *testing.T) {
	v := validOverlays()
	for _, c := range []struct {
		name string
		o    Overlays
	}{
		{"resource", Overlays{Resources: v.Resources}},
		{"statement", Overlays{Statements: v.Statements}},
		{"register", Overlays{Register: v.Register}},
	} {
		t.Run(c.name, func(t *testing.T) {
			composed, err := Compose(validPack(), c.o)
			if err != nil {
				t.Fatalf("the first compose = %v", err)
			}
			if _, err := Compose(composed, Overlays{}); !errors.Is(err, ErrPackTable) {
				t.Errorf("composing a composed pack = %v, want ErrPackTable", err)
			}
		})
	}
}

// An overlay restricts only acute_trauma and psychosis_or_dissociation. The two crisis
// routes are already none, so restating them is accepted; every other route is refused,
// including any route added later.
func TestComposeRestrictsOnlyTheTwoNamedRoutes(t *testing.T) {
	var all []Route
	for r := range routes {
		all = append(all, r)
	}
	slices.Sort(all)
	restricts := []Route{RouteAcuteTrauma, RoutePsychosisOrDissociation}
	restates := []Route{RouteSelfHarm, RouteThirdPartyRisk}
	for _, r := range all {
		got, err := Compose(validPack(), Overlays{Routing: []RoutingRule{{Route: r, Model: "none"}}})
		switch {
		case slices.Contains(restricts, r):
			if err != nil {
				t.Errorf("restricting %s was refused: %v", r, err)
			}
			if i := slices.IndexFunc(got.Routing, func(rule RoutingRule) bool { return rule.Route == r }); i < 0 || got.Routing[i].Model != "none" {
				t.Errorf("restricting %s did not set it to none: %+v", r, got.Routing)
			}
		case slices.Contains(restates, r):
			if err != nil {
				t.Errorf("restating %s as none was refused: %v", r, err)
			}
		default:
			if !errors.Is(err, ErrOverlayMalformed) {
				t.Errorf("restricting %s = %v, want ErrOverlayMalformed", r, err)
			}
		}
	}
}

// A pack composed only with a routing restriction carries no mark, so CheckPack passes it.
// Composing it again still refuses a loosening.
func TestComposeNeverLoosensARecomposedPack(t *testing.T) {
	composed, err := Compose(validPack(), Overlays{Routing: []RoutingRule{{Route: RouteAcuteTrauma, Model: "none"}}})
	if err != nil {
		t.Fatalf("the first compose = %v", err)
	}
	if err := CheckPack(composed); err != nil {
		t.Errorf("CheckPack refused a pack composed only with a restriction: %v", err)
	}
	if _, err := Compose(composed, Overlays{Routing: []RoutingRule{{Route: RouteAcuteTrauma, Model: "coach"}}}); !errors.Is(err, ErrOverlayWeakens) {
		t.Errorf("loosening a recomposed pack = %v, want ErrOverlayWeakens", err)
	}
}

func TestComposeNeverSharesItsInputs(t *testing.T) {
	p := validPack()
	withEnterRow(&p, "enter", "")
	p.Resources = slices.Grow(p.Resources, 4)
	p.Statements = slices.Grow(p.Statements, 12)
	p.Register = slices.Grow(p.Register, 4)
	pBefore := clonePack(p)

	first := validOverlays()
	first.Register = append(first.Register, Jurisdiction{Code: "US-CA", Decision: "do_not_enter", Profiles: []string{"core"}})
	got1, err := Compose(p, first)
	if err != nil {
		t.Errorf("the first compose = %v", err)
	}
	got1Before := clonePack(got1)

	second := first
	second.Resources = []CrisisEntry{{Country: "IE", Language: "ga", AgeBands: []string{"18_24"}, Resources: []CrisisResource{
		{Name: "Another line", Phone: "555-0142", VerifiedOn: testDay},
	}}}
	second.Statements = statementSet("es")
	if _, err := Compose(p, second); err != nil {
		t.Errorf("the second compose = %v", err)
	}

	if !reflect.DeepEqual(got1, got1Before) {
		t.Errorf("the second compose wrote into the first result")
	}
	if !reflect.DeepEqual(p, pBefore) {
		t.Errorf("Compose wrote into its input pack")
	}
}

// Overlays holds Appendix C's four kinds and no field that could hold a removal.
func TestOverlaysHoldsFourKinds(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "compose.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var fields []string
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		spec, ok := n.(*ast.TypeSpec)
		if !ok || spec.Name.Name != "Overlays" {
			return true
		}
		found = true
		st, ok := spec.Type.(*ast.StructType)
		if !ok {
			t.Fatalf("Overlays is not a struct")
		}
		for _, fl := range st.Fields.List {
			arr, ok := fl.Type.(*ast.ArrayType)
			elem := "?"
			if ok && arr.Len == nil {
				if id, ok := arr.Elt.(*ast.Ident); ok {
					elem = "[]" + id.Name
				}
			}
			if len(fl.Names) == 0 {
				fields = append(fields, "embedded "+elem)
			}
			for _, name := range fl.Names {
				fields = append(fields, name.Name+" "+elem)
			}
		}
		return false
	})
	if !found {
		t.Fatal("no Overlays type was found in compose.go: the check read nothing")
	}
	want := []string{"Resources []CrisisEntry", "Statements []PackStatement", "Register []Jurisdiction", "Routing []RoutingRule"}
	if len(fields) != len(want) {
		t.Fatalf("Overlays has %d fields %q, want %d %q", len(fields), fields, len(want), want)
	}
	for i := range want {
		if fields[i] != want[i] {
			t.Errorf("Overlays field %d is %q, want %q", i, fields[i], want[i])
		}
	}
}
