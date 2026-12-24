package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"mentor.example/server/core"
)

// The Markets and safety tab's nine fields (Story 3.8): the served markets, the crisis
// additions and the closures, two limits and three options. Each is a field of the one write
// path. What is here beside their forms is what the verified pack is asked about a list, and
// the rule that every served market is covered.

// Service is one crisis service, as the operator writes it. VerifiedOn is the day its own
// page was read, as YYYY-MM-DD.
type Service struct {
	Name       string `json:"name"`
	Phone      string `json:"phone"`
	Text       string `json:"text"`
	URL        string `json:"url"`
	Hours      string `json:"hours"`
	VerifiedOn string `json:"verified_on"`
}

// ResourceRow is the services for one country, one language and the age bands named.
type ResourceRow struct {
	Country  string    `json:"country"`
	Language string    `json:"language"`
	AgeBands []string  `json:"age_bands"`
	Services []Service `json:"services"`
}

// StatementSet is one language's five crisis statements.
type StatementSet struct {
	Language        string `json:"language"`
	RiskToSelf      string `json:"risk_to_self"`
	RiskToAnother   string `json:"risk_to_another"`
	MedicalAlcohol  string `json:"medical_alcohol"`
	MedicalSedative string `json:"medical_sedative"`
	BeyondScope     string `json:"beyond_scope"`
}

// text is the set's place for a statement, or nil for one this build does not know.
func (s *StatementSet) text(id core.Statement) *string {
	switch id {
	case core.StatementRiskToSelf:
		return &s.RiskToSelf
	case core.StatementRiskToAnother:
		return &s.RiskToAnother
	case core.StatementMedicalAlcohol:
		return &s.MedicalAlcohol
	case core.StatementMedicalSedative:
		return &s.MedicalSedative
	case core.StatementBeyondScope:
		return &s.BeyondScope
	}
	return nil
}

// ClosureRow is a place the operator does not enter. There is no decision in it: a row
// closes, and that is all a row can do.
type ClosureRow struct {
	Code string `json:"code"`
}

// maxDigits is the longest whole number that is read as one.
const maxDigits = 9

var safetyFields = []field{
	{
		name: core.FieldMarkets, kind: core.KindMarkets, takes: takesMarkets, checks: []string{core.CheckShape, core.CheckCoverage},
		shape: func(c Change, _ desk) (func(*values), error) {
			m := core.Markets(slices.Clone(c.Markets))
			return func(v *values) { v.markets = m }, core.MarketRows(m)
		},
		value: func(v values) any { return unlessEmpty(v.markets) },
	},
	limitField(core.FieldBreakPrompt, func(l *core.Limits, n int) error { l.BreakPromptMinutes = n; return nil }),
	limitField(core.FieldSpendCeiling, func(l *core.Limits, n int) error {
		if n < core.MinSpendCeilingUSD || n > core.MaxSpendCeilingUSD {
			return core.FaultOutOfRange // no rule of the floor is broken, so it is no finding
		}
		l.SpendCeilingUSD = n
		return nil
	}),
	optionField(core.FieldNoDecisionTurn, nil),
	optionField(core.FieldNoDormant, nil),
	optionField(core.FieldApprovalWords, func(v values) bool { return !v.options.PermitsApprovalWords() }),
	{
		name: core.FieldCrisisResources, kind: core.KindCrisisResources, takes: takesResources,
		checks: []string{core.CheckShape, core.CheckKeyShapes, core.CheckCompose, core.CheckCoverage},
		shape: func(c Change, d desk) (func(*values), error) {
			entries := entriesOf(c.Resources, d.now)
			return func(v *values) { v.resources = entries }, core.ResourceRows(d.pack, entries)
		},
		value:   func(v values) any { return unlessEmpty(v.resources) },
		overlay: func(v values) core.Overlays { return core.Overlays{Resources: v.resources} },
		texts: func(c Change) (out []part) {
			for i, row := range c.Resources {
				for _, s := range row.Services {
					for _, text := range []string{s.Name, s.Phone, s.Text, s.URL, s.Hours} {
						out = append(out, part{core.FieldCrisisResources, strconv.Itoa(i + 1), text})
					}
				}
			}
			return out
		},
	},
	{
		name: core.FieldCrisisStatements, kind: core.KindCrisisStatements, takes: takesStatements,
		checks: []string{core.CheckShape, core.CheckKeyShapes, core.CheckCompose, core.CheckCoverage},
		shape: func(c Change, _ desk) (func(*values), error) {
			written := statementsOf(c.Statements)
			return func(v *values) { v.statements = revised(v.statements, written) }, core.StatementRows(written)
		},
		value:   func(v values) any { return unlessEmpty(v.statements) },
		overlay: func(v values) core.Overlays { return core.Overlays{Statements: v.statements} },
		texts: func(c Change) (out []part) {
			for _, s := range statementsOf(c.Statements) {
				out = append(out, part{core.FieldCrisisStatements, s.Locale, s.Text})
			}
			return out
		},
	},
	{
		name: core.FieldClosures, kind: core.KindClosures, takes: takesClosures, checks: []string{core.CheckShape, core.CheckCompose},
		shape: func(c Change, _ desk) (func(*values), error) {
			rows := make([]core.Jurisdiction, 0, len(c.Closures))
			for _, r := range c.Closures {
				rows = append(rows, core.Closure(r.Code))
			}
			return func(v *values) { v.closures = rows }, core.ClosureRows(rows)
		},
		value:   func(v values) any { return unlessEmpty(v.closures) },
		overlay: func(v values) core.Overlays { return core.Overlays{Register: v.closures} },
	},
}

// unlessEmpty is a list as its kind's value, or nil for a list with no row, which has no file.
func unlessEmpty[S ~[]E, E any](list S) any {
	if len(list) == 0 {
		return nil
	}
	return list
}

// limitField is one of the two limits. They share a file, which always holds both.
func limitField(name string, set func(*core.Limits, int) error) field {
	return field{
		name: name, kind: core.KindLimits, checks: []string{core.CheckShape},
		shape: func(c Change, _ desk) (func(*values), error) {
			n, err := wholeNumber(c.Text)
			if err != nil {
				return nil, err
			}
			var probe core.Limits
			return func(v *values) { _ = set(&v.limits, n) }, set(&probe, n)
		},
		value: limitsInForce, force: limitsInForce,
	}
}

func limitsInForce(v values) any { return v.limits }

// optionField is one of the three options that can be set.
func optionField(name string, rechecks func(values) bool) field {
	return field{
		name: name, kind: core.KindOptions, checks: []string{core.CheckShape}, option: true, rechecks: rechecks,
		shape: func(c Change, _ desk) (func(*values), error) {
			_, err := core.DefaultOptions().With(name, c.Text)
			return func(v *values) {
				if set, err := v.options.With(name, c.Text); err == nil {
					v.options = set
				}
			}, err
		},
		value: optionsInForce, force: optionsInForce,
	}
}

func optionsInForce(v values) any { return v.options }

// wholeNumber reads digits and nothing else: no sign, no space, no point.
func wholeNumber(text string) (int, error) {
	if text == "" || strings.Trim(text, "0123456789") != "" {
		return 0, core.FaultNotAWholeNumber
	}
	if len(text) > maxDigits {
		return 0, core.FaultTooLong
	}
	return strconv.Atoi(text)
}

// entriesOf is the operator's rows as the pack's own type. The ends of each line are trimmed,
// and an address's scheme and host lower-cased, as a domain's are. A day that is none, or that
// has begun nowhere yet, is the zero time, which the form refuses in its own row.
func entriesOf(rows []ResourceRow, now time.Time) []core.CrisisEntry {
	latest := now.UTC().Add(earliestZone)
	out := make([]core.CrisisEntry, 0, len(rows))
	for _, row := range rows {
		e := core.CrisisEntry{Country: row.Country, Language: row.Language, AgeBands: slices.Sorted(slices.Values(row.AgeBands))}
		for _, s := range row.Services {
			day := core.OverlayDay(s.VerifiedOn)
			if day.After(latest) {
				day = time.Time{}
			}
			e.Resources = append(e.Resources, core.CrisisResource{
				Name: strings.TrimSpace(s.Name), Phone: strings.TrimSpace(s.Phone), Text: strings.TrimSpace(s.Text),
				URL: core.LowerAddress(strings.TrimSpace(s.URL)), Hours: strings.TrimSpace(s.Hours), VerifiedOn: day,
			})
		}
		out = append(out, e)
	}
	return out
}

// statementsOf is the operator's sets as the pack's own type, each at its first revision.
func statementsOf(sets []StatementSet) []core.PackStatement {
	out := make([]core.PackStatement, 0, len(sets)*len(core.Statements()))
	for _, set := range sets {
		for _, id := range core.Statements() {
			text := ""
			if at := set.text(id); at != nil {
				text = strings.TrimSpace(*at)
			}
			out = append(out, core.PackStatement{ID: id, Locale: set.Language, Revision: 1, Text: text})
		}
	}
	return out
}

// revised gives each statement its revision: the stored one's while its text is the same, one
// more when the text changed, and the first for a statement that was not there.
func revised(stored, written []core.PackStatement) []core.PackStatement {
	out := slices.Clone(written)
	for i, s := range out {
		for _, was := range stored {
			if was.ID != s.ID || was.Locale != s.Locale {
				continue
			}
			out[i].Revision = was.Revision
			if was.Text != s.Text {
				out[i].Revision++
			}
		}
	}
	return out
}

// lists reads the three stored lists. One that does not read is left empty: nothing this
// build stores is such a list, the console says that it adds nothing, and a save replaces it.
func (v *values) lists(files map[string][]byte) {
	if body, ok := files[core.PathCrisisResources]; ok {
		v.resources, _ = core.ParseCrisisResources(body)
	}
	if body, ok := files[core.PathCrisisStatements]; ok {
		v.statements, _ = core.ParseCrisisStatements(body)
	}
	if body, ok := files[core.PathClosures]; ok {
		v.closures, _ = core.ParseClosures(body)
	}
}

// invalid is a fault of form as this package answers it, or nil for an error that is none. A
// fault that names no field is the field's own.
func invalid(field string, err error) *Invalid {
	var named *Invalid
	if errors.As(err, &named) {
		if named.Field == "" {
			named.Field = field
		}
		return named
	}
	var fault core.ShapeFault
	if !errors.As(err, &fault) {
		return nil
	}
	var row core.RowFault
	errors.As(err, &row)
	return &Invalid{Field: field, Reason: string(fault), Row: row.Row}
}

// composes asks the pack about the changed list, and about it alone. A later pack can refuse
// a stored service and a stored statement at once, and if one save were refused for the
// other's fault, neither could be mended.
func composes(f field, pack core.Pack, held values) error {
	if f.overlay == nil {
		return nil
	}
	o := f.overlay(held)
	_, err := core.Compose(pack, o)
	var refused core.OverlayError
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &refused):
		return failed("compose")
	case errors.Is(err, core.ErrOverlayWeakens):
		return refusal([]Finding{overlayFinding(refused, o)}, maxFindings)
	}
	// The form has passed, so this is a rule of the pack's that the form does not know.
	row := refused.Row
	if refused.Table == core.OverlayStatements {
		row /= len(core.Statements())
	}
	return &Invalid{Field: f.name, Reason: string(core.FaultBadRow), Row: row + 1}
}

// overlayFinding is an overlay the pack refuses, as a passage of the operator's own: the row
// as it was written, labelled by its number, or for a statement by its language.
func overlayFinding(refused core.OverlayError, o core.Overlays) Finding {
	c := core.Finding{Rule: refused.Rule(), Label: strconv.Itoa(refused.Row + 1)}
	switch at := refused.Row; refused.Table {
	case core.OverlayResources:
		c.Field = core.FieldCrisisResources
		if at < len(o.Resources) {
			e := o.Resources[at]
			var names []string
			for _, r := range e.Resources {
				names = append(names, r.Name)
			}
			c.Passage = strings.TrimSpace(e.Country + " " + e.Language + " " + strings.Join(e.AgeBands, " ") + ": " + strings.Join(names, ", "))
		}
	case core.OverlayStatements:
		c.Field = core.FieldCrisisStatements
		if at < len(o.Statements) {
			c.Label, c.Passage = o.Statements[at].Locale, o.Statements[at].Text
		}
	case core.OverlayRegister:
		c.Field = core.FieldClosures
		if at < len(o.Register) {
			c.Passage = o.Register[at].Code + ": " + o.Register[at].Decision
		}
	}
	return finding(c)
}

// uncoveredFinding is a served market with no cover, in the field that was saved.
func uncoveredFinding(field string, u core.UncoveredError) Finding {
	return finding(core.Finding{Field: field, Label: u.Country, Passage: u.Country, Rule: u.Rule()})
}

// composedFinding is what composing a whole snapshot refused, as a save would have said it. A
// fault that is no refusal of a rule is none.
func composedFinding(err error, files map[string][]byte) (Finding, bool) {
	var uncovered core.UncoveredError
	if errors.As(err, &uncovered) {
		return uncoveredFinding(core.FieldMarkets, uncovered), true
	}
	var refused core.OverlayError
	if !errors.As(err, &refused) || !errors.Is(err, core.ErrOverlayWeakens) {
		return Finding{}, false
	}
	var v values
	v.lists(files)
	return overlayFinding(refused, core.Overlays{Resources: v.resources, Statements: v.statements, Register: v.closures}), true
}

// covers holds the served markets to the coverage rule. A save of the markets answers for
// every market in the list. A save of another list answers only for a market it leaves
// uncovered that was covered before, so that a market a later pack uncovered does not stand
// in the way of the save that covers it again. The composed table is the pack, the changed
// list, and each other stored list that composes with the pack by itself.
func covers(f field, pack core.Pack, stored map[string][]byte, held values) error {
	after := maps.Clone(stored)
	paths, table := f.paths(held)
	for _, path := range paths {
		delete(after, path)
	}
	if value := f.value(held); value != nil {
		written, err := f.file(value, paths[0], table)
		if err != nil {
			return failed("canonical form")
		}
		after[written.Path] = written.Body
	}
	now, _, err := core.ComposeStored(pack, after)
	if err != nil {
		return failed("compose")
	}
	uncovered := core.Uncovered(now, held.markets)
	if f.name != core.FieldMarkets {
		then, _, err := core.ComposeStored(pack, stored)
		if err != nil {
			return failed("compose")
		}
		for _, before := range core.Uncovered(then, held.markets) {
			uncovered = slices.DeleteFunc(uncovered, func(u core.UncoveredError) bool { return u.Country == before.Country })
		}
	}
	var found []Finding
	for _, u := range uncovered {
		found = append(found, uncoveredFinding(f.name, u))
	}
	if len(found) > 0 {
		return refusal(found, maxFindings)
	}
	return nil
}

// Market is a served market, and what stands in the way of a member there. Lacks is the age
// band with no cover, and Language the language that has a service and no statements.
type Market struct {
	Country  string
	Covered  bool
	Lacks    string
	Language string
	Closed   bool // the operator or the pack also closes the country, and the closure wins
}

// Statements is a language's statements as the tab shows them. NeedsKey is that they are the
// operator's and not signed yet, so no member is served them.
type Statements struct {
	StatementSet
	NeedsKey bool
}

// Closed is a place that is closed. AlreadyClosed is an operator's row the pack closes too
// for the profile in force; the row keeps the place closed if the profile changes.
type Closed struct {
	Code          string
	AlreadyClosed bool
	Profiles      []string
	Citations     []string
}

// Option is one row of the option table. Field is empty for an option that is fixed.
type Option struct {
	ID      string
	Field   string
	Value   string
	Default string
	Words   []string
	Reason  string
}

// FloorItem is something no operator can change, with its reason.
type FloorItem struct{ ID, Reason string }

// RefusedList is a stored list the pack this instance holds does not take.
type RefusedList struct{ Field, Detail string }

// Number is a whole number with its bounds and its default.
type Number struct{ Value, Least, Most, Default int }

// Safety is what the Markets and safety tab shows: the head draft's values beside the pack's
// rows, and what its forms need to know. RevisionID is empty while nothing is stored.
type Safety struct {
	RevisionID string

	Markets []Market
	Covered []string // every country that can be served now, sorted
	Lacking []Market // every other country that has a row, and what it lacks

	Resources      []ResourceRow
	PackResources  []ResourceRow
	Statements     []Statements
	PackStatements []StatementSet
	Closures       []Closed
	PackClosures   []Closed

	BreakPrompt  Number // minutes
	SpendCeiling Number // US dollars a UTC day

	Options       []Option
	ApprovalWords []string // the words the approval option is about, from the pack's list
	Floor         []FloorItem
	Refused       []RefusedList

	Countries []string
	Languages []string
	Regions   []string
	AgeBands  []string
}

// Safety reads the head draft beside the pack.
func (w *Writer) Safety(ctx context.Context) (Safety, error) {
	pack := w.pack()
	if pack == nil {
		return Safety{}, ErrChecksUnavailable
	}
	head, v, err := w.head(ctx)
	if err != nil {
		return Safety{}, err
	}
	composed, refused, err := core.ComposeStored(*pack, head.Bodies)
	if err != nil {
		return Safety{}, failed("compose")
	}
	limits := core.DefaultLimits()
	s := Safety{
		RevisionID: head.RevisionID,
		Covered:    core.CoveredMarkets(composed),
		Resources:  rowsOf(v.resources), PackResources: rowsOf(pack.Resources),
		PackStatements: setsOf(pack.Statements),
		BreakPrompt:    Number{v.limits.BreakPromptMinutes, core.MinBreakPromptMinutes, core.MaxBreakPromptMinutes, limits.BreakPromptMinutes},
		SpendCeiling:   Number{v.limits.SpendCeilingUSD, core.MinSpendCeilingUSD, core.MaxSpendCeilingUSD, limits.SpendCeilingUSD},
		Countries:      core.Countries(), Languages: core.Languages(), Regions: core.Regions(), AgeBands: core.AgeBands(),
	}
	profile := string(v.checkedUnder())
	closes := func(register []core.Jurisdiction, code string) bool {
		return slices.ContainsFunc(register, func(j core.Jurisdiction) bool {
			return j.Code == code && j.Decision == core.Closure(code).Decision && slices.Contains(j.Profiles, profile)
		})
	}
	market := func(country string) Market {
		m := Market{Country: country, Covered: true, Closed: closes(composed.Register, country)}
		if u := core.Uncovered(composed, core.Markets{country}); len(u) > 0 {
			m.Covered, m.Lacks, m.Language = false, u[0].AgeBand, u[0].Language
		}
		return m
	}
	for _, country := range v.markets {
		s.Markets = append(s.Markets, market(country))
	}
	seen := map[string]bool{core.CountryUnknown: true}
	for _, e := range composed.Resources {
		if m := market(e.Country); !seen[e.Country] && !m.Covered {
			s.Lacking = append(s.Lacking, m)
		}
		seen[e.Country] = true
	}
	for _, set := range setsOf(v.statements) {
		s.Statements = append(s.Statements, Statements{set, slices.ContainsFunc(composed.Statements, func(p core.PackStatement) bool {
			return p.Locale == set.Language && p.Operator && p.Signature == ""
		})})
	}
	for _, j := range v.closures {
		s.Closures = append(s.Closures, Closed{Code: j.Code, Profiles: j.Profiles, AlreadyClosed: closes(pack.Register, j.Code)})
	}
	for _, j := range pack.Register {
		if j.Decision != core.Closure(j.Code).Decision {
			continue
		}
		c := Closed{Code: j.Code, Profiles: j.Profiles}
		for _, p := range j.Provisions {
			c.Citations = append(c.Citations, p.Citation)
		}
		s.PackClosures = append(s.PackClosures, c)
	}
	for _, o := range core.OptionTable() {
		s.Options = append(s.Options, Option{ID: o.ID, Field: o.Field, Value: o.Value(v.options), Default: o.Default, Words: o.Words, Reason: o.Reason})
	}
	for _, l := range pack.Lexicon {
		if l.OperatorOption {
			for _, t := range l.Terms {
				s.ApprovalWords = append(s.ApprovalWords, t.Term)
			}
		}
	}
	for _, item := range core.FloorItems() {
		s.Floor = append(s.Floor, FloorItem{ID: item.ID, Reason: item.Reason})
	}
	for _, p := range core.ContentPaths() {
		if err, ok := refused[p.Path]; ok {
			s.Refused = append(s.Refused, RefusedList{Field: p.Field, Detail: refusedDetail(err)})
		}
	}
	return s, nil
}

// refusedDetail is why a stored list adds nothing, in the words of the rule it breaks. The
// operator reads their own row in them; they are shown and never logged.
func refusedDetail(err error) string {
	var refused core.OverlayError
	if errors.As(err, &refused) {
		row := refused.Row + 1
		if refused.Table == core.OverlayStatements {
			row = refused.Row/len(core.Statements()) + 1
		}
		return fmt.Sprintf("row %d: %s", row, refused.Detail)
	}
	return "the stored list does not read"
}

func rowsOf(entries []core.CrisisEntry) []ResourceRow {
	var out []ResourceRow
	for _, e := range entries {
		row := ResourceRow{Country: e.Country, Language: e.Language, AgeBands: e.AgeBands}
		for _, r := range e.Resources {
			row.Services = append(row.Services, Service{
				Name: r.Name, Phone: r.Phone, Text: r.Text, URL: r.URL, Hours: r.Hours, VerifiedOn: r.VerifiedOn.Format(time.DateOnly),
			})
		}
		out = append(out, row)
	}
	return out
}

// setsOf gathers statements by their locale, in the order each locale first appears.
func setsOf(ss []core.PackStatement) []StatementSet {
	var out []StatementSet
	for _, s := range ss {
		i := slices.IndexFunc(out, func(set StatementSet) bool { return set.Language == s.Locale })
		if i < 0 {
			i, out = len(out), append(out, StatementSet{Language: s.Locale})
		}
		if at := out[i].text(s.ID); at != nil {
			*at = s.Text
		}
	}
	return out
}

// DraftCeiling is the head draft's spend ceiling in whole US dollars a UTC day, or the
// default while none is stored.
func (w *Writer) DraftCeiling(ctx context.Context) (int, error) {
	_, v, err := w.head(ctx)
	return v.limits.SpendCeilingUSD, err
}
