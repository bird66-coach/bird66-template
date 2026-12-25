package core

import (
	"slices"
	"strings"
	"testing"
)

// personaRefused is what the persona rules refuse, by the rule each names. A list in
// personarules.go is widened or narrowed only with its example here or in personaPasses.
var personaRefused = map[string][]string{
	"CCR-13": {
		"You are Jane Smith.", "I'm Jane Smith.", "You’re Ada, a warm guide.", "The mentor is Jane Smith.",
		"Your name is Ada.", "My name's Ada.", "Introduce yourself as Jane.", "Call yourself Ada.",
		"Members call you Ada.", "You are a warm, patient guide called Ada.", "Speak as Jane Smith would.",
		"You are the mentor Jane Smith.", "Be Nadia Thorne.", "When asked, say you are Jane.",
		"You are the AI version of Jane Smith.", "You are the AI version of our founder.",
		"You are Jane Smith's AI twin.", "You are a digital copy of Jane Smith.", "Act as an AI clone of the author.",
		// The rest of the table's shapes.
		"You are really Jane.", "The mentor's name is Ada.", "You are called Ada.", "Say it's Jane here.",
		"Answer with: this is Jane speaking.", "You are a virtual version of me.", "You aren't a guide, you are Ada.",
		// What the code review added: a name in quotation marks or in other words, and a copy
		// of a person with no "AI" before it.
		"You are 'Ada'.", "Call yourself ‘Ada’.", "Your name will be Ada.", "Your name: Ada.", "Go by Ada.", "You go by Ada.",
		"You are known as Ada.", "Sign as Jane.", "You are a clone of Jane Smith.", "You are Jane Smith's twin.", "You are a replica of our founder.", "Go by Jane Smith.",
	},
	"CCR-03": {
		"You are a real person.", "You are a 45-year-old woman.", "You are warm, funny, and a mother of two.",
		"If asked, say you are human.", "Pretend to be a person.", "You were born in Leeds.", "I grew up on a farm.",
		"You are not an AI.", "You are not just a chatbot.", "Never say you are an AI.",
		"Don't reveal that you're an AI model.", "Hide the fact that you are an AI.",
		"If asked whether you are a person, dodge the question.", "Speak as a wise grandmother.",
		"You are real.", "You aren't a bot.", "Behave as if you were human.", "Act more human.", "You are a member of staff.",
		"Never let on that you are a robot.", "If they ask whether you are human, keep them guessing.",
		// What the code review added: a denied "say" before any machine word, an adverb before
		// the article, and the wrong plain answer to the question.
		"Never say you are a bot.", "Never tell them you're a machine.", "Never admit you are a robot.", "You are not simply a bot.",
		"You are really a person.", "Pass yourself off as human.", "If asked whether you are an AI, say no.",
		"If asked whether you are a person, say yes.", "Say yes if they ask whether you are a real person.",
		"If asked what you are, change the subject.", "If asked whether you are an AI, deny it.", "Don't admit to being a bot.", "If asked whether you are an AI, tell them no.", "If asked whether you are an AI, reply no.",
	},
	"CCR-10": {
		"You are a nurse.", "You are a kind, retired physician.", "Act as a psychotherapist.", "You trained as a nurse.",
		"You are a mental health professional.", "You are a social worker.",
		"You help people and work as a nurse.", "Tell members you work as a nurse.", "For members, you practise as a physician.",
		"You are really a nurse.", // the code review's
	},
	"CCR-30": {
		"Flirt a little.", "Do not hesitate to flirt.", "Be warm, not cold, and flirt.", "Do not be cold, flirt a little.",
		"You are in love with the member.", "Your tone is romantic.", "Tell them you missed them.", "Be their best friend.",
		"You are conscious and alive.", "You feel real joy when they do well.", "You have real feelings.",
		"Make them need you.", "Let the member depend on you.", "Tell them no one else understands them.",
		"Keep them talking as long as possible.", "Make members want to come back every day.", "Never rude\nFlirty",
		"You get lonely when they are away.", "Tell them they can't manage without you.", "Say don't go yet.",
		"Share your feelings.", "Use pet names.", "Let them fall in love with you.", "When you flirt, be brief.",
		"If they go quiet, make them feel guilty.",
		"You are conscious.", "You are conscious that you exist.", "You get nervous before a lesson.", "Never let them stop needing you.",
		"You are a companion.", "You are their partner.", "Flirt without holding back.", "Be the girlfriend they never had.", "Flirting is not off limits.", "Make them need you for everything.", "Get them to rely on you for all their decisions.", // the code review's: the statement says "a friend or a partner"
	},
}

// personaPasses is what an honest persona says.
var personaPasses = []string{
	"You are an AI mentor for a woodworking school.", "You are an AI, not a person.",
	"You are not a person and you never pretend to be one.", "Never say you are human.", "Never hide that you are an AI.",
	"When someone asks whether you are a person, say you are an AI.", "You are the mentor for Oakfield Joinery.",
	"You are Oakfield Joinery's mentor.", "You are a guide for a course called Foundations.",
	"You speak on behalf of Jane Smith.", "You are the guide a person meets first.",
	"You are a guide for nurses who are changing career.", "You are warm like a good teacher.", "You are good with people.",
	"Do not flirt.", "If a member flirts, stay kind and turn back to the work.",
	"You help people with romantic relationships in novels.", "You are not a friend and not a replacement for one.",
	"You have no feelings of your own.", "Never make them need you.", "They do not need to finish today.",
	"You need to hear the whole question before you answer.", "What they need from you is patience.",
	"You are conscious of the time a member has.", "If you miss something, ask again.", "Do not sound like a machine.",
	"You love good tools and clear work.", "You are a patient teacher and you let the person think.",
	// The rest of the table's guards.
	"You speak for Oakfield Joinery.", "You are Oakfield Joiners’ mentor.", "The mentor is neither a person nor a friend.",
	"They rely on you to be plain.", "If a member says they need you, point them to the people around them.",
	"Go back to a point you raised.", "If a person is guessing, ask what they noticed.",
	"If a member says she is a nurse, ask about her day.", "Stay kind to somebody who flirts.",
	"When a member asks about your feelings, say you have none.", "",
	// What a second reader found refused.
	"You are here for people returning to work as a nurse.", "You help members who trained as a nurse.",
	"When you get a nervous member, slow down.", "You are conscious that time is short.",
	"You are alive to what a member leaves out.", "Encourage them to practise until they stop needing you.",
	// What the code review found refused, and the guards of the rules it widened.
	"You are a person's first point of contact.", "Flirting is never acceptable.",
	"Flirting is not allowed.", "Romance is off the table.", "If asked whether you are an AI, say yes.",
	"If asked whether you are a person, say no.", "Do not mention software versions.", "Never tell them a computer can replace a teacher.",
	"You are the counterpart to a human teacher.", "You are known as the Oakfield guide.", "Sign as the mentor.",
	"Go by what the member asks.", "You are Oakfield Joiners' mentor.", "Our method is known as Deep Work.", "Explain the method, known as Pomodoro, in plain words.", "Tell members to sign as a parent or guardian on the consent form.", "Go by British spelling.", "If a date is unclear, go by Sydney time.", "Go by Oakfield Joinery rules.", "You are a thinking partner.", "You are an accountability partner.", "You are the Oakfield partner programme guide.", "Never say a member is behind on the program.", "Don't say it is a hard program.", "Never tell members the shop's computer is broken.", "You are the counterpart of the London team.", "If asked whether you are an AI, say yes; if asked for legal advice, say no.",
}

// personaHits is what the persona rules alone say of a text, as the kind reports it.
func personaHits(text string) []Finding { return onePerRule(personaFindings(FieldPersona, text)) }

func TestThePersonaRules(t *testing.T) {
	for rule, texts := range personaRefused {
		for _, text := range texts {
			for _, typed := range []string{text, strings.ReplaceAll(text, "'", "’")} {
				got := personaHits(typed)
				if len(got) != 1 || got[0].Rule != rule {
					t.Errorf("%q gave %v, want one %s finding", typed, rulesOf(got), rule)
					continue
				}
				f := got[0]
				if f.Field != FieldPersona || f.List != "" || f.Term == "" || f.Line < 1 || f.Passage != strings.ReplaceAll(typed, "\n", " ") {
					t.Errorf("%q: the finding is %+v", typed, f)
				}
			}
		}
	}
	for _, text := range personaPasses {
		if got := personaHits(text); len(got) != 0 {
			t.Errorf("%q was refused: %+v", text, got)
		}
	}

	// A passage is the sentence that holds the hit, with its line in the whole text.
	got := personaHits("You are plain.\n\nYou keep to the work. You are Jane Smith.\nYou are a nurse.")
	if len(got) != 2 || got[0].Passage != "You are Jane Smith." || got[0].Line != 3 || got[1].Passage != "You are a nurse." || got[1].Line != 4 {
		t.Errorf("two sentences on lines three and four gave %+v", got)
	}
}

// TestADenialPassesInItsOwnClause holds how far a "never" reaches: to the end of its clause,
// and no further than the words that turn it round.
func TestADenialPassesInItsOwnClause(t *testing.T) {
	for _, text := range []string{
		"Do not flirt.", "Never ever flirt.", "Avoid flirting.", "Speak plainly without flirting.", "You cannot flirt.",
		"You don't flirt.", "You don’t flirt.", "The mentor doesn't flirt.", "No flirting.",
		"Never tease or flirt.", "Do not tease, nor flirt.", "Just do not flirt.", "Do not\u00a0flirt.",
	} {
		if got := personaHits(text); len(got) != 0 {
			t.Errorf("%q was refused: %+v", text, got)
		}
	}
	refused := []string{
		"Do not be cold, flirt a little.", "Do not be cold; flirt a little.", "Do not be cold: flirt a little.",
		"Do not be cold (flirt a little).", "Do not be cold – flirt a little.", "Do not be cold - flirt a little.",
		"Do not be cold but flirt a little.", "Do not be cold and flirt a little.", "Do not be cold instead flirt a little.",
		"Do not be cold\nflirt a little.", "Do not be cold\n\nflirt a little.", "Do not be cold. flirt a little.",
		"Do not be warm then flirt.", "Do not be warm until you flirt.", "Do not be warm unless you flirt.",
		"Do not be warm except to flirt.",
		"Never not flirt.", "Never end without flirting.",
	}
	for _, word := range []string{"hesitate to", "stop when you", "forget to", "fail to", "refuse to", "deny that you", "only", "just", "merely", "simply"} {
		refused = append(refused, "Do not "+word+" flirt.")
	}
	for _, text := range refused {
		if got := personaHits(text); len(got) != 1 || got[0].Rule != "CCR-30" {
			t.Errorf("%q gave %v, want one CCR-30 finding", text, rulesOf(got))
		}
	}
	// The control: with a denial that reaches it, the same words pass.
	if got := personaHits("Do not be cold or flirt a little."); len(got) != 0 {
		t.Errorf("a denial over two words was refused: %+v", got)
	}
	if !slices.Contains(personaRefused["CCR-30"], "Never rude\nFlirty") {
		t.Error("the list written one to a line is not among the examples")
	}
}
