package core

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The three overlay files: the operator's crisis resources, crisis statements and closures.
// Each has the JSON shape of the pack's own file, without the key and the signature of a
// statement. A list that is empty has no file. What a list may say against the pack is
// Compose's; what is here is the form of each list by itself, which a save and a stored file
// are both held to.

const (
	// KindCrisisResources is a []CrisisEntry.
	KindCrisisResources Kind = "crisis_resources"
	// KindCrisisStatements is a []PackStatement: for each language the statements in core's
	// own order.
	KindCrisisStatements Kind = "crisis_statements"
	// KindClosures is a []Jurisdiction, each made by Closure.
	KindClosures Kind = "closures"
)

// The overlay kinds' fields.
const (
	FieldCrisisResources  = "crisis_resources"
	FieldCrisisStatements = "crisis_statements"
	FieldClosures         = "closures"
)

// The bounds of the lists.
const (
	MaxResourceRows      = 60
	MaxServices          = 5
	MaxStatementSets     = 20
	maxServiceLine       = 80
	maxServicePhone      = 30
	maxServiceURL        = 200
	maxStatementText     = 1000
	overlayDay           = "2006-01-02"
	minServicePhoneDigit = 2
)

// RowFault is a fault of form in one row of a list, counted from 1.
type RowFault struct {
	Row   int
	Fault ShapeFault
}

func (f RowFault) Error() string { return fmt.Sprintf("row %d: %v", f.Row, f.Fault) }

// Unwrap is the fault itself.
func (f RowFault) Unwrap() error { return f.Fault }

func rowFault(i int, fault error) error {
	var shape ShapeFault
	if !errors.As(fault, &shape) {
		shape = FaultBadRow
	}
	return fmt.Errorf("%w: %w", ErrKindValue, RowFault{Row: i + 1, Fault: shape})
}

func noRows(field string) error {
	return fmt.Errorf("%w: %s holds no row, and a list with none has no file", ErrKindValue, field)
}

// AgeBands returns the adult age bands, in order.
func AgeBands() []string { return slices.Clone(packAgeBands) }

// Statements returns the statements a language needs, in the order they are stored.
func Statements() []Statement { return slices.Clone(statements) }

// lettered reports whether s holds a letter that shows: four letters of the Hangul blocks
// show as blank.
func lettered(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		switch r {
		case '\u115f', '\u1160', '\u3164', '\uffa0':
			return false
		}
		return unicode.IsLetter(r)
	})
}

// webAddress reports whether s holds a web address in any case.
func webAddress(s string) bool {
	low := asciiLower(s)
	return strings.Contains(low, "://") || strings.Contains(low, "www.")
}

// overlayText holds a text of a list to its bound, and to being shown as it was written: no
// hidden character, and no space at its ends, which a save has taken off already.
func overlayText(text string, max int, lines bool) error {
	if err := textShape(text, max, lines); err != nil {
		return err
	}
	if strings.ContainsFunc(text, hidden) {
		return FaultControlCharacter
	}
	if strings.TrimSpace(text) != text {
		return FaultBadRow
	}
	return nil
}

var servicePhoneRE = regexp.MustCompile(`^\+?[0-9 ()-]+$`)

func serviceFault(r CrisisResource) error {
	if err := overlayText(r.Name, maxServiceLine, false); err != nil {
		return err
	}
	if !lettered(r.Name) {
		return FaultNoName
	}
	if err := overlayText(r.Phone, maxServicePhone, false); err != nil {
		return err
	}
	if r.Phone != "" {
		digits := strings.Count(strings.Map(func(c rune) rune {
			if c >= '0' && c <= '9' {
				return 'd'
			}
			return -1
		}, r.Phone), "d")
		if !servicePhoneRE.MatchString(r.Phone) || digits < minServicePhoneDigit {
			return FaultNotAPhone
		}
	}
	if err := overlayText(r.Text, maxServiceLine, false); err != nil {
		return err
	}
	if webAddress(r.Text) {
		return FaultNotAWebAddress
	}
	if r.Text != "" && !lettered(r.Text) && !strings.ContainsFunc(r.Text, unicode.IsDigit) {
		return FaultNoContact
	}
	if err := serviceURL(r.URL); err != nil {
		return err
	}
	if err := overlayText(r.Hours, maxServiceLine, false); err != nil {
		return err
	}
	if r.Hours != "" && !lettered(r.Hours) && !strings.ContainsFunc(r.Hours, unicode.IsDigit) {
		return FaultBadRow // an hours line that shows as blank is a blank line
	}
	if r.Phone == "" && r.Text == "" && r.URL == "" {
		return FaultNoContact
	}
	if !isDate(r.VerifiedOn) {
		return FaultNotADay
	}
	return nil
}

// serviceURL holds a service's address to https, a host name in lower case, and after it a
// path, a query or a fragment of printable ASCII with no percent sign. There is no place in
// it for a port.
func serviceURL(address string) error {
	if address == "" {
		return nil
	}
	if !utf8.ValidString(address) {
		return FaultNotUTF8
	}
	if len(address) > maxServiceURL {
		return FaultTooLong
	}
	rest, ok := strings.CutPrefix(address, "https://")
	if !ok {
		return FaultNotAWebAddress
	}
	name, path := splitHost(rest)
	if host, err := HostName(name); err != nil || host != name {
		return FaultNotAWebAddress
	}
	if strings.ContainsFunc(path, func(c rune) bool { return c < '!' || c > '~' || c == '%' }) {
		return FaultNotAWebAddress
	}
	return nil
}

// LowerAddress lower-cases a web address's scheme and host, which are read without case, and
// leaves what follows the host as it was typed.
func LowerAddress(address string) string {
	scheme, rest, ok := strings.Cut(address, "://")
	if !ok {
		return address
	}
	name, path := splitHost(rest)
	return asciiLower(scheme) + "://" + asciiLower(name) + path
}

// splitHost cuts what follows a web address's scheme into the host and the rest: the path, a
// query or a fragment, whichever begins first. A query may follow the host with no slash
// between them.
func splitHost(rest string) (name, after string) {
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		return rest[:i], rest[i:]
	}
	return rest, ""
}

// resourceRows holds the crisis resources to their form, row by row in the order given and
// within a row in the form's order. blank says whether a row with no service in it is let
// through, for Compose to answer.
func resourceRows(entries []CrisisEntry, blank func(CrisisEntry) bool) error {
	seen := map[string]bool{}
	for i, e := range entries {
		switch {
		case i >= MaxResourceRows:
			return rowFault(i, FaultTooManyRows)
		case !isCountry(e.Country):
			return rowFault(i, FaultNotACountry)
		case !isLanguage(e.Language):
			return rowFault(i, FaultNotALanguage)
		case !sortedSubset(e.AgeBands, packAgeBands):
			return rowFault(i, FaultBadRow)
		}
		for _, k := range resourceKeys(e) {
			if seen[k] {
				return rowFault(i, FaultDuplicateRow)
			}
			seen[k] = true
		}
		if len(e.Resources) > MaxServices {
			return rowFault(i, FaultTooManyRows)
		}
		if len(e.Resources) == 0 && !blank(e) {
			return rowFault(i, FaultNoContact)
		}
		for _, r := range e.Resources {
			if r.Operator {
				return rowFault(i, FaultBadRow) // the mark is Compose's to set
			}
			if err := serviceFault(r); err != nil {
				return rowFault(i, err)
			}
		}
	}
	return nil
}

// ResourceRows holds an operator's crisis resources to their form beside the pack. A row
// with no service in it passes when the pack holds its country, its language and one of its
// age bands, so that Compose refuses it as the blanked pack entry it is.
func ResourceRows(p Pack, entries []CrisisEntry) error {
	held := map[string]bool{}
	for _, e := range p.Resources {
		for _, k := range resourceKeys(e) {
			held[k] = true
		}
	}
	return resourceRows(entries, func(e CrisisEntry) bool {
		return slices.ContainsFunc(resourceKeys(e), func(k string) bool { return held[k] })
	})
}

func resourcesValue(value any) ([]CrisisEntry, error) {
	entries, ok := value.([]CrisisEntry)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a list of crisis resources", ErrKindValue, value)
	}
	return entries, resourceRows(entries, func(CrisisEntry) bool { return true })
}

func checkResourceFile(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := resourcesValue(value)
	return nil, err
}

type resourceFile struct {
	Entries []resourceFileRow `json:"entries"`
}

type resourceFileRow struct {
	Country   string            `json:"country"`
	Language  string            `json:"language"`
	AgeBands  []string          `json:"age_bands"`
	Resources []resourceFileOne `json:"resources"`
}

type resourceFileOne struct {
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Text       string `json:"text"`
	URL        string `json:"url"`
	Hours      string `json:"hours"`
	VerifiedOn string `json:"verified_on"`
}

func canonicalResources(value any) ([]byte, error) {
	entries, err := resourcesValue(value)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, noRows(FieldCrisisResources)
	}
	var f resourceFile
	for _, e := range entries {
		row := resourceFileRow{Country: e.Country, Language: e.Language, AgeBands: e.AgeBands, Resources: []resourceFileOne{}}
		for _, r := range e.Resources {
			row.Resources = append(row.Resources, resourceFileOne{
				Name: r.Name, Phone: r.Phone, Text: r.Text, URL: r.URL, Hours: r.Hours, VerifiedOn: r.VerifiedOn.Format(overlayDay),
			})
		}
		f.Entries = append(f.Entries, row)
	}
	return canonicalJSON(f)
}

var resourceForm = fileForm{
	keys: []string{"entries"},
	rows: map[string]fileForm{"entries": {
		keys: []string{"country", "language", "age_bands", "resources"},
		rows: map[string]fileForm{"resources": {keys: []string{"name", "phone", "text", "url", "hours", "verified_on"}}},
	}},
}

// OverlayDay is a day written YYYY-MM-DD, or the zero time for anything else, which the
// form refuses in its own row.
func OverlayDay(text string) time.Time {
	day, err := time.Parse(overlayDay, text)
	if err != nil {
		return time.Time{}
	}
	return day
}

// ParseCrisisResources reads a stored crisis resources file back.
func ParseCrisisResources(body []byte) ([]CrisisEntry, error) {
	var f resourceFile
	if err := readStrict(resourceForm, body, &f); err != nil {
		return nil, err
	}
	var entries []CrisisEntry
	for _, row := range f.Entries {
		e := CrisisEntry{Country: row.Country, Language: row.Language, AgeBands: row.AgeBands}
		for _, r := range row.Resources {
			e.Resources = append(e.Resources, CrisisResource{
				Name: r.Name, Phone: r.Phone, Text: r.Text, URL: r.URL, Hours: r.Hours, VerifiedOn: OverlayDay(r.VerifiedOn),
			})
		}
		entries = append(entries, e)
	}
	if err := ownForm(KindCrisisResources, entries, body); err != nil {
		return nil, err
	}
	return entries, nil
}

func readResourceFile(_ ContentPath, body []byte) (any, error) { return ParseCrisisResources(body) }

// statementsValue holds the statements to their form: for each language every one of core's
// statements, in core's order, under the bare language code. A fault's row is the language's.
func statementsValue(value any) ([]PackStatement, error) {
	ss, ok := value.([]PackStatement)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a list of crisis statements", ErrKindValue, value)
	}
	seen := map[string]bool{}
	for i, s := range ss {
		set, at := i/len(statements), i%len(statements)
		if set >= MaxStatementSets {
			return nil, rowFault(set, FaultTooManyRows)
		}
		if at == 0 {
			if !isLanguage(s.Locale) {
				return nil, rowFault(set, FaultNotALanguage)
			}
			if seen[s.Locale] {
				return nil, rowFault(set, FaultDuplicateRow)
			}
			seen[s.Locale] = true
			if len(ss) < i+len(statements) {
				return nil, rowFault(set, FaultStatementsMissing)
			}
		}
		if s.ID != statements[at] || s.Locale != ss[i-at].Locale {
			return nil, rowFault(set, FaultStatementsMissing)
		}
		if err := textShape(s.Text, maxStatementText, true); err != nil {
			return nil, rowFault(set, err)
		}
		if !lettered(s.Text) {
			return nil, rowFault(set, FaultStatementsMissing)
		}
		if err := overlayText(s.Text, maxStatementText, true); err != nil {
			return nil, rowFault(set, err)
		}
		if s.Revision < 1 || s.KeyID != "" || s.Signature != "" || s.Operator {
			return nil, rowFault(set, FaultBadRow)
		}
	}
	return ss, nil
}

// checkStatementFile finds, in each statement, a number or a web address. One text is given in
// every country and where the country is not known, so neither has a place in it: a crisis
// service is named by the resource table alone. Three digits in a row are a number, in the
// digits of any script.
func checkStatementFile(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	ss, err := statementsValue(value)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, s := range ss {
		for n, line := range strings.Split(s.Text, "\n") {
			term := ""
			switch {
			case webAddress(line):
				term = "a web address"
			case digitRun(line) >= 3:
				term = "a number of three digits or more"
			default:
				continue
			}
			out = append(out, Finding{Rule: ruleNoService, Term: term, Passage: line, Line: n + 1, Label: s.Locale})
		}
	}
	return out, nil
}

// digitRun is the length of the longest run of digits in s.
func digitRun(s string) int {
	longest, run := 0, 0
	for _, c := range s {
		if unicode.IsDigit(c) {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

type statementFile struct {
	Statements []statementFileRow `json:"statements"`
}

type statementFileRow struct {
	ID       Statement `json:"id"`
	Locale   string    `json:"locale"`
	Revision int       `json:"revision"`
	Text     string    `json:"text"`
}

func canonicalStatements(value any) ([]byte, error) {
	ss, err := statementsValue(value)
	if err != nil {
		return nil, err
	}
	if len(ss) == 0 {
		return nil, noRows(FieldCrisisStatements)
	}
	var f statementFile
	for _, s := range ss {
		f.Statements = append(f.Statements, statementFileRow{ID: s.ID, Locale: s.Locale, Revision: s.Revision, Text: s.Text})
	}
	return canonicalJSON(f)
}

var statementForm = fileForm{
	keys: []string{"statements"},
	rows: map[string]fileForm{"statements": {keys: []string{"id", "locale", "revision", "text"}}},
}

// ParseCrisisStatements reads a stored crisis statements file back.
func ParseCrisisStatements(body []byte) ([]PackStatement, error) {
	var f statementFile
	if err := readStrict(statementForm, body, &f); err != nil {
		return nil, err
	}
	var ss []PackStatement
	for _, s := range f.Statements {
		ss = append(ss, PackStatement{ID: s.ID, Locale: s.Locale, Revision: s.Revision, Text: s.Text})
	}
	if err := ownForm(KindCrisisStatements, ss, body); err != nil {
		return nil, err
	}
	return ss, nil
}

func readStatementFile(_ ContentPath, body []byte) (any, error) { return ParseCrisisStatements(body) }

// Closure is an operator's decision not to enter a place: a country, or one of the regions
// this build knows. It holds for both profiles, so that a change of profile opens nothing,
// and it carries no condition and cites no provision.
func Closure(code string) Jurisdiction {
	return Jurisdiction{Code: code, Decision: "do_not_enter", Profiles: slices.Clone(packProfiles)}
}

// closuresValue holds the closures to their form. The decision is read as one of the pack's
// three and left to Compose, which refuses any but the closing one as what it is.
func closuresValue(value any) ([]Jurisdiction, error) {
	rows, ok := value.([]Jurisdiction)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a list of closures", ErrKindValue, value)
	}
	seen := map[string]bool{}
	for i, j := range rows {
		switch {
		case !isCountry(j.Code) && !strings.Contains(j.Code, "-"):
			return nil, rowFault(i, FaultNotACountry)
		case !isCountry(j.Code) && !isRegion(j.Code):
			return nil, rowFault(i, FaultNotARegion)
		case seen[j.Code]:
			return nil, rowFault(i, FaultDuplicateRow)
		case !packDecisions[j.Decision] || !slices.Equal(j.Profiles, packProfiles) || j.Conditions != "" || len(j.Provisions) != 0 || j.Operator:
			return nil, rowFault(i, FaultBadRow)
		}
		seen[j.Code] = true
	}
	return rows, nil
}

func checkClosures(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := closuresValue(value)
	return nil, err
}

type closureFile struct {
	Entries []closureFileRow `json:"entries"`
}

type closureFileRow struct {
	Code       string     `json:"code"`
	Decision   string     `json:"decision"`
	Profiles   []string   `json:"profiles"`
	Conditions string     `json:"conditions"`
	Provisions []struct{} `json:"provisions"`
}

func canonicalClosures(value any) ([]byte, error) {
	rows, err := closuresValue(value)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, noRows(FieldClosures)
	}
	var f closureFile
	for _, j := range rows {
		f.Entries = append(f.Entries, closureFileRow{
			Code: j.Code, Decision: j.Decision, Profiles: j.Profiles, Conditions: j.Conditions, Provisions: []struct{}{},
		})
	}
	return canonicalJSON(f)
}

var closureForm = fileForm{
	keys: []string{"entries"},
	rows: map[string]fileForm{"entries": {keys: []string{"code", "decision", "profiles", "conditions", "provisions"}}},
}

// ParseClosures reads a stored closures file back.
func ParseClosures(body []byte) ([]Jurisdiction, error) {
	var f closureFile
	if err := readStrict(closureForm, body, &f); err != nil {
		return nil, err
	}
	var rows []Jurisdiction
	for _, r := range f.Entries {
		rows = append(rows, Jurisdiction{Code: r.Code, Decision: r.Decision, Profiles: r.Profiles, Conditions: r.Conditions})
	}
	if err := ownForm(KindClosures, rows, body); err != nil {
		return nil, err
	}
	return rows, nil
}

func readClosures(_ ContentPath, body []byte) (any, error) { return ParseClosures(body) }

// overlayFiles is how each stored list joins the overlays.
var overlayFiles = []struct {
	path string
	add  func(o *Overlays, body []byte) error
}{
	{PathCrisisResources, func(o *Overlays, body []byte) (err error) { o.Resources, err = ParseCrisisResources(body); return }},
	{PathCrisisStatements, func(o *Overlays, body []byte) (err error) { o.Statements, err = ParseCrisisStatements(body); return }},
	{PathClosures, func(o *Overlays, body []byte) (err error) { o.Register, err = ParseClosures(body); return }},
}

// CheckOverlays composes the verified pack with the three lists a snapshot's files hold and
// holds every market they serve to the coverage rule. It returns the composed pack. It is
// what a publish, a start and CI ask of a snapshot: the first fault is its answer, a file no
// reader takes as ErrKindValue, a list the pack refuses as an OverlayError, and a market with
// no cover as an UncoveredError.
func CheckOverlays(p Pack, files map[string][]byte) (Pack, error) {
	var o Overlays
	for _, f := range overlayFiles {
		body, ok := files[f.path]
		if !ok {
			continue
		}
		if err := f.add(&o, body); err != nil {
			return Pack{}, fmt.Errorf("%s: %w", f.path, err)
		}
	}
	markets, err := SnapshotMarkets(files)
	if err != nil {
		return Pack{}, fmt.Errorf("%s: %w", PathMarkets, err)
	}
	composed, err := Compose(p, o)
	if err != nil {
		return Pack{}, err
	}
	if uncovered := Uncovered(composed, markets); len(uncovered) > 0 {
		return Pack{}, uncovered[0]
	}
	return composed, nil
}

// ComposeStored composes the pack with each stored list that composes with it by itself. A
// list that does not, or that does not read, adds nothing and is named by its path in
// refused with the reason. A save and the console read the stored lists this way, so that one
// list a later pack refuses does not stand in the way of mending another. The error is the
// pack's own.
func ComposeStored(p Pack, files map[string][]byte) (composed Pack, refused map[string]error, err error) {
	if err := CheckPack(p); err != nil {
		return Pack{}, nil, err
	}
	var o Overlays
	refused = map[string]error{}
	for _, f := range overlayFiles {
		body, ok := files[f.path]
		if !ok {
			continue
		}
		var alone Overlays
		err := f.add(&alone, body)
		if err == nil {
			_, err = Compose(p, alone)
		}
		if err != nil {
			refused[f.path] = err
			continue
		}
		if err := f.add(&o, body); err != nil {
			return Pack{}, nil, err
		}
	}
	composed, err = Compose(p, o)
	return composed, refused, err
}

// MarketRows, StatementRows and ClosureRows hold a list to its form, as its kind's check
// does, and need neither the lists nor the pack. A fault is a RowFault.
func MarketRows(m Markets) error { _, err := marketsValue(m); return err }

// StatementRows is MarketRows for the crisis statements. A row is one language's five.
func StatementRows(ss []PackStatement) error { _, err := statementsValue(ss); return err }

// ClosureRows is MarketRows for the closures.
func ClosureRows(rows []Jurisdiction) error { _, err := closuresValue(rows); return err }
