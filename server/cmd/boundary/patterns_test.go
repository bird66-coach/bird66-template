package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The samples below are this test's own, keyed by the rules' fixed identifiers, so that
// dropping an entry from patternRules drops its run-time sample with it but not these.
// Each is built from fragments: no file in this directory holds a hit.

// expectedPatternIDs is the identifier set the list must hold, written out as literals.
var expectedPatternIDs = []string{
	"short-name", "tag",
	"workflow-amendment", "workflow-appendix", "workflow-constitutio" + "n", "workflow-h3",
	"workflow-rule-id", "workflow-section-sign", "workflow-tk", "workflow-v01",
}

// patternByID finds an entry by its identifier, or nil.
func patternByID(id string) *patternRule {
	for i := range patternRules {
		if patternRules[i].id == id {
			return &patternRules[i]
		}
	}
	return nil
}

// TestThePatternsRefuseTheirSamples (decision 3): the identifiers are exactly the
// expected set; rule 1 hits a numbered, a bare and a split tag; rule 2 hits; each of
// rule 3's patterns hits inside .github/workflows/ and none outside it.
func TestThePatternsRefuseTheirSamples(t *testing.T) {
	var ids []string
	for _, p := range patternRules {
		ids = append(ids, p.id)
	}
	sort.Strings(ids)
	if strings.Join(ids, " ") != strings.Join(expectedPatternIDs, " ") {
		t.Errorf("the pattern identifiers are %v, want %v", ids, expectedPatternIDs)
	}

	open := "[" + "LEG" + "AL"
	hitsIn := func(path, body, id string) bool {
		for _, h := range findPatterns(path, []byte(body)) {
			if h.id == id {
				return true
			}
		}
		return false
	}
	for name, body := range map[string]string{
		"numbered": "// " + open + " S-" + "05] the hold\n",
		"bare":     "// a " + open + "] change\n",
		"split":    "// the rule\n// " + open + "\n// S-" + "05] says so\n",
	} {
		if !hitsIn("core/x.go", body, "tag") {
			t.Errorf("rule 1 misses the %s tag", name)
		}
	}
	if !hitsIn("README.md", "the "+"L"+"PG says", "short-name") {
		t.Error("rule 2 misses the short name")
	}
	if hitsIn("README.md", "the "+"l"+"pg file", "short-name") {
		t.Error("rule 2 is not case-sensitive")
	}
	// Joined to an identifier tail, which \b would let past (code review of 7 October
	// 2026), and at the start and the end of the text.
	for _, joined := range []string{"see " + "L" + "PG_v2 here", "see " + "L" + "PGv2 here", "x_" + "L" + "PG here", "L" + "PG", "\n" + "L" + "PG\n"} {
		if !hitsIn("README.md", joined, "short-name") {
			t.Errorf("rule 2 misses %q", strings.ReplaceAll(joined, "L"+"PG", "<the short name>"))
		}
	}
	// The hit's line is the name's own line, not the line of the separator before it.
	if hits := findPatterns("README.md", []byte("one\n"+"L"+"PG two\n")); len(hits) != 1 || hits[0].line != 2 {
		t.Errorf("rule 2's hit should be on line 2: %+v", hits)
	}

	workflowSamples := map[string]string{
		"workflow-constitutio" + "n": "# per the " + "Constitu" + "tion\n",
		"workflow-section-sign":      "# see " + "\xc2\xa7" + "4\n",
		"workflow-rule-id":           "# rule " + "S" + "-05 holds\n",
		"workflow-tk":                "# the " + "T" + "K-A item\n",
		"workflow-v01":               "# check " + "V" + "-01 first\n",
		"workflow-h3":                "# marked " + "[H" + "3]\n",
		"workflow-appendix":          "# from " + "appen" + "dix d\n",
		"workflow-amendment":         "# under " + "Amend" + "ment C\n",
	}
	for id, body := range workflowSamples {
		if !hitsIn(".github/workflows/ci.yml", body, id) {
			t.Errorf("rule 3's %s misses inside the workflows", id)
		}
		if !hitsIn(".github/workflows/other.yaml", body, id) {
			t.Errorf("rule 3's %s misses in a .yaml workflow", id)
		}
		if !hitsIn(".github/workflows/upper.YML", body, id) {
			t.Errorf("rule 3's %s misses in a .YML workflow (code review of 7 October 2026)", id)
		}
		for _, outside := range []string{"docs/ci.yml", ".github/dependabot.yml", "server/x.go"} {
			if hitsIn(outside, body, id) {
				t.Errorf("rule 3's %s hits outside the workflows, in %s", id, outside)
			}
		}
	}
}

// TestThePatternsDoNotMatchThemselves (decision 3): every rule, its path condition
// ignored, has no hit in any file of this directory, tests included.
func TestThePatternsDoNotMatchThemselves(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no source files found: %v", err)
	}
	read := 0
	for _, f := range files {
		body, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		read++
		for _, p := range patternRules {
			if loc := p.rx.FindIndex(body); loc != nil {
				t.Errorf("%s:%d: rule %d (%s) matches its own source", f, 1+bytes.Count(body[:loc[0]], []byte("\n")), p.rule, p.id)
			}
		}
	}
	if read < 5 {
		t.Fatalf("read %d files, so an absence proves nothing", read)
	}
	// The control: the same reading finds a tag built here.
	if patternByID("tag").rx.FindIndex([]byte("x ["+"LEG"+"AL] y")) == nil {
		t.Fatal("the control did not hit, so an absence above proves nothing")
	}
}

// TestAPatternSelfTestFailureExitsTwo: with a rule swapped in that cannot hit its
// sample, the run exits 2 and names the self-test.
func TestAPatternSelfTestFailureExitsTwo(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "# A clean tree\n"})
	saved := patternRules
	t.Cleanup(func() { patternRules = saved })
	swapped := append([]patternRule(nil), saved...)
	swapped[0].rx = regexp.MustCompile(`a\bb`)
	patternRules = swapped
	code, out := r.gate()
	if code != 2 || !strings.Contains(out, "pattern self-test failed") {
		t.Errorf("exit %d, want 2 naming the pattern self-test:\n%s", code, out)
	}
}

// TestAPatternSelfTestReadsThroughApplies (code review of 7 October 2026): the run-time
// self-test reads each sample through the path condition, so a condition that reads
// nothing fails it on the miss, and one that reads everything fails it on the workflow
// rules hitting outside the workflows.
func TestAPatternSelfTestReadsThroughApplies(t *testing.T) {
	r := plantRepo(t, map[string]string{"README.md": "# A clean tree\n"})
	saved := isWorkflowFile
	t.Cleanup(func() { isWorkflowFile = saved })
	isWorkflowFile = func(string) bool { return false }
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "did not hit its own sample") {
		t.Errorf("a condition that reads nothing: exit %d, want 2 naming the miss:\n%s", code, out)
	}
	isWorkflowFile = func(string) bool { return true }
	if code, out := r.gate(); code != 2 || !strings.Contains(out, "outside the workflows") {
		t.Errorf("a condition that reads everything: exit %d, want 2 naming the workflow rule:\n%s", code, out)
	}
	isWorkflowFile = saved
	if code, out := r.gate(); code != 0 {
		t.Errorf("the control: exit %d, want 0:\n%s", code, out)
	}
}

// TestAUTF16BlobIsReadByThePatterns (code review of 7 October 2026): the pattern rules
// read a UTF-16 blob decoded, as the seeds do, in the tree scan and the history scan.
func TestAUTF16BlobIsReadByThePatterns(t *testing.T) {
	tag := "// a [" + "LEG" + "AL D-" + "02] cite\n"
	for name, body := range map[string]string{
		"little-endian": string(utf16Bytes(tag, binary.LittleEndian, true)),
		"big-endian":    string(utf16Bytes(tag, binary.BigEndian, true)),
	} {
		t.Run(name, func(t *testing.T) {
			r := plantRepo(t, map[string]string{"notes.go": body})
			if code, out := r.gate(); code != 1 || !strings.Contains(out, "notes.go:1: pattern rule 1 (tag) hits") || !strings.Contains(out, " 1 pattern hits") {
				t.Errorf("tree scan: exit %d, want 1 and one pattern hit:\n%s", code, out)
			}
			r.commit("base")
			base := strings.TrimSpace(r.git("rev-parse", "HEAD"))
			r.write("notes.go", "// clean\n")
			r.commit("cleaned")
			r.write("x.go", body)
			r.commit("planted")
			r.write("x.go", "// clean\n")
			r.commit("cleaned again")
			if code, out := r.history("-history", "HEAD", "-exclude", base); code != 1 || !strings.Contains(out, " x.go:1: pattern rule 1 (tag) hits") {
				t.Errorf("history scan: exit %d, want 1 and the pattern hit:\n%s", code, out)
			}
		})
	}
	// The control: the same text as UTF-8 is read once, not twice.
	r := plantRepo(t, map[string]string{"notes.go": tag})
	if code, out := r.gate(); code != 1 || !strings.Contains(out, " 1 pattern hits") {
		t.Errorf("UTF-8 control: exit %d, want 1 and exactly one pattern hit:\n%s", code, out)
	}
}

// TestAPatternHitFailsTheRun: one file holds the canary and a tag numbered in the D
// class, which rule 3 cannot match, and an allow row covers the canary's digest at that
// path. The run exits 1 with the canary allowed and exactly one pattern hit, naming the
// path and line and not printing the matched text.
func TestAPatternHitFailsTheRun(t *testing.T) {
	tag := "[" + "LEG" + "AL D-" + "02]"
	r := plantRepo(t, map[string]string{"notes.md": "It says " + phrase() + ".\n\nA " + tag + " cite.\n"})
	r.write(allowPath, emptyAllow+"notes.md\t"+canaryDigest(t)+"\tthe test's own canary\n")
	r.git("add", "-A")
	code, out := r.gate()
	if code != 1 {
		t.Errorf("exit %d, want 1:\n%s", code, out)
	}
	if !strings.Contains(out, "0 unallowed hits, 1 pattern hits, 1 allowed") {
		t.Errorf("want the canary allowed and one pattern hit:\n%s", out)
	}
	if !strings.Contains(out, "notes.md:3: pattern rule 1 (tag) hits") {
		t.Errorf("the hit does not name the path and line:\n%s", out)
	}
	if strings.Contains(out, "LEG"+"AL") {
		t.Errorf("the matched text was printed:\n%s", out)
	}
}

// TestAPatternInAPathFailsTheRun: a path holding the short name is a pattern hit, named
// with the refused span masked, so the hit line does not print it (code review of 7
// October 2026), in the tree scan and the history scan alike.
func TestAPatternInAPathFailsTheRun(t *testing.T) {
	r := plantRepo(t, map[string]string{"docs/" + "L" + "PG-notes.md": "clean\n"})
	code, out := r.gate()
	if code != 1 || !strings.Contains(out, "docs/[refused]-notes.md: (path) pattern rule 2 (short-name) hits") {
		t.Errorf("exit %d, want 1 and a masked path hit:\n%s", code, out)
	}
	if strings.Contains(out, "L"+"PG") {
		t.Errorf("the refused text was printed:\n%s", out)
	}
	r.commit("planted")
	code, out = r.history("-history", "HEAD")
	if code != 1 || !strings.Contains(out, " docs/[refused]-notes.md: (path) pattern rule 2 (short-name) hits") || strings.Contains(out, "L"+"PG") {
		t.Errorf("history: exit %d, want 1 and a masked path hit:\n%s", code, out)
	}
}
