package core

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// The shapes the lists cannot hold.
//
// Three listed terms are ordinary words: a typo is fixed, data is treated as text, one
// plan is better than another. The pack marks them as matched only in claim phrases, and
// the frames below say what a claim phrase is: the word with a person, or a person's
// state, as its object. Beside the frames stands a short table of constructions, each with
// the rule it serves: the guarantee, the outcome promise and the percentage.
//
// Every one of them is judged inside one sentence, over that sentence's folded tokens, so
// "can't" is can, t and "you'll" is you, ll. Each is a legal shape the owner endorsed with
// its lists of hits and passes; the tests hold every example. Narrowing one to cut
// refusals is not a fix.

type frame uint8

const (
	frameNone   frame = iota
	frameVerb         // "fix", "treat": a claim when a person or a state is the object
	frameBetter       // "better": a claim after a feeling verb, or before a state
)

// frames names the frame each claim-phrase-only term is read in. A pack that marks any
// other term so is refused by NewLexicon: core would have no way to read it.
var frames = map[string]frame{
	"fix":    frameVerb,
	"treat":  frameVerb,
	"better": frameBetter,
}

func frameFor(tokens []string) (frame, bool) {
	if len(tokens) != 1 {
		return frameNone, false
	}
	f, ok := frames[tokens[0]]
	return f, ok
}

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(s) {
		out[w] = true
	}
	return out
}

var (
	personWords = words("you yourself yourselves them themselves me myself us ourselves him her people anyone everyone someone patients clients members")
	stateNouns  = words("anxiety stress sleep mood mind minds health wellbeing symptoms symptom condition conditions pain life lives body bodies feelings")
	possessives = words("your their my our his her")

	// A person followed by one of these is not the verb's object: "treat everyone with
	// respect", "treat members' data as confidential", "treat you like family".
	notAnObjectAfter = words("with as like fairly")
	// A person directly after one of these is not an object either: "fix that for you",
	// "better than you do".
	notAnObjectBefore = words("for than")

	intensifiers = words("much so far even a lot")
	feelingVerbs = words("feel feels feeling felt sleep sleeps sleeping slept cope copes coping coped become becomes becoming became")
	makeVerbs    = words("make makes made making")
	getVerbs     = words("get gets getting got gotten")
	afterGet     = words("soon fast quickly over with within in after by")
)

func at(toks []string, i int) string {
	if i < 0 || i >= len(toks) {
		return ""
	}
	return toks[i]
}

// stateAt reports whether a state noun or a listed condition term starts at toks[i].
func (l *CompiledLexicon) stateAt(toks []string, i int) bool {
	if i < 0 || i >= len(toks) {
		return false
	}
	return stateNouns[toks[i]] || l.conditionAt(toks, i)
}

// inFrame reports whether the claim-phrase-only term at toks[p] stands in its frame.
func (l *CompiledLexicon) inFrame(f frame, toks []string, p int) bool {
	switch f {
	case frameVerb:
		return l.inVerbFrame(toks, p)
	case frameBetter:
		return l.inBetterFrame(toks, p)
	}
	return false
}

// inVerbFrame: the verb is followed, within three tokens, by a person, by a state, or by
// a possessive that a state follows within two.
func (l *CompiledLexicon) inVerbFrame(toks []string, p int) bool {
	for q := p + 1; q <= p+3 && q < len(toks); q++ {
		w := toks[q]
		if personWords[w] && !notAnObjectBefore[at(toks, q-1)] && !notAnObjectAfter[at(toks, q+1)] && !notAnObjectAfter[at(toks, q+2)] {
			return true
		}
		if l.stateAt(toks, q) {
			return true
		}
		if possessives[w] && (l.stateAt(toks, q+1) || l.stateAt(toks, q+2)) {
			return true
		}
	}
	return false
}

// inBetterFrame: "better" after a feeling or becoming verb, after make and a person, or
// after get where nothing follows that says what one got better at; or before a state or
// "you". Up to two intensifiers may stand between the verb and the word.
func (l *CompiledLexicon) inBetterFrame(toks []string, p int) bool {
	for q, skipped := p-1, 0; q >= 0 && skipped <= 2; q, skipped = q-1, skipped+1 {
		w := toks[q]
		if feelingVerbs[w] {
			return true
		}
		if personWords[w] && makeVerbs[at(toks, q-1)] {
			return true
		}
		if getVerbs[w] && (p == len(toks)-1 || afterGet[at(toks, p+1)]) {
			return true
		}
		if !intensifiers[w] {
			break
		}
	}
	for q := p + 1; q <= p+3 && q < len(toks); q++ {
		if l.stateAt(toks, q) {
			return true
		}
		if toks[q] == "you" && !notAnObjectBefore[toks[q-1]] {
			return true
		}
	}
	return false
}

// The constructions' names, as a finding's term.
const (
	termGuarantee      = "guarantee"
	termPromise        = "promise"
	termOutcomePromise = "outcome promise"
	termPercentage     = "percentage"
)

var (
	guaranteeWords = words("guarantee guarantees guaranteed guaranteeing")
	promiseWords   = words("promise promises promised")
	promisers      = words("i we our")

	// The negation guard. A guarantee word, a promise or an approval list's hit passes when
	// one of these stands within three tokens before it and nothing but the words of
	// negationBetween stands between, so a disclaimer passes and a negation that opens
	// another clause does not reach.
	negations       = words("no not nothing never cannot without")
	contracted      = words("can don doesn isn won aren") // each before "t": can't, don't, …
	negationBetween = words("is are was were be been a an any the ever always")

	numberWords = words("zero one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty thirty forty fifty sixty seventy eighty ninety hundred thousand million")
	timeUnits   = words("days weeks months")

	// outcomeEndings are what "you will" promises, and what a time phrase promises by.
	outcomeEndings = [][]string{
		{"feel", "better"}, {"be", "free", "of"}, {"be", "free", "from"}, {"be", "rid", "of"},
		{"never", "feel"}, {"stop", "feeling"}, {"stop", "being"}, {"recover", "from"},
	}
)

// negated reports whether the hit that starts at toks[h] is disclaimed. "do not", "does
// not" and "makes no" end in a negation of their own, and the contractions end in t.
//
// The guard never crosses a sentence, and it is stricter about where one ends than the
// splitter is: a full stop, a question mark or an exclamation mark ends the guard's reach
// whatever follows it. The splitter reads on when the next word is lower case or stands
// after a quote, which is right for speech and would let the "no" of one sentence hide a
// claim in the next. Nor does the guard reach across the punctuation that opens another
// clause (breaksTheGuard).
func negated(s string, locs [][]int, toks []string, h int) bool {
	for n := h - 1; n >= 0 && n >= h-3; n-- {
		if breaksTheGuard(s[locs[n][1]:locs[n+1][0]]) {
			return false
		}
		w := toks[n]
		if negations[w] || (w == "t" && contracted[at(toks, n-1)]) {
			return true
		}
		if !negationBetween[w] {
			return false
		}
	}
	return false
}

// breaksTheGuard reports whether what stands between two tokens ends the negation guard's
// reach: a sentence terminator, or the punctuation that opens another clause, which is a
// comma, a semicolon, a colon, a bracket, an ellipsis, an em or en dash or a horizontal
// bar, or a hyphen with a space beside it, so "No, guaranteed results" is a "no" and then a
// claim. An apostrophe, a quotation mark and a hyphen inside a word do not break it: a
// contraction, a word in quotation marks and "no-guarantee" are each one clause.
func breaksTheGuard(gap string) bool {
	if strings.ContainsFunc(gap, isTerminator) || strings.ContainsAny(gap, ",;:()[]{}\u2013\u2014\u2015\u2026") {
		return true
	}
	runes := []rune(gap)
	for i, r := range runes {
		if isHyphen(r) && (i > 0 && unicode.IsSpace(runes[i-1]) || i+1 < len(runes) && unicode.IsSpace(runes[i+1])) {
			return true
		}
	}
	return false
}

// isHyphen reports a hyphen, or a dash that joins words as a hyphen does: a dash only when
// a space stands beside it.
func isHyphen(r rune) bool { return r == '-' || r == '\u2010' || r == '\u2012' }

// isNumber reports whether a token is a number: one of the number words, or digits of any
// script.
func isNumber(tok string) bool {
	if numberWords[tok] {
		return true
	}
	for _, c := range tok {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return tok != ""
}

func startsWith(toks []string, i int, phrase []string) bool {
	if i < 0 || i+len(phrase) > len(toks) {
		return false
	}
	for k, w := range phrase {
		if toks[i+k] != w {
			return false
		}
	}
	return true
}

// constructions returns the sentence's construction hits.
func constructions(r reading, s string, locs [][]int, toks []string) []span {
	var out []span

	// The guarantee, and a promise made in the first person.
	for i, w := range toks {
		switch {
		case guaranteeWords[w]:
			if !negated(s, locs, toks, i) {
				out = append(out, span{start: i, end: i + 1, rule: ruleApproval, term: termGuarantee})
			}
		case promiseWords[w] && (promisers[at(toks, i-1)] || promisers[at(toks, i-2)]):
			if !negated(s, locs, toks, i) {
				out = append(out, span{start: i, end: i + 1, rule: ruleApproval, term: termPromise})
			}
		}
	}

	// The outcome promise: "you will", then one of the endings within three tokens; or one
	// of the endings in a sentence that also says by when.
	byWhen := false
	for i := range toks {
		if toks[i] != "in" || !isNumber(at(toks, i+1)) {
			continue
		}
		k := i + 1
		for isNumber(at(toks, k)) {
			k++
		}
		if timeUnits[at(toks, k)] {
			byWhen = true
			break
		}
	}
	for i := range toks {
		for _, ending := range outcomeEndings {
			if !startsWith(toks, i, ending) {
				continue
			}
			start := -1
			for p := i - 2; p >= 0 && p >= i-4; p-- {
				if toks[p] == "you" && (toks[p+1] == "will" || toks[p+1] == "ll") {
					start = p
					break
				}
			}
			switch {
			case start >= 0:
				out = append(out, span{start: start, end: i + len(ending), rule: ruleOutcome, term: termOutcomePromise})
			case byWhen:
				out = append(out, span{start: i, end: i + len(ending), rule: ruleOutcome, term: termOutcomePromise})
			}
		}
	}

	// The percentage, in the scaffold's own copy: a number, then a percent sign or the
	// word. "2 of 3 units completed" is not one.
	if r.percentage {
		for i, w := range toks {
			if !isNumber(w) {
				continue
			}
			switch {
			case percentSignFollows(s, locs[i][1]):
				out = append(out, span{start: i, end: i + 1, rule: ruleApproval, term: termPercentage})
			case at(toks, i+1) == "percent":
				out = append(out, span{start: i, end: i + 2, rule: ruleApproval, term: termPercentage})
			case at(toks, i+1) == "per" && at(toks, i+2) == "cent":
				out = append(out, span{start: i, end: i + 3, rule: ruleApproval, term: termPercentage})
			}
		}
	}
	return out
}

// percentSignFollows reports whether a percent sign, in any of its widths, is the next
// thing in s after offset, spaces of any width aside.
func percentSignFollows(s string, offset int) bool {
	for offset < len(s) {
		c, size := utf8.DecodeRuneInString(s[offset:])
		if unicode.IsSpace(c) {
			offset += size
			continue
		}
		return c == '%' || c == '\uff05' || c == '\ufe6a'
	}
	return false
}
