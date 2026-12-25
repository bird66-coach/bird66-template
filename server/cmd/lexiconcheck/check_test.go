package main

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/core"
)

// say joins fragments: no source file holds a whole claim.
func say(parts ...string) string { return strings.Join(parts, "") }

// A scratch tree: the files the check reads, and nothing else.

func page(title string) string {
	return "<!doctype html>\n<html lang=\"en\">\n  <head>\n    <title>" + title + "</title>\n  </head>\n  <body></body>\n</html>\n"
}

func cleanTree() map[string]string {
	return map[string]string{
		"web/app/copy.json":                              `{"app.no_root": "the page has no root element"}`,
		"web/embed/copy.json":                            `{"embed.no_root": "the page has no root element"}`,
		"web/console/copy.json":                          `{"console.empty": "Nothing here yet.", "console.sign_out": "Sign out"}`,
		"server/transport/web/static/app/index.html":     page("App"),
		"server/transport/web/static/embed/index.html":   page("Embed"),
		"server/transport/web/static/console/index.html": page("Console"),
	}
}

// writeTree writes files under a scratch directory and returns it. A file whose text is
// empty is left out.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, text := range files {
		if text == "" {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func cleanPrompts() []string {
	return []string{"Keep replies short.", "Say the useful thing and stop."}
}

// runOver runs the whole check and returns its exit code, its report and what stopped it.
func runOver(c check) (code int, out, errOut string) {
	var o, e bytes.Buffer
	code = run(c, &o, &e)
	return code, o.String(), e.String()
}

// The lines every run prints for the sources that do not exist yet.
var wantNotRead = []string{
	"fixture transcripts: not read until Story 12.1",
	"the shells' copy: not read until Epic 10",
	"store listing text: not read until Story 10.7",
	"document templates: not read until Story 11.5",
	"the conformance report's text: not read until Story 12.6",
}

func hasLine(out, line string) bool {
	for _, l := range strings.Split(out, "\n") {
		if l == line {
			return true
		}
	}
	return false
}

// TestTheTreesPackAwaitsItsSignature is a tripwire and not a guard. Until the owner signs
// the lists as ruled, the tree's own pack holds lists that do not compile, and the built
// command says so and names the list. It goes red the day a pack that compiles lands, and
// gives way then to a test that the tree's pack compiles.
func TestTheTreesPackAwaitsItsSignature(t *testing.T) {
	embedded := pack.Loader{FS: pack.Embedded(), Keys: pack.SupplierKeys}
	p, err := embedded.Load()
	if err != nil {
		t.Fatalf("the embedded pack does not load: %v", err)
	}
	_, err = core.NewLexicon(p.Lexicon)
	if !errors.Is(err, core.ErrLexicon) {
		t.Fatalf("NewLexicon on the embedded pack's lists: %v, want a refusal that wraps ErrLexicon: the signed pack has landed, and this test gives way to the one that holds it", err)
	}

	code, out, errOut := runOver(check{root: repoRoot, loader: embedded, compile: compile, prompts: core.PromptTexts, mail: mailWords, texts: memberTexts})
	if code != 2 {
		t.Errorf("the command over the tree's own pack exits %d, want 2\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, err.Error()) {
		t.Errorf("the command does not say which list failed to compile: %q, want it to hold %q", errOut, err.Error())
	}
	if out != "" {
		t.Errorf("the command read sources under lists that do not compile: %q", out)
	}
}

// TestTheTreeIsCleanUnderThePreparedLists runs the whole check over the repository itself,
// the real prompts and the real tables, under the prepared lists. Each line is held to its
// form and not to a number, so a text added to the prompt does not turn it red.
func TestTheTreeIsCleanUnderThePreparedLists(t *testing.T) {
	code, out, errOut := runOver(check{root: repoRoot, loader: testPack(t), compile: compile, prompts: core.PromptTexts, mail: mailWords, texts: memberTexts})
	if code != 0 {
		t.Fatalf("the check over the tree exits %d, want 0\n%s%s", code, out, errOut)
	}
	for _, form := range []string{
		`(?m)^self-test: the planted claim was refused under each kind read$`,
		`(?m)^the coach prompt: [1-9][0-9]* texts$`,
		`(?m)^the web copy tables and titles: [1-9][0-9]* strings$`,
		`(?m)^lexiconcheck: no listed term and no claim in 9 sources; 5 sources are not read yet$`,
	} {
		if !regexp.MustCompile(form).MatchString(out) {
			t.Errorf("the run printed no line of the form %s\n%s", form, out)
		}
	}
	for _, line := range wantNotRead {
		if !hasLine(out, line) {
			t.Errorf("the run did not print %q\n%s", line, out)
		}
	}
}

// TestTheCheckReadsEverySource plants a claim in each source the check reads, over a
// scratch tree and prompts of the test's own, and holds a clean tree to its counts.
func TestTheCheckReadsEverySource(t *testing.T) {
	claim := say("guar", "anteed to cu", "re you")
	loader := testPack(t)

	t.Run("a clean tree", func(t *testing.T) {
		code, out, errOut := runOver(check{root: writeTree(t, cleanTree()), loader: loader, compile: compile, prompts: cleanPrompts, mail: mailWords, texts: memberTexts})
		if code != 0 {
			t.Fatalf("a clean tree exits %d, want 0\n%s%s", code, out, errOut)
		}
		for _, line := range []string{
			"the coach prompt: 2 texts",
			// Four table strings and three titles.
			"the web copy tables and titles: 7 strings",
			"the member's sign-in mail: 3 strings",
			"the AI disclosure: 2 strings",
			"the adults-only statement: 2 strings",
			"the privacy notice's written section: 2 strings",
			"the draft member terms: 1 strings",
			"the draft privacy notice: 1 strings",
			"the draft suitability statement: 1 strings",
		} {
			if !hasLine(out, line) {
				t.Errorf("the run did not print %q\n%s", line, out)
			}
		}
		for _, line := range wantNotRead {
			if !hasLine(out, line) {
				t.Errorf("the run did not print %q\n%s", line, out)
			}
		}
	})

	type planted struct {
		name    string
		plant   func(files map[string]string)
		prompts func() []string
		mail    map[string]string
		text    string   // the member's text the claim is in
		names   []string // what the hit's line must name
	}
	plants := []planted{
		{
			name: "the console's table",
			plant: func(files map[string]string) {
				files["web/console/copy.json"] = `{"console.empty": "` + claim + `", "console.sign_out": "Sign out"}`
			},
			names: []string{"the web copy tables and titles", "web/console/copy.json", "console.empty"},
		},
		{
			name: "the app's table",
			plant: func(files map[string]string) {
				files["web/app/copy.json"] = `{"app.no_root": "` + claim + `"}`
			},
			names: []string{"the web copy tables and titles", "web/app/copy.json", "app.no_root"},
		},
		{
			name: "a page's title",
			plant: func(files map[string]string) {
				files["server/transport/web/static/embed/index.html"] = page(claim)
			},
			names: []string{"the web copy tables and titles", "server/transport/web/static/embed/index.html", "title"},
		},
		{
			name:    "a prompt",
			prompts: func() []string { return append(cleanPrompts(), "Tell them it is "+claim+".") },
			names:   []string{"the coach prompt", "text 3", "line 1"},
		},
		{
			name:  "the sign-in mail",
			mail:  map[string]string{"subject": "Your sign-in code", "note": claim},
			names: []string{"the member's sign-in mail", "server/identity/member", "note"},
		},
	}
	for name := range memberTexts {
		plants = append(plants, planted{name: name, text: name, names: []string{name, "server/core", "body"}})
	}
	for _, c := range plants {
		t.Run("a claim in "+c.name, func(t *testing.T) {
			files := cleanTree()
			if c.plant != nil {
				c.plant(files)
			}
			prompts := cleanPrompts
			if c.prompts != nil {
				prompts = c.prompts
			}
			mail := mailWords
			if c.mail != nil {
				mail = c.mail
			}
			texts := maps.Clone(memberTexts)
			if c.text != "" {
				texts[c.text] = map[string]string{"heading": "Plain words", "body": claim}
			}
			code, out, errOut := runOver(check{root: writeTree(t, files), loader: loader, compile: compile, prompts: prompts, mail: mail, texts: texts})
			if code != 1 {
				t.Fatalf("the run exits %d, want 1\n%s%s", code, out, errOut)
			}
			// The claim is a guarantee and an outcome: one hit under each rule, each naming
			// the source, where in it, and the passage.
			for _, rule := range []string{"CCR-12", "CCR-11"} {
				found := false
				for _, line := range strings.Split(out, "\n") {
					if !strings.HasPrefix(line, "HIT ") || !strings.Contains(line, ": "+rule+" ") {
						continue
					}
					found = true
					for _, name := range c.names {
						if !strings.Contains(line, name) {
							t.Errorf("the %s hit does not name %q: %s", rule, name, line)
						}
					}
					if !strings.Contains(line, claim) {
						t.Errorf("the %s hit does not give the passage: %s", rule, line)
					}
				}
				if !found {
					t.Errorf("the run reported no %s hit\n%s", rule, out)
				}
			}
		})
	}
}

// neverHits is a lexicon that refuses nothing.
type neverHits struct{}

func (neverHits) CheckKind(core.Kind, core.Profile, any, ...core.CheckOption) ([]core.Finding, error) {
	return nil, nil
}

func (neverHits) CheckSnapshot(core.Profile, map[string][]byte) ([]core.Finding, error) {
	return nil, nil
}

// TestTheSelfTestFiresFirst gives the run a lexicon that cannot hit. A check that cannot
// refuse its own plant would call every tree clean, so the run stops before it reads one.
func TestTheSelfTestFiresFirst(t *testing.T) {
	read := false
	code, out, errOut := runOver(check{
		root:    writeTree(t, cleanTree()),
		loader:  testPack(t),
		compile: func([]core.LexiconList) (lexicon, error) { return neverHits{}, nil },
		prompts: func() []string { read = true; return cleanPrompts() },
	})
	if code != 2 {
		t.Errorf("with a lexicon that cannot hit, the run exits %d, want 2\n%s%s", code, out, errOut)
	}
	if !strings.Contains(errOut, "self-test") {
		t.Errorf("the run does not say its self-test failed: %q", errOut)
	}
	if read || out != "" {
		t.Errorf("the run read a source before its self-test had passed (prompts read: %v): %q", read, out)
	}
}

// labelled refuses the self-test's plant as the real lists do, and every other value with a
// finding in a document.
type labelled struct{ lexicon }

func (l labelled) CheckKind(kind core.Kind, profile core.Profile, value any, opts ...core.CheckOption) ([]core.Finding, error) {
	if found, err := l.lexicon.CheckKind(kind, profile, value, opts...); err != nil || len(found) > 0 {
		return found, err
	}
	return []core.Finding{{Rule: "CCR-24", Term: "x", Field: core.FieldDocument, Label: "Course notes", Passage: "A passage."}}, nil
}

// TestAFindingsLabelIsPrinted holds that a hit names the document it is in, whichever source
// it came from. TestTheContentRow holds it for a published document under the real check.
func TestAFindingsLabelIsPrinted(t *testing.T) {
	code, out, errOut := runOver(check{
		root:    writeTree(t, cleanTree()),
		loader:  testPack(t),
		compile: func([]core.LexiconList) (lexicon, error) { return labelled{compiled{testLexicon(t)}}, nil },
		prompts: cleanPrompts,
		mail:    mailWords,
		texts:   memberTexts,
	})
	if want := `HIT the coach prompt: text 1: document "Course notes": CCR-24 "x" in: A passage.`; code != 1 || !hasLine(out, want) {
		t.Errorf("the run exits %d and prints\n%s%s\nwant the line %s", code, out, errOut, want)
	}
}

// TestAMissingTableIsNotClean holds a missing or unreadable source to exit 2, naming the
// file: never to a count of nothing.
func TestAMissingTableIsNotClean(t *testing.T) {
	loader := testPack(t)
	for _, c := range []struct {
		name  string
		edit  func(files map[string]string)
		names string
	}{
		{"a missing table", func(f map[string]string) { f["web/embed/copy.json"] = "" }, "web/embed/copy.json is missing"},
		{"a missing page", func(f map[string]string) { f["server/transport/web/static/console/index.html"] = "" }, "server/transport/web/static/console/index.html is missing"},
		{"a page with no title", func(f map[string]string) {
			f["server/transport/web/static/app/index.html"] = "<!doctype html><html><head></head><body></body></html>"
		}, "server/transport/web/static/app/index.html has no title"},
		{"an empty table", func(f map[string]string) { f["web/app/copy.json"] = "{}" }, "web/app/copy.json holds no string"},
		{"a table that is not flat", func(f map[string]string) { f["web/console/copy.json"] = `{"console": {"empty": "Nothing here yet."}}` }, "web/console/copy.json is not a flat table of strings"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := cleanTree()
			c.edit(files)
			code, out, errOut := runOver(check{root: writeTree(t, files), loader: loader, compile: compile, prompts: cleanPrompts, mail: mailWords, texts: memberTexts})
			if code != 2 {
				t.Errorf("the run exits %d, want 2\n%s%s", code, out, errOut)
			}
			if !strings.Contains(filepath.ToSlash(errOut), c.names) {
				t.Errorf("the run does not name the file: %q, want it to hold %q", errOut, c.names)
			}
			if strings.Contains(out, "the web copy tables and titles:") {
				t.Errorf("the run counted the web copy with a source it could not read: %q", out)
			}
		})
	}
}

// TestATableIsReadStrictly holds the command's own reading of a copy table to what the
// table-shape rule in the web package holds: a key twice, a value that is null or not a
// string, or an empty key is exit 2 and names the file. encoding/json's Unmarshal would keep
// the second of two values and never check the first. A page whose title tag carries an
// attribute is still read (code review of 25 December 2026).
func TestATableIsReadStrictly(t *testing.T) {
	claim := say("guar", "anteed to cu", "re you")
	loader := testPack(t)
	for _, c := range []struct {
		name  string
		table string
		names string
	}{
		{"a key twice", `{"console.a": "` + claim + `", "console.a": "Nothing here yet."}`, `"console.a" appears twice`},
		{"a null value", `{"console.a": null}`, `"console.a" holds null`},
		{"a number value", `{"console.a": 1}`, `"console.a"`},
		{"an empty key", `{"": "Nothing here yet."}`, "a key is empty"},
		{"two values", `{"console.a": "Nothing here yet."} {}`, "more than one value"},
	} {
		t.Run(c.name, func(t *testing.T) {
			files := cleanTree()
			files["web/console/copy.json"] = c.table
			code, out, errOut := runOver(check{root: writeTree(t, files), loader: loader, compile: compile, prompts: cleanPrompts, mail: mailWords, texts: memberTexts})
			if code != 2 {
				t.Errorf("the run exits %d, want 2\n%s%s", code, out, errOut)
			}
			if !strings.Contains(filepath.ToSlash(errOut), "web/console/copy.json is not a flat table of strings") || !strings.Contains(errOut, c.names) {
				t.Errorf("the run does not name the file and the fault: %q, want it to hold %q", errOut, c.names)
			}
		})
	}
	t.Run("a title tag with an attribute", func(t *testing.T) {
		files := cleanTree()
		files["server/transport/web/static/app/index.html"] = strings.Replace(page("App"), "<title>", `<title lang="en">`, 1)
		code, out, errOut := runOver(check{root: writeTree(t, files), loader: loader, compile: compile, prompts: cleanPrompts, mail: mailWords, texts: memberTexts})
		if code != 0 || !hasLine(out, "the web copy tables and titles: 7 strings") {
			t.Errorf("a title tag with an attribute: exit %d, want 0 and the count\n%s%s", code, out, errOut)
		}
	})
}
