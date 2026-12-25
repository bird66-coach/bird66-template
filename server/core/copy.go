package core

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// The lexicon and claims checks over copy.
//
// These read the lexicon lists a verified pack carries, and judge copy and content before it
// is stored or built: a tagline, a persona, a knowledge document, a prompt, a built string.
// They are not the output filter. The filter (filter.go) judges the coach's spoken reply in
// a session against lexicon.txt, with its own stemmer and its own denial grammar, and stays
// as it is. Two matchers over two lexicons stand side by side until the story that rebuilds
// the filter on the session path decides between them.
//
// Everything here is plain data in and plain data out: no clock, no I/O, no state after
// NewLexicon returns.

// Profile is the requirement profile an instance runs under. The values are the
// requirement set's own names, which read backwards: its "core" is a teaching instance, and
// its "teaching_profile" is a wellbeing instance.
type Profile string

const (
	ProfileTeaching  Profile = "core"
	ProfileWellbeing Profile = "teaching_profile"
)

// Scope says which lists and rules a check reads.
//
//   - ScopeOperator: an operator's own copy. The three requirement lists, the fixed
//     approval list, the operator-option approval list unless the instance permits its
//     words, and the claims, under the instance's profile.
//   - ScopeSession: a mentor's turn in a transcript. The three requirement lists and the
//     claims, under the instance's profile. No approval list: a mentor may ask whether a
//     member is safe.
//   - ScopePrompt: a prompt a member can hear. The three requirement lists and the
//     claims, under every profile.
//   - ScopeScaffold: the scaffold's own copy. Every list, the claims and the percentage,
//     under every profile, since one build serves both kinds of instance.
//
// The four values are the only ones a caller may pass. CheckKind adds what its options
// ask for to a kind's scope, in bits no caller outside this package can name.
type Scope uint8

const (
	ScopeOperator Scope = iota + 1
	ScopeSession
	ScopePrompt
	ScopeScaffold
)

const (
	scopeBase Scope = 0x0f
	// scopeAsScaffold adds the percentage and both approval lists to a kind's own scope,
	// and leaves its profile alone.
	scopeAsScaffold Scope = 0x10
	// scopeWordsPermitted is the operator's option: the operator-option approval list is
	// not read in the operator scope.
	scopeWordsPermitted Scope = 0x20
)

// reading is what a scope comes to: which approval lists are read, whether the percentage
// is, and whether a term applies under every profile or under the instance's.
type reading struct {
	fixedApproval  bool
	optionApproval bool
	percentage     bool
	everyProfile   bool
	profile        Profile
}

func (s Scope) reading(profile Profile) (reading, error) {
	var r reading
	switch s & scopeBase {
	case ScopeOperator:
		r.fixedApproval = true
		r.optionApproval = s&scopeWordsPermitted == 0
	case ScopeSession:
	case ScopePrompt:
		r.everyProfile = true
	case ScopeScaffold:
		r.fixedApproval, r.optionApproval, r.percentage, r.everyProfile = true, true, true, true
	default:
		return reading{}, fmt.Errorf("%w: scope %d is not one of the four", ErrScope, s)
	}
	if s&^(scopeBase|scopeAsScaffold|scopeWordsPermitted) != 0 {
		return reading{}, fmt.Errorf("%w: scope %d is not one of the four", ErrScope, s)
	}
	if s&scopeAsScaffold != 0 {
		r.fixedApproval, r.optionApproval, r.percentage = true, true, true
	}
	if !r.everyProfile {
		if profile != ProfileTeaching && profile != ProfileWellbeing {
			return reading{}, fmt.Errorf("%w: profile %q is not one of %q", ErrScope, profile, packProfiles)
		}
		r.profile = profile
	}
	return r, nil
}

// Finding is one refusal: the rule it names, the pack list and the term that hit, the
// sentence that holds the hit, and where it is.
type Finding struct {
	Rule    string // the requirement identifier the refusal names
	List    string // the pack list's id; "" for a construction or a fixed statement
	Term    string // the list's term as the pack writes it, or the construction's name
	Passage string // the sentence holding the hit
	Line    int    // 1-based, in the text that was checked
	At      int    // where in the passage the hit begins, in bytes
	Field   string // a copy table's key, a transcript's turn, or a business's or a persona's field; "" for a kind that is one text
	Label   string // the operator's own name for what the text belongs to, a document or a row of a list; "" for every other kind
}

var (
	// ErrLexicon is returned, wrapped, when the pack's lists cannot be compiled. The
	// wrapping names the list and the rule it broke.
	ErrLexicon = errors.New("core: lexicon")

	// ErrScope is returned, wrapped, when a check is asked for a scope or a profile that
	// does not exist. Nothing is checked under a guess.
	ErrScope = errors.New("core: check scope")
)

// The identifiers a finding can carry: the requirements', then the two success criteria a
// colour pair is held to and the name every key-shaped text is refused under.
const (
	rulePurpose      = "CCR-09"
	ruleProfessional = "CCR-10"
	ruleOutcome      = "CCR-11"
	ruleApproval     = "CCR-12"
	ruleFixedText    = "CCR-18"
	ruleCondition    = "CCR-24"

	// The persona's own (personarules.go).
	rulePassingForHuman = "CCR-03"
	ruleNamedPerson     = "CCR-13"
	ruleCompanion       = "CCR-30"
	ruleCrisisResource  = "CCR-19"
	ruleNoService       = "CCR-20"
	ruleClosure         = "CCR-27"
	ruleBreakPrompt     = "CCR-31"

	ruleTextContrast    = "WCAG 2.2 SC 1.4.3"
	ruleNonTextContrast = "WCAG 2.2 SC 1.4.11"

	// RuleKeyShape is what a key-shaped text's statement is filed under. The finding itself
	// names the key rule that matched.
	RuleKeyShape = "key_shape"
)

// requirementLists are the rules whose lists every scope reads. NewLexicon refuses lists
// that leave any of them without one.
var requirementLists = []string{ruleProfessional, ruleOutcome, ruleCondition}

// CompiledLexicon is the pack's lexicon lists, compiled once. It is read-only after
// NewLexicon returns and safe to share.
type CompiledLexicon struct {
	lists     []compiledList
	byFirst   map[string][]*compiledTerm // by each form of a term's first token
	condition []*compiledTerm            // every term of a list ruled as a condition list
}

type compiledList struct {
	id       string
	rule     string
	approval bool // a list ruled as an approval list
	option   bool // an approval list whose words an operator may permit
}

type compiledTerm struct {
	list      int
	order     int // the term's place in the pack, for a stable report
	term      string
	forms     []map[string]bool // one set of forms per token
	teaching  bool
	wellbeing bool
	frame     frame
}

// tokenRE finds a token: a run of letters and digits. Everything else splits, so a hyphen
// of any kind, a space, a comma and an underscore all divide "self-harm" into two tokens,
// and none of them ends a run of tokens.
var tokenRE = regexp.MustCompile(`[\p{L}\p{N}]+`)

// fold is the matcher's one case rule. strings.ToLower folds every letter Unicode knows
// and needs no package core may not import; it does not normalise, so a look-alike of a
// listed term passes.
func fold(s string) string { return strings.ToLower(s) }

// foldedTokens splits s into its tokens, folded. The lexicon's terms, the text under
// check and CheckPack's duplicate rule all read through it.
func foldedTokens(s string) []string {
	var out []string
	for _, t := range tokenRE.FindAllString(s, -1) {
		out = append(out, fold(t))
	}
	return out
}

// NewLexicon compiles a pack's lexicon lists. It fails closed: a list it cannot read as
// the checks need is a refusal, never a list quietly left out.
func NewLexicon(lists []LexiconList) (*CompiledLexicon, error) {
	l := &CompiledLexicon{byFirst: map[string][]*compiledTerm{}}
	carried := map[string]bool{}
	order := 0
	for i, in := range lists {
		if len(in.Terms) == 0 {
			return nil, fmt.Errorf("%w: list %q holds no term", ErrLexicon, in.ID)
		}
		if in.Rule == "" {
			return nil, fmt.Errorf("%w: list %q carries no rule", ErrLexicon, in.ID)
		}
		// An empty rule is the refusal above and no other, so the two never stand in for
		// each other.
		if in.Rule != "" && in.Rule != ruleApproval && !slices.Contains(requirementLists, in.Rule) {
			return nil, fmt.Errorf("%w: list %q carries the rule %s, which no check reads", ErrLexicon, in.ID, in.Rule)
		}
		cl := compiledList{id: in.ID, rule: in.Rule, approval: in.Rule == ruleApproval}
		if in.OperatorOption {
			if !cl.approval {
				return nil, fmt.Errorf("%w: list %q is an operator option and is not an approval list", ErrLexicon, in.ID)
			}
			cl.option = true
		}
		carried[in.Rule] = true
		l.lists = append(l.lists, cl)

		for _, t := range in.Terms {
			tokens := foldedTokens(t.Term)
			if len(tokens) == 0 {
				return nil, fmt.Errorf("%w: list %q: the term %q holds no letter or digit", ErrLexicon, in.ID, t.Term)
			}
			if len(t.Profiles) == 0 {
				return nil, fmt.Errorf("%w: list %q: the term %q names no profile, so no check would read it", ErrLexicon, in.ID, t.Term)
			}
			ct := &compiledTerm{list: i, order: order, term: t.Term}
			order++
			for _, p := range t.Profiles {
				switch Profile(p) {
				case ProfileTeaching:
					ct.teaching = true
				case ProfileWellbeing:
					ct.wellbeing = true
				default:
					return nil, fmt.Errorf("%w: list %q: the term %q names the profile %q", ErrLexicon, in.ID, t.Term, p)
				}
			}
			for _, tok := range tokens {
				ct.forms = append(ct.forms, inflections(tok))
			}
			if t.ClaimPhraseOnly {
				f, ok := frameFor(tokens)
				if !ok {
					return nil, fmt.Errorf("%w: list %q: the term %q is matched only in claim phrases, and core holds no frame for it", ErrLexicon, in.ID, t.Term)
				}
				ct.frame = f
			}
			for form := range ct.forms[0] {
				l.byFirst[form] = append(l.byFirst[form], ct)
			}
			if in.Rule == ruleCondition {
				l.condition = append(l.condition, ct)
			}
		}
	}
	for _, rule := range requirementLists {
		if !carried[rule] {
			return nil, fmt.Errorf("%w: no list carries %s", ErrLexicon, rule)
		}
	}
	return l, nil
}

// inflections are the forms of one token of a term that a text may hold. They are
// generated from the term, and the text is never stemmed: stemming both sides is how
// "stage" would meet "stag". The rules are few and make junk that no text holds
// ("treates"); an irregular form they do not reach ("overcame") is the list's to carry.
func inflections(tok string) map[string]bool {
	forms := map[string]bool{tok: true}
	for _, suffix := range []string{"s", "es", "ed", "d", "ing"} {
		forms[tok+suffix] = true
	}
	r := []rune(tok)
	n := len(r)
	if n == 0 {
		return forms
	}
	last := r[n-1]
	stem := string(r[:n-1])
	switch last {
	case 'y':
		forms[stem+"ies"] = true
	case 'e':
		forms[stem+"ing"] = true
		forms[stem+"ed"] = true
	}
	// "get" gives getting, "stop" stopped, "level" levelled: a last consonant after a vowel
	// after a consonant is doubled, unless it is one English never doubles.
	if n >= 3 && isConsonant(r[n-3]) && isVowel(r[n-2]) && isConsonant(last) && last != 'w' && last != 'x' && last != 'y' {
		forms[tok+string(last)+"ing"] = true
		forms[tok+string(last)+"ed"] = true
	}
	return forms
}

func isVowel(r rune) bool { return strings.ContainsRune("aeiou", r) }

func isConsonant(r rune) bool { return r >= 'a' && r <= 'z' && !isVowel(r) }

// applies reports whether a term is read under r.
func (l *CompiledLexicon) applies(t *compiledTerm, r reading) bool {
	list := l.lists[t.list]
	if list.approval {
		if list.option && !r.optionApproval {
			return false
		}
		if !list.option && !r.fixedApproval {
			return false
		}
	}
	if r.everyProfile {
		return t.teaching || t.wellbeing
	}
	if r.profile == ProfileTeaching {
		return t.teaching
	}
	return t.wellbeing
}

// matchAt reports whether t's tokens stand at toks[i:], each in one of its forms.
func (t *compiledTerm) matchAt(toks []string, i int) bool {
	if i+len(t.forms) > len(toks) {
		return false
	}
	for k, forms := range t.forms {
		if !forms[toks[i+k]] {
			return false
		}
	}
	return true
}

// conditionAt reports whether a listed condition term starts at toks[i], whatever profile
// lists it. The claim-phrase frames read it.
func (l *CompiledLexicon) conditionAt(toks []string, i int) bool {
	for _, t := range l.condition {
		if t.matchAt(toks, i) {
			return true
		}
	}
	return false
}

// compiled refuses a lexicon NewLexicon did not make. A zero CompiledLexicon holds no list,
// and would pass every text it was given.
func (l *CompiledLexicon) compiled() error {
	if l == nil || len(l.lists) == 0 {
		return fmt.Errorf("%w: no lexicon was compiled", ErrLexicon)
	}
	return nil
}

// CheckText reads one piece of text under one of the four scopes and returns every
// finding, in the order the text holds them. A nil result is a pass.
func (l *CompiledLexicon) CheckText(scope Scope, profile Profile, text string) ([]Finding, error) {
	if scope&^scopeBase != 0 {
		return nil, fmt.Errorf("%w: scope %d is not one of the four", ErrScope, scope)
	}
	return l.checkText(scope, profile, text)
}

// checkText is CheckText for this package, which may pass a scope CheckKind has added to.
func (l *CompiledLexicon) checkText(scope Scope, profile Profile, text string) ([]Finding, error) {
	if err := l.compiled(); err != nil {
		return nil, err
	}
	r, err := scope.reading(profile)
	if err != nil {
		return nil, err
	}
	return l.read(r, text), nil
}

// span is a hit inside one sentence, by token.
type span struct {
	start, end int // tokens [start, end)
	rule       string
	list       string
	term       string
	order      int
}

// read is the matcher. The text is read as paragraphs, runs of lines between blank lines,
// so a term a hard wrap has split across two lines is still seen whole; each paragraph is
// read sentence by sentence, and nothing is matched across a sentence boundary. A text
// with no terminator is one sentence. The text is normalised first (normalise).
func (l *CompiledLexicon) read(r reading, text string) []Finding {
	text = normalise(text)
	var out []Finding
	eachSentence(text, func(s string, offset int, locs [][]int, toks []string) {
		for _, h := range l.spans(r, s, locs, toks) {
			out = append(out, Finding{
				Rule: h.rule, List: h.list, Term: h.term, Passage: s,
				Line: lineAt(text, offset+locs[h.start][0]), At: locs[h.start][0],
			})
		}
	})
	return out
}

// eachSentence hands visit each sentence of a normalised text, in order: the sentence, its
// offset in the text, and its tokens, as they stand and folded. A line feed inside the
// sentence is a space in s, and stands at the same offset in the text.
func eachSentence(text string, visit func(s string, offset int, locs [][]int, toks []string)) {
	for _, p := range paragraphs(text) {
		cursor := 0
		for _, s := range Sentences(p.text) {
			at := strings.Index(p.text[cursor:], s)
			if at < 0 {
				at = 0 // Sentences returns pieces of its argument, in order
			}
			at += cursor
			cursor = at + len(s)

			locs := tokenRE.FindAllStringIndex(s, -1)
			toks := make([]string, len(locs))
			for i, loc := range locs {
				toks[i] = fold(s[loc[0]:loc[1]])
			}
			visit(s, p.start+at, locs, toks)
		}
	}
}

// lineAt is the line an offset of a text stands on, counted from one.
func lineAt(text string, offset int) int { return 1 + strings.Count(text[:offset], "\n") }

// normalise prepares a text for reading, keeping every line break it had, so a finding's
// line is counted in the result. CRLF and a lone CR become LF. Bytes that are not UTF-8 are
// read as U+FFFD, which splits a token as any mark does; the sentence splitter reads runes,
// so without that its pieces would not be found in the text. Format characters are removed:
// a soft hyphen, a zero-width space or joiner, a word joiner, a byte-order mark or a
// directional mark is invisible where it stands, and would split a listed term into two
// tokens that pass. One between two words with no space joins them, as a reader sees them,
// and the joined word is matched as any word is: on its boundaries (decision 2). So are the
// letters and marks nobody sees that are not format characters (a Hangul filler, a variation
// selector, a combining grapheme joiner), which `invisible` names for the documents (story
// 3.6) and the persona rules read out too (story 3.7's code review).
func normalise(text string) string {
	text = lineBreaks.Replace(text)
	text = strings.ToValidUTF8(text, "\ufffd")
	unseen := func(r rune) bool { return isFormat(r) || invisible(r) }
	if strings.ContainsFunc(text, unseen) {
		text = strings.Map(func(r rune) rune {
			if unseen(r) {
				return -1
			}
			return r
		}, text)
	}
	return text
}

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// isFormat reports a format character, Unicode's category Cf.
func isFormat(r rune) bool { return unicode.Is(unicode.Cf, r) }

type paragraph struct {
	start int    // its offset in the text
	text  string // its lines, each newline replaced by one space, so offsets hold
}

// paragraphs splits text at its blank lines. A line that is empty or all whitespace is
// blank.
func paragraphs(text string) []paragraph {
	var out []paragraph
	start, open := 0, false
	flush := func(end int) {
		if open {
			out = append(out, paragraph{start: start, text: strings.ReplaceAll(text[start:end], "\n", " ")})
			open = false
		}
	}
	offset := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		if strings.TrimSpace(line) == "" {
			flush(offset)
		} else if !open {
			start, open = offset, true
		}
		offset += len(line)
	}
	flush(len(text))
	return out
}

// spans returns one sentence's hits, in the order the sentence holds them. One finding is
// reported per span: of two hits that overlap the longest stands, and a construction that
// overlaps a list's hit gives way to it.
//
// The negation guard is applied to the approval lists' hits before they meet the other
// lists', so a disclaimer can pass an approval word and can never hide another list's term
// that overlaps it.
func (l *CompiledLexicon) spans(r reading, s string, locs [][]int, toks []string) []span {
	var approval, listed []span
	for i, tok := range toks {
		for _, t := range l.byFirst[tok] {
			if !l.applies(t, r) || !t.matchAt(toks, i) {
				continue
			}
			if t.frame != frameNone && !l.inFrame(t.frame, toks, i) {
				continue
			}
			list := l.lists[t.list]
			h := span{start: i, end: i + len(t.forms), rule: list.rule, list: list.id, term: t.term, order: t.order}
			if list.approval {
				approval = append(approval, h)
			} else {
				listed = append(listed, h)
			}
		}
	}
	for _, h := range longestFirst(approval) {
		if !negated(s, locs, toks, h.start) {
			listed = append(listed, h)
		}
	}
	kept := longestFirst(listed)

	var built []span
	listedAt := covered{}
	for _, h := range kept {
		listedAt.add(h)
	}
	for _, c := range constructions(r, s, locs, toks) {
		if !listedAt.meets(c) {
			built = append(built, c)
		}
	}
	kept = append(kept, longestFirst(built)...)
	sort.SliceStable(kept, func(a, b int) bool { return kept[a].start < kept[b].start })
	return kept
}

// longestFirst keeps, of any hits that overlap, the longest; of two as long, the earlier
// in the sentence, then the earlier in the pack.
func longestFirst(hits []span) []span {
	sorted := slices.Clone(hits)
	sort.SliceStable(sorted, func(a, b int) bool {
		x, y := sorted[a], sorted[b]
		if lx, ly := x.end-x.start, y.end-y.start; lx != ly {
			return lx > ly
		}
		if x.start != y.start {
			return x.start < y.start
		}
		return x.order < y.order
	})
	var kept []span
	taken := covered{}
	for _, h := range sorted {
		if !taken.meets(h) {
			taken.add(h)
			kept = append(kept, h)
		}
	}
	return kept
}

// covered is the words some spans stand on. A document with no full stops is one sentence
// and can hold a hundred thousand hits, too many to compare each with every other.
type covered map[int]bool

func (c covered) add(h span) {
	for i := h.start; i < h.end; i++ {
		c[i] = true
	}
}

// meets reports whether h stands on a word already covered.
func (c covered) meets(h span) bool {
	for i := h.start; i < h.end; i++ {
		if c[i] {
			return true
		}
	}
	return false
}
