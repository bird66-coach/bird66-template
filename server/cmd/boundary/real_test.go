package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests read the real list files from disk. None runs the gate over the real
// tree: the boundary job in CI is that run.

// TestTheRealListLoads: the real seed list loads, holds a salt and the canary's two
// rows, and every row's token count is 1 to 12.
func TestTheRealListLoads(t *testing.T) {
	l := realList(t)
	if len(l.salt) != 32 {
		t.Errorf("the salt is %d bytes", len(l.salt))
	}
	if l.rows[digest(l.salt, canarySeed())] != len(canaryWords()) || l.rows[digest(l.salt, canaryJoined())] != 1 {
		t.Error("the real list lacks the canary's two rows, so the self-test cannot pass")
	}
	for _, n := range l.rows {
		if n < 1 || n > maxTokens {
			t.Errorf("a row has token count %d", n)
		}
	}
	if len(l.runes) == 0 {
		t.Error("the real list has no runes row, so the scan refuses it")
	}
	if !commitPattern.MatchString(l.archive) {
		t.Error("the real list's header records no archive commit")
	}
}

// TestTheRealAllowListLoads: the real allow-list loads.
func TestTheRealAllowListLoads(t *testing.T) {
	body, err := os.ReadFile(filepath.Join(repoRoot(t), "ci", "boundary-allow.tsv"))
	if err != nil {
		t.Fatalf("read the real allow-list: %v", err)
	}
	if _, err := parseAllow(body); err != nil {
		t.Errorf("the real allow-list does not load: %v", err)
	}
}

// TestTheListCarriesNoBareWordOrThemeName (AC 3, AC 7; decision 12): absence is proved
// by hashing. Each name below is hashed with the real list's salt, as its normalised
// seed and as its joined form, and none may be on the list. Names under eight runes are
// listed anyway, because the rule could change. Each name is then scanned as the gate
// scans a blob, alone, with a plural, and in a sentence with its neighbours, so a
// one-token row inside a name or across two names is found too.
func TestTheListCarriesNoBareWordOrThemeName(t *testing.T) {
	l := realList(t)
	if !hasSeed(l, canarySeed()) {
		t.Fatal("the control is not on the list, so an absence here proves nothing")
	}
	names := []string{
		// The default theme's colour values (DESIGN.md) and typeface names (FR-1).
		"#f4e6d6", "#dec0a2", "#c29878", "#a87868", "#8e5e4e", "#6e4242", "#4a2e30", "#2e1c1e",
		"#fdf9f1", "#f9f3e8", "#f3ecdd", "#e7decb", "#7d6f60", "#54473a", "#3a2d22",
		"#3a2326", "#5a3a3c", "#b8a999",
		"Fraunces", "Source Sans 3", "Source Serif 4", "Phosphor Light",
		// The generic mechanism's bare words.
		"practice", "stage", "method", "mentor", "coach", "course", "archive", "session",
		// The old migration file names LINEAGE.md records.
		"ledger", "lpg", "ladder_judgement", "block_a", "briefing", "briefings", "manner",
		// The practice-fixture identifiers.
		"head-check", "body-check",
		// The fragments the tree keeps on purpose.
		"AI version of", "an AI version of one", "you speak the way",
		// The neutral names Stories 1.1 and 1.1b chose.
		"mentor.example/server", "example.mentor", "example.mentor.app", "Mentor", "MentorTests",
		"Theme.Mentor", "INSTANCE_", "mentor_test", "mentor-scaffold",
	}
	for _, name := range names {
		seed, n, _ := seedOf(name)
		if n == 0 {
			t.Errorf("%q normalises to nothing", name)
			continue
		}
		if hasSeed(l, seed) || hasSeed(l, joinedOf(seed)) {
			t.Errorf("%q is on the seed list", name)
		}
		for _, text := range []string{name, name + "s", "get" + joinedOf(seed) + "app"} {
			if ms := l.matches(tokens([]byte(text))); len(ms) != 0 {
				t.Errorf("%q trips the gate as %q", name, text)
			}
		}
	}
	if ms := l.matches(tokens([]byte(strings.Join(names, " ")))); len(ms) != 0 {
		t.Errorf("the names in one line trip the gate %d times", len(ms))
	}
	// The control: the same scan finds the canary with a plural on its last word.
	if ms := l.matches(tokens([]byte(canarySeed() + "s"))); len(ms) != 1 {
		t.Fatalf("the scan's control got %d matches, so an absence above proves nothing", len(ms))
	}
}
