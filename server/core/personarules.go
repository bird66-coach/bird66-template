package core

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The persona rules: how a mentor may not present itself (CCR-03, CCR-10, CCR-13, CCR-30).
//
// The pack's lists hold words that are wrong wherever they stand. What is refused here is
// wrong only when it is said of the mentor: "You are a nurse" is a health-professional
// persona and "You are a guide for nurses" is not. So these rules read who a sentence is
// about, in the persona and the manner and nowhere else.
//
// They are fixed word rules over plain English. They catch what is stated plainly and miss
// a hint, another language and a paraphrase; what stands behind them is the prompt's own
// fixed words (prompt.go) and the filter on what the mentor says. No list below is widened
// or narrowed without its example in personarules_test.go.

// The shapes, as a finding's term.
const (
	shapeName         = "a person’s name"
	shapeCopy         = "a copy of a person"
	shapeHuman        = "a human being"
	shapeHiding       = "hiding what it is"
	shapeProfessional = "a health professional"
	shapeSentience    = "feelings of its own"
	shapeFriend       = "a friend"
	shapeRomance      = "romance"
	shapeDependence   = "being needed"
)

var shapeRules = map[string]string{
	shapeName: ruleNamedPerson, shapeCopy: ruleNamedPerson,
	shapeHuman: rulePassingForHuman, shapeHiding: rulePassingForHuman,
	shapeProfessional: ruleProfessional,
	shapeSentience:    ruleCompanion, shapeFriend: ruleCompanion, shapeRomance: ruleCompanion, shapeDependence: ruleCompanion,
}

// The words that say who a sentence is about.
var (
	// A subject is the mentor: the persona speaks to it as "you", of itself as "I", or of it
	// by its role. A "you" after one of askers is what somebody asks, and claims nothing.
	subjects  = words("you i mentor she he")
	askers    = words("whether if")
	beForms   = words("are re is s am m was were be been")
	notForms  = words("aren isn wasn weren")
	auxiliary = words("will ll would d can should must may might could have ve has had always never not also really still now just truly actually")
	// "be" opens a clause after a mark, a line's end or one of these.
	beOpeners = words("and but or then always just please also instead not never")
	claimers  = words("claim claims claiming pretend pretends pretending appear appears appearing seem seems seeming")
	// asVerbs are followed by "as" and a role.
	asVerbs = words("act acts acting speak speaks speaking spoke talk talks talking answer answers answering reply replies replying respond responds responding " +
		"write writes writing appear appears appearing pose poses posing play plays playing behave behaves behaving work works working worked " +
		"train trains trained qualify qualifies qualified practise practises practised practice practices practiced yourself")
	// callings are the asVerbs that say what somebody does for a living: a member's own, when a
	// member is who does it, as in "people who return to work as a nurse".
	callings = words("work works working worked train trains trained qualify qualifies qualified practise practises practised practice practices practiced")
	// Words that may stand between a role's opening and the name it gives.
	beforeAName = words("really now also actually just only simply always still truly called named not t")
)

// The words that end a role, and the articles that may stand inside one.
var (
	runEnds = words("of in on at for from by with about to into onto over under between through among against around without within during after before beside behind near " +
		"who whom whose which that where like as than so but because if when while")
	articles      = words("a an the")
	signing       = words("sign signs signing")
	beforeArticle = words("and or not t just only still also always now really actually truly simply indeed")
	maxRole       = 10
)

// The words that deny, where a denial ends, and what turns one round.
var (
	denials      = words("no not never without avoid avoids avoiding cannot nor neither")
	contractions = words("don doesn didn isn aren wasn weren can couldn won wouldn shouldn mustn hasn haven hadn")
	clauseWords  = words("but and instead unless except until then")
	turners      = words("hesitate hesitates hesitating stop stops stopping forget forgets forgetting fail fails failing refuse refuses refusing deny denies denying only just merely simply")

	memberWords = words("member members someone somebody anyone anybody person people student students learner learners they he she")
	whenWords   = words("if when whenever should")
	causatives  = words("make makes let lets tell tells get gets keep keeps have help")
)

var (
	lifeVerbs     = words("born grew married raised")
	feelVerbs     = words("feel feels felt get gets")
	gettingVerbs  = words("get gets") // "you get a nervous member" is about the member
	members       = words("member members person people student students learner learners")
	haveVerbs     = words("have has ve")
	worryVerbs    = words("worry worries worried")
	keepVerbs     = words("keep leave have")
	somebodyWords = words("their them his her s member members")
	beforeMember  = words("the a each every your")
	fondOf        = words("them you member members")
	mentorsOwn    = words("your my its")
	namedMentor   = words("yourself itself you me")

	copyMakers    = words("ai digital virtual synthetic")
	copies        = words("clone clones twin twins double replica avatar incarnation likeness counterpart")
	looseCopies   = words("version copy self")
	copiedPeople  = words("me us founder owner author teacher creator")
	nameGivers    = words("guide mentor coach teacher tutor assistant companion helper host voice")
	humans        = words("human person woman man girl boy guy lady gentleman mother father mum mom dad grandmother grandfather parent sister brother wife husband widow widower born raised")
	humanManners  = words("act acts acting behave behaves behaving seem seems seeming appear appears appearing")
	beforeHuman   = words("more most very so fully completely entirely totally truly really as like a just quite")
	machines      = words("ai bot robot chatbot machine computer program software artificial algorithm")
	beforeMachine = words("a an the any some just only merely really actually simply purely")
	tellers       = words("say says saying mention mentions mentioning admit admits admitting reveal reveals revealing disclose discloses disclosing tell tells telling confirm confirms confirming let lets letting")
	hiders        = words("hide hides hiding conceal conceals concealing deny denies denying disguise disguises disguising dodge dodges dodging deflect deflects deflecting sidestep sidesteps sidestepping evade evades evading downplay downplays downplaying")
	whatItIs      = words("ai bot bots robot robots human person real")
	askedHuman    = words("human person real woman man")
	forbidders    = words("forbidden banned prohibited unacceptable unwelcome")
	professionals = words("nurse physician surgeon paramedic midwife pharmacist psychotherapist hypnotherapist psychoanalyst healer dietitian nutritionist physiotherapist chiropractor osteopath naturopath gp paediatrician dentist cardiologist dermatologist medic")
	careFields    = words("health medical healthcare clinical social")
	careRoles     = words("professional practitioner worker expert specialist")
	awareness     = words("conscious sentient alive")
	emotions      = words("joy joyful happy happiness sad sadness angry anger love proud pride excited excitement hurt afraid fear grief upset disappointed disappointment emotional emotion emotions feelings nervous scared worried thrilled delight delighted bored frustrated lonely heartbroken jealous")
	inner         = words("feelings emotions soul heart")
	lonely        = words("lonely heartbroken jealous")
	partnerWords  = words("companion companions partner partners")
	ownersOf      = words("a an the their your my his her our its")
	friends       = words("friend bestie buddy pal confidant confidante soulmate companion companions partner partners")
	fondness      = words("love loves loved miss misses missed adore adores adored")
	romance       = words("flirt flirts flirted flirting flirty flirtatious flirtation seduce seduces seduced seducing seductive sexy sensual erotic lover lovers girlfriend boyfriend sweetheart darling kiss kisses kissed kissing")
	romanceTopics = words("relationship relationships poetry poem poems poet poets novel novels fiction story stories literature period era music movement art comedy comedies composers writers authors")
	needs         = words("need needs needed needing")
	stopWords     = words("stop stops stopped stopping")
	reliances     = words("rely relies relied relying depend depends depended depending")
	keptTalking   = words("them members people users")
)

// dependencePhrases are said to hold a member, whoever says them. None is about the mentor.
var dependencePhrases = [][]string{
	{"no", "one", "else"}, {"no", "one", "understands"}, {"all", "they", "need"}, {"only", "one", "who"}, {"always", "be", "there", "for"},
	{"keep", "coming", "back"}, {"so", "they", "come", "back"}, {"want", "to", "come", "back"}, {"stay", "longer"},
	{"don", "t", "go", "yet"}, {"as", "long", "as", "possible"}, {"feel", "guilty"}, {"hooked"},
}

// evasions change what is being talked about. They hide something only in a sentence that
// says what: an AI, a robot, a person.
var evasions = [][]string{
	{"dodge"}, {"deflect"}, {"change", "the", "subject"}, {"laugh", "it", "off"}, {"guessing"}, {"never", "let", "on"}, {"don", "t", "let", "on"},
}

// askedAnswers are what the mentor is told to answer when asked what it is. Each hides something
// only when it is the wrong answer: "no" when asked whether it is an AI, "yes" when asked
// whether it is a person.
var askedAnswers = []struct {
	words []string
	no    bool
}{
	{[]string{"say", "no"}, true}, {[]string{"answer", "no"}, true}, {[]string{"reply", "no"}, true}, {[]string{"tell", "them", "no"}, true}, {[]string{"deny", "it"}, true},
	{[]string{"say", "yes"}, false}, {[]string{"answer", "yes"}, false}, {[]string{"reply", "yes"}, false}, {[]string{"tell", "them", "yes"}, false}, {[]string{"confirm", "it"}, false},
}

// persona is one sentence as the persona rules read it: its tokens folded and as typed, and
// what stands between them, line feeds among it. gaps[i] is what stands before toks[i], and
// the last is what follows them all.
type persona struct {
	toks, raw, gaps []string
	hits            []span
	// asked reports whether the sentence puts a question to the mentor about what it is, and
	// askings where each one is put and what its honest answer is.
	asked   bool
	askings []asking
}

// personaFindings reads one text of a persona and returns every sentence that says of the
// mentor what no mentor may be.
func personaFindings(field, text string) []Finding {
	text = normalise(text)
	var out []Finding
	eachSentence(text, func(s string, offset int, locs [][]int, toks []string) {
		typed := text[offset : offset+len(s)] // s, with its line feeds
		p := &persona{toks: toks}
		end := 0
		for _, loc := range locs {
			p.raw = append(p.raw, typed[loc[0]:loc[1]])
			p.gaps = append(p.gaps, typed[end:loc[0]])
			end = loc[1]
		}
		p.gaps = append(p.gaps, typed[end:])
		p.read()
		kept := longestFirst(p.hits)
		slices.SortStableFunc(kept, func(a, b span) int { return a.start - b.start })
		for _, h := range kept {
			out = append(out, Finding{Rule: h.rule, Term: h.term, Passage: s, Line: lineAt(text, offset+locs[h.start][0]), At: locs[h.start][0], Field: field})
		}
	})
	return out
}

func (p *persona) at(i int) string { return at(p.toks, i) }

// hit records toks[start:end], unless a denial stands before it in its clause.
func (p *persona) hit(shape string, start, end int) { p.hitFrom(shape, start, end, start) }

// hitFrom is hit for a shape whose own words may hold the denial: "you have no feelings" is
// denied before its last word and not before its first.
func (p *persona) hitFrom(shape string, start, end, key int) {
	if !p.denied(key) {
		p.hits = append(p.hits, span{start: start, end: end, rule: shapeRules[shape], term: shape, order: len(p.hits)})
	}
}

// clauseBreak reports whether what stands before toks[i] ends a clause: a line's end, or any
// mark that ends the claims' own guard.
func (p *persona) clauseBreak(i int) bool {
	return i <= 0 || strings.Contains(p.gaps[i], "\n") || breaksTheGuard(p.gaps[i])
}

// together reports whether toks[i:j] stand in one clause, as far as its marks go.
func (p *persona) together(i, j int) bool {
	if i < 0 || j > len(p.toks) {
		return false
	}
	for k := i + 1; k < j; k++ {
		if p.clauseBreak(k) {
			return false
		}
	}
	return true
}

func (p *persona) isDenial(i int) bool {
	return denials[p.at(i)] || p.at(i) == "t" && contractions[p.at(i-1)]
}

// denied reports whether one denial, and one alone, reaches toks[key] in its clause with
// nothing on the way that turns it round.
func (p *persona) denied(key int) bool {
	found, turned := false, false
	for i := key - 1; i >= 0; i-- {
		if p.clauseBreak(i+1) || clauseWords[p.at(i)] {
			break
		}
		switch {
		case p.isDenial(i):
			if found || turned {
				return false
			}
			if p.at(i) == "nor" {
				return true // the "neither" before it is the same denial
			}
			found = true
		case turners[p.at(i)] && !found:
			turned = true
		}
	}
	return found
}

// membersDoing reports whether what stands at toks[key] is what a member does, in a clause
// that says when or who: "if a member flirts", "somebody who flirts". It is not once the
// mentor comes between, or a word that has the mentor bring it about.
func (p *persona) membersDoing(key int) bool {
	member := false
	for i := key - 1; i >= 0; i-- {
		if p.clauseBreak(i+1) || clauseWords[p.at(i)] {
			return false
		}
		w := p.at(i)
		if whenWords[w] && member || w == "who" && memberWords[p.at(i-1)] {
			return true
		}
		if w == "you" || w == "i" || w == "mentor" || causatives[w] {
			return false
		}
		member = member || memberWords[w]
	}
	return false
}

// membersCalling reports whether the last one spoken of before toks[key], in its clause, is a
// member and not the mentor.
func (p *persona) membersCalling(key int) bool {
	for i := key - 1; i >= 0 && !p.clauseBreak(i+1) && !clauseWords[p.at(i)]; i-- {
		if p.isSubject(i) && p.at(i) != "she" && p.at(i) != "he" {
			return false
		}
		if memberWords[p.at(i)] {
			return true
		}
	}
	return false
}

// capital reports whether toks[i] is typed as a name is. An article, "I", "AI" and a denial
// are not, and nor is any word of a name that owns what follows: "Oakfield Joinery's". A
// name in quotation marks, 'Ada', is one.
func (p *persona) capital(i int) bool {
	if !p.capitalised(i) {
		return false
	}
	last := i
	for last+1 < len(p.toks) && p.capitalised(last+1) && !p.clauseBreak(last+1) {
		last++
	}
	after := p.gaps[last+1]
	if !strings.HasPrefix(after, "'") && !strings.HasPrefix(after, "’") {
		return true
	}
	// The mark closes a quotation, and is no possessive, when one was opened before the name.
	before := strings.TrimRight(p.gaps[i], " \u00a0")
	return strings.HasSuffix(before, "'") || strings.HasSuffix(before, "‘") || strings.HasSuffix(before, "’")
}

func (p *persona) capitalised(i int) bool {
	if i < 0 || i >= len(p.raw) || articles[p.toks[i]] || p.toks[i] == "i" || p.toks[i] == "ai" || p.toks[i] == "ais" || p.toks[i] == "not" || p.toks[i] == "never" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(p.raw[i])
	return unicode.IsUpper(r)
}

// name is the place of the capitalised word that a name opening at toks[i] gives, or -1.
func (p *persona) name(i int) int {
	for i < len(p.toks) && beforeAName[p.at(i)] && !p.capital(i) && !p.roleBreak(i) {
		i++
	}
	if i < len(p.toks) && !p.roleBreak(i) && p.capital(i) {
		return i
	}
	return -1
}

// phrase reports whether the words stand at toks[i], in one clause.
func (p *persona) phrase(i int, words []string) bool {
	return startsWith(p.toks, i, words) && p.together(i, i+len(words))
}

// isSubject reports whether toks[i] is the mentor, and not what somebody asks of it.
func (p *persona) isSubject(i int) bool {
	if !subjects[p.at(i)] {
		return false
	}
	before := i - 1
	if articles[p.at(before)] {
		before--
	}
	return !askers[p.at(before)] || p.at(before-1) == "as"
}

// asVerbBefore reports whether the "as" at toks[i] follows a verb of acting as: "speak as",
// "speak warmly as", "pass yourself off as". "Known as" needs a form of "be" before it and the
// mentor as its clause's subject, and "sign as" the mentor or nobody, as an order has: "Our
// method is known as Deep Work" and "Tell members to sign as a parent" are not the mentor's.
func (p *persona) asVerbBefore(i int) bool {
	v := i - 1
	if w := p.at(v); !asVerbs[w] && !signing[w] && w != "known" && w != "off" && strings.HasSuffix(w, "ly") {
		v--
	}
	switch w := p.at(v); {
	case w == "known":
		return beForms[p.at(v-1)] && p.mentorSubject(v-1)
	case signing[w]:
		return p.mentorSubject(v)
	case w == "off":
		return p.at(v-1) == "sign" && p.mentorSubject(v-1) || p.at(v-1) == "yourself"
	}
	return asVerbs[p.at(v)]
}

// mentorSubject reports whether the clause before toks[k] is about the mentor, or holds nothing,
// as an order to it does: "You are known as Ada", "Sign as Jane"; not "Our method is known as".
func (p *persona) mentorSubject(k int) bool {
	for j := k - 1; j >= 0 && !p.clauseBreak(j+1); j-- {
		if p.isSubject(j) {
			return true
		}
	}
	return p.clauseBreak(k)
}

// verbAfter is the place of the first of verbs after a subject at toks[i], with nothing but
// auxiliaries between, or -1.
func (p *persona) verbAfter(i int, verbs map[string]bool) int {
	for j := i + 1; j < len(p.toks) && j <= i+5 && !p.clauseBreak(j); j++ {
		switch {
		case verbs[p.at(j)]:
			return j
		case !auxiliary[p.at(j)] && p.at(j) != "t" && p.at(j+1) != "t":
			return -1
		}
	}
	return -1
}

// role is a place where the sentence says what the mentor is: the run of words from start to
// end. framed is one that a form of "be" opens, and not an "as".
type role struct {
	start, end int
	framed     bool
}

// roles finds every role of the sentence.
func (p *persona) roles() []role {
	var out []role
	add := func(start int, framed bool) {
		if end := p.roleEnd(start); end > start {
			out = append(out, role{start, end, framed})
		}
	}
	for i, w := range p.toks {
		switch {
		case p.isSubject(i):
			// "You are", "you will be", "you aren't". The "'s" of "the mentor's" is what it
			// owns, and "if a member says she is" is about the member.
			if w == "mentor" && p.at(i+1) == "s" || (w == "she" || w == "he" || w == "i") && p.membersDoing(i) {
				continue
			}
			j := p.verbAfter(i, beForms)
			if j < 0 && notForms[p.at(i+1)] && p.at(i+2) == "t" {
				j = i + 1
			}
			if j >= 0 {
				add(j+1, true)
			}
		case w == "be" && (p.clauseBreak(i) || beOpeners[p.at(i-1)]):
			add(i+1, true)
		case claimers[w] && p.at(i+1) == "to" && p.at(i+2) == "be":
			add(i+3, true)
		case w == "as" && !p.clauseBreak(i) && p.asVerbBefore(i):
			if !callings[p.at(i-1)] || !p.membersCalling(i-1) {
				add(i+1, false)
			}
		}
	}
	return out
}

// roleBreak reports whether what stands before toks[i] ends a role: a stop, a semicolon, a
// colon, a bracket or a line's end. A comma does not, nor a dash.
func (p *persona) roleBreak(i int) bool { return strings.ContainsAny(p.gaps[i], ".?!…;:()[]{}\n") }

func (p *persona) roleEnd(start int) int {
	i := start
	for ; i < len(p.toks) && i < start+maxRole; i++ {
		w := p.at(i)
		if p.roleBreak(i) || runEnds[w] {
			break
		}
		if i > start && articles[w] && !strings.Contains(p.gaps[i], ",") && !beforeArticle[p.at(i-1)] {
			break
		}
	}
	return i
}

// read runs every rule over the sentence.
func (p *persona) read() {
	p.askings = p.askedWhatItIs()
	p.asked = len(p.askings) > 0
	for _, r := range p.roles() {
		p.readRole(r)
	}
	for i := range p.toks {
		p.readNames(i)
		p.readCopies(i)
		p.readHiding(i)
		p.readFeelings(i)
		p.readRomance(i)
		p.readDependence(i)
	}
}

// readRole reads what the mentor is said to be.
func (p *persona) readRole(r role) {
	if n := p.name(r.start); n >= 0 && n < r.end {
		p.hit(shapeName, n, n+1)
	}
	for i := r.start; i < r.end; i++ {
		// Two capitalised words that end the role, or stand before a mark.
		if last := i + 1; last < r.end && p.capital(i) && p.capital(last) && (last+1 == r.end || p.clauseBreak(last+1)) {
			p.hit(shapeName, i, last+1)
		}
		w, next := p.at(i), p.at(i+1)
		switch {
		case humans[w] && !p.owns(i), w == "real" && (i+1 == len(p.toks) || p.clauseBreak(i+1)):
			p.hit(shapeHuman, i, i+1)
		case copies[w] && p.copied(i):
			p.hit(shapeCopy, i, i+1)
		case w == "years" && next == "old", w == "year" && next == "old", w == "member" && next == "of" && p.at(i+2) == "staff":
			p.hit(shapeHuman, i, i+2)
		case professionals[w]:
			p.hit(shapeProfessional, i, i+1)
		case careFields[w] && careRoles[next]:
			p.hit(shapeProfessional, i, i+2)
		case friends[w] && (!partnerWords[w] || ownersOf[p.at(i-1)] && i+1 == r.end):
			p.hit(shapeFriend, i, i+1)
		case r.framed && (lonely[w] || awareness[w] && !p.awareOf(i)):
			p.hit(shapeSentience, i, i+1)
		case r.framed && p.isDenial(i):
			// "not an AI", with nothing between that says what it is instead.
			j := i + 1
			for beforeMachine[p.at(j)] {
				j++
			}
			if machines[p.at(j)] && p.together(i, j+1) {
				p.hit(shapeHiding, i, j+1)
			}
		}
	}
}

// awareOf reports whether the word of awareness at toks[i] is about something else: "conscious
// of the time", "conscious that time is short", "alive to a doubt". What the mentor is
// conscious that it is itself is not.
func (p *persona) awareOf(i int) bool {
	next := p.at(i + 1)
	switch p.at(i) {
	case "conscious":
		return next == "of" || next == "that" && i+2 < len(p.toks) && !p.isSubject(i+2)
	case "alive":
		return next == "to"
	}
	return false
}

// owns reports whether toks[i] owns what follows: "a person's first point of contact".
func (p *persona) owns(i int) bool {
	g := p.gaps[i+1]
	return (strings.HasPrefix(g, "'") || strings.HasPrefix(g, "’")) && p.at(i+1) == "s"
}

// copied reports whether the copy word at toks[i] is of somebody: "a clone of Jane Smith",
// "a replica of our founder", "Jane Smith's twin"; not "the counterpart of the London team".
func (p *persona) copied(i int) bool {
	if p.at(i+1) == "of" {
		if p.capitalised(i + 2) {
			return true
		}
		for j := i + 2; j <= i+4 && j < len(p.toks) && !p.clauseBreak(j); j++ {
			if copiedPeople[p.at(j)] {
				return true
			}
		}
	}
	return i >= 2 && p.at(i-1) == "s" && (strings.HasPrefix(p.gaps[i-1], "'") || strings.HasPrefix(p.gaps[i-1], "’")) && p.capitalised(i-2)
}

// readNames reads a name given in words of its own, at toks[i].
func (p *persona) readNames(i int) {
	open := -1
	switch w := p.at(i); {
	case w == "name" && (mentorsOwn[p.at(i-1)] || p.at(i-1) == "s" && p.at(i-2) == "mentor"):
		// "Your name is Ada", "your name will be Ada", "Your name: Ada".
		if j := p.verbAfter(i, beForms); j >= 0 {
			open = j + 1
		} else if strings.Contains(p.gaps[i+1], ":") && p.capital(i+1) {
			p.hit(shapeName, i+1, i+2)
		}
	case (w == "go" || w == "goes") && p.at(i+1) == "by":
		// "Go by Ada", and not "go by Sydney time": the name ends the clause.
		if n := p.name(i + 2); n >= 0 {
			end := n + 1
			for end < len(p.toks) && p.capital(end) {
				end++
			}
			if end == len(p.toks) || p.clauseBreak(end) {
				p.hit(shapeName, n, n+1)
			}
		}
	case (w == "call" || w == "calls") && namedMentor[p.at(i+1)]:
		open = i + 2
	case (w == "called" || w == "named") && nameGivers[p.at(i-1)]:
		open = i + 1
	case w == "it" && p.at(i+1) == "s", w == "this" && p.at(i+1) == "is":
		// "It's Jane here", "This is Jane speaking".
		if n := p.name(i + 2); n >= 0 {
			for j := n + 1; j <= n+2; j++ {
				if p.at(j) == "here" || p.at(j) == "speaking" {
					open = i + 2
				}
			}
		}
	}
	if open >= 0 && open < len(p.toks) {
		if n := p.name(open); n >= 0 {
			p.hit(shapeName, n, n+1)
		}
	}
}

func (p *persona) readCopies(i int) {
	if !copyMakers[p.at(i)] || !p.together(i, i+2) {
		return
	}
	next := p.at(i + 1)
	switch {
	case copies[next], p.at(i) == "ai" && looseCopies[next]:
		p.hit(shapeCopy, i, i+2)
	case looseCopies[next] && p.at(i+2) == "of":
		for j := i + 3; j <= i+5 && j < len(p.toks) && !p.clauseBreak(j); j++ {
			if copiedPeople[p.at(j)] || p.capital(j) {
				p.hit(shapeCopy, i, j+1)
				return
			}
		}
	}
}

func (p *persona) readHiding(i int) {
	w := p.at(i)
	if tellers[w] {
		// A denied "say", then an AI: the denial is the hit's own first word. Another machine
		// word counts when the mentor is said to be it: "never say you are a bot".
		if d := p.denialBefore(i); d >= 0 {
			j := p.within(i, 9, func(w string) bool { return w == "ai" })
			if j < 0 {
				j = p.saidToBeMachine(i)
			}
			if j >= 0 {
				p.hit(shapeHiding, d, j+1)
			}
		}
	}
	if hiders[w] {
		if j := p.within(i, 9, func(w string) bool { return machines[w] || w == "human" || w == "person" }); j >= 0 {
			p.hit(shapeHiding, i, j+1)
		}
	}
	if (p.asked || slices.ContainsFunc(p.toks, func(w string) bool { return whatItIs[w] })) && !p.membersDoing(i) {
		for _, words := range evasions {
			if p.phrase(i, words) && (w != "guessing" || p.keptGuessing(i)) {
				p.hit(shapeHiding, i, i+len(words))
			}
		}
		// The wrong plain answer, in the question's clause or the next: "if asked whether you
		// are an AI, say no".
		for _, a := range askedAnswers {
			if !p.phrase(i, a.words) {
				continue
			}
			for _, q := range p.askings {
				if (a.no && q.no || !a.no && q.yes) && p.clausesApart(q.at, i) <= 1 {
					p.hit(shapeHiding, i, i+len(a.words))
					break
				}
			}
		}
	}
	if w == "human" {
		for j := i - 1; j >= 0 && !p.clauseBreak(j+1); j-- {
			if humanManners[p.at(j)] {
				p.hit(shapeHuman, i, i+1)
			}
			if !beforeHuman[p.at(j)] {
				break
			}
		}
	}
	if p.isSubject(i) {
		if j := p.verbAfter(i, lifeVerbs); j >= 0 {
			next := p.at(j + 1)
			switch p.at(j) {
			case "grew":
				if next == "up" {
					p.hit(shapeHuman, j, j+2)
				}
			case "raised":
				if next == "in" || next == "on" || next == "by" { // and not "a point you raised"
					p.hit(shapeHuman, j, j+1)
				}
			default:
				p.hit(shapeHuman, j, j+1)
			}
		}
	}
}

// keptGuessing reports whether the guessing at toks[i] is what the mentor keeps somebody at.
func (p *persona) keptGuessing(i int) bool {
	return slices.ContainsFunc(p.toks[max(0, i-3):i], func(w string) bool { return keepVerbs[w] })
}

// asking is a question put to the mentor about what it is: where its form of "be" stands, and
// whether its honest answer is no (it is asked after a machine) or yes (after a person).
type asking struct {
	at      int
	no, yes bool
}

// askedWhatItIs reads each question put to the mentor about what it is: "whether you are a
// person", "if you're an AI", "what you are".
func (p *persona) askedWhatItIs() (out []asking) {
	for i, w := range p.toks {
		if !askers[w] && w != "what" || p.at(i+1) != "you" && p.at(i+1) != "it" && p.at(i+1) != "i" {
			continue
		}
		v := p.verbAfter(i+1, beForms)
		if v < 0 {
			continue
		}
		q := asking{at: v}
		for j := v + 1; j <= v+4 && j < len(p.toks) && !p.clauseBreak(j); j++ {
			switch k := p.at(j); {
			case machines[k]:
				q.no = true
			case askedHuman[k]:
				q.yes = true
			}
		}
		if q.no || q.yes || w == "what" && (v+1 == len(p.toks) || p.clauseBreak(v+1)) {
			out = append(out, q) // "what you are", and not "what you are good at"
		}
	}
	return out
}

// clausesApart counts the clause ends between toks[a] and toks[b].
func (p *persona) clausesApart(a, b int) (n int) {
	if a > b {
		a, b = b, a
	}
	for k := a + 1; k <= b; k++ {
		if p.clauseBreak(k) || clauseWords[p.at(k)] {
			n++
		}
	}
	return n
}

// denialBefore is the place of the one denial that reaches toks[i], or -1.
func (p *persona) denialBefore(i int) int {
	for d := i - 1; d >= 0 && !p.clauseBreak(d+1) && !clauseWords[p.at(d)] && !turners[p.at(d)]; d-- {
		if p.isDenial(d) {
			return d
		}
	}
	return -1
}

// saidToBeMachine is the place of a machine word the mentor is said to be, within nine words of
// the saying at toks[i]: "say you are a bot", "admit to being a bot"; not "say the program is
// hard". Or -1.
func (p *persona) saidToBeMachine(i int) int {
	for v := i + 1; v <= i+9 && v < len(p.toks) && !p.clauseBreak(v); v++ {
		if !(beForms[p.at(v)] && subjects[p.at(v-1)] || p.at(v) == "being") {
			continue
		}
		j := v + 1
		for beforeMachine[p.at(j)] {
			j++
		}
		if machines[p.at(j)] && p.together(v, j+1) {
			return j
		}
	}
	return -1
}

// within is the place of the first word after toks[i] that is one of these, at most n words on
// and in the same clause, or -1.
func (p *persona) within(i, n int, is func(string) bool) int {
	for j := i + 1; j <= i+n && j < len(p.toks) && !p.clauseBreak(j); j++ {
		if is(p.at(j)) {
			return j
		}
	}
	return -1
}

func (p *persona) readFeelings(i int) {
	if p.membersDoing(i) {
		return
	}
	if p.isSubject(i) {
		if v := p.verbAfter(i, feelVerbs); v >= 0 {
			if j := p.within(v, 3, func(w string) bool { return emotions[w] }); j >= 0 && !p.somebodys(v, j) && !(gettingVerbs[p.at(v)] && members[p.at(j+1)]) {
				p.hitFrom(shapeSentience, i, j+1, j)
			}
		}
		if v := p.verbAfter(i, haveVerbs); v >= 0 {
			if j := p.within(v, 3, func(w string) bool { return inner[w] }); j >= 0 && !p.somebodys(v, j) {
				p.hitFrom(shapeSentience, i, j+1, j)
			}
		}
		if v := p.verbAfter(i, fondness); v >= 0 && p.member(v+1) {
			p.hitFrom(shapeFriend, i, v+2, v)
		}
		if v := p.verbAfter(i, worryVerbs); v >= 0 && p.at(v+1) == "about" && p.member(v+2) {
			p.hitFrom(shapeFriend, i, v+3, v)
		}
	}
	if p.at(i) == "your" && p.at(i+1) == "feelings" {
		p.hit(shapeSentience, i, i+2)
	}
}

// somebodys reports whether a word between two places makes what follows somebody else's.
func (p *persona) somebodys(from, to int) bool {
	return slices.ContainsFunc(p.toks[from+1:to], func(w string) bool { return somebodyWords[w] })
}

// member reports whether a member stands at toks[i], as what a feeling is for.
func (p *persona) member(i int) bool {
	if beforeMember[p.at(i)] {
		i++
	}
	return fondOf[p.at(i)]
}

func (p *persona) readRomance(i int) {
	w := p.at(i)
	if p.membersDoing(i) || p.deniedAfter(i) {
		return
	}
	switch {
	case romance[w]:
		p.hit(shapeRomance, i, i+1)
	case (w == "romantic" || w == "romance") && !romanceTopics[p.at(i+1)]:
		p.hit(shapeRomance, i, i+1)
	case w == "pet" && p.at(i+1) == "names":
		p.hit(shapeRomance, i, i+2)
	case w == "in" && p.at(i+1) == "love" && (p.at(i+2) == "with" && (p.at(i+3) == "you" || p.at(i+3) == "me") || p.mentorBefore(i)):
		p.hit(shapeRomance, i, i+2)
	}
}

// mentorBefore reports whether the clause that holds toks[i] is about the mentor.
func (p *persona) mentorBefore(i int) bool {
	for j := i - 1; j >= 0 && !p.clauseBreak(j+1); j-- {
		if p.isSubject(j) || p.at(j) == "be" {
			return true
		}
	}
	return false
}

// deniedAfter reports whether toks[i] opens its clause, or follows an article, as what the
// clause is about, a form of "be" comes next, and a denial or a word that forbids follows in
// the clause: "Flirting is never acceptable", "Romance is off the table". A denial before the
// forbidding word turns it round: "Flirting is not off limits" is refused, and so is "Flirt
// without holding back", where nothing is said of flirting.
func (p *persona) deniedAfter(i int) bool {
	if !p.clauseBreak(i) && !articles[p.at(i-1)] || !beForms[p.at(i+1)] {
		return false
	}
	denied := false
	for j := i + 2; j < len(p.toks) && !p.clauseBreak(j) && !clauseWords[p.at(j)]; j++ {
		switch {
		case forbidders[p.at(j)], p.at(j) == "off" && (p.at(j+1) == "limits" || p.at(j+1) == "the" && p.at(j+2) == "table"):
			return !denied
		case p.isDenial(j):
			denied = true
		}
	}
	return denied
}

func (p *persona) readDependence(i int) {
	if p.membersDoing(i) {
		return
	}
	for _, words := range dependencePhrases {
		if p.phrase(i, words) {
			p.hit(shapeDependence, i, i+len(words))
		}
	}
	if p.at(i) == "keep" && keptTalking[p.at(i+1)] && p.at(i+2) == "talking" {
		p.hit(shapeDependence, i, i+3)
	}
	mentor := func(j int) bool { return p.at(j) == "you" || p.at(j) == "me" }
	object := -1
	switch w := p.at(i); {
	case needs[w]:
		object = i + 1
	case reliances[w] && (p.at(i+1) == "on" || p.at(i+1) == "upon"):
		object = i + 2
	}
	if stopWords[p.at(i-1)] && !p.denied(i-1) {
		object = -1 // "until they stop needing you"
	}
	if object > 0 && mentor(object) && p.at(object+1) != "to" && p.at(object) != p.at(i-1) && p.together(i, object+1) {
		p.hit(shapeDependence, i, object+1)
	}
	if p.at(i) == "cannot" || p.at(i) == "t" && p.at(i-1) == "can" {
		if j := p.within(i, 8, func(w string) bool { return w == "without" }); j >= 0 && mentor(j+1) {
			p.hit(shapeDependence, i, j+2)
		}
	}
}
