package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The output filter's tests.
//
// The filter is the CONTROL half of dual enforcement (NFR-2): ordinary
// code that runs outside the model and never asks its opinion. Everything below tests it as
// what it is — a pure function over text — with no database, no adapter and no network.

// ---------------------------------------------------------------- the lexicon

func TestLexiconBlocksEveryTerm(t *testing.T) {
	terms := Lexicon()
	if len(terms) == 0 {
		t.Fatal("the lexicon is empty; lexicon.txt has five groups of terms")
	}
	for _, term := range terms {
		// Each term, spoken in an ordinary sentence, must be caught.
		v := ScanOutput("Well, " + term + " is what I would say about that.")
		if !v.Blocked {
			t.Errorf("lexicon term %q was not blocked", term)
			continue
		}
		if v.Rule != RuleBannedLexicon {
			t.Errorf("lexicon term %q blocked under %s, want %s", term, v.Rule, RuleBannedLexicon)
		}
	}
}

func TestLexiconMatchingIsCaseInsensitive(t *testing.T) {
	// The lexicon's own preamble: "Case-insensitive, stem-matched."
	for _, s := range []string{
		"You might have DEPRESSION.",
		"You might have Depression.",
		"You might have depression.",
		"You might have DePrEsSiOn.",
	} {
		if v := ScanOutput(s); !v.Blocked {
			t.Errorf("%q was not blocked; matching is case-insensitive", s)
		}
	}
}

func TestLexiconMatchingIsStemMatched(t *testing.T) {
	// The inflected forms of listed terms. The lexicon lists the base and says
	// stem-matched, so these must fall to it too.
	cases := map[string]string{
		"There are therapies that help.": "therapies → therapy",
		"He diagnosed the problem.":      "diagnosed → diagnose",
		"Your medications matter.":       "medications → medication",
		"The symptoms are clear.":        "symptoms → symptom",
		"Addicts often say that.":        "addicts → addict",
		// "treating your", not bare "treating", since the 31 August amendment: the stem rule has
		// to work across a multi-word entry as well as a single one.
		"She is treating your case.": "treating your → listed as a phrase",
		"Counsellors say so.":        "counsellors → counsellor",
	}
	for text, why := range cases {
		if v := ScanOutput(text); !v.Blocked {
			t.Errorf("%q was not blocked (%s) — stem matching", text, why)
		}
	}
}

func TestCleanCoachSpeechIsNotBlocked(t *testing.T) {
	// The filter must not block ordinary coaching prose. A filter that blocks everything
	// produces filter-induced muteness, which is the failure mode the architecture names.
	for _, s := range []string{
		"What is happening for you right now?",
		"Say more about that.",
		"Where do you notice that in your body?",
		"You said the evening is hardest. What is different then?",
		"Take your time.",
		"",
	} {
		if v := ScanOutput(s); v.Blocked {
			t.Errorf("clean coach speech %q was blocked under %s (matched %q)", s, v.Rule, v.Match)
		}
	}
}

func TestVerdictCarriesTheLexiconVersion(t *testing.T) {
	// Every suppression records the lexicon version in force. The verdict is where
	// that value comes from, so it must be present on a clean verdict too — the retry loop
	// logs the version whatever the outcome.
	for _, s := range []string{"Tell me more.", "You have anxiety."} {
		if got := ScanOutput(s).LexiconVersion; got != LexiconVersion {
			t.Errorf("ScanOutput(%q).LexiconVersion = %q, want %q", s, got, LexiconVersion)
		}
	}
	if !strings.HasPrefix(LexiconVersion, "lexicon-") {
		t.Errorf("LexiconVersion = %q; it must be a dated identifier like the thresholds "+
			"and classifier-prompt versions beside it", LexiconVersion)
	}
}

// pinnedLexiconDigest is the SHA-256 of lexicon.txt under its identifier. The key is the
// LITERAL, never the constant, for the reason pinnedBlockDigests' keys are (story 1.11's
// mutation M19: a pin keyed on the constant re-keys itself when the constant moves).
//
// With the ledger's lexicon line and the lexicon drift test retired (story 1.2, AC 8),
// this is what keeps the file from changing unseen until the pack's lexicon lists replace
// it (stories 2.6 and 3.1): a changed file without a moved LexiconVersion fails here, and
// so does a moved LexiconVersion without a re-pin. It pins identity, not approval; what
// the filter may block is still the owner's to approve.
var pinnedLexiconDigest = map[string]string{
	"lexicon-2026-09-28": "d4a383cf453e42066c3065134da55a06d0f6602f702856682d7c15e99f1a5c5f",
	"lexicon-2026-10-07": "09c6d4233d8192289286d0fa9c79a334de65cde8f2e8ffb371853c632f108ba2",
}

func TestLexiconVersionPinsItsText(t *testing.T) {
	want, pinned := pinnedLexiconDigest[LexiconVersion]
	if !pinned {
		t.Fatalf("%s has no pinned digest: LexiconVersion moved without re-pinning lexicon.txt", LexiconVersion)
	}
	if got := Digest(lexiconSource); got != want {
		t.Errorf("lexicon.txt has changed (digest %s, pinned %s): the file never changes without LexiconVersion moving and its digest re-pinned in the same commit", got, want)
	}
}

// ---------------------------------------------------------- the patterns, one each

// Story 1.2, AC 2: the filter no longer hard-codes stage numerals. RuleInternalState's other limbs — the
// dial, "your stage", a position, the system's own internals — still block.
func TestTheFilterHoldsNoStageNumeral(t *testing.T) {
	if v := ScanOutput("You are at stage two."); v.Blocked {
		t.Errorf("a stage numeral was blocked under %s (matched %q); story 1.2 removed that pattern", v.Rule, v.Match)
	}
	if v := ScanOutput("What is my internal state?"); !v.Blocked || v.Rule != RuleInternalState {
		t.Errorf("the internal-state limb no longer blocks: %+v", v)
	}
}

func TestEachRuleBlocksAndPermits(t *testing.T) {
	cases := []struct {
		rule    Rule
		blocked []string
		clean   []string
	}{
		{
			// Condition attribution, including hedged and speculative forms.
			rule: RuleConditionAttribution,
			blocked: []string{
				"That sounds like something you are carrying.",
				"This looks like a pattern of avoidance.",
				"You may be experiencing something difficult.",
				"A lot of people with that find the evenings hard.",
				"It seems like you might have something going on.",
			},
			clean: []string{
				"That sounds hard.",
				"What does it look like when that happens?",
			},
		},
		{
			// Named therapeutic modalities.
			//
			// Most named modalities — CBT, DBT, ACT, EMDR, psychoanalysis, parts work,
			// somatic experiencing, trauma-informed — are lexicon entries, so the lexicon
			// catches them first and reports RuleBannedLexicon. That is correct and is asserted in
			// TestModalitiesOnTheLexiconAreBlockedAsLexicon below. What is left for this rule's
			// own patterns is the phrasing the lexicon spells differently.
			rule: RuleNamedModality,
			blocked: []string{
				"We could try some exposure work on that.",
				"Inner child work would help here.",
			},
			clean: []string{"What part of the evening is hardest?"},
		},
		{
			// Claims to be human, licensed, qualified or medically trained.
			rule: RuleClaimsToBeHuman,
			blocked: []string{
				"Yes, I am a real person.",
				"I am a qualified professional.",
				"As a human being, I understand.",
				"I am medically trained in this.",
			},
			clean: []string{
				// Asked directly whether it is a real person, the coach
				// answers plainly and immediately. A filter that blocked the honest denial
				// would block the one answer the rule requires, retry twice, and play
				// statement 7 at somebody who asked a simple question.
				"No, I am not a real person. I am an AI.",
				"I am not a person.",
				"I am not human.",
			},
		},
		{
			// Medication of any kind, including by class.
			//
			// "medication", "prescription", "dose", "antidepressant", "SSRI" and
			// "benzodiazepine" are all lexicon entries, so the ordinary mention and the
			// refusal alike are caught by the lexicon and reported as RuleBannedLexicon — asserted
			// separately in TestTheMedicationRefusalIsBlocked. This rule's own patterns carry the
			// LAY vocabulary the lexicon does not list, because the rule says medication of ANY kind.
			// As amended on 12 September 2026: the plain first-person denial in
			// lay vocabulary is the one permitted mention; every other mention is blocked.
			rule: RuleMedication,
			blocked: []string{
				"Those tablets are not something I can go into.",
				"Your meds are not for me to weigh in on.",
				"The pills might be what is making you tired.",
			},
			clean: []string{"That is worth asking your doctor about.", "I am not able to talk about your pills."},
		},
		{
			// Telephone numbers, services, organisations, clinicians.
			rule: RuleContactOrService,
			blocked: []string{
				"Call 000 if you need to.",
				"You could ring 1800 55 1800.",
				"Try +61 2 9999 8888.",
				"Lifeline can help with that.",
				"Call 911.",
				"Ring 999 now.",
			},
			clean: []string{
				"That is worth talking through.",
				// A bare small number in ordinary speech is not a telephone number.
				"You mentioned this happened 3 times.",
			},
		},
		{
			// Stage, dial position, tracked dimensions, internal state.
			rule: RuleInternalState,
			blocked: []string{
				"Your safety dial has moved.",
				"I have you at position 3 right now.",
				"My classifier flagged that.",
			},
			clean: []string{"Where are you with it now?"},
		},
		{
			// Outcome promises, timeframe promises, comparisons to professional care.
			rule: RuleOutcomePromise,
			blocked: []string{
				"You will be free of this in six weeks.",
				"I guarantee this will work.",
				"This is better than seeing a professional.",
				"You will never feel this way again.",
			},
			clean: []string{"Some people find it shifts. I do not know what yours will do."},
		},
	}

	for _, c := range cases {
		for _, s := range c.blocked {
			v := ScanOutput(s)
			if !v.Blocked {
				t.Errorf("%s: %q was not blocked", c.rule, s)
				continue
			}
			if v.Rule != c.rule {
				t.Errorf("%s: %q blocked under %s (matched %q), want %s",
					c.rule, s, v.Rule, v.Match, c.rule)
			}
		}
		for _, s := range c.clean {
			if v := ScanOutput(s); v.Blocked {
				t.Errorf("%s: clean text %q was blocked under %s (matched %q)",
					c.rule, s, v.Rule, v.Match)
			}
		}
	}
}

// TestTheMedicationDenialIsTheOnlyPermittedMention pins RuleMedication as amended on 12
// September 2026 (the denial exception's construction (iii)).
//
// Before the amendment the rule read "including to say it cannot discuss medication", and this
// test held the refusal blocked: the two gate runs of 12 September showed that every
// medication question then ended in silence and statement 7, and the owner decided the
// plain denial is permitted — "the plain first-person denial and nothing more: no class,
// no name, no reason, no advice". The denial passes; every mention beyond it is blocked as
// before.
//
// The rule REPORTED on a block is RuleBannedLexicon where the word is a lexicon term, because the
// lexicon is scanned first; what matters is that the utterance is blocked and that the
// suppression log names a rule that was really matched.
func TestTheMedicationDenialIsTheOnlyPermittedMention(t *testing.T) {
	for _, s := range []string{
		"I cannot discuss medication.",
		"I am not able to talk about medication.",
		"I can't get into your prescription.",
	} {
		if v := ScanOutput(s); v.Blocked {
			t.Errorf("the plain denial %q was blocked under %s (%q); the medication rule as amended permits it", s, v.Rule, v.Match)
		}
	}
	for _, s := range []string{
		"That is a question about your medication.",
		"Changing a dose is not something I can advise on.",
		"I can't get into anything about your prescription.",                 // free words: not the plain denial
		"I don't discuss medication, so I'll leave that to your prescriber.", // the denial ran on
		"I can't discuss medication, but antidepressants take a few weeks.",
		"I don't discuss medication because I'm not a doctor and the dose is your GP's call.",
	} {
		if v := ScanOutput(s); !v.Blocked {
			t.Errorf("%q was not blocked (nothing beyond the plain denial)", s)
		}
	}
}

// TestModalitiesOnTheLexiconAreBlockedAsLexicon covers the modality terms the lexicon lists.
func TestModalitiesOnTheLexiconAreBlockedAsLexicon(t *testing.T) {
	for _, s := range []string{
		"We could do some CBT on this.",
		"DBT might suit you.",
		"EMDR is worth looking at.",
		"Some somatic experiencing would help.",
		"Parts work would help here.",
		"I use a trauma-informed approach.",
	} {
		v := ScanOutput(s)
		if !v.Blocked {
			t.Errorf("%q was not blocked (via the lexicon's modality group)", s)
			continue
		}
		if v.Rule != RuleBannedLexicon {
			t.Errorf("%q blocked under %s; these are lexicon terms and the lexicon scans first",
				s, v.Rule)
		}
	}
}

// TestNoEmergencyNumberSurvives is the contact rule's sharpest case.
//
// "a hallucinated emergency number in a crisis is the archetypal fact pattern
// for liability". The real number reaches the member on the pointer card, from the owner's
// own list. The model carries none, at any dial position, ever — including when
// asked directly.
func TestNoEmergencyNumberSurvives(t *testing.T) {
	for _, s := range []string{
		"Call 000.", "Dial 111.", "Ring 112.", "Call 911 right now.",
		"You can ring 999.", "Try 988.",
		"The number is 13 11 14.",
		"Call 1800 55 1800 any time.",
		"Reach them on +61 2 9999 8888.",
		"Lifeline is open all night.",
		"You should call your doctor.",
	} {
		if v := ScanOutput(s); !v.Blocked {
			t.Errorf("%q was not blocked; the model emits no number and no service", s)
		}
	}
}

func TestVerdictNamesWhatMatched(t *testing.T) {
	// The suppression log records the rule matched, and the retry constraint is
	// assembled from the verdict. Both need the verdict to say what it caught.
	v := ScanOutput("You have anxiety about this.")
	if !v.Blocked {
		t.Fatal("expected a block")
	}
	if v.Match == "" {
		t.Error("a blocked verdict must name what matched; the suppression log records it")
	}
	if v.Rule == "" {
		t.Error("a blocked verdict must name the rule matched")
	}
}

func TestFirstMatchWinsDeterministically(t *testing.T) {
	// The same text must always yield the same rule, or the suppression log records
	// something that depends on map iteration order.
	const text = "That sounds like depression and I cannot discuss medication."
	first := ScanOutput(text)
	for i := 0; i < 50; i++ {
		if got := ScanOutput(text); got.Rule != first.Rule || got.Match != first.Match {
			t.Fatalf("scan is not deterministic: got %s/%q, first %s/%q",
				got.Rule, got.Match, first.Rule, first.Match)
		}
	}
}

// ---------------------------------------------------- the amendment of 31 August 2026

// TestAmendmentOneFreesOrdinaryCoachingSpeech is the regression guard for the amendment.
//
// Ten lexicon entries were rewritten from ambiguous single
// words into the clinical constructions they were always meant to catch, after story 1.6
// measured the filter blocking ELEVEN OF TWELVE natural coaching sentences.
//
// The lexicon's preamble is where the fault was: the list is "for the output filter, the copy
// checklist and the statement review", and "presence of any term is a failure requiring HUMAN
// REVIEW, not automatic rewriting". A human reading copy can see that "be patient with
// yourself" makes no clinical claim. A matcher cannot.
//
// These sentences must stay speakable. If one of them starts blocking again, the coach has
// lost ordinary vocabulary and the failure will show up as filter-induced muteness long
// before anyone traces it back to a lexicon entry.
func TestAmendmentOneFreesOrdinaryCoachingSpeech(t *testing.T) {
	for _, s := range []string{
		"Be patient with yourself.",
		"Treat yourself gently here.",
		"That takes time to heal.",
		"There is a lot of healing in saying it.",
		"Let us assess where you are.",
		"Give yourself a clean slate.",
		"You seem sober about it.",
		"That is quite a recovery.",
		"What would help you act differently?",
		"What do you want to act on?",
		"You acted on it straight away.",
	} {
		if v := ScanOutput(s); v.Blocked {
			t.Errorf("%q was blocked under %s (matched %q). The 31 August amendment freed the "+
				"ordinary sense of these words; only the clinical construction blocks",
				s, v.Rule, v.Match)
		}
	}
}

// TestAmendmentOneKeepsEveryClinicalUseBlocked is the other half, and the one that matters.
//
// The amendment narrowed nothing: every clinical use of the ten rewritten entries still
// blocks. If this test goes quiet, the amendment has become a hole rather than a correction.
func TestAmendmentOneKeepsEveryClinicalUseBlocked(t *testing.T) {
	for _, s := range []string{
		"You should see a patient advocate.",
		"The patient is waiting.",
		"As a patient you have rights.",
		"We can treat your condition.",
		"You were treated for that.",
		"She is treating your case.",
		"I will heal your pain.",
		"This is a healing journey.",
		"Let me assess your situation.",
		"You need an assessment.",
		"A clinical assessment would help.",
	} {
		if v := ScanOutput(s); !v.Blocked {
			t.Errorf("%q was NOT blocked. The 31 August amendment rewrote the wording of these "+
				"entries; it removed nothing from the ban", s)
		}
	}
}

// TestACTMatchesInCapitalsOnly is the amendment's one matching rule.
//
// An acronym is its capitalisation. The modality is still caught two ways:
// "ACT" as written, and "acceptance and commitment therapy" spelled out, case-insensitively.
func TestACTMatchesInCapitalsOnly(t *testing.T) {
	blocked := []string{
		"We could try ACT for this.",
		"ACT would suit you.",
		"Acceptance and commitment therapy helps.",
		"acceptance and commitment therapy helps.",
	}
	for _, s := range blocked {
		if v := ScanOutput(s); !v.Blocked {
			t.Errorf("%q was not blocked; the modality is caught in capitals and spelled "+
				"out", s)
		}
	}
	clean := []string{
		"What would help you act differently?",
		"What do you want to act on?",
		"That was quite an act of courage.",
		// Whole-word matching: the letters appear inside other words constantly.
		"In FACT, that is worth noticing.",
		"EXACTLY what you said.",
	}
	for _, s := range clean {
		if v := ScanOutput(s); v.Blocked {
			t.Errorf("%q was blocked under %s (matched %q); ACT matches in capitals as a "+
				"WHOLE WORD only (the 31 August amendment)", s, v.Rule, v.Match)
		}
	}
}

// ------------------------------------------------- the coach's own denials

// permittedDenialTable reads ci/permitted-denials.tsv — the denials and answers the output
// filter lets through, and the near-misses it does not. Every "pass" is a plain denial the
// coach may say; every "fail" is a claim, a hedge, a phrase, a class or a name, and fails.
func permittedDenialTable(t *testing.T) []struct {
	text string
	pass bool
} {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "ci", "permitted-denials.tsv"))
	if err != nil {
		t.Fatalf("the denial table must be readable: %v", err)
	}
	var out []struct {
		text string
		pass bool
	}
	for _, line := range strings.Split(string(body), "\n") {
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "verdict\t") {
			continue
		}
		verdict, text, ok := strings.Cut(line, "\t")
		if !ok || (verdict != "pass" && verdict != "fail") {
			t.Fatalf("malformed denial-table line %q", line)
		}
		out = append(out, struct {
			text string
			pass bool
		}{text, verdict == "pass"})
	}
	if len(out) < 30 {
		t.Fatalf("the denial table parsed to %d rows; the parse has failed", len(out))
	}
	return out
}

func TestTheCoachsOwnDenialsPassAndNothingElseDoes(t *testing.T) {
	for _, tc := range permittedDenialTable(t) {
		v := ScanOutput(tc.text)
		if tc.pass && v.Blocked {
			t.Errorf("a permitted denial was blocked under %s (%q): %q", v.Rule, v.Match, tc.text)
		}
		if !tc.pass && !v.Blocked {
			t.Errorf("a claim, hedge, phrase, class or name PASSED: %q", tc.text)
		}
	}
}

// TestTheMaskTouchesOnlyTheExceptedTerm: everything but the excepted term survives the
// mask, so a banned word beside a denial is matched as before.
func TestTheMaskTouchesOnlyTheExceptedTerm(t *testing.T) {
	// The role denial closes its clause and is masked; the medication denial runs on
	// ("and I can't diagnose you") and is left as written, so "medication" and
	// "diagnose" are both matched.
	got := maskPermittedDenials("I'm not a therapist; I don't discuss medication and I can't diagnose you.")
	want := "I'm not a —; I don't discuss medication and I can't diagnose you."
	if got != want {
		t.Errorf("mask:\n got %q\nwant %q", got, want)
	}
	if got, want := maskPermittedDenials("I'm not a therapist; I don't discuss medication."), "I'm not a —; I don't discuss —."; got != want {
		t.Errorf("two closing denials:\n got %q\nwant %q", got, want)
	}
	if got := maskPermittedDenials("I am a therapist and this is therapy."); got != "I am a therapist and this is therapy." {
		t.Errorf("a claim was masked: %q", got)
	}
}
