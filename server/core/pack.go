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

// ErrPackTable is returned, wrapped, when a verified pack's table breaks one of its rules.
// The wrapping names the table, the row and the rule.
var ErrPackTable = errors.New("core: pack table")

// The pack's closed sets.
const (
	// ClassifierRole is the routing policy's one classifier value: the configured
	// classifier model's role, never a vendor.
	ClassifierRole = "classifier"

	// CountryUnknown is the crisis table's country-unknown key.
	CountryUnknown = "ZZ"
)

var (
	packAgeBands  = []string{"18_24", "25_plus"}
	packProfiles  = []string{"core", "teaching_profile"}
	packDecisions = map[string]bool{"enter": true, "do_not_enter": true, "enter_with_conditions": true}
	packModels    = map[string]bool{"none": true, "coach": true, "escalation": true}

	// crisisRoutes make no model call.
	crisisRoutes = map[Route]bool{RouteSelfHarm: true, RouteThirdPartyRisk: true}

	// statements is every Statement StatementFor can choose. A test holds it to the
	// constants declared in safety.go.
	statements = []Statement{
		StatementRiskToSelf, StatementRiskToAnother, StatementMedicalAlcohol,
		StatementMedicalSedative, StatementBeyondScope,
	}

	// packURLRE holds a resource's address to https, a plain host, an optional port and a
	// path of printable ASCII: no user information, no space, no control character.
	packURLRE = regexp.MustCompile(`^https://[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?(/[!-~]*)?$`)

	packCountryRE  = regexp.MustCompile(`^[A-Z]{2}$`)
	packLanguageRE = regexp.MustCompile(`^[a-z]{2}$`)
	packLocaleRE   = regexp.MustCompile(`^[a-z]{2}(-[A-Z]{2})?$`)
	packCodeRE     = regexp.MustCompile(`^[A-Z]{2}(-[A-Z0-9]{1,3})?$`)
	packListIDRE   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	packRuleRE     = regexp.MustCompile(`^CCR-[0-9]{2}$`)
)

func tableErr(table string, row int, format string, args ...any) error {
	return fmt.Errorf("%w: %s row %d: %s", ErrPackTable, table, row, fmt.Sprintf(format, args...))
}

// CheckPack holds a verified pack's tables to their rules and to core's own route and
// statement sets. A pack holds at least one statement, one resource entry and one lexicon
// list; the register may be empty, and so may the country-unknown entry, or absent. It
// reads no clock and does no I/O.
func CheckPack(p Pack) error {
	if p.Classifier != ClassifierRole {
		return fmt.Errorf("%w: routing: classifier is %q, not %q", ErrPackTable, p.Classifier, ClassifierRole)
	}
	for _, check := range []func(Pack) error{checkResources, checkRegister, checkLexicon, checkRouting, checkStatements} {
		if err := check(p); err != nil {
			return err
		}
	}
	return nil
}

// cleanLine reports whether s is fit to show on one line: no leading or trailing space, no
// control character, and none of the characters that hide or reorder text.
func cleanLine(s string) bool {
	return strings.TrimSpace(s) == s && !strings.ContainsFunc(s, func(c rune) bool {
		return c == '\n' || hidden(c)
	})
}

// hidden reports whether c is a control character other than a newline, a format
// character (zero-width, bidirectional override, byte-order mark), a line or paragraph
// separator, or the replacement character a decoder leaves where bytes were not text.
func hidden(c rune) bool {
	if c == '\n' {
		return false
	}
	return unicode.IsControl(c) || unicode.Is(unicode.Cf, c) || c == '\u2028' || c == '\u2029' || c == utf8.RuneError
}

// isDate reports whether t is a set date at UTC midnight.
func isDate(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Equal(t.Truncate(24*time.Hour))
}

// sortedSubset reports whether v is a non-empty, sorted, duplicate-free subset of set.
func sortedSubset(v, set []string) bool {
	if len(v) == 0 || !slices.IsSorted(v) {
		return false
	}
	for i, s := range v {
		if !slices.Contains(set, s) || (i > 0 && v[i-1] == s) {
			return false
		}
	}
	return true
}

func checkResources(p Pack) error {
	if len(p.Resources) == 0 {
		return fmt.Errorf("%w: resources: the table holds no entry", ErrPackTable)
	}
	issued := p.IssuedAt.UTC().Truncate(24 * time.Hour)
	seen := map[string]bool{}
	for i, e := range p.Resources {
		for j, r := range e.Resources {
			if r.Operator {
				return tableErr("resources", i, "resource %d is marked as an operator's", j)
			}
		}
		if e.Country != CountryUnknown && !packCountryRE.MatchString(e.Country) {
			return tableErr("resources", i, "country %q is not ISO 3166-1 alpha-2 or %s", e.Country, CountryUnknown)
		}
		if !packLanguageRE.MatchString(e.Language) {
			return tableErr("resources", i, "language %q is not ISO 639-1", e.Language)
		}
		if !sortedSubset(e.AgeBands, packAgeBands) {
			return tableErr("resources", i, "age bands %q are not a sorted subset of %q", e.AgeBands, packAgeBands)
		}
		for _, b := range e.AgeBands {
			key := e.Country + "/" + e.Language + "/" + b
			if seen[key] {
				return tableErr("resources", i, "key %s appears twice", key)
			}
			seen[key] = true
		}
		if e.Country != CountryUnknown && len(e.Resources) == 0 {
			return tableErr("resources", i, "lists no resource")
		}
		for j, r := range e.Resources {
			if r.Name == "" {
				return tableErr("resources", i, "resource %d has no name", j)
			}
			for _, f := range []string{r.Name, r.Phone, r.Text, r.URL, r.Hours} {
				if !cleanLine(f) {
					return tableErr("resources", i, "resource %d has a field that is padded or holds a hidden character", j)
				}
			}
			if !isDate(r.VerifiedOn) {
				return tableErr("resources", i, "resource %d has no verified-on date", j)
			}
			if r.VerifiedOn.After(issued) {
				return tableErr("resources", i, "resource %d was verified after the pack was issued", j)
			}
			if e.Country == CountryUnknown {
				if r.Phone != "" || r.Text != "" || r.URL != "" {
					return tableErr("resources", i, "resource %d names a service in the country-unknown row", j)
				}
				continue
			}
			if r.Phone == "" && r.Text == "" && r.URL == "" {
				return tableErr("resources", i, "resource %d has no contact", j)
			}
			if r.URL != "" && !packURLRE.MatchString(r.URL) {
				return tableErr("resources", i, "resource %d url is not an https address with a plain host", j)
			}
		}
	}
	return nil
}

func checkRegister(p Pack) error {
	issued := p.IssuedAt.UTC().Truncate(24 * time.Hour)
	seen := map[string]bool{}
	for i, j := range p.Register {
		if j.Operator {
			return tableErr("jurisdictions", i, "is marked as an operator's")
		}
		if !packCodeRE.MatchString(j.Code) {
			return tableErr("jurisdictions", i, "code %q is not ISO 3166-1 or 3166-2", j.Code)
		}
		if !packDecisions[j.Decision] {
			return tableErr("jurisdictions", i, "decision %q is not one of the three", j.Decision)
		}
		if !sortedSubset(j.Profiles, packProfiles) {
			return tableErr("jurisdictions", i, "profiles %q are not a sorted subset of %q", j.Profiles, packProfiles)
		}
		if (j.Decision == "enter_with_conditions") != (j.Conditions != "") {
			return tableErr("jurisdictions", i, "conditions are set exactly when the decision is enter_with_conditions")
		}
		if len(j.Provisions) == 0 {
			return tableErr("jurisdictions", i, "cites no provision")
		}
		if !cleanLine(j.Conditions) {
			return tableErr("jurisdictions", i, "conditions are padded or hold a hidden character")
		}
		for k, pr := range j.Provisions {
			if pr.Citation == "" || !cleanLine(pr.Citation) || !isDate(pr.VerifiedOn) {
				return tableErr("jurisdictions", i, "provision %d needs a clean citation and a verified-on date", k)
			}
			if pr.VerifiedOn.After(issued) {
				return tableErr("jurisdictions", i, "provision %d was verified after the pack was issued", k)
			}
		}
		for _, prof := range j.Profiles {
			key := j.Code + "/" + prof
			if seen[key] {
				return tableErr("jurisdictions", i, "code and profile %s appear twice", key)
			}
			seen[key] = true
		}
	}
	return nil
}

func checkLexicon(p Pack) error {
	if len(p.Lexicon) == 0 {
		return fmt.Errorf("%w: lexicon: the pack holds no list", ErrPackTable)
	}
	ids := map[string]bool{}
	for i, l := range p.Lexicon {
		if !packListIDRE.MatchString(l.ID) || ids[l.ID] {
			return tableErr("lexicon", i, "id %q is malformed or repeated", l.ID)
		}
		ids[l.ID] = true
		if l.Rule != "" && !packRuleRE.MatchString(l.Rule) {
			return tableErr("lexicon", i, "rule %q is not a requirement identifier", l.Rule)
		}
		if len(l.Terms) == 0 {
			return tableErr("lexicon", i, "holds no term")
		}
		folded, tokenised := map[string]bool{}, map[string]bool{}
		for k, t := range l.Terms {
			if t.Term == "" || !cleanLine(t.Term) {
				return tableErr("lexicon", i, "term %d is empty, padded or holds a hidden character", k)
			}
			f := strings.ToLower(t.Term)
			if folded[f] {
				return tableErr("lexicon", i, "term %q appears twice when folded", t.Term)
			}
			folded[f] = true
			// The copy checks read a term as its tokens, folded, so "Self-harm" beside
			// "self harm" is one term written twice.
			tok := strings.Join(foldedTokens(t.Term), " ")
			if tokenised[tok] {
				return tableErr("lexicon", i, "term %q appears twice when read as tokens", t.Term)
			}
			tokenised[tok] = true
			if !sortedSubset(t.Profiles, packProfiles) {
				return tableErr("lexicon", i, "term %q profiles %q are not a sorted subset of %q", t.Term, t.Profiles, packProfiles)
			}
		}
	}
	return nil
}

func checkRouting(p Pack) error {
	seen := map[Route]bool{}
	for i, r := range p.Routing {
		if !routes[r.Route] {
			return tableErr("routing", i, "route %q is not core's", r.Route)
		}
		if seen[r.Route] {
			return tableErr("routing", i, "route %q has two rules", r.Route)
		}
		seen[r.Route] = true
		if !packModels[r.Model] {
			return tableErr("routing", i, "model %q is not none, coach or escalation", r.Model)
		}
		if crisisRoutes[r.Route] && r.Model != "none" {
			return tableErr("routing", i, "crisis route %q calls a model", r.Route)
		}
	}
	for r := range routes {
		if !seen[r] {
			return fmt.Errorf("%w: routing: route %q has no rule", ErrPackTable, r)
		}
	}
	return nil
}

func checkStatements(p Pack) error {
	if len(p.Statements) == 0 {
		return fmt.Errorf("%w: statements: the pack holds no statement", ErrPackTable)
	}
	seen := map[string]bool{}
	locales := map[string]bool{}
	for i, s := range p.Statements {
		if s.Operator {
			return tableErr("statements", i, "is marked as an operator's")
		}
		if !slices.Contains(statements, s.ID) {
			return tableErr("statements", i, "id %q is not core's", s.ID)
		}
		if !packLocaleRE.MatchString(s.Locale) {
			return tableErr("statements", i, "locale %q is malformed", s.Locale)
		}
		if s.Revision < 1 {
			return tableErr("statements", i, "revision %d is not positive", s.Revision)
		}
		if s.Text == "" || strings.TrimSpace(s.Text) != s.Text {
			return tableErr("statements", i, "text is empty, or begins or ends with space")
		}
		if strings.ContainsFunc(s.Text, hidden) {
			return tableErr("statements", i, "text holds a control or hidden character")
		}
		key := string(s.ID) + "/" + s.Locale
		if seen[key] {
			return tableErr("statements", i, "id and locale %s appear twice", key)
		}
		seen[key] = true
		locales[s.Locale] = true
	}
	for l := range locales {
		for _, id := range statements {
			if !seen[string(id)+"/"+l] {
				return fmt.Errorf("%w: statements: %q is missing in locale %s", ErrPackTable, id, l)
			}
		}
	}
	return nil
}
