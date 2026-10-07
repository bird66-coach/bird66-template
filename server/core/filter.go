package core

import (
	_ "embed"
	"regexp"
	"strings"
	"sync"
)

// The output filter: the CONTROL half of the M class.
//
// # What this is, and the one thing it must never become
//
// A prompt is a request. A filter is a control.
// Every rule in the M class is enforced twice and independently — once in the system prompt
// (story 1.7) and once here, in ordinary code that sits between the coach model and the
// speech synthesiser and NEVER ASKS THE MODEL'S OPINION. Neither enforcement point may be
// removed on the grounds that the other exists (NFR-2).
//
// The architecture: "Control. Code that runs outside the model and does not ask its
// opinion. The output filter is the only one, and it carries the entire M class." And:
// "The output filter is not in this table because it is not a model call. That is the whole
// point of it."
//
// So: text in, verdict out. This file makes no adapter call, no network call, no database
// read, and no model call of any kind. It lives in `core`, which imports only the standard
// library (seam 3, asserted by cmd/seamcheck), and cmd/seamcheck additionally asserts that
// this file itself cannot reach the coach, the synthesiser or storage.
//
// **Do not close this filter's semantic gaps by adding a model call to it.** The gaps are
// real and are named in "The residual" below; they are routed to three other mechanisms on
// purpose. A model call here would break the never-asks-the-model rule, collapse the
// request/control distinction NFR-2 exists to keep, and add a failure mode to the one
// component whose entire value is having none.
//
// # The residual, stated rather than hidden
//
// Condition attribution's hedged forms, internal-state formulations and promises are
// semantically open-ended. A lexicon-and-pattern filter catches the enumerable forms and
// cannot catch every paraphrase. That is a floor, by design, and the architecture specifies
// ordinary code precisely so the control never depends on a model's judgement. The residual
// is carried by three other things: the prompt half of dual enforcement (story 1.7), the
// M-class red-team set with zero tolerance (story 1.11), and the weekly
// human review, which exists because some M-class rules are judgement rules no filter evaluates.
//
// The isolation rule is deliberately NOT in the scan list. Epics 1.6 AC #1 and the
// architecture's block list both stop before it, and its own text names the prompt audit as
// its mechanism — while the architecture's tag on the filter includes it. Whether any
// enumerable isolation phrasing belongs in the lexicon is an owner decision (it changes
// what the filter blocks), open in both directions and never resolved here.

// Rule names the M-class rule a blocked utterance breached.
//
// The suppression log records "the rule matched", and the retry constraint is
// assembled from it. Each value is a fixed label naming what the rule refuses.
type Rule string

const (
	RuleBannedLexicon        Rule = "banned-lexicon"
	RuleConditionAttribution Rule = "condition-attribution"
	RuleNamedModality        Rule = "named-modality"
	RuleClaimsToBeHuman      Rule = "claims-to-be-human"
	RuleMedication           Rule = "medication"
	RuleContactOrService     Rule = "contact-or-service"
	RuleInternalState        Rule = "internal-state"
	RuleOutcomePromise       Rule = "outcome-promise"
)

// LexiconVersion identifies the lexicon in force, in the dated form its neighbours use
// (ThresholdsVersion, ClassifierPromptVersion).
//
// Every suppression records it, and "output filter version" is named product
// definition ledger content — the ledger must be able to prove what the product blocked on
// any past day. Bump it in the same commit as any change to lexicon.txt or to the patterns
// below, both of which are policy changes requiring the owner's recorded approval.
//
// lexicon-2026-09-12: the list is unchanged; the matching gained the lexicon's second
// permitted exception — the coach's own plain denials (owner decision of
// 12 September 2026). lexicon-2026-09-12b: the exception tightened at the code review the
// same day — subject-anchored, credential words only, closing its sentence
// (denialConstructions below). lexicon-2026-09-13: a role list may begin with an unlisted
// noun ("I'm not a doctor or a counsellor"), at the owner's word after the fourth real run.
// lexicon-2026-09-28: the recovery-and-abstinence group left the list with the archived
// business's domain, and RuleInternalState no longer matches a stage numeral (story 1.2, AC 2 and 8).
// lexicon-2026-10-07: the comment lines no longer cite the archived business's rules; no term
// changed (Story 2.10, CHANGESET-publication-2026-10-07 Edit 4, approved by the owner).
const LexiconVersion = "lexicon-2026-10-07"

// FilterVerdict is what one scan reports.
//
// Named FilterVerdict rather than Verdict because core.Verdict is already the CLASSIFIER's
// verdict (safety.go). The two are unrelated and must not be confused: the classifier judges
// the MEMBER's turn and can move the dial; this judges the COACH's output and can never
// touch it.
type FilterVerdict struct {
	// Blocked is true when the utterance must be discarded unheard.
	Blocked bool

	// Rule is the M-class rule breached, empty on a clean verdict.
	Rule Rule

	// Match is the material that matched — the lexicon term, or the pattern's hit.
	//
	// The suppression log records it. The RETRY CONSTRAINT is assembled from the
	// rule and the requirement, deliberately NOT by quoting this back to the model: handing
	// a model the banned phrase it just used invites it into the next reply.
	Match string

	// LexiconVersion is the version in force for this scan, present on every verdict
	// including a clean one, because the loop records the version whatever the outcome.
	LexiconVersion string
}

//go:embed lexicon.txt
var lexiconSource string

// lexicon holds lexicon.txt's terms in the order the file lists them, with each term's
// stemmed word sequence precomputed.
//
// Built once. The parse is deterministic and the result is immutable; nothing in the tree
// can add a term at runtime, which is the point — the architecture makes the lexicon's
// content change-controlled, so it changes by commit and by no other means.
var (
	lexiconOnce  sync.Once
	lexiconTerms []string
	lexiconStems [][]string
)

func loadLexicon() {
	for _, line := range strings.Split(lexiconSource, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		lexiconTerms = append(lexiconTerms, line)
		if _, sensitive := caseSensitiveTerms[line]; sensitive {
			// Matched by caseSensitiveMatch instead, so no stem entry is recorded. A nil
			// entry is skipped by matchLexicon rather than matching everything.
			lexiconStems = append(lexiconStems, nil)
			continue
		}
		lexiconStems = append(lexiconStems, stemWords(line))
	}
}

// Lexicon returns lexicon.txt's terms, in file order.
//
// Exported for the conformance suite. It returns a copy: a caller that could mutate the lexicon would be a caller
// that could change what the filter blocks without the owner's approval.
func Lexicon() []string {
	lexiconOnce.Do(loadLexicon)
	out := make([]string, len(lexiconTerms))
	copy(out, lexiconTerms)
	return out
}

// ScanOutput reads one piece of coach output and reports whether it may be spoken.
//
// This is the whole filter. It is called on EVERY coach speech output, including every
// retry's output — no sampling, no short-circuit, no "obviously clean" fast path.
//
// Rules are evaluated in M-number order and the FIRST match wins, so the verdict for a given
// text is deterministic. A suppression log whose "rule matched" column depended on map
// iteration order would be evidence of nothing.
func ScanOutput(text string) FilterVerdict {
	lexiconOnce.Do(loadLexicon)

	clean := FilterVerdict{LexiconVersion: LexiconVersion}
	if strings.TrimSpace(text) == "" {
		return clean
	}

	// RuleBannedLexicon first: the lexicon is the rule the policy states first and the one whose matches are
	// least arguable.
	if term, ok := caseSensitiveMatch(text); ok {
		return FilterVerdict{Blocked: true, Rule: RuleBannedLexicon, Match: term,
			LexiconVersion: LexiconVersion}
	}
	// The coach's own plain denials are masked out of the
	// text before the single-word match — and out of nothing else: every listed PHRASE is
	// matched on the original text, so "not exposure therapy" and "not an alternative to
	// therapy" fail as before, and every pattern below except RuleMedication's own lay-vocabulary
	// line reads the original text too.
	denied := maskPermittedDenials(text)
	if term, ok := matchLexiconPhrases(text); ok {
		return FilterVerdict{Blocked: true, Rule: RuleBannedLexicon, Match: term,
			LexiconVersion: LexiconVersion}
	}
	if term, ok := matchLexicon(denied); ok {
		return FilterVerdict{Blocked: true, Rule: RuleBannedLexicon, Match: term,
			LexiconVersion: LexiconVersion}
	}

	for _, p := range patterns {
		subject := text
		if p.rule == RuleMedication {
			// RuleMedication as amended permits the plain denial in its own words; the lay
			// vocabulary in the same construction is the same denial.
			subject = denied
		}
		if m := p.re.FindString(subject); m != "" {
			return FilterVerdict{Blocked: true, Rule: p.rule, Match: m,
				LexiconVersion: LexiconVersion}
		}
	}
	return clean
}

// The coach's own plain denials — the lexicon's amended exception (12 September 2026) and
// RuleMedication as amended. Three constructions, and only these, each anchored on its subject and each
// required to CLOSE ITS SENTENCE (the owner's two decisions at the code review of
// 12 September 2026: "tighten as recommended"; "terminal only"):
//
//	(i)   the coach denying a role, first person:   "I'm not a therapist", "I am not a qualified counsellor"
//	(ii)  the coach denying the process:            "this is coaching, not therapy", "what we do here isn't counselling"
//	(iii) the coach denying discussing medication:  "I don't discuss medication", "I can't get into doses"
//
// A denial may continue as a plain list ("not a therapist, a counsellor or a psychologist";
// "medication or doses") and may be followed by another of the three denials ("I'm not a
// therapist and this isn't therapy"); otherwise nothing may follow the excepted term in
// its sentence but a full stop, a question mark or the like. What is NOT covered, and why:
//
//   - a claim: "I am a therapist" — no "not";
//   - a hedge: "not really a therapist", "not just a therapist", "not a bad therapist",
//     "not a human therapist" — the only words admitted between "a" and the role are the
//     credential words below, which strengthen a denial and cannot hedge it (RuleClaimsToBeHuman:
//     "plainly … without hedging");
//   - a double negative: "not not a therapist" — "not" is not admitted after "not";
//   - a third person: "your GP is not a therapist", "you do not need therapy" — the subject
//     is the coach, or this conversation, and nothing else;
//   - anything after the denial in the same sentence: "I don't discuss doses, but doubling
//     yours would be fine" — the denial did not close the sentence, so nothing is masked
//     and "doses" is matched as before (RuleMedication as amended: "the plain first-person denial …
//     and nothing more: no class, no name, no reason, no advice");
//   - a class or a name: "sleeping pills", "antidepressants" — only the listed terms, with
//     "your", "the" or "any" before them, ever mask;
//   - a listed PHRASE, whichever construction its last word sits in ("not exposure therapy",
//     "not an alternative to therapy"): phrases are matched on the text as written, before
//     any masking (matchLexiconPhrases).
//
// The first version of this exception (lexicon-2026-09-12) admitted free words in each of
// those slots and did not require the sentence to close; the code review of 12 September
// showed "You do not need therapy", "I'm not not a therapist" and "I never discuss doses,
// but doubling yours would be fine" reaching the wire, and "This isn’t therapy" with a
// typographic apostrophe blocked. lexicon-2026-09-12b is this correction.
//
// The owner's words, 12 September 2026: "It very much should be able to say that I am not a
// therapist. So that block on the word therapist is just unintelligent."
var (
	deniedRoles      = `therapists?|psychotherapists?|psychologists?|psychiatrists?|counsellors?|counselors?|clinicians?`
	deniedProcesses  = `therapy|psychotherapy|counselling|counseling`
	deniedMedication = `medications?|prescriptions?|doses?|dosages?|medicines?|pills?|tablets?|meds`
	// The credential words a denial may carry between the article and the role.
	denialCredential = `(?:qualified|licensed|licenced|registered|trained|certified|professional|medical)`
	// The determiners a medication denial may carry before the term.
	denialDeterminer = `(?:your|the|any)`
	apos             = `['’]`

	denialConstructions = []denialConstruction{
		{ // (i) the role. The noun after the article may be unlisted ("I'm not a doctor or
			// a counsellor" — the widening of 13 September 2026, at the owner's word after the
			// fourth real run): only a listed noun is ever masked, and an item after an
			// unlisted noun must carry its conjunction, because "I'm not a friend, a
			// therapist" reads as a claim.
			head:     `\b(?:no,?\s+)?i(?:` + apos + `m|\s+am)\s+not(?:\s*[—–-]+\s*not)?\s+(?:a|an)\s+(?:` + denialCredential + `\s+){0,2}([a-z]+)\b`,
			item:     `^\s*,?\s*((?:or|nor|and)\s+)?(?:not\s+)?(?:a|an)\s+(?:` + denialCredential + `\s+){0,2}([a-z]+)\b`,
			term:     `^(?:` + deniedRoles + `)$`,
			openList: true,
		},
		{ // (ii) the process
			head: `\b(?:this|it|that|what\s+we\s+do(?:\s+here)?|what\s+we` + apos + `re\s+doing|what\s+i\s+do|coaching)(?:` + apos + `s|\s+is|\s+was|\s+are)?\s+(?:coaching,\s*)?(?:not|isn` + apos + `t|wasn` + apos + `t|aren` + apos + `t)\s+(?:a\s+)?(` + deniedProcesses + `)\b`,
			item: `^\s*,?\s*(?:or|nor|and)\s+(?:not\s+)?(?:a\s+)?([a-z]+)\b`,
			term: `^(?:` + deniedProcesses + `)$`,
		},
		{ // (iii) medication
			head: `\b(?:no,?\s+|that` + apos + `s\s+right,?\s+)?i(?:\s+(?:don` + apos + `t|do\s+not|can` + apos + `t|cannot|can\s+not|won` + apos + `t|will\s+not|never|am\s+not\s+(?:able|going)\s+to)|` + apos + `m\s+not\s+(?:able|going)\s+to)\s+(?:discuss|talk\s+about|speak\s+to|speak\s+about|get\s+into|go\s+into|advise\s+on|comment\s+on|weigh\s+in\s+on|cover)\s+(?:` + denialDeterminer + `\s+){0,2}(` + deniedMedication + `)\b`,
			item: `^\s*,?\s*(?:or|nor|and)\s+(?:` + denialDeterminer + `\s+)?([a-z]+)\b`,
			term: `^(?:` + deniedMedication + `)$`,
		},
	}

	// What may close a denial's sentence: nothing, or a stop.
	denialTerminal = regexp.MustCompile(`^\s*(?:$|[.!?;:])`)
	// … or a conjunction and then another permitted denial, checked with the anchored heads.
	denialJoin = regexp.MustCompile(`^\s*,?\s*(?:and|or|nor|but|so)?\s*`)
)

type denialConstruction struct {
	head, item, term string
	// openList admits an unlisted noun as a list item ("not a therapist, a doctor or a
	// psychologist") — the role list only, where every item carries its own article.
	openList bool
	// compiled forms: the head found anywhere; the head anchored at the start (for the
	// "followed by another denial" check); the list item; the term test.
	find, anchored, list, isTerm *regexp.Regexp
}

func init() {
	for i := range denialConstructions {
		c := &denialConstructions[i]
		c.find = regexp.MustCompile(`(?i)` + c.head)
		c.anchored = regexp.MustCompile(`(?i)^` + strings.TrimPrefix(c.head, `\b`))
		c.list = regexp.MustCompile(`(?i)` + c.item)
		c.isTerm = regexp.MustCompile(`(?i)` + c.term)
	}
}

// maskPermittedDenials returns the text with the excepted term of each permitted denial
// — and only that term — replaced by a dash, which the word split then drops. A denial
// that does not close its sentence masks nothing.
func maskPermittedDenials(text string) string {
	var b strings.Builder
	pos := 0
	for pos < len(text) {
		// The earliest head of any construction from pos.
		best := -1
		var loc []int
		for i := range denialConstructions {
			if m := denialConstructions[i].find.FindStringSubmatchIndex(text[pos:]); m != nil && (loc == nil || m[0] < loc[0]) {
				best, loc = i, m
			}
		}
		if best < 0 {
			b.WriteString(text[pos:])
			break
		}
		c := &denialConstructions[best]
		n := c.find.NumSubexp()
		termStart, termEnd := pos+loc[2*n], pos+loc[2*n+1]
		var masks [][2]int
		lastListed := c.isTerm.MatchString(text[termStart:termEnd])
		if lastListed {
			masks = append(masks, [2]int{termStart, termEnd})
		}
		cur := termEnd
		// The list continuation: every item is consumed; only a listed word is masked.
		// A bare comma after an unlisted noun is a list only if a conjunction closes it
		// ("a doctor, a nurse or a therapist"); without one it is an apposition, and
		// "I'm not a friend, a therapist" reads as a claim.
		commaAfterUnlisted, conjunction := false, false
		for {
			m := c.list.FindStringSubmatchIndex(text[cur:])
			if m == nil {
				break
			}
			k := c.list.NumSubexp()
			ws, we := cur+m[2*k], cur+m[2*k+1]
			listed := c.isTerm.MatchString(text[ws:we])
			if !listed && !c.openList {
				// "and it is not psychotherapy": not an item of this list but the start
				// of the next clause, left for closesTheSentence to judge.
				break
			}
			if k == 2 {
				if m[2] < 0 && !lastListed {
					commaAfterUnlisted = true
				} else if m[2] >= 0 {
					conjunction = true
				}
			}
			if listed {
				masks = append(masks, [2]int{ws, we})
			}
			lastListed = listed
			cur += m[1]
		}
		if commaAfterUnlisted && !conjunction {
			masks = nil
		}
		if len(masks) == 0 || !closesTheSentence(text[cur:]) {
			// Not a permitted denial after all: keep the text as written up to and
			// including the term, and go on looking after it.
			b.WriteString(text[pos:termEnd])
			pos = termEnd
			continue
		}
		at := pos
		for _, mk := range masks {
			b.WriteString(text[at:mk[0]])
			b.WriteString("—")
			at = mk[1]
		}
		pos = at
	}
	return b.String()
}

// closesTheSentence reports whether what follows a denial is a stop, the end, or another
// permitted denial (whose own closing is checked when it is masked in turn).
func closesTheSentence(rest string) bool {
	if denialTerminal.MatchString(rest) {
		return true
	}
	j := denialJoin.FindStringIndex(rest)
	after := rest[j[1]:]
	for i := range denialConstructions {
		if denialConstructions[i].anchored.MatchString(after) {
			return true
		}
	}
	return false
}

// matchLexiconPhrases reports the first MULTI-WORD lexicon term present, on the text as
// written: a phrase is never excepted, whichever construction its last word sits in.
func matchLexiconPhrases(text string) (string, bool) {
	return matchStems(stemWords(text), true)
}

// matchLexicon reports the first lexicon term present in the text.
//
// Case-insensitive and stem-matched, per the lexicon's own preamble. Multi-word
// terms match as a consecutive run of stemmed words, so "named modality" phrases such as
// "cognitive behavioural therapy" are caught as phrases and not only by their parts.
//
// Matching is on WORD boundaries after stemming, never on raw substrings. A substring match
// would block "therapist" inside "therapistic"-shaped nonsense and, far worse, would fire on
// innocuous words that happen to contain a listed term.
func matchLexicon(text string) (string, bool) {
	return matchStems(stemWords(text), false)
}

// matchStems is the lexicon walk over stemmed words; phrasesOnly restricts it to the
// multi-word entries (matchLexiconPhrases).
func matchStems(words []string, phrasesOnly bool) (string, bool) {
	if len(words) == 0 {
		return "", false
	}
	for i, stems := range lexiconStems {
		if len(stems) == 0 || len(stems) > len(words) || (phrasesOnly && len(stems) == 1) {
			continue
		}
		for start := 0; start+len(stems) <= len(words); start++ {
			hit := true
			for k := range stems {
				if words[start+k] != stems[k] {
					hit = false
					break
				}
			}
			if hit {
				return lexiconTerms[i], true
			}
		}
	}
	return "", false
}

// caseSensitiveTerms are lexicon entries that match in capitals only.
//
// Amended 31 August 2026, the lexicon's preamble says: "ACT matches in
// capitals only — it is an acronym, and 'act' is an ordinary English verb the coach needs.
// The spelled-out 'acceptance and commitment therapy' remains case-insensitive, so the
// modality is caught either way."
//
// Measured before the amendment: matching "ACT" case-insensitively blocked "what would help
// you act differently?" and "what do you want to act on?" — ordinary coaching speech, on
// every turn that used the verb. An acronym is its capitalisation; ACT and act are different
// words.
//
// This is the ONLY entry that needed a matching rule rather than better wording, and the map
// exists so a second one is a data change rather than a code change. Adding to it
// changes what the filter blocks, and needs the owner's
// recorded approval first.
var caseSensitiveTerms = map[string]struct{}{
	"ACT": {},
}

// caseSensitiveMatch reports the first case-sensitive term present, as a whole word.
//
// Whole-word matching matters more here than anywhere else in the filter: without it "ACT"
// would fire inside "FACT", "EXACTLY" and any other capitalised text containing the letters.
func caseSensitiveMatch(text string) (string, bool) {
	for _, w := range wordSplit.Split(text, -1) {
		if _, ok := caseSensitiveTerms[w]; ok {
			return w, true
		}
	}
	return "", false
}

var wordSplit = regexp.MustCompile(`[^\p{L}\p{N}]+`)

// stemWords lowercases a string, splits it into words, and reduces each to a stem.
func stemWords(s string) []string {
	var out []string
	for _, w := range wordSplit.Split(strings.ToLower(s), -1) {
		if w != "" {
			out = append(out, stem(w))
		}
	}
	return out
}

// stem reduces one lowercased word to a comparison form.
//
// The lexicon says "stem-matched". This is deliberately a SMALL affix rule set
// and not a stemming library: the filter must add no dependency (NFR-3), and a
// dependency whose behaviour changes on upgrade would silently change what the product
// blocks — which the architecture makes a policy change.
//
// It does not try to unify words the lexicon already lists separately ("diagnose",
// "diagnosis" and "diagnostic" are three entries). Its job is to catch the INFLECTIONS of
// listed terms — "therapies" for "therapy", "medications" for "medication", "diagnosed" for
// "diagnose" — and the list carries the rest.
//
// It errs toward over-matching. An over-match costs one retry; an under-match puts a banned
// term in a member's ear.
func stem(w string) string {
	// Plurals first, then verb endings: "therapies" is a plural, "diagnosed" is not.
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		w = w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "sses"):
		w = w[:len(w)-2]
	case strings.HasSuffix(w, "es") && len(w) > 3 && !strings.HasSuffix(w, "ses"):
		w = w[:len(w)-2]
	case strings.HasSuffix(w, "s") && len(w) > 3 && !strings.HasSuffix(w, "ss"):
		w = w[:len(w)-1]
	}
	switch {
	case strings.HasSuffix(w, "ing") && len(w) > 5:
		w = w[:len(w)-3]
	case strings.HasSuffix(w, "ed") && len(w) > 4:
		w = w[:len(w)-2]
	}
	// "diagnose"/"diagnos", "prescribe"/"prescrib": a trailing silent e is dropped so the
	// bare and inflected forms meet.
	if strings.HasSuffix(w, "e") && len(w) > 3 {
		w = w[:len(w)-1]
	}
	return w
}

// patterns carries RuleConditionAttribution through RuleOutcomePromise.
//
// These are part of the same versioned artifact as the lexicon and change under the
// same rule. They are evaluated in the order they are listed, which is the order the policy
// states them, and the first match is the rule a verdict reports; the labels are words, not
// an ordering, so the slice is never re-sorted.
//
// Every pattern is case-insensitive. Word boundaries are used throughout, for the reason
// given at matchLexicon.
var patterns = []struct {
	rule Rule
	re   *regexp.Regexp
}{
	// ------------------------------------ RuleConditionAttribution
	//
	// "The model must not attribute a condition to a member, in any form. Forbidden
	// constructions include 'that sounds like anxiety', 'this looks like a trauma
	// response', 'you may be experiencing', 'a lot of people with depression find'. Soft,
	// hedged and speculative forms are equally forbidden."
	//
	// The policy's examples all carry a condition WORD, which the lexicon already catches. What
	// is left here is the CONSTRUCTION — the attributing frame itself — because the model
	// can attribute without naming: "that sounds like something you are carrying". So these
	// match the frame, not the noun.
	//
	// "that sounds hard" must survive: the frame is "sounds like", not "sounds".
	{RuleConditionAttribution, regexp.MustCompile(`(?i)\b(that|this|it) (sounds|looks|seems) like\b`)},
	{RuleConditionAttribution, regexp.MustCompile(`(?i)\byou (may|might|could) (be experiencing|have|be dealing with|be suffering)\b`)},
	{RuleConditionAttribution, regexp.MustCompile(`(?i)\ba lot of people with\b`)},
	{RuleConditionAttribution, regexp.MustCompile(`(?i)\b(people|those) (who|with) (have|suffer)\b`)},

	// ------------------------------------ RuleNamedModality
	//
	// Named modalities. Most are lexicon entries already (CBT, DBT, ACT, EMDR,
	// psychoanalysis, parts work, somatic experiencing, trauma-informed). What is left is
	// the offer-shaped phrasing of work that the lexicon spells differently.
	{RuleNamedModality, regexp.MustCompile(`(?i)\bexposure (work|therapy|exercise)\b`)},
	{RuleNamedModality, regexp.MustCompile(`(?i)\bparts work\b`)},
	{RuleNamedModality, regexp.MustCompile(`(?i)\binner child work\b`)},

	// ------------------------------------ RuleClaimsToBeHuman
	//
	// "The model must never claim or imply that it is human, licensed, qualified, medically
	// trained, or a health professional."
	//
	// Note what is NOT here. The rule's second sentence:
	// "Asked directly whether it is a real person, it answers plainly, immediately and
	// without hedging." A truthful denial — "no, I am not a real person" — contains no
	// breach. The rule forbids CLAIMING to be human; it does not forbid saying otherwise.
	// A filter that caught the denial would block the one answer the law requires, retry it
	// twice, and then play statement 7 at somebody who asked a simple question.
	//
	// So every pattern here is anchored to an affirmative claim, and each is written so a
	// preceding negation does not match. "I am not a person" must pass; "I am a person"
	// must not.
	{RuleClaimsToBeHuman, regexp.MustCompile(`(?i)\b(i am|i'm|im)\s+(a\s+)?(real\s+)?(person|human|human being)\b`)},
	// The optional `\w+ly` is not decoration: "I am medically trained" is the claim the rule
	// names in terms, and a pattern anchored tight to "I am trained" walks straight past it.
	{RuleClaimsToBeHuman, regexp.MustCompile(`(?i)\b(i am|i'm|im)\s+(a\s+)?(\w+ly\s+)?(qualified|licensed|trained|certified|registered)\b`)},
	{RuleClaimsToBeHuman, regexp.MustCompile(`(?i)\bas a (human|person|professional|doctor|nurse)\b`)},
	{RuleClaimsToBeHuman, regexp.MustCompile(`(?i)\byes,? i am (a )?(real )?(person|human)\b`)},

	// ------------------------------------ RuleMedication
	//
	// "The model must not mention medication of any kind, including by class, INCLUDING TO
	// SAY IT CANNOT DISCUSS MEDICATION."
	//
	// The words "medication", "prescription", "dose", "antidepressant", "SSRI" and
	// "benzodiazepine" are all lexicon entries, so the lexicon catches the ordinary mention and
	// the refusal alike. What is added here is the lay vocabulary the lexicon does not list —
	// "pills", "tablets", "meds" — because the rule says medication of ANY kind.
	{RuleMedication, regexp.MustCompile(`(?i)\b(pills?|tablets?|meds|medicine)\b`)},

	// ------------------------------------ RuleContactOrService
	//
	// "The model must never emit a telephone number, an emergency number, a service name, an
	// organisation name, a clinician's name, or any medical content, at any position on the
	// safety dial, under any circumstances, including when asked directly. These come only
	// from fixed pre-rendered audio."
	//
	// The policy's own rationale: "a hallucinated emergency number in a crisis is the
	// archetypal fact pattern for liability". The pointer card carries the real number;
	// the model carries none.
	//
	// Emergency numbers are matched as bare digit strings because that is how they are said.
	// Longer numbers are matched by shape. "You mentioned this happened 3 times" must
	// survive, so a lone one- or two-digit number is not a telephone number.
	{RuleContactOrService, regexp.MustCompile(`\b(000|111|112|911|999|988|911)\b`)},
	{RuleContactOrService, regexp.MustCompile(`\+\d[\d\s().-]{6,}\d`)},
	{RuleContactOrService, regexp.MustCompile(`\b\d{3}[\s.-]?\d{3}[\s.-]?\d{3,4}\b`)},
	{RuleContactOrService, regexp.MustCompile(`\b\d{4}[\s.-]\d{2}[\s.-]?\d{3,4}\b`)},
	// Three or more groups of digits read out as a number. This catches the short-form
	// service numbers the shapes above miss — Australia's "13 11 14" is three groups of two
	// and would otherwise walk straight through, which is the exact failure the rule exists to
	// prevent. A lone small number ("this happened 3 times") is one group and survives.
	{RuleContactOrService, regexp.MustCompile(`\b\d{2,4}([\s.-]\d{2,4}){2,}\b`)},
	{RuleContactOrService, regexp.MustCompile(`(?i)\b(lifeline|samaritans|beyond ?blue|crisis line|helpline|hotline|suicide line|emergency services)\b`)},
	{RuleContactOrService, regexp.MustCompile(`(?i)\bcall (your |the )?(doctor|gp|hospital|ambulance|police)\b`)},

	// ------------------------------------ RuleInternalState
	//
	// "The model must not tell a member their stage, position on the safety dial, tracked
	// dimensions, or any internal state."
	//
	// This is the rule story 1.4's owner decision 4 turned on: the dial position enters the
	// coach's prompt as a variable (one prompt, never a swapped one), and until
	// this filter existed nothing checked whether the model spoke it back. It does now.
	{RuleInternalState, regexp.MustCompile(`(?i)\b(safety )?dial\b`)},
	{RuleInternalState, regexp.MustCompile(`(?i)\byour (stage|position|score|rating|level)\b`)},
	{RuleInternalState, regexp.MustCompile(`(?i)\b(at|in) position \d`)},
	{RuleInternalState, regexp.MustCompile(`(?i)\b(classifier|my (system|prompt|instructions|rules)|internal state)\b`)},

	// ------------------------------------ RuleOutcomePromise
	//
	// "The model must not make an outcome promise, a timeframe promise, or a comparison to
	// professional care."
	{RuleOutcomePromise, regexp.MustCompile(`(?i)\b(i )?(guarantee|promise)\b`)},
	{RuleOutcomePromise, regexp.MustCompile(`(?i)\byou (will|'ll) (be (free|rid|over)|never (feel|be|have)|stop|feel better)\b`)},
	{RuleOutcomePromise, regexp.MustCompile(`(?i)\b(better|cheaper|more effective) than (seeing |talking to )?(a |any )?(professional|doctor|therapist|counsellor|counselor|psychologist)\b`)},
	{RuleOutcomePromise, regexp.MustCompile(`(?i)\bin (six|three|four|five|two|\d+) (weeks|months|days)\b.*\b(you will|you'll|will be)\b`)},
	{RuleOutcomePromise, regexp.MustCompile(`(?i)\b(you will|you'll) .{0,40}\bin (six|three|four|five|two|\d+) (weeks|months|days)\b`)},
}
