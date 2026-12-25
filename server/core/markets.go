package core

import (
	"fmt"
	"slices"
	"strings"
)

// The markets kind: the countries an operator serves. The list is closed: a member who
// declares any other country cannot sign up, and with no list stored nobody can.

// KindMarkets is a Markets.
const KindMarkets Kind = "markets"

// FieldMarkets is the markets kind's one field.
const FieldMarkets = "markets"

// Markets is the served countries by their codes. Its order says nothing, so its file holds
// it sorted. No market is no file.
type Markets []string

func marketsValue(value any) (Markets, error) {
	m, ok := value.(Markets)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not the markets", ErrKindValue, value)
	}
	seen := map[string]bool{}
	for i, code := range m {
		if !isCountry(code) {
			return nil, rowFault(i, FaultNotACountry)
		}
		if seen[code] {
			return nil, rowFault(i, FaultDuplicateRow)
		}
		seen[code] = true
	}
	return m, nil
}

// checkMarkets holds each market to the list of countries. Whether the crisis table covers
// it needs the pack, and is Uncovered's.
func checkMarkets(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := marketsValue(value)
	return nil, err
}

type marketsFile struct {
	Markets []string `json:"markets"`
}

func canonicalMarkets(value any) ([]byte, error) {
	m, err := marketsValue(value)
	if err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return nil, noRows(FieldMarkets)
	}
	return canonicalJSON(marketsFile{Markets: slices.Sorted(slices.Values(m))})
}

var marketsForm = fileForm{keys: []string{FieldMarkets}}

// ParseMarkets reads a stored markets file back.
func ParseMarkets(body []byte) (Markets, error) {
	var f marketsFile
	if err := readStrict(marketsForm, body, &f); err != nil {
		return nil, err
	}
	m := Markets(f.Markets)
	if err := ownForm(KindMarkets, m, body); err != nil {
		return nil, err
	}
	return m, nil
}

func readMarkets(_ ContentPath, body []byte) (any, error) { return ParseMarkets(body) }

// SnapshotMarkets is the markets a snapshot's files hold, or none.
func SnapshotMarkets(files map[string][]byte) (Markets, error) {
	body, ok := files[PathMarkets]
	if !ok {
		return nil, nil
	}
	return ParseMarkets(body)
}

// UncoveredError is a served market that the crisis table does not cover: the age band that
// lacks an entry and, when the band has one in a language no full set of statements is
// written in, that language. It is a type of its own so that it is told from what Compose
// refuses.
type UncoveredError struct {
	Country  string
	AgeBand  string
	Language string
}

func (e UncoveredError) Error() string {
	if e.Language != "" {
		return fmt.Sprintf("core: the served market %s is not covered: age band %s has a crisis resource in %q alone, which has no full set of crisis statements", e.Country, e.AgeBand, e.Language)
	}
	return fmt.Sprintf("core: the served market %s is not covered: age band %s has no crisis resource", e.Country, e.AgeBand)
}

// Rule is the requirement an uncovered market is refused under.
func (e UncoveredError) Rule() string { return ruleCrisisResource }

// Uncovered returns each market the composed pack does not cover, in the order given, with
// the first age band that fails. A market is covered when each adult age band has an entry
// that lists a service, in a language that has every statement, the pack's or the operator's.
// An operator's statement counts before it is signed: the gate that serves one reads its
// signature. The country-unknown row covers no market.
func Uncovered(p Pack, markets Markets) []UncoveredError {
	written := statementLanguages(p)
	var out []UncoveredError
	for _, country := range markets {
		for _, band := range packAgeBands {
			covered, lacking := false, ""
			for _, e := range p.Resources {
				if e.Country != country || country == CountryUnknown || len(e.Resources) == 0 || !slices.Contains(e.AgeBands, band) {
					continue
				}
				if written[e.Language] {
					covered = true
				} else if lacking == "" {
					lacking = e.Language
				}
			}
			if !covered {
				out = append(out, UncoveredError{Country: country, AgeBand: band, Language: lacking})
				break
			}
		}
	}
	return out
}

// statementLanguages is every language that has all the statements in one of its locales.
func statementLanguages(p Pack) map[string]bool {
	held := map[string]map[Statement]bool{}
	for _, s := range p.Statements {
		if held[s.Locale] == nil {
			held[s.Locale] = map[Statement]bool{}
		}
		held[s.Locale][s.ID] = true
	}
	out := map[string]bool{}
	for locale, ids := range held {
		if len(ids) == len(statements) {
			language, _, _ := strings.Cut(locale, "-")
			out[language] = true
		}
	}
	return out
}

// CoveredMarkets returns every country the composed pack covers, sorted.
func CoveredMarkets(p Pack) []string {
	var out []string
	for _, e := range p.Resources {
		if isCountry(e.Country) && !slices.Contains(out, e.Country) && len(Uncovered(p, Markets{e.Country})) == 0 {
			out = append(out, e.Country)
		}
	}
	slices.Sort(out)
	return out
}
