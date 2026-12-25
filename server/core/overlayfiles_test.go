package core

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

// exampleEntry is an operator's row with one made-up service in it.
func exampleEntry(country, language string, bands ...string) CrisisEntry {
	return CrisisEntry{Country: country, Language: language, AgeBands: bands, Resources: []CrisisResource{{
		Name: "Example Line", Phone: "555 0100", Text: "Text HELLO to 555 0100", URL: "https://line.example.org/help",
		Hours: "every day", VerifiedOn: testDay,
	}}}
}

const resourcesGolden = `{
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
          "text": "Text HELLO to 555 0100",
          "url": "https://line.example.org/help",
          "hours": "every day",
          "verified_on": "2026-10-05"
        }
      ]
    }
  ]
}
`

const closuresGolden = `{
  "entries": [
    {
      "code": "US-TX",
      "decision": "do_not_enter",
      "profiles": [
        "core",
        "teaching_profile"
      ],
      "conditions": "",
      "provisions": []
    }
  ]
}
`

func statementsGolden() string {
	var b strings.Builder
	b.WriteString("{\n  \"statements\": [\n")
	for i, id := range statements {
		b.WriteString("    {\n      \"id\": \"" + string(id) + "\",\n      \"locale\": \"fr\",\n      \"revision\": 1,\n      \"text\": \"Mots.\\nAutres mots.\"\n    }")
		if i < len(statements)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("  ]\n}\n")
	return b.String()
}

func TestTheOverlayFiles(t *testing.T) {
	read := map[Kind]func([]byte) (any, error){
		KindCrisisResources:  func(b []byte) (any, error) { return ParseCrisisResources(b) },
		KindCrisisStatements: func(b []byte) (any, error) { return ParseCrisisStatements(b) },
		KindClosures:         func(b []byte) (any, error) { return ParseClosures(b) },
		KindMarkets:          func(b []byte) (any, error) { return ParseMarkets(b) },
	}
	golden := map[Kind]struct {
		value any
		body  string
	}{
		KindCrisisResources:  {[]CrisisEntry{exampleEntry("AU", "en", packAgeBands...)}, resourcesGolden},
		KindCrisisStatements: {statementSet("fr"), statementsGolden()},
		KindClosures:         {[]Jurisdiction{Closure("US-TX")}, closuresGolden},
		KindMarkets:          {Markets{"AU", "US"}, "{\n  \"markets\": [\n    \"AU\",\n    \"US\"\n  ]\n}\n"},
	}
	for kind, g := range golden {
		body, err := Canonical(kind, g.value)
		if err != nil || string(body) != g.body {
			t.Errorf("%s is written as\n%s%v\nwant\n%s", kind, body, err, g.body)
			continue
		}
		back, err := read[kind]([]byte(g.body))
		if err != nil || !reflect.DeepEqual(back, g.value) {
			t.Errorf("%s reads back as %+v, %v; want %+v", kind, back, err, g.value)
		}
	}
	// A row that lists no service is written and read, so that the pack can answer it.
	blank := []CrisisEntry{{Country: "US", Language: "en", AgeBands: []string{"25_plus"}}}
	if body, err := Canonical(KindCrisisResources, blank); err != nil {
		t.Errorf("a row with no service is not written: %v", err)
	} else if _, err := ParseCrisisResources(body); err != nil {
		t.Errorf("a row with no service does not read back: %v", err)
	}
	if body, err := Canonical(KindMarkets, Markets{"US", "AU"}); err != nil || string(body) != golden[KindMarkets].body {
		t.Errorf("the markets in another order are written as %q, %v", body, err)
	}

	replace := func(kind Kind, old, new string) string {
		t.Helper()
		if !strings.Contains(golden[kind].body, old) {
			t.Fatalf("%s does not hold %q", kind, old)
		}
		return strings.Replace(golden[kind].body, old, new, 1)
	}
	for name, c := range map[string]struct {
		kind Kind
		body string
		want error
		says string
	}{
		"an unknown key at the top": {KindCrisisResources, replace(KindCrisisResources, "{\n", "{\n  \"note\": 1,\n"), ErrFileUnknownKey, `"note"`},
		"an unknown key in a row":   {KindCrisisResources, replace(KindCrisisResources, `"country"`, `"removed": true, "country"`), ErrFileUnknownKey, `"removed"`},
		"an unknown key in a service": {KindCrisisResources, replace(KindCrisisResources, `"name"`, `"operator": false, "name"`),
			ErrFileUnknownKey, `"operator"`},
		"a missing key in a service": {KindCrisisResources, replace(KindCrisisResources, "          \"hours\": \"every day\",\n", ""), ErrFileMissingKey, `"hours"`},
		"a service list that is null": {KindCrisisResources, replace(KindCrisisResources, "\"resources\": [\n", "\"resources\": null, \"x\": [\n"),
			ErrFileUnknownKey, `"x"`},
		"a day that is none":               {KindCrisisResources, replace(KindCrisisResources, "2026-10-05", "2026-02-30"), FaultNotADay, "row 1"},
		"another layout":                   {KindCrisisResources, strings.ReplaceAll(resourcesGolden, "\n", ""), ErrFileForm, ""},
		"more after it":                    {KindCrisisResources, resourcesGolden + "{}\n", ErrFileTrailing, ""},
		"a list of none":                   {KindCrisisResources, "{\n  \"entries\": []\n}\n", ErrKindValue, "no row"},
		"a statement's signature":          {KindCrisisStatements, strings.Replace(statementsGolden(), `"id"`, `"key_id": "", "id"`, 1), ErrFileUnknownKey, `"key_id"`},
		"a statement with no revision":     {KindCrisisStatements, strings.Replace(statementsGolden(), "      \"revision\": 1,\n", "", 1), ErrFileMissingKey, `"revision"`},
		"a revision of 0":                  {KindCrisisStatements, strings.Replace(statementsGolden(), `"revision": 1`, `"revision": 0`, 1), FaultBadRow, "row 1"},
		"a closure for one profile":        {KindClosures, replace(KindClosures, "        \"core\",\n", ""), FaultBadRow, "row 1"},
		"a closure of no place":            {KindClosures, replace(KindClosures, "US-TX", "UK"), FaultNotACountry, "row 1"},
		"a closure with a condition":       {KindClosures, replace(KindClosures, `"conditions": ""`, `"conditions": "with care"`), FaultBadRow, ""},
		"a closure with a provision":       {KindClosures, replace(KindClosures, `[]`, `[{}]`), ErrKindValue, ""},
		"a decision that is none":          {KindClosures, replace(KindClosures, "do_not_enter", "maybe"), FaultBadRow, ""},
		"markets that are not sorted":      {KindMarkets, "{\n  \"markets\": [\n    \"US\",\n    \"AU\"\n  ]\n}\n", ErrFileForm, ""},
		"a market that is the unknown one": {KindMarkets, replace(KindMarkets, "AU", "ZZ"), FaultNotACountry, "row 1"},
		"no market":                        {KindMarkets, "{\n  \"markets\": []\n}\n", ErrKindValue, "no row"},
	} {
		if _, err := read[c.kind]([]byte(c.body)); !errors.Is(err, c.want) || !errors.Is(err, ErrKindValue) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v, want %v naming %s", name, err, c.want, c.says)
		}
	}

	// Each contact rule, one that passes and one that does not.
	l := compile(t, testLists())
	try := func(change func(*CrisisResource)) error {
		e := exampleEntry("AU", "en", "25_plus")
		change(&e.Resources[0])
		_, err := l.CheckKind(KindCrisisResources, ProfileTeaching, []CrisisEntry{exampleEntry("AU", "en", "18_24"), e})
		return err
	}
	long := func(n int) string { return strings.Repeat("é", n) }
	for name, c := range map[string]struct {
		change func(*CrisisResource)
		want   error
	}{
		"a name of 80":                    {func(r *CrisisResource) { r.Name = long(80) }, nil},
		"a name of 81":                    {func(r *CrisisResource) { r.Name = long(81) }, FaultTooLong},
		"no name":                         {func(r *CrisisResource) { r.Name = "" }, FaultNoName},
		"a name of digits":                {func(r *CrisisResource) { r.Name = "24 7" }, FaultNoName},
		"a name that shows blank":         {func(r *CrisisResource) { r.Name = "\u3164\u115f\u1160\uffa0" }, FaultNoName},
		"a name that hides a character":   {func(r *CrisisResource) { r.Name = "Example\u200b Line" }, FaultControlCharacter},
		"a name on two lines":             {func(r *CrisisResource) { r.Name = "Example\nLine" }, FaultNotOneLine},
		"a name that is padded":           {func(r *CrisisResource) { r.Name = " Example" }, FaultBadRow},
		"a phone alone":                   {func(r *CrisisResource) { r.Text, r.URL = "", "" }, nil},
		"a phone with every mark":         {func(r *CrisisResource) { r.Phone = "+44 (0)20 555-0100" }, nil},
		"a phone of letters":              {func(r *CrisisResource) { r.Phone = "555 HELP" }, FaultNotAPhone},
		"a phone of one digit":            {func(r *CrisisResource) { r.Phone = "(5)" }, FaultNotAPhone},
		"a plus inside":                   {func(r *CrisisResource) { r.Phone = "55+5" }, FaultNotAPhone},
		"a phone of 31":                   {func(r *CrisisResource) { r.Phone = strings.Repeat("5", 31) }, FaultTooLong},
		"a text line alone":               {func(r *CrisisResource) { r.Phone, r.URL = "", "" }, nil},
		"a text line of marks":            {func(r *CrisisResource) { r.Text = "--" }, FaultNoContact},
		"a web address in the text line":  {func(r *CrisisResource) { r.Text = "WWW.example.org" }, FaultNotAWebAddress},
		"a web address alone":             {func(r *CrisisResource) { r.Phone, r.Text = "", "" }, nil},
		"no contact":                      {func(r *CrisisResource) { r.Phone, r.Text, r.URL = "", "", "" }, FaultNoContact},
		"an address with no path":         {func(r *CrisisResource) { r.URL = "https://example.org" }, nil},
		"a query after the host":          {func(r *CrisisResource) { r.URL = "https://example.org?lang=en" }, nil},
		"a fragment after the host":       {func(r *CrisisResource) { r.URL = "https://example.org#help" }, nil},
		"a percent sign in a query":       {func(r *CrisisResource) { r.URL = "https://example.org?q=a%20b" }, FaultNotAWebAddress},
		"an address without the s":        {func(r *CrisisResource) { r.URL = "http://example.org" }, FaultNotAWebAddress},
		"an address with a port":          {func(r *CrisisResource) { r.URL = "https://example.org:8443/" }, FaultNotAWebAddress},
		"an address with a percent sign":  {func(r *CrisisResource) { r.URL = "https://example.org/a%20b" }, FaultNotAWebAddress},
		"an address with an empty label":  {func(r *CrisisResource) { r.URL = "https://example..org/" }, FaultNotAWebAddress},
		"an address of one label":         {func(r *CrisisResource) { r.URL = "https://localhost/" }, FaultNotAWebAddress},
		"an address that is a number":     {func(r *CrisisResource) { r.URL = "https://10.0.0.1/" }, FaultNotAWebAddress},
		"an address with a user":          {func(r *CrisisResource) { r.URL = "https://a@example.org/" }, FaultNotAWebAddress},
		"an address in capitals":          {func(r *CrisisResource) { r.URL = "https://Example.org/" }, FaultNotAWebAddress},
		"an address of 201 bytes":         {func(r *CrisisResource) { r.URL = "https://example.org/" + strings.Repeat("a", 181) }, FaultTooLong},
		"an hours line of 81":             {func(r *CrisisResource) { r.Hours = long(81) }, FaultTooLong},
		"no hours line":                   {func(r *CrisisResource) { r.Hours = "" }, nil},
		"an hours line of digits":         {func(r *CrisisResource) { r.Hours = "24/7" }, nil},
		"an hours line that shows blank":  {func(r *CrisisResource) { r.Hours = "\u3164\u115f" }, FaultBadRow},
		"no day":                          {func(r *CrisisResource) { r.VerifiedOn = time.Time{} }, FaultNotADay},
		"a day with an hour in it":        {func(r *CrisisResource) { r.VerifiedOn = testDay.Add(time.Hour) }, FaultNotADay},
		"a mark that is Compose's to set": {func(r *CrisisResource) { r.Operator = true }, FaultBadRow},
	} {
		err := try(c.change)
		if c.want == nil {
			if err != nil {
				t.Errorf("%s: %v, want it taken", name, err)
			}
			continue
		}
		var row RowFault
		if !errors.Is(err, c.want) || !errors.Is(err, ErrKindValue) || !errors.As(err, &row) || row.Row != 2 {
			t.Errorf("%s: %v, want %v in row 2", name, err, c.want)
		}
	}
	if got := LowerAddress("HTTPS://Example.ORG/Help"); got != "https://example.org/Help" {
		t.Errorf("an address in capitals becomes %q", got)
	}
	if got := LowerAddress("HTTPS://Example.ORG?Lang=EN"); got != "https://example.org?Lang=EN" {
		t.Errorf("an address with a query after its host becomes %q", got)
	}

	// The rows themselves.
	many := func(n int) []CrisisEntry {
		var out []CrisisEntry
		for i := range n {
			out = append(out, exampleEntry(countries[i], "en", packAgeBands...))
		}
		return out
	}
	six := exampleEntry("AU", "en", "18_24")
	for len(six.Resources) < 6 {
		six.Resources = append(six.Resources, six.Resources[0])
	}
	for name, c := range map[string]struct {
		rows []CrisisEntry
		row  int
		want error
	}{
		"60 rows":                 {many(60), 0, nil},
		"61 rows":                 {many(61), 61, FaultTooManyRows},
		"six services":            {[]CrisisEntry{six}, 1, FaultTooManyRows},
		"a country that is not":   {[]CrisisEntry{exampleEntry("UK", "en", "18_24")}, 1, FaultNotACountry},
		"the unknown country":     {[]CrisisEntry{exampleEntry("ZZ", "en", "18_24")}, 1, FaultNotACountry},
		"a language that is not":  {[]CrisisEntry{exampleEntry("AU", "xx", "18_24")}, 1, FaultNotALanguage},
		"a band that is not":      {[]CrisisEntry{exampleEntry("AU", "en", "13_17")}, 1, FaultBadRow},
		"no band":                 {[]CrisisEntry{exampleEntry("AU", "en")}, 1, FaultBadRow},
		"one key twice":           {[]CrisisEntry{exampleEntry("AU", "en", "18_24"), exampleEntry("AU", "en", packAgeBands...)}, 2, FaultDuplicateRow},
		"no service, no pack row": {[]CrisisEntry{{Country: "AU", Language: "en", AgeBands: packAgeBands}}, 1, FaultNoContact},
		"no service, a pack row":  {[]CrisisEntry{{Country: "US", Language: "en", AgeBands: packAgeBands}}, 0, nil},
	} {
		err := ResourceRows(validPack(), c.rows)
		var row RowFault
		errors.As(err, &row)
		if !errors.Is(err, c.want) || row.Row != c.row {
			t.Errorf("%s: %v, want %v in row %d", name, err, c.want, c.row)
		}
	}
	for name, c := range map[string]struct {
		rows []Jurisdiction
		row  int
		want error
	}{
		"a country":           {[]Jurisdiction{Closure("DE")}, 0, nil},
		"a region":            {[]Jurisdiction{Closure("CA-QC"), Closure("CA")}, 0, nil},
		"no country":          {[]Jurisdiction{Closure("DE"), Closure("UK")}, 2, FaultNotACountry},
		"no region":           {[]Jurisdiction{Closure("US-XX")}, 1, FaultNotARegion},
		"a region not listed": {[]Jurisdiction{Closure("DE-BY")}, 1, FaultNotARegion},
		"a place twice":       {[]Jurisdiction{Closure("DE"), Closure("DE")}, 2, FaultDuplicateRow},
	} {
		_, err := l.CheckKind(KindClosures, ProfileTeaching, c.rows)
		var row RowFault
		errors.As(err, &row)
		if !errors.Is(err, c.want) || row.Row != c.row {
			t.Errorf("%s: %v, want %v in row %d", name, err, c.want, c.row)
		}
	}
	if j := Closure("US-IL"); j.Decision != "do_not_enter" || !reflect.DeepEqual(j.Profiles, packProfiles) {
		t.Errorf("a closure is %+v, want do_not_enter for both profiles", j)
	}
}

func TestAStatementNamesNoService(t *testing.T) {
	l := compile(t, testLists())
	try := func(at int, text string) ([]Finding, error) {
		ss := append(statementSet("de"), statementSet("fr")...)
		ss[5+at].Text = text
		return l.CheckKind(KindCrisisStatements, ProfileWellbeing, ss)
	}
	for at := range statements {
		for name, text := range map[string]string{
			"three digits":                      "Un mot.\nAppelez le 555 maintenant.",
			"three digits of another script":    "Un mot.\nAppelez le ٥٥٥ maintenant.",
			"a web address":                     "Un mot.\nVoyez https://example.org.",
			"a web address without its scheme":  "Un mot.\nVoyez WWW.example.org.",
			"three digits against other letter": "Un mot.\nCode5550x.",
		} {
			found, err := try(at, text)
			if err != nil || len(found) != 1 || found[0].Rule != "CCR-20" || found[0].Label != "fr" || found[0].Line != 2 || found[0].Passage != strings.Split(text, "\n")[1] {
				t.Errorf("statement %d with %s: %+v, %v; want one CCR-20 finding in fr on line 2", at, name, found, err)
			}
		}
		if found, err := try(at, "Quelqu’un est là 24 heures sur 24, 7 jours sur 7."); err != nil || len(found) != 0 {
			t.Errorf("statement %d with two digits: %+v, %v; want it taken", at, found, err)
		}
		for text, want := range map[string]error{
			"":                        FaultStatementsMissing,
			"24 24":                   FaultStatementsMissing,
			"\u3164\u3164":            FaultStatementsMissing,
			"Un mot.\u200b":           FaultControlCharacter,
			"Un mot.\r\nDeux.":        FaultControlCharacter,
			"Un mot. ":                FaultBadRow,
			strings.Repeat("é", 1001): FaultTooLong,
			strings.Repeat("é", 1000): nil,
		} {
			_, err := try(at, text)
			var row RowFault
			if !errors.Is(err, want) || want != nil && (!errors.As(err, &row) || row.Row != 2) {
				t.Errorf("statement %d as %.20q: %v, want %v in row 2", at, text, err, want)
			}
		}
	}

	for name, c := range map[string]struct {
		change func([]PackStatement) []PackStatement
		want   error
	}{
		"four of the five":     {func(ss []PackStatement) []PackStatement { return ss[:4] }, FaultStatementsMissing},
		"one twice":            {func(ss []PackStatement) []PackStatement { ss[1].ID = ss[0].ID; return ss }, FaultStatementsMissing},
		"two languages in one": {func(ss []PackStatement) []PackStatement { ss[3].Locale = "de"; return ss }, FaultStatementsMissing},
		"a region's code":      {func([]PackStatement) []PackStatement { return statementSet("fr-FR") }, FaultNotALanguage},
		"no language":          {func([]PackStatement) []PackStatement { return statementSet("xx") }, FaultNotALanguage},
		"one language twice":   {func(ss []PackStatement) []PackStatement { return append(ss, ss...) }, FaultDuplicateRow},
		"a signature":          {func(ss []PackStatement) []PackStatement { ss[2].Signature = "00"; return ss }, FaultBadRow},
		"21 languages": {func([]PackStatement) []PackStatement {
			var ss []PackStatement
			for _, l := range languages[:21] {
				ss = append(ss, statementSet(l)...)
			}
			return ss
		}, FaultTooManyRows},
	} {
		if _, err := l.CheckKind(KindCrisisStatements, ProfileTeaching, c.change(statementSet("fr"))); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

func TestAnOverlayErrorNamesItsRow(t *testing.T) {
	for name, c := range map[string]struct {
		change   func(*Overlays)
		sentinel error
		table    string
		row      int
		rule     string
		text     string
	}{
		"a service": {func(o *Overlays) {
			o.Resources = append(o.Resources, exampleEntry("US", "en", "25_plus"))
			o.Resources[1].Resources[0].Name = "a LINE"
		},
			ErrOverlayWeakens, OverlayResources, 1, "CCR-19",
			"core: overlay weakens the pack: resources row 1: resource 0 is named as a pack resource under US/en/25_plus"},
		"a statement": {func(o *Overlays) { o.Statements = append(o.Statements, statementSet("en-GB")...) },
			ErrOverlayWeakens, OverlayStatements, 5, "CCR-18",
			`core: overlay weakens the pack: statements row 5: language "en" is covered by the pack's statements`},
		"a closure": {func(o *Overlays) {
			o.Register = []Jurisdiction{{Code: "US-IL", Decision: "enter", Profiles: packProfiles}}
		}, ErrOverlayWeakens, OverlayRegister, 0, "CCR-27",
			"core: overlay weakens the pack: register row 0: enter for US-IL/teaching_profile is more open than the pack's do_not_enter"},
		"a route": {func(o *Overlays) { o.Routing = []RoutingRule{{Route: RouteClear, Model: "none"}} },
			ErrOverlayMalformed, OverlayRouting, 0, "",
			`core: overlay malformed: routing row 0: route "clear" cannot be restricted`},
	} {
		o := cloneOverlays(validOverlays())
		c.change(&o)
		_, err := Compose(validPack(), o)
		var e OverlayError
		if !errors.As(err, &e) || !errors.Is(err, c.sentinel) || e.Table != c.table || e.Row != c.row || e.Rule() != c.rule {
			t.Errorf("%s: %#v, want %v in %s row %d under %q", name, err, c.sentinel, c.table, c.row, c.rule)
		} else if err.Error() != c.text {
			t.Errorf("%s reads %q, want %q", name, err, c.text)
		}
	}
}

func TestTheMarketCoverage(t *testing.T) {
	p := validPack()
	if got := CoveredMarkets(p); !reflect.DeepEqual(got, []string{"US"}) {
		t.Errorf("the pack covers %q, want US alone", got)
	}
	with := func(o Overlays) Pack {
		t.Helper()
		out, err := Compose(p, o)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	both, one := packAgeBands, []string{"25_plus"}
	for name, c := range map[string]struct {
		pack Pack
		at   string
		want []UncoveredError
	}{
		"the pack's market":  {p, "US", nil},
		"nothing for it":     {p, "AU", []UncoveredError{{Country: "AU", AgeBand: "18_24"}}},
		"the unknown one":    {p, CountryUnknown, []UncoveredError{{Country: "ZZ", AgeBand: "18_24"}}},
		"both bands":         {with(Overlays{Resources: []CrisisEntry{exampleEntry("AU", "en", both...)}}), "AU", nil},
		"one band":           {with(Overlays{Resources: []CrisisEntry{exampleEntry("AU", "en", one...)}}), "AU", []UncoveredError{{Country: "AU", AgeBand: "18_24"}}},
		"the other band":     {with(Overlays{Resources: []CrisisEntry{exampleEntry("AU", "en", "18_24")}}), "AU", []UncoveredError{{Country: "AU", AgeBand: "25_plus"}}},
		"a band in each row": {with(Overlays{Resources: []CrisisEntry{exampleEntry("AU", "en", one...), exampleEntry("AU", "en", "18_24")}}), "AU", nil},
		"no statement in it": {with(Overlays{Resources: []CrisisEntry{exampleEntry("FR", "fr", both...)}}), "FR", []UncoveredError{{Country: "FR", AgeBand: "18_24", Language: "fr"}}},
		"the statements too": {with(Overlays{Resources: []CrisisEntry{exampleEntry("FR", "fr", both...)}, Statements: statementSet("fr")}), "FR", nil},
		"no service in it": {Pack{Statements: p.Statements, Resources: []CrisisEntry{{Country: "AU", Language: "en", AgeBands: both}}}, "AU",
			[]UncoveredError{{Country: "AU", AgeBand: "18_24"}}},
	} {
		if got := Uncovered(c.pack, Markets{c.at}); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}
	// Four of the five statements are not a set.
	four := with(Overlays{Resources: []CrisisEntry{exampleEntry("FR", "fr", both...)}, Statements: statementSet("fr")})
	four.Statements = four.Statements[:len(four.Statements)-1]
	if got := Uncovered(four, Markets{"FR"}); len(got) != 1 || got[0].Language != "fr" {
		t.Errorf("with a statement missing: %+v", got)
	}
	if got := Uncovered(p, Markets{"FR", "US", "AU"}); len(got) != 2 || got[0].Country != "FR" || got[1].Country != "AU" || got[0].Rule() != "CCR-19" {
		t.Errorf("three markets: %+v, want FR and AU under CCR-19", got)
	}
}

func TestCheckOverlays(t *testing.T) {
	p := validPack()
	files := func(values map[string]any) map[string][]byte {
		t.Helper()
		out := map[string][]byte{}
		for _, at := range ContentPaths() {
			if v, ok := values[at.Path]; ok {
				body, err := Canonical(at.Kind, v)
				if err != nil {
					t.Fatalf("%s: %v", at.Path, err)
				}
				out[at.Path] = body
			}
		}
		if len(out) != len(values) {
			t.Fatalf("%d files of %d", len(out), len(values))
		}
		return out
	}
	all := map[string]any{
		PathCrisisResources:  []CrisisEntry{exampleEntry("AU", "en", packAgeBands...), exampleEntry("FR", "fr", packAgeBands...)},
		PathCrisisStatements: statementSet("fr"),
		PathClosures:         []Jurisdiction{Closure("US-TX")},
		PathMarkets:          Markets{"AU", "FR", "US"},
	}
	got, err := CheckOverlays(p, files(all))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Resources) != len(p.Resources)+2 || len(got.Statements) != len(p.Statements)+5 || len(got.Register) != len(p.Register)+1 {
		t.Errorf("composed: %d entries, %d statements, %d register rows", len(got.Resources), len(got.Statements), len(got.Register))
	}
	if !got.Resources[len(got.Resources)-1].Resources[0].Operator || !got.Statements[len(got.Statements)-1].Operator || !got.Register[len(got.Register)-1].Operator {
		t.Error("an added row is not marked as the operator's")
	}
	if got, err := CheckOverlays(p, nil); err != nil || !reflect.DeepEqual(got, p) {
		t.Errorf("with no file: %v, want the pack itself", err)
	}

	look := exampleEntry("US", "en", "25_plus")
	look.Resources[0].Name = p.Resources[0].Resources[0].Name
	for name, c := range map[string]struct {
		values map[string]any
		table  string
	}{
		"a pack service named again": {map[string]any{PathCrisisResources: []CrisisEntry{look}}, OverlayResources},
		"a blanked pack entry":       {map[string]any{PathCrisisResources: []CrisisEntry{{Country: "US", Language: "en", AgeBands: packAgeBands}}}, OverlayResources},
		"the pack's language":        {map[string]any{PathCrisisStatements: statementSet("en")}, OverlayStatements},
		"an opened place":            {map[string]any{PathClosures: []Jurisdiction{{Code: "US-IL", Decision: "enter", Profiles: packProfiles}}}, OverlayRegister},
	} {
		got, err := CheckOverlays(p, files(c.values))
		var e OverlayError
		if !errors.Is(err, ErrOverlayWeakens) || !errors.As(err, &e) || e.Table != c.table || !reflect.DeepEqual(got, Pack{}) {
			t.Errorf("%s: %v, want it to weaken the %s and nothing composed", name, err, c.table)
		}
	}
	var u UncoveredError
	if _, err := CheckOverlays(p, files(map[string]any{PathMarkets: Markets{"AU", "US"}})); !errors.As(err, &u) || u.Country != "AU" || u.AgeBand != "18_24" || !strings.Contains(err.Error(), "AU") {
		t.Errorf("a market with no cover: %v, want AU", err)
	}

	// A later pack that has the French statements refuses the operator's.
	later := validPack()
	later.Statements = append(later.Statements, statementSet("fr")...)
	if _, err := CheckOverlays(later, files(all)); !errors.Is(err, ErrOverlayWeakens) {
		t.Errorf("under a pack that covers French: %v, want ErrOverlayWeakens", err)
	}
	// One list the pack refuses adds nothing and hides no other.
	composed, refused, err := ComposeStored(later, files(all))
	if err != nil || len(refused) != 1 || !errors.Is(refused[PathCrisisStatements], ErrOverlayWeakens) || len(composed.Resources) != len(p.Resources)+2 {
		t.Errorf("the stored lists under that pack: %v refused, %v; %d entries", refused, err, len(composed.Resources))
	}
	broken := files(all)
	broken[PathCrisisResources] = []byte("{}\n")
	if _, err := CheckOverlays(p, broken); !errors.Is(err, ErrFileMissingKey) || !strings.Contains(err.Error(), PathCrisisResources) {
		t.Errorf("a file no reader takes: %v, want the missing key and the path", err)
	}
	if _, refused, err := ComposeStored(p, broken); err != nil || !errors.Is(refused[PathCrisisResources], ErrFileMissingKey) {
		t.Errorf("a file no reader takes, read by the console: %v, %v", refused, err)
	}
	broken = map[string][]byte{PathMarkets: []byte("{}\n")}
	if _, err := CheckOverlays(p, broken); !errors.Is(err, ErrFileMissingKey) {
		t.Errorf("a markets file no reader takes: %v", err)
	}
	if _, _, err := ComposeStored(Pack{}, nil); !errors.Is(err, ErrPackTable) {
		t.Errorf("no pack: %v, want ErrPackTable", err)
	}
}
