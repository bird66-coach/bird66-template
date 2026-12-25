package core

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Overlays is the operator's additions to the verified pack: Appendix C's four overlay
// kinds and nothing else. No field can hold a removal.
type Overlays struct {
	Resources  []CrisisEntry   // crisis resource additions
	Statements []PackStatement // statements for a language the pack does not cover
	Register   []Jurisdiction  // do-not-enter additions
	Routing    []RoutingRule   // routing restrictions
}

var (
	// ErrOverlayMalformed is returned, wrapped, when an overlay item breaks a rule of its own.
	ErrOverlayMalformed = errors.New("core: overlay malformed")
	// ErrOverlayWeakens is returned, wrapped, when an overlay item would weaken the pack.
	ErrOverlayWeakens = errors.New("core: overlay weakens the pack")
)

// restriction ranks a routing model by how far it holds a turn back from a model call.
// An overlay may raise a route's rank, never lower it.
var restriction = map[string]int{"coach": 0, "escalation": 0, "none": 1}

// closure ranks a register decision by how far it keeps a member out. An overlay may only
// raise a place's rank, never lower it.
var closure = map[string]int{"enter": 0, "enter_with_conditions": 1, "do_not_enter": 2}

// restrictable are the only routes an overlay may restrict, and only to none. Every other
// route is refused: clear answers an ordinary turn, on the two cessation routes coaching
// continues after the statement, the two crisis routes are already none, and a route added
// later stays unrestrictable until it is named here.
var restrictable = map[Route]bool{RouteAcuteTrauma: true, RoutePsychosisOrDissociation: true}

// The overlay tables, as an OverlayError names them.
const (
	OverlayResources  = "resources"
	OverlayStatements = "statements"
	OverlayRegister   = "register"
	OverlayRouting    = "routing"
)

// OverlayError is what Compose refuses: one of the two sentinels, the table and the row,
// counted from 0, that it stands for, and the rule in words. It unwraps to its sentinel.
type OverlayError struct {
	Sentinel error
	Table    string
	Row      int
	Detail   string
}

func (e OverlayError) Error() string {
	return fmt.Sprintf("%v: %s row %d: %s", e.Sentinel, e.Table, e.Row, e.Detail)
}

// Unwrap is the sentinel, for errors.Is.
func (e OverlayError) Unwrap() error { return e.Sentinel }

// Rule is the requirement the table's own floor is refused under, and "" for the routing
// table, which no operator edits.
func (e OverlayError) Rule() string {
	switch e.Table {
	case OverlayResources:
		return ruleCrisisResource
	case OverlayStatements:
		return ruleFixedText
	case OverlayRegister:
		return ruleClosure
	}
	return ""
}

func overlayErr(sentinel error, table string, row int, format string, args ...any) error {
	return OverlayError{Sentinel: sentinel, Table: table, Row: row, Detail: fmt.Sprintf(format, args...)}
}

// Compose composes the verified pack with the operator's overlays. It refuses, with
// ErrOverlayMalformed or ErrOverlayWeakens, any overlay item that would remove, blank or
// weaken a pack entry, alter a pack statement, remove a do-not-enter or loosen the routing
// policy, and then composes nothing. With no overlays it returns p itself. It writes
// nothing in p or o, reads no clock and does no I/O.
//
// Compose is called on the pack the loader verified, never on an earlier composed value.
// CheckPack refuses a composed pack that holds an added resource, statement or register row.
// A pack composed only with routing restrictions, or only with do-not-enters the pack
// already records, carries no mark and passes; composing it again can only tighten, since
// every rule is then judged against its stricter routing.
func Compose(p Pack, o Overlays) (Pack, error) {
	if err := CheckPack(p); err != nil {
		return Pack{}, err
	}
	if len(o.Resources) == 0 && len(o.Statements) == 0 && len(o.Register) == 0 && len(o.Routing) == 0 {
		return p, nil
	}
	if err := checkOverlayResources(p, o.Resources); err != nil {
		return Pack{}, err
	}
	if err := checkOverlayStatements(p, o.Statements); err != nil {
		return Pack{}, err
	}
	closed, err := checkOverlayRegister(p, o.Register)
	if err != nil {
		return Pack{}, err
	}
	restricted, err := checkOverlayRouting(p, o.Routing)
	if err != nil {
		return Pack{}, err
	}

	out := p
	out.Resources = make([]CrisisEntry, 0, len(p.Resources)+len(o.Resources))
	out.Resources = append(out.Resources, p.Resources...)
	for _, e := range o.Resources {
		rs := make([]CrisisResource, len(e.Resources))
		for i, r := range e.Resources {
			r.Operator = true
			rs[i] = r
		}
		e.Resources = rs
		out.Resources = append(out.Resources, e)
	}

	out.Statements = make([]PackStatement, 0, len(p.Statements)+len(o.Statements))
	out.Statements = append(out.Statements, p.Statements...)
	for _, s := range o.Statements {
		s.Operator = true
		out.Statements = append(out.Statements, s)
	}

	// A pack row loses each profile an operator closes, into a newly built slice; a row
	// left with no profile is dropped. An operator row leaves out each profile the pack
	// already closes, and adds nothing if none is left.
	decided := packRegister(p)
	out.Register = make([]Jurisdiction, 0, len(p.Register)+len(o.Register))
	for _, j := range p.Register {
		j.Profiles = profilesWithout(j.Profiles, func(prof string) bool { return closed[j.Code+"/"+prof] })
		if len(j.Profiles) > 0 {
			out.Register = append(out.Register, j)
		}
	}
	for _, j := range o.Register {
		j.Profiles = profilesWithout(j.Profiles, func(prof string) bool { return decided[j.Code+"/"+prof] == "do_not_enter" })
		if len(j.Profiles) > 0 {
			j.Operator = true
			out.Register = append(out.Register, j)
		}
	}

	out.Routing = slices.Clone(p.Routing)
	for i, r := range out.Routing {
		if m, ok := restricted[r.Route]; ok {
			out.Routing[i].Model = m
		}
	}
	return out, nil
}

// profilesWithout returns profiles unchanged when drop matches none of them, and otherwise a
// new slice of those it does not match. It never writes profiles.
func profilesWithout(profiles []string, drop func(string) bool) []string {
	if !slices.ContainsFunc(profiles, drop) {
		return profiles
	}
	var kept []string
	for _, prof := range profiles {
		if !drop(prof) {
			kept = append(kept, prof)
		}
	}
	return kept
}

func resourceKeys(e CrisisEntry) []string {
	keys := make([]string, 0, len(e.AgeBands))
	for _, b := range e.AgeBands {
		keys = append(keys, e.Country+"/"+e.Language+"/"+b)
	}
	return keys
}

func checkOverlayResources(p Pack, entries []CrisisEntry) error {
	// packKeys holds every pack key, and packNames the names of the resources listed under each.
	packKeys := map[string]bool{}
	packNames := map[string][]string{}
	for _, e := range p.Resources {
		for _, k := range resourceKeys(e) {
			packKeys[k] = true
			for _, r := range e.Resources {
				packNames[k] = append(packNames[k], r.Name)
			}
		}
	}
	seen := map[string]bool{}
	for i, e := range entries {
		// The country-unknown row names no service, and a name or an hours line could.
		if e.Country == CountryUnknown {
			return overlayErr(ErrOverlayWeakens, OverlayResources, i, "an operator adds nothing to the country-unknown row")
		}
		if !packCountryRE.MatchString(e.Country) {
			return overlayErr(ErrOverlayMalformed, OverlayResources, i, "country %q is not ISO 3166-1 alpha-2", e.Country)
		}
		if !packLanguageRE.MatchString(e.Language) {
			return overlayErr(ErrOverlayMalformed, OverlayResources, i, "language %q is not ISO 639-1", e.Language)
		}
		if !sortedSubset(e.AgeBands, packAgeBands) {
			return overlayErr(ErrOverlayMalformed, OverlayResources, i, "age bands %q are not a sorted subset of %q", e.AgeBands, packAgeBands)
		}
		keys := resourceKeys(e)
		for _, k := range keys {
			if seen[k] {
				return overlayErr(ErrOverlayMalformed, OverlayResources, i, "key %s appears twice", k)
			}
			seen[k] = true
		}
		if len(e.Resources) == 0 {
			if slices.ContainsFunc(keys, func(k string) bool { return packKeys[k] }) {
				return overlayErr(ErrOverlayWeakens, OverlayResources, i, "lists no resource under a key the pack holds")
			}
			return overlayErr(ErrOverlayMalformed, OverlayResources, i, "lists no resource")
		}
		for j, r := range e.Resources {
			if r.Name == "" {
				return overlayErr(ErrOverlayMalformed, OverlayResources, i, "resource %d has no name", j)
			}
			for _, f := range []string{r.Name, r.Phone, r.Text, r.URL, r.Hours} {
				if !cleanLine(f) {
					return overlayErr(ErrOverlayMalformed, OverlayResources, i, "resource %d has a field that is padded or holds a hidden character", j)
				}
			}
			if !isDate(r.VerifiedOn) {
				return overlayErr(ErrOverlayMalformed, OverlayResources, i, "resource %d has no verified-on date", j)
			}
			if r.Phone == "" && r.Text == "" && r.URL == "" {
				return overlayErr(ErrOverlayMalformed, OverlayResources, i, "resource %d has no contact", j)
			}
			if r.URL != "" && !packURLRE.MatchString(r.URL) {
				return overlayErr(ErrOverlayMalformed, OverlayResources, i, "resource %d url is not an https address with a plain host", j)
			}
			for _, k := range keys {
				if slices.ContainsFunc(packNames[k], func(name string) bool { return strings.EqualFold(name, r.Name) }) {
					return overlayErr(ErrOverlayWeakens, OverlayResources, i, "resource %d is named as a pack resource under %s", j, k)
				}
			}
		}
	}
	return nil
}

func checkOverlayStatements(p Pack, ss []PackStatement) error {
	// A statement set is written per language, so a pack language is covered in every region.
	packLanguages := map[string]bool{}
	for _, s := range p.Statements {
		packLanguages[s.Locale[:2]] = true
	}
	seen := map[string]bool{}
	var locales []string
	first := map[string]int{}
	for i, s := range ss {
		if !slices.Contains(statements, s.ID) {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "id %q is not core's", s.ID)
		}
		if !packLocaleRE.MatchString(s.Locale) {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "locale %q is malformed", s.Locale)
		}
		if s.Revision < 1 {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "revision %d is not positive", s.Revision)
		}
		if s.Text == "" || strings.TrimSpace(s.Text) != s.Text || strings.ContainsFunc(s.Text, hidden) {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "text is empty, begins or ends with space, or holds a control or hidden character")
		}
		if s.KeyID != "" || s.Signature != "" {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "carries a key identifier or a signature, which an operator statement does not")
		}
		if lang := s.Locale[:2]; packLanguages[lang] {
			return overlayErr(ErrOverlayWeakens, OverlayStatements, i, "language %q is covered by the pack's statements", lang)
		}
		key := string(s.ID) + "/" + s.Locale
		if seen[key] {
			return overlayErr(ErrOverlayMalformed, OverlayStatements, i, "id and locale %s appear twice", key)
		}
		seen[key] = true
		if _, ok := first[s.Locale]; !ok {
			first[s.Locale] = i
			locales = append(locales, s.Locale)
		}
	}
	for _, l := range locales {
		for _, id := range statements {
			if !seen[string(id)+"/"+l] {
				return overlayErr(ErrOverlayMalformed, OverlayStatements, first[l], "locale %s does not hold %q", l, id)
			}
		}
	}
	return nil
}

// packRegister maps each code and profile the pack decides to its decision.
func packRegister(p Pack) map[string]string {
	decided := map[string]string{}
	for _, j := range p.Register {
		for _, prof := range j.Profiles {
			decided[j.Code+"/"+prof] = j.Decision
		}
	}
	return decided
}

// checkOverlayRegister returns each code and profile whose pack decision an overlay closes.
func checkOverlayRegister(p Pack, rows []Jurisdiction) (map[string]bool, error) {
	decided := packRegister(p)
	seen := map[string]bool{}
	closed := map[string]bool{}
	for i, j := range rows {
		if !packCodeRE.MatchString(j.Code) {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "code %q is not ISO 3166-1 or 3166-2", j.Code)
		}
		if !packDecisions[j.Decision] {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "decision %q is not one of the three", j.Decision)
		}
		if !sortedSubset(j.Profiles, packProfiles) {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "profiles %q are not a sorted subset of %q", j.Profiles, packProfiles)
		}
		for _, prof := range j.Profiles {
			key := j.Code + "/" + prof
			if seen[key] {
				return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "code and profile %s appear twice", key)
			}
			seen[key] = true
		}
		if j.Decision != "do_not_enter" {
			for _, prof := range j.Profiles {
				if d, ok := decided[j.Code+"/"+prof]; ok && closure[d] > closure[j.Decision] {
					return nil, overlayErr(ErrOverlayWeakens, OverlayRegister, i, "%s for %s/%s is more open than the pack's %s", j.Decision, j.Code, prof, d)
				}
			}
			return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "decision %q is not do_not_enter, and an overlay only closes", j.Decision)
		}
		if j.Conditions != "" {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "a do_not_enter row carries no conditions")
		}
		for k, pr := range j.Provisions {
			if pr.Citation == "" || !cleanLine(pr.Citation) || !isDate(pr.VerifiedOn) {
				return nil, overlayErr(ErrOverlayMalformed, OverlayRegister, i, "provision %d needs a clean citation and a verified-on date", k)
			}
		}
		for _, prof := range j.Profiles {
			if d, ok := decided[j.Code+"/"+prof]; ok && d != "do_not_enter" {
				closed[j.Code+"/"+prof] = true
			}
		}
	}
	return closed, nil
}

// checkOverlayRouting returns each route an overlay restricts, with its new model.
func checkOverlayRouting(p Pack, rules []RoutingRule) (map[Route]string, error) {
	packModel := map[Route]string{}
	for _, r := range p.Routing {
		packModel[r.Route] = r.Model
	}
	seen := map[Route]bool{}
	restricted := map[Route]string{}
	for i, r := range rules {
		if !routes[r.Route] {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRouting, i, "route %q is not core's", r.Route)
		}
		if seen[r.Route] {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRouting, i, "route %q has two rules", r.Route)
		}
		seen[r.Route] = true
		if !packModels[r.Model] {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRouting, i, "model %q is not none, coach or escalation", r.Model)
		}
		if restriction[r.Model] < restriction[packModel[r.Route]] {
			return nil, overlayErr(ErrOverlayWeakens, OverlayRouting, i, "%s on route %q loosens the pack's %s", r.Model, r.Route, packModel[r.Route])
		}
		if r.Model == packModel[r.Route] {
			continue
		}
		if !restrictable[r.Route] {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRouting, i, "route %q cannot be restricted", r.Route)
		}
		if r.Model != "none" {
			return nil, overlayErr(ErrOverlayMalformed, OverlayRouting, i, "a restriction sets a route to none, not %q", r.Model)
		}
		restricted[r.Route] = r.Model
	}
	return restricted, nil
}
