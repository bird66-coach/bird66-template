package main

// The pattern rules (Story 2.10, decision 3).
//
// The seed list holds phrases of at least eight letters and digits, as salted hashes.
// It cannot hold the archived legal policy's bracketed tag, which is shorter, or a form
// that matches many rule numbers at once. These rules can: each is a plain pattern,
// compiled here from a literal in this file and never read from a file, and each carries
// nothing of the archived material but a bracket, a word and a boundary.
//
// Every pattern is compiled on its own, never joined into one alternation, where a
// case-insensitive flag would leak into the case-sensitive rules. Each is written so its
// own source text does not match it, and no file in this directory holds a hit
// (TestThePatternsDoNotMatchThemselves).
//
// A hit names the path, the line and the rule, and never prints the matched text. The
// allow-list does not apply to a pattern hit.
//
// On every run, before it reads the tree, each rule is run over its own sample, built
// from fragments so this file never holds it, and the run stops with exit 2 unless each
// hits.

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// patternRule is one entry: a fixed identifier, the rule it belongs to (1, 2 or 3), its
// pattern, whether it reads only the workflow files, and its run-time sample.
type patternRule struct {
	id            string
	rule          int
	rx            *regexp.Regexp
	workflowsOnly bool
	sample        func() string
}

// patternRules are the three rules: 1, the archived policy's bracketed tag; 2, its
// three-letter short name, case-sensitive; 3, Story 1.6's workflow-comment rule, one
// entry per label of its aid list, in the workflow files only.
var patternRules = []patternRule{
	{"tag", 1, regexp.MustCompile(`\[LEG[A]L\b`), false,
		func() string { return "a comment cites [" + "LEG" + "AL D-" + "02] here" }},
	// Rule 2 is bounded on the left by hand, not by \b: a `\b` is satisfied by an
	// underscore or a letter, so the short name joined to an identifier tail (`_v2`,
	// `v2`) would pass; on the right it is bounded by nothing. The group marks the name
	// itself, and the hit's line is counted from it.
	{"short-name", 2, regexp.MustCompile(`(?:^|[^A-Za-z0-9])(L[P]G)`), false,
		func() string { return "the " + "L" + "PG v2 says" }},
	{"workflow-constitutio" + "n", 3, regexp.MustCompile(`(?i)\bconstitutio[n]\b`), true,
		func() string { return "# per the " + "constitu" + "tion" }},
	{"workflow-section-sign", 3, regexp.MustCompile(`\x{00A7}`), true,
		func() string { return "# see " + "\xc2\xa7" + "4" }},
	{"workflow-rule-id", 3, regexp.MustCompile(`\b[RSMTXEFCG]-\d{2}\b`), true,
		func() string { return "# rule " + "R" + "-13 holds" }},
	{"workflow-tk", 3, regexp.MustCompile(`\bT[K]-A\b`), true,
		func() string { return "# the " + "T" + "K-A item" }},
	{"workflow-v01", 3, regexp.MustCompile(`\bV-0[1]\b`), true,
		func() string { return "# check " + "V" + "-01 first" }},
	{"workflow-h3", 3, regexp.MustCompile(`\[H[3]\]`), true,
		func() string { return "# marked " + "[H" + "3]" }},
	{"workflow-appendix", 3, regexp.MustCompile(`(?i)\bappendi[x] d\b`), true,
		func() string { return "# from " + "Appen" + "dix D" }},
	{"workflow-amendment", 3, regexp.MustCompile(`(?i)\bamendment [bc]\b`), true,
		func() string { return "# under " + "amend" + "ment b" }},
}

// workflowFile reports whether a path is a workflow file, which rule 3 reads. The suffix
// is read in any case, so `.YML` is not a way past the rule.
func workflowFile(path string) bool {
	if !strings.HasPrefix(path, ".github/workflows/") {
		return false
	}
	lower := strings.ToLower(path)
	return strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")
}

// isWorkflowFile is workflowFile, held in a variable so a test can break it both ways
// and show that the self-test reads through applies.
var isWorkflowFile = workflowFile

// applies reports whether the rule reads the file at path.
func (p patternRule) applies(path string) bool {
	return !p.workflowsOnly || isWorkflowFile(path)
}

// selfTestPaths are the paths the self-test reads each sample at: a workflow file for a
// rule that reads only those, and a plain file otherwise, which must not be read by a
// workflow rule. So the self-test goes through applies, as the scan does.
const (
	selfTestWorkflowPath = ".github/workflows/self-test.yml"
	selfTestPlainPath    = "self-test.md"
)

// patternSelfTest runs each rule over its own sample through the same reading as the
// scan, and fails unless each hits at the path it reads and, for a workflow rule, misses
// at a path it does not.
func patternSelfTest() error {
	if len(patternRules) == 0 {
		return errors.New("pattern self-test failed: there are no pattern rules")
	}
	for _, p := range patternRules {
		path := selfTestPlainPath
		if p.workflowsOnly {
			path = selfTestWorkflowPath
		}
		if !hitsRule(findPatterns(path, []byte(p.sample())), p.id) {
			return fmt.Errorf("pattern self-test failed: rule %d (%s) did not hit its own sample", p.rule, p.id)
		}
		if p.workflowsOnly && hitsRule(findPatterns(selfTestPlainPath, []byte(p.sample())), p.id) {
			return fmt.Errorf("pattern self-test failed: rule %d (%s) read a file outside the workflows", p.rule, p.id)
		}
	}
	return nil
}

// hitsRule reports whether hits holds one of the rule with the identifier.
func hitsRule(hits []patternHit, id string) bool {
	for _, h := range hits {
		if h.id == id {
			return true
		}
	}
	return false
}

// patternHit is one hit: the rule, the line, and where the refused text sits in the
// body, so a path hit can be printed with that span masked. The text itself is never
// printed.
type patternHit struct {
	rule       int
	id         string
	line       int
	start, end int
}

// findPatterns runs every rule that reads path over body and returns its hits, one per
// match, in the order of the rules. A rule with a group reports the group, so the context
// it matched around the refused text is not part of the hit.
func findPatterns(path string, body []byte) []patternHit {
	var hits []patternHit
	for _, p := range patternRules {
		if !p.applies(path) {
			continue
		}
		for _, loc := range p.rx.FindAllSubmatchIndex(body, -1) {
			start, end := loc[0], loc[1]
			if p.rx.NumSubexp() > 0 && loc[2] >= 0 {
				start, end = loc[2], loc[3]
			}
			hits = append(hits, patternHit{rule: p.rule, id: p.id, line: 1 + bytes.Count(body[:start], []byte("\n")), start: start, end: end})
		}
	}
	return hits
}

// maskHits returns text with every hit's span replaced, so a path that holds refused
// text can be named without printing it.
func maskHits(text string, hits []patternHit) string {
	var b strings.Builder
	last := 0
	for _, h := range hits {
		if h.start < last || h.end > len(text) {
			continue
		}
		b.WriteString(text[last:h.start])
		b.WriteString("[refused]")
		last = h.end
	}
	b.WriteString(text[last:])
	return b.String()
}
