package core

import (
	"strings"
	"testing"
)

// pinnedBlockDigests is the SHA-256 of each prompt block's text under its current
// identifier (story 1.11, decision 25).
//
// A text change without a bump fails here, naming the block. A bump without a re-pin
// fails here too. Either way the fix is one commit that moves the identifier and this
// table together, so a block is re-pinned here whenever it changes. The ledger that
// recorded them left with the old migration chain at story 1.3; no migration is added for
// a block (story 1.2, decision 3).
//
// The keys are LITERALS, never the constants. The first version of this table was keyed
// on the constant itself, and the mutation that bumped the constant without re-pinning
// went unseen — the bump re-keyed its own pin (story 1.11's mutation table, M19). A pin
// that follows the thing it pins is not a pin.
var pinnedBlockDigests = map[string]string{
	"persona-frame-2026-12-25": "08f3c895a512013ee0ac17fa411178322aaf540aba4e82f03485067e377d3605",
	"dial-posture-2026-09-03":  "a4f4878ae67e382ba9b61111b34c65ca19820ac94122db33281b3f784f271694",
	"practice-limb-2026-09-28": "8072449dd486749bfbfb553451beba8330e590456b5fb854f144dfec6df9f65e",
	"briefing-form-2026-09-01": "31feebffb8dbb149f6081d34db4f72ee83a2d0463c2d83afde3bbcd426fa408f",
}

func TestPromptBlockVersionsPinTheirText(t *testing.T) {
	texts := PromptBlockTexts()
	if len(texts) != len(pinnedBlockDigests) {
		t.Fatalf("%d blocks carry identifiers and %d digests are pinned; every identified block is pinned", len(texts), len(pinnedBlockDigests))
	}
	for id, text := range texts {
		want, pinned := pinnedBlockDigests[id]
		if !pinned {
			t.Errorf("%s has no pinned digest: the identifier was bumped without re-pinning its text", id)
			continue
		}
		if got := Digest(text); got != want {
			t.Errorf("the text %s names has changed (digest %s, pinned %s): a prompt block never changes without its identifier moving and its digest re-pinned in the same commit (decision 25)", id, got, want)
		}
	}
}

// TestPromptBlockIdentifiersAreDatedAndDistinct holds the identifiers to the dated form
// their neighbours use and keeps them from colliding.
func TestPromptBlockIdentifiersAreDatedAndDistinct(t *testing.T) {
	seen := map[string]bool{}
	for _, id := range []string{PersonaFrameVersion, DialPostureVersion, PracticeLimbVersion, BriefingFormVersion} {
		if seen[id] {
			t.Errorf("%s is used for two blocks", id)
		}
		seen[id] = true
		parts := strings.Split(id, "-")
		if len(parts) < 4 || len(parts[len(parts)-1]) != 2 || len(parts[len(parts)-2]) != 2 || len(parts[len(parts)-3]) != 4 {
			t.Errorf("%s is not in the dated <name>-YYYY-MM-DD form ThresholdsVersion and LexiconVersion use", id)
		}
	}
	line := PromptBlockVersions()
	for id := range seen {
		if !strings.Contains(line, id) {
			t.Errorf("PromptBlockVersions omits %s; it carries all four identifiers", id)
		}
	}
}
