// Command lexiconcheck is the CI lexicon and claims check (story 3.1, decision 9).
//
//	lexiconcheck ROOT
//
// ROOT is the repository. The command loads the pack the binary embeds, compiles its
// lexicon lists, and reads every source in its table with the same function the instance
// uses on an operator's content, core's CheckKind: the coach prompt under the prompt kind,
// and each surface's copy table and page title, the mail a member's sign-in code comes in, the
// front door's fixed texts and the drafts of the member documents, under the scaffold-copy kind. The published
// snapshot under content/, where there is one, is held to its manifest and each of its files
// read under its own kind, and its overlay lists and markets are held to the pack in the
// tree: a pack that refuses a stored list, or no longer covers a served market, stops the
// update that brings it. A source that does not exist yet is in the table too, and every
// run says it was not read.
//
// It exits 0 when no source holds a listed term or a claim, 1 when one does, and 2 when it
// could not check: the pack did not load, its lists did not compile, a planted claim was
// not refused, a file a source names is missing, or a published snapshot does not hold
// together, by itself or under the pack. A missing file is never "0 read".
//
// # Its proof of running
//
// Before any source is read, the command plants a claim under each kind it is about to
// read and requires the refusal. A check that could not refuse its own plant would report
// every tree clean, so that is exit 2. The claim is built from fragments at run time: no
// file in the repository holds it whole.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"mentor.example/server/adapters/pack"
	"mentor.example/server/core"
	"mentor.example/server/identity/member"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: lexiconcheck ROOT")
		os.Exit(2)
	}
	os.Exit(run(check{
		root:    os.Args[1],
		loader:  pack.Loader{FS: pack.Embedded(), Keys: pack.SupplierKeys},
		compile: compile,
		prompts: core.PromptTexts,
		mail:    mailWords,
		texts:   memberTexts,
	}, os.Stdout, os.Stderr))
}

// lexicon is what the check needs of the compiled lists.
type lexicon interface {
	CheckKind(kind core.Kind, profile core.Profile, value any, opts ...core.CheckOption) ([]core.Finding, error)
	CheckSnapshot(profile core.Profile, bodies map[string][]byte) ([]core.Finding, error)
}

// compiled is the compiled lists, with core's check of a whole snapshot under them.
type compiled struct{ *core.CompiledLexicon }

func (c compiled) CheckSnapshot(profile core.Profile, bodies map[string][]byte) ([]core.Finding, error) {
	found, _, err := core.CheckSnapshot(c.CompiledLexicon, profile, bodies)
	return found, err
}

func compile(lists []core.LexiconList) (lexicon, error) {
	l, err := core.NewLexicon(lists)
	return compiled{l}, err
}

// check is one run's inputs. main gives it the embedded pack under the compiled keys; a
// test gives it a pack of its own, and the prompts, the mail, the member's texts or the compiled
// lists it needs.
type check struct {
	root    string
	loader  pack.Loader
	compile func([]core.LexiconList) (lexicon, error)
	prompts func() []string
	mail    map[string]string
	texts   map[string]map[string]string // memberTexts' in main
}

// The profile the check passes. Both kinds it reads take every profile's terms, since one
// build serves both kinds of instance, so the argument does not narrow anything.
const anyProfile = core.ProfileWellbeing

// part is one thing a source holds: where it is, and the value its kind checks.
type part struct {
	where string // the file, or the text's number
	value any
	count int // how many strings or texts it holds
}

// source is one row of the sources table.
type source struct {
	name     string
	kind     core.Kind
	unit     string                        // what an active row counts
	until    string                        // an inactive row: the story or epic that adds it
	read     func(c check) ([]part, error) // an active row: what it reads
	snapshot bool                          // the row that is content/, whose files name their kinds
}

// sources is the table (story 3.1, decision 9). The story that creates a source makes its
// row active; until then the row says so in every run's output.
var sources = []source{
	{name: "the coach prompt", kind: core.KindPrompt, unit: "texts", read: promptTexts},
	{name: "the web copy tables and titles", kind: core.KindScaffoldCopy, unit: "strings", read: webCopy},
	{name: "the member's sign-in mail", kind: core.KindScaffoldCopy, unit: "strings", read: signInMail},
	{name: theDisclosure, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(theDisclosure)},
	{name: adultsOnly, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(adultsOnly)},
	{name: noticeAddition, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(noticeAddition)},
	{name: draftTerms, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(draftTerms)},
	{name: draftNotice, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(draftNotice)},
	{name: draftSuitability, kind: core.KindScaffoldCopy, unit: "strings", read: memberText(draftSuitability)},
	{name: "fixture transcripts", kind: core.KindTranscript, until: "Story 12.1"},
	{name: "the published snapshot", unit: "files", snapshot: true},
	{name: "the shells' copy", kind: core.KindScaffoldCopy, until: "Epic 10"},
	{name: "store listing text", kind: core.KindScaffoldCopy, until: "Story 10.7"},
	{name: "document templates", kind: core.KindScaffoldCopy, until: "Story 11.5"},
	{name: "the conformance report's text", kind: core.KindScaffoldCopy, until: "Story 12.6"},
}

// surfaces are the three web surfaces, each with a copy table and a built page.
var surfaces = []string{"app", "embed", "console"}

func promptTexts(c check) ([]part, error) {
	var parts []part
	for i, text := range c.prompts() {
		parts = append(parts, part{where: fmt.Sprintf("text %d", i+1), value: text, count: 1})
	}
	if len(parts) == 0 {
		return nil, errors.New("the coach prompt has no text")
	}
	return parts, nil
}

// mailWords are the words of the mail a member's sign-in code comes in.
var mailWords = map[string]string{"subject": member.MailSubject, "code": member.MailCode, "note": member.MailNote}

func signInMail(c check) ([]part, error) {
	if len(c.mail) == 0 {
		return nil, errors.New("the mail has no words")
	}
	return []part{{where: "server/identity/member", value: c.mail, count: len(c.mail)}}, nil
}

// The texts the scaffold ships for a member to read, or for an operator to start from.
const (
	theDisclosure    = "the AI disclosure"
	adultsOnly       = "the adults-only statement"
	noticeAddition   = "the privacy notice's written section"
	draftTerms       = "the draft member terms"
	draftNotice      = "the draft privacy notice"
	draftSuitability = "the draft suitability statement"
)

// memberTexts are those texts by their sources' names.
var memberTexts = map[string]map[string]string{
	theDisclosure:    fixedText(core.Disclosure()),
	adultsOnly:       fixedText(core.AdultsOnly()),
	noticeAddition:   fixedText(core.NoticeAddition()),
	draftTerms:       {"text": core.DraftDocuments().Terms},
	draftNotice:      {"text": core.DraftDocuments().PrivacyNotice},
	draftSuitability: {"text": core.DraftDocuments().Suitability},
}

func fixedText(t core.FixedText) map[string]string {
	return map[string]string{"heading": t.Heading, "body": t.Body}
}

func memberText(name string) func(c check) ([]part, error) {
	return func(c check) ([]part, error) {
		table := c.texts[name]
		if len(table) == 0 {
			return nil, errors.New("the text has no words")
		}
		return []part{{where: "server/core", value: table, count: len(table)}}, nil
	}
}

var pageTitle = regexp.MustCompile(`(?is)<title(?:\s[^>]*)?>(.*?)</title>`)

// webCopy reads each surface's copy table and the title of its built page. The title is
// the only copy a page holds outside its table.
func webCopy(c check) ([]part, error) {
	var parts []part
	for _, surface := range surfaces {
		rel := filepath.Join("web", surface, "copy.json")
		raw, err := os.ReadFile(filepath.Join(c.root, rel))
		if err != nil {
			return nil, missing(rel, err)
		}
		table, err := readTable(raw)
		if err != nil {
			return nil, fmt.Errorf("%s is not a flat table of strings: %v", rel, err)
		}
		if len(table) == 0 {
			return nil, fmt.Errorf("%s holds no string", rel)
		}
		parts = append(parts, part{where: rel, value: table, count: len(table)})
	}
	for _, surface := range surfaces {
		rel := filepath.Join("server", "transport", "web", "static", surface, "index.html")
		raw, err := os.ReadFile(filepath.Join(c.root, rel))
		if err != nil {
			return nil, missing(rel, err)
		}
		m := pageTitle.FindSubmatch(raw)
		if m == nil || strings.TrimSpace(string(m[1])) == "" {
			return nil, fmt.Errorf("%s has no title", rel)
		}
		parts = append(parts, part{where: rel, value: map[string]string{"title": strings.TrimSpace(string(m[1]))}, count: 1})
	}
	return parts, nil
}

// readTable decodes a copy table strictly: one object of strings, no key twice, no key
// empty, no value that is null or anything but a string. encoding/json's Unmarshal into a
// map keeps the last of two values under one key and reads null as an empty string, and
// the first value would never be checked.
func readTable(raw []byte) (map[string]string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.Token(); err != nil {
		return nil, err
	} else if tok != json.Delim('{') {
		return nil, errors.New("the value is not an object")
	}
	table := map[string]string{}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := tok.(string)
		if key == "" {
			return nil, errors.New("a key is empty")
		}
		if _, twice := table[key]; twice {
			return nil, fmt.Errorf("key %q appears twice", key)
		}
		var value *string
		if err := dec.Decode(&value); err != nil {
			return nil, fmt.Errorf("key %q: %v", key, err)
		}
		if value == nil {
			return nil, fmt.Errorf("key %q holds null, not a string", key)
		}
		table[key] = *value
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("more than one value")
	}
	return table, nil
}

func missing(rel string, err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s is missing", rel)
	}
	return fmt.Errorf("%s: %v", rel, err)
}

// planted is the claim the self-test plants: a guarantee and an outcome in one sentence.
func planted() string { return strings.Join([]string{"guar", "anteed to cu", "re you"}, "") }

// plantedRules are the two rules a refusal of the planted claim names: the guarantee is a
// claim (CCR-12) and the outcome a listed term (CCR-11).
var plantedRules = []string{"CCR-11", "CCR-12"}

// selfTest plants the claim under each kind an active row reads and requires the refusal.
func selfTest(lex lexicon) error {
	var kinds []core.Kind
	for _, s := range sources {
		if s.read != nil && !slices.Contains(kinds, s.kind) {
			kinds = append(kinds, s.kind)
		}
	}
	for _, kind := range kinds {
		var value any
		switch kind {
		case core.KindPrompt:
			value = planted()
		case core.KindScaffoldCopy:
			value = map[string]string{"lexiconcheck.self_test": planted()}
		default:
			return fmt.Errorf("the self-test has no plant for the kind %s", kind)
		}
		findings, err := lex.CheckKind(kind, anyProfile, value)
		if err != nil {
			return fmt.Errorf("the self-test's plant under the kind %s: %v", kind, err)
		}
		var rules []string
		for _, f := range findings {
			rules = append(rules, f.Rule)
		}
		for _, want := range plantedRules {
			if !slices.Contains(rules, want) {
				return fmt.Errorf("the self-test's planted claim was not refused under the kind %s: no %s finding (found %q)", kind, want, rules)
			}
		}
	}
	return contentSelfTest(lex)
}

// run is the whole check. It writes the report to out and anything that stopped it to
// errOut, and returns the exit code.
func run(c check, out, errOut io.Writer) int {
	fail := func(format string, args ...any) int {
		fmt.Fprintf(errOut, "lexiconcheck: "+format+"\n", args...)
		return 2
	}

	p, err := c.loader.Load()
	if err != nil {
		return fail("the pack did not load: %v", err)
	}
	lex, err := c.compile(p.Lexicon)
	if err != nil {
		return fail("the pack's lexicon lists do not compile: %v", err)
	}
	if err := selfTest(lex); err != nil {
		return fail("%v", err)
	}
	fmt.Fprintln(out, "self-test: the planted claim was refused under each kind read")

	hits, read, waiting := 0, 0, 0
	report := func(s source, where string, findings []core.Finding) {
		for _, f := range findings {
			hits++
			at := fmt.Sprintf("line %d", f.Line)
			if f.Field != "" {
				at = f.Field
			}
			if f.Label != "" {
				at += fmt.Sprintf(" %q", f.Label)
			}
			list := ""
			if f.List != "" {
				list = " (" + f.List + ")"
			}
			fmt.Fprintf(out, "HIT %s: %s: %s: %s%s %q in: %s\n", s.name, where, at, f.Rule, list, f.Term, f.Passage)
		}
	}
	for _, s := range sources {
		if s.until != "" {
			waiting++
			fmt.Fprintf(out, "%s: not read until %s\n", s.name, s.until)
			continue
		}
		if s.snapshot {
			files, err := readContent(c.root)
			if err != nil {
				return fail("%s: %v", s.name, err)
			}
			if files == nil {
				fmt.Fprintf(out, "%s: no published snapshot in this checkout\n", s.name)
				continue
			}
			bodies, err := verifyContent(files)
			if err != nil {
				return fail("%s: %v", s.name, err)
			}
			profile, err := core.CheckedUnder(bodies)
			if err != nil {
				return fail("%s: %v", s.name, err)
			}
			findings, err := lex.CheckSnapshot(profile, bodies)
			if err != nil {
				return fail("%s: %v", s.name, err)
			}
			report(s, contentDir, findings)
			if _, err := core.CheckOverlays(p, bodies); err != nil {
				return fail("%s: under the pack in this tree: %v", s.name, err)
			}
			read++
			fmt.Fprintf(out, "%s: %d %s\n", s.name, len(bodies), s.unit)
			continue
		}
		parts, err := s.read(c)
		if err != nil {
			return fail("%s: %v", s.name, err)
		}
		count := 0
		for _, pt := range parts {
			count += pt.count
			findings, err := lex.CheckKind(s.kind, anyProfile, pt.value)
			if err != nil {
				return fail("%s: %s: %v", s.name, pt.where, err)
			}
			report(s, pt.where, findings)
		}
		read++
		fmt.Fprintf(out, "%s: %d %s\n", s.name, count, s.unit)
	}

	if hits > 0 {
		fmt.Fprintf(out, "lexiconcheck: %d hits; each line above names its source, its key or line, its rule and its passage\n", hits)
		return 1
	}
	fmt.Fprintf(out, "lexiconcheck: no listed term and no claim in %d sources; %d sources are not read yet\n", read, waiting)
	return 0
}
