package main

import (
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// The CI assertions are themselves tested: each test deliberately introduces a violation
// and confirms the check catches it, in scratch trees, so the assertions are proven on
// every CI run rather than once by hand.

// scratchModule is the module path every scratch tree is written under. It is not the real
// one, so every planted test also proves that no assertion depends on the real module path.
const scratchModule = "example.test/scratch"

// minimalSchedule classes one table, members, as member-linked. tree writes it unless the
// files given hold the schedule's path; that path with the value "-" writes no schedule.
const minimalSchedule = `{"rows":[{"row":"Member","class":"member_linked","fields":["member identifier"],"permitted_by":"D-11"}],
"tables":[{"name":"members","row":"Member","columns":[{"name":"member_id","type":"text","not_null":true,"fields":["member identifier"]}]}]}`

func tree(t *testing.T, files map[string]string) *sourceTree {
	t.Helper()
	root := t.TempDir()
	if _, ok := files["go.mod"]; !ok {
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module "+scratchModule+"\n\ngo 1.26\n"), 0o644); err != nil {
			t.Fatalf("write go.mod: %v", err)
		}
	}
	if _, ok := files[scheduleFile]; !ok {
		files = withFiles(files, map[string]string{scheduleFile: minimalSchedule})
	}
	for path, body := range files {
		if path == scheduleFile && body == "-" {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	loaded, err := load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return loaded
}

func TestStorageExclusivityCatchesADriverImportOutsideStorage(t *testing.T) {
	clean := tree(t, map[string]string{
		"storage/postgres.go": "package storage\n\nimport _ \"github.com/jackc/pgx/v5/stdlib\"\n",
	})
	if got := checkStorageExclusivity(clean); len(got) != 0 {
		t.Fatalf("the storage module may import the driver: %v", got)
	}

	violating := tree(t, map[string]string{
		"transport/transport.go": "package transport\n\nimport _ \"github.com/jackc/pgx/v5/stdlib\"\n",
	})
	if got := checkStorageExclusivity(violating); len(got) == 0 || got[0].assertion != nameDriver {
		t.Fatalf("a driver import outside the storage module was not caught under its name: %v", got)
	}
}

func TestSeamOneCatchesAnIdentifierFreeQuery(t *testing.T) {
	clean := tree(t, map[string]string{
		"storage/members.go": `package storage

import "context"

type MemberID string

func (s *MemberStore) Get(ctx context.Context, id MemberID) error {
	_, err := s.sql.QueryContext(ctx, "SELECT 1 FROM members WHERE member_id = $1", id)
	return err
}
`,
		"storage/systemscope/systemscope.go": "package systemscope\n\nvar Tables = []string{\"content_strings\"}\n",
	})
	if got := checkSeamOne(clean); len(got) != 0 {
		t.Fatalf("a properly threaded call was flagged: %v", got)
	}

	violating := tree(t, map[string]string{
		"storage/members.go": `package storage

import "context"

type MemberID string

func (s *MemberStore) All(ctx context.Context) error {
	_, err := s.sql.QueryContext(ctx, "SELECT member_id FROM members")
	return err
}
`,
		"storage/systemscope/systemscope.go": "package systemscope\n\nvar Tables = []string{\"content_strings\"}\n",
	})
	if got := checkSeamOne(violating); len(got) == 0 || got[0].assertion != nameMemberID {
		t.Fatalf("an identifier-free member-data query was not caught under its name: %v", got)
	}
}

func TestBackgroundContextCaughtOnRequestScopedPaths(t *testing.T) {
	clean := tree(t, map[string]string{
		"cmd/instance/main.go": "package main\n\nimport \"context\"\n\nvar _ = context.Background()\n",
	})
	if got := checkNoBackgroundContext(clean); len(got) != 0 {
		t.Fatalf("a process entrypoint may root a context: %v", got)
	}

	for _, bad := range []string{
		"package app\n\nimport \"context\"\n\nfunc f() { _ = context.Background() }\n",
		"package app\n\nimport \"context\"\n\nfunc f() { _ = context.TODO() }\n",
	} {
		violating := tree(t, map[string]string{"app/app.go": bad})
		if got := checkNoBackgroundContext(violating); len(got) == 0 || got[0].assertion != nameContext {
			t.Fatalf("context.Background/TODO on a request-scoped path was not caught under its name: %s", bad)
		}
	}
}

// TestTheRealTreePasses runs every assertion over the actual repository, so the tests
// above cannot pass while the tree they protect is broken.
func TestTheRealTreePasses(t *testing.T) {
	real, err := load("../..")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	// One list, shared with main. This test previously enumerated the assertions itself
	// and went stale the moment one was added: an added assertion ran in the binary and not
	// here, and this test reported success without ever calling it.
	//
	// Capture isolation, which reads the client trees rather than the parsed Go source, is
	// in the one list too: it once ran only through the binary and never here.
	for _, f := range allSourceAssertions(real) {
		t.Errorf("SEAM BREACH [%s] %s: %s", f.assertion, f.pos, f.detail)
	}
}

// TestTheRegistryCountIsPinned is THE COUNT IS THE CONTROL for the registry itself: an
// entry removed from `assertions`, or added without recording it, is red here and refused
// by main, without a second list to keep in step.
func TestTheRegistryCountIsPinned(t *testing.T) {
	if got := len(assertions); got != registeredAssertions {
		t.Fatalf("the registry holds %d assertions but %d are pinned; adding or retiring an "+
			"assertion is a recorded act, and registeredAssertions is where it is recorded",
			got, registeredAssertions)
	}
	seen := map[string]bool{}
	for i, a := range assertions {
		if strings.TrimSpace(a.name) == "" {
			t.Errorf("assertion %d has no name; -list and the conformance report derive their "+
				"enumeration from the names, so an unnamed entry is an unreported one", i+1)
		}
		if seen[a.name] {
			t.Errorf("assertion %d duplicates the name %q", i+1, a.name)
		}
		seen[a.name] = true
		if a.fn == nil {
			t.Errorf("assertion %d (%s) has no check", i+1, a.name)
		}
	}
	// The entries that must be present by name: capture isolation, and the layout
	// assertions 1 to 11.
	for _, want := range []string{
		nameCapture,
		nameLayout, nameGraph, nameStdlibOnly, nameNoIO, nameThreePorts, nameCoreTypes,
		nameNoVendorName, nameNoInterface, nameVendorCode, nameRoutes, nameStores,
		nameEnvironment, nameModelCalls,
	} {
		if !seen[want] {
			t.Errorf("the registry does not carry %q", want)
		}
	}
}

// TestCaptureIsolationCatchesEachBreach is assertion 15's by-violation test.
//
// Assertion 15 reads REAL DIRECTORIES from the repository root rather than a parsed Go
// tree, so its fixture is a directory laid out the way the two clients are, anchored by
// the deny-list marker repoRoot looks for.
func TestCaptureIsolationCatchesEachBreach(t *testing.T) {
	const (
		androidEngine  = "android/app/src/main/kotlin/example/mentor/capture/CaptureEngine.kt"
		androidCapture = "android/app/src/main/kotlin/example/mentor/capture/OnDeviceSpeechSource.kt"
		androidOther   = "android/app/src/main/kotlin/example/mentor/session/SessionScreen.kt"
		iosEngine      = "ios/Mentor/Capture/CaptureEngine.swift"
		iosCapture     = "ios/Mentor/Capture/OnDeviceSpeechSource.swift"
		iosOther       = "ios/Mentor/Session/SessionView.swift"
		marker         = "ci/forbidden-dependencies.tsv"
	)
	clean := map[string]string{
		marker:         "# the deny-list marker\n",
		androidEngine:  "package example.mentor.capture\n\nclass CaptureEngine\n",
		androidCapture: "package example.mentor.capture\n\nimport android.speech.SpeechRecognizer\n\nval r = AudioRecord(1)\n",
		androidOther:   "package example.mentor.session\n\n// the capture module owns AudioRecord( and android.speech; not here\nclass SessionScreen\n",
		iosEngine:      "final class CaptureEngine {}\n",
		iosCapture:     "import Speech\n\nlet e = AVAudioEngine()\n",
		iosOther:       "import SwiftUI\n\n// AVAudioEngine( is constructed only in Capture/\nstruct SessionView {}\n",
	}
	layout := func(t *testing.T, files map[string]string) string {
		t.Helper()
		root := t.TempDir()
		for path, body := range files {
			full := filepath.Join(root, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
				t.Fatalf("write: %v", err)
			}
		}
		return root
	}
	with := func(overrides map[string]string) map[string]string {
		out := map[string]string{}
		for k, v := range clean {
			out[k] = v
		}
		for k, v := range overrides {
			out[k] = v
		}
		return out
	}

	if got := checkCaptureIsolation(layout(t, clean)); len(got) != 0 {
		t.Fatalf("a clean pair of client trees was flagged (the capture module may import the platform; a comment naming a symbol is not a breach): %v", got)
	}

	breaches := []struct {
		name  string
		files map[string]string
	}{
		{"a second Android file importing the recogniser",
			with(map[string]string{androidOther: "package x\n\nimport android.speech.SpeechRecognizer\n"})},
		{"the Android engine reaching for the platform",
			with(map[string]string{androidEngine: "package x\n\nimport android.util.Log\n\nclass CaptureEngine\n"})},
		{"an iOS file outside Capture/ constructing the audio engine",
			with(map[string]string{iosOther: "import SwiftUI\n\nlet e = AVAudioEngine()\n"})},
		{"a second Android file constructing AudioRecord",
			with(map[string]string{androidOther: "package x\n\nval r = AudioRecord(1)\n"})},
		{"the iOS engine importing a platform framework",
			with(map[string]string{iosEngine: "import AVFoundation\n\nfinal class CaptureEngine {}\n"})},
	}
	for _, b := range breaches {
		got := checkCaptureIsolation(layout(t, b.files))
		if len(got) == 0 {
			t.Errorf("%s was not caught", b.name)
			continue
		}
		if got[0].assertion != nameCapture {
			t.Errorf("%s: the breach names %q, not the registry's name", b.name, got[0].assertion)
		}
	}

	// Vacuity, in both directions the assertion could pass by not running: no repository
	// marker to anchor on, and a marker with no client trees beneath it.
	unanchored := layout(t, map[string]string{"README.md": "not a repository\n"})
	if got := checkCaptureIsolation(unanchored); len(got) == 0 {
		t.Error("with no repository root to find, the assertion passed by not running")
	}
	bare := layout(t, map[string]string{marker: "# the deny-list marker\n"})
	got := checkCaptureIsolation(bare)
	if len(got) != 2 {
		t.Errorf("a marker with no client trees beneath it must be a breach per platform; got %v", got)
	}
	// A breach names the tree relative to the repository root: an absolute path would carry
	// the machine's user name into logs.
	for _, f := range got {
		if filepath.IsAbs(f.pos) || strings.Contains(f.pos, bare) {
			t.Errorf("a capture breach reports the absolute path %q", f.pos)
		}
	}
	noEngine := with(nil)
	delete(noEngine, iosEngine)
	if got := checkCaptureIsolation(layout(t, noEngine)); len(got) != 1 {
		t.Errorf("a missing capture engine must be a breach; got %v", got)
	}
}

// TestFilterNeverAsksAModelCatchesEachBreach is assertion 16's by-violation test.
func TestFilterNeverAsksAModelCatchesEachBreach(t *testing.T) {
	want := nameFilter
	clean := tree(t, map[string]string{
		filterFile: "package core\n\nimport \"sync\"\n\nvar once sync.Once\n\nfunc scan() { once.Do(func() {}) }\n",
	})
	if got := checkFilterNeverAsksAModel(clean); len(got) != 0 {
		t.Fatalf("a pure filter was flagged (sync.Once's Do is the false positive once trimmed): %v", got)
	}
	for _, bad := range map[string]string{
		"calling Complete on something":    "package core\n\ntype a interface{ Complete() }\n\nfunc scan(x a) { x.Complete() }\n",
		"calling Stream on the model":      "package core\n\ntype a interface{ Stream() }\n\nfunc scan(x a) { x.Stream() }\n",
		"holding an Adapter":               "package core\n\ntype h struct{ Adapter int }\n\nfunc scan(x h) int { return x.Adapter }\n",
		"calling Speak on the synthesiser": "package core\n\ntype v interface{ Speak() }\n\nfunc scan(x v) { x.Speak() }\n",
	} {
		got := checkFilterNeverAsksAModel(tree(t, map[string]string{filterFile: bad}))
		if len(got) == 0 {
			t.Errorf("the filter %s and was not caught", bad[:0]+describe(bad))
			continue
		}
		if got[0].assertion != want {
			t.Errorf("the breach names %q, not the registry's name", got[0].assertion)
		}
	}
	missing := checkFilterNeverAsksAModel(tree(t, map[string]string{"core/other.go": "package core\n"}))
	if len(missing) != 1 || missing[0].assertion != want {
		t.Errorf("a missing filter file must be a breach; got %v", missing)
	}
}

// describe is a label for a planted source in the tests above.
func describe(src string) string {
	if i := strings.Index(src, "\n\n"); i >= 0 && len(src) > i+2 {
		return strings.TrimSpace(strings.Split(src[i+2:], "\n")[0])
	}
	return src
}

// TestPromptHalfCannotBeConfiguredOffCatchesEachBreach is assertion 17's by-violation
// test: the ways a review made it fail by hand, run on every CI run.
func TestPromptHalfCannotBeConfiguredOffCatchesEachBreach(t *testing.T) {
	const want = namePrompt
	assembly := func(decl, body string) string {
		return "package core\n\n" + decl + "\n\ntype Block struct{ Text string }\n\ntype Prompt struct{ System []Block }\n\n" +
			"func Assemble() Prompt {\n" + body + "\n}\n"
	}
	clean := map[string]string{
		assemblyFile: assembly(`const methodBlock = "You are a coach."`, "\treturn Prompt{System: []Block{{Text: methodBlock}}}"),
	}
	if got := checkPromptHalfCannotBeConfiguredOff(tree(t, clean)); len(got) != 0 {
		t.Fatalf("an unconditional fixed block was flagged: %v", got)
	}
	breaches := map[string]map[string]string{
		"the fixed block as a var": {
			assemblyFile: assembly(`var methodBlock = "You are a coach."`, "\treturn Prompt{System: []Block{{Text: methodBlock}}}"),
		},
		"the fixed block as an empty constant": {
			assemblyFile: assembly(`const methodBlock = ""`, "\treturn Prompt{System: []Block{{Text: methodBlock}}}"),
		},
		"the fixed block behind a condition": {
			assemblyFile: assembly(`const methodBlock = "You are a coach."`+"\n\nvar on bool", "\tp := Prompt{}\n\tif on {\n\t\tp.System = []Block{{Text: methodBlock}}\n\t}\n\treturn p"),
		},
		"the fixed block referenced but not assembled": {
			assemblyFile: assembly(`const methodBlock = "You are a coach."`, "\t_ = methodBlock\n\treturn Prompt{System: []Block{{Text: \"\"}}}"),
		},
		"the fixed block inside a loop": {
			assemblyFile: assembly(`const methodBlock = "You are a coach."`, "\tp := Prompt{}\n\tfor i := 0; i < 1; i++ {\n\t\tp.System = []Block{{Text: methodBlock}}\n\t}\n\treturn p"),
		},
	}
	for name, files := range breaches {
		got := checkPromptHalfCannotBeConfiguredOff(tree(t, files))
		if len(got) == 0 {
			t.Errorf("%s was not caught", name)
			continue
		}
		if got[0].assertion != want {
			t.Errorf("%s: the breach names %q, not the registry's name", name, got[0].assertion)
		}
	}
}

// TestTimeBandCannotReachStatementSelectionCatchesEachBreach is assertion 18's
// by-violation test: the two ways a review made it fail by hand.
func TestTimeBandCannotReachStatementSelectionCatchesEachBreach(t *testing.T) {
	const want = nameTimeBand
	clean := map[string]string{
		"core/safety.go": "package core\n\nfunc Assess() {}\n",
	}
	if got := checkTimeBandCannotReachStatementSelection(tree(t, clean)); len(got) != 0 {
		t.Fatalf("a statement path that never names the band was flagged: %v", got)
	}
	reading := map[string]string{}
	for k, v := range clean {
		reading[k] = v
	}
	reading["core/safety.go"] = "package core\n\ntype turn struct{ TimeOfDay string }\n\nfunc Assess(t turn) string { return t.TimeOfDay }\n"
	got := checkTimeBandCannotReachStatementSelection(tree(t, reading))
	if len(got) == 0 {
		t.Error("the statement path read the band and was not caught")
	} else if got[0].assertion != want {
		t.Errorf("the breach names %q, not the registry's name", got[0].assertion)
	}

	// Vacuity: a file on the statement path that is not found is a moved path, not a
	// clean one.
	renamed := map[string]string{}
	for k, v := range clean {
		renamed[k] = v
	}
	delete(renamed, "core/safety.go")
	renamed["core/assess.go"] = "package core\n\nfunc Assess() {}\n"
	if got := checkTimeBandCannotReachStatementSelection(tree(t, renamed)); len(got) == 0 {
		t.Error("a statement-path file vanished and the assertion passed over its absence")
	}
}

// TestBackgroundContextCaughtInACompositionRootUnderCmd proves the request-context
// exemption is scoped by file role, not by directory.
//
// A handler builder beside main.go, such as a composition root's, is not an entrypoint. It
// builds the per-request handler, so a context.Background() substituted there severs
// cancellation on the request path and leaves work running after the member has gone. A directory-wide exemption
// for cmd/ would wave it straight through while the check still reported success.
func TestBackgroundContextCaughtInACompositionRootUnderCmd(t *testing.T) {
	entrypoint := tree(t, map[string]string{
		"cmd/instance/main.go": "package main\n\nimport \"context\"\n\nvar _ = context.Background()\n",
	})
	if got := checkNoBackgroundContext(entrypoint); len(got) != 0 {
		t.Fatalf("a process entrypoint may still root a context: %v", got)
	}

	compositionRoot := tree(t, map[string]string{
		"cmd/instance/app.go": "package main\n\nimport \"context\"\n\nfunc newTurnHandler() { _ = context.Background() }\n",
	})
	if got := checkNoBackgroundContext(compositionRoot); len(got) == 0 {
		t.Fatal("context.Background() in a composition root under cmd/ was not caught; the exemption must be by file role, not by directory")
	}
}

// DB.Handle(), the raw pool the schema runner needs, may be called only as
// schema.Apply's argument, so the statement scan cannot be worked around from an
// entrypoint file that assertion 13's statement limb does not scan.
func TestSeamOneHoldsHandleToTheSchemaRunner(t *testing.T) {
	system := "package systemscope\n\nvar Tables = []string{\"content_strings\"}\n"
	clean := tree(t, map[string]string{
		"cmd/instance/main.go": `package main

import ("context"; "example.com/storage/schema")

func run(ctx context.Context, db *DB) error {
	_, err := schema.Apply(ctx, db.Handle())
	return err
}
`,
		"storage/systemscope/systemscope.go": system,
	})
	if got := checkSeamOne(clean); len(got) != 0 {
		t.Fatalf("Handle() as schema.Apply's argument was flagged: %v", got)
	}

	dodge := tree(t, map[string]string{
		"cmd/instance/main.go": `package main

import "context"

func run(ctx context.Context, db *DB) error {
	rows, err := db.Handle().QueryContext(ctx, "SELECT DISTINCT member_id FROM turn_log")
	_ = rows
	return err
}
`,
		"storage/systemscope/systemscope.go": system,
	})
	if got := checkSeamOne(dodge); len(got) == 0 {
		t.Fatal("db.Handle() used as a query handle in an entrypoint was not caught; that is the route around the statement scan")
	}

	held := tree(t, map[string]string{
		"cmd/instance/main.go": `package main

func run(db *DB) {
	h := db.Handle()
	_ = h
}
`,
		"storage/systemscope/systemscope.go": system,
	})
	if got := checkSeamOne(held); len(got) == 0 {
		t.Fatal("db.Handle() held in a variable was not caught; only schema.Apply(ctx, db.Handle()) is permitted")
	}

	// A method value is the same door without the parentheses.
	value := tree(t, map[string]string{
		"cmd/instance/main.go": `package main

import "context"

func run(ctx context.Context, db *DB) error {
	h := db.Handle
	rows, err := h().QueryContext(ctx, "SELECT DISTINCT member_id FROM turn_log")
	_ = rows
	return err
}
`,
		"storage/systemscope/systemscope.go": system,
	})
	if got := checkSeamOne(value); len(got) == 0 {
		t.Fatal("db.Handle taken as a method value was not caught")
	}
}

// ---------------------------------------------------------------- the layout assertions

// withFiles returns base with overrides applied; an empty value deletes the path.
func withFiles(base map[string]string, overrides map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overrides {
		if v == "" {
			delete(out, k)
			continue
		}
		out[k] = v
	}
	return out
}

// expect runs one check over a scratch tree and asserts how many breaches it finds, and
// that every one carries the registry's name.
func expect(t *testing.T, label string, check func(*sourceTree) []failure, name string, files map[string]string, want int) {
	t.Helper()
	got := check(tree(t, files))
	if len(got) != want {
		t.Errorf("%s: want %d breach(es), got %d: %v", label, want, len(got), got)
		return
	}
	for _, f := range got {
		if f.assertion != name {
			t.Errorf("%s: the breach names %q, not %q", label, f.assertion, name)
		}
	}
}

const scratchPorts = `package ports

import (
	"context"

	"example.test/scratch/core"
)

type Model interface {
	Stream(ctx context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error)
	Capabilities(model string) core.ModelCapabilities
}

type Voice interface {
	Speak(ctx context.Context, sentence string) ([]byte, error)
	Capabilities() core.VoiceCapabilities
}

type PackLoader interface {
	Load() (core.Pack, error)
}
`

const scratchSeams = `package core

type ModelRequest struct{ Model string }
type ModelChunk struct{ Text string }
type ModelResponse struct{ Text string }
type ModelCapabilities []string
type SpeakCapabilities []string
type ListenCapabilities []string
type VoiceCapabilities struct {
	Speak  SpeakCapabilities
	Listen ListenCapabilities
}
type Pack struct{}
`

func TestLayoutExistsAndNothingSitsOutsideIt(t *testing.T) {
	clean := map[string]string{}
	for _, p := range requiredPackages {
		clean[p+"/doc.go"] = "package " + path.Base(p) + "\n"
	}
	clean["storage/schema/schema.go"] = "package schema\n"
	delete(clean, "storage/doc.go")
	clean["cmd/instance/main.go"] = "package main\n"
	expect(t, "the whole layout, storage holding only sub-packages", checkLayout, nameLayout, clean, 0)
	expect(t, "infra/geo missing", checkLayout, nameLayout, withFiles(clean, map[string]string{"infra/geo/doc.go": ""}), 1)
	expect(t, "a package with only a test file", checkLayout, nameLayout,
		withFiles(clean, map[string]string{"app/doc.go": "", "app/app_test.go": "package app\n"}), 1)
	expect(t, "a directory outside the layout", checkLayout, nameLayout, withFiles(clean, map[string]string{"helpers/x.go": "package helpers\n"}), 1)
	expect(t, "a file in the module root", checkLayout, nameLayout, withFiles(clean, map[string]string{"x.go": "package x\n"}), 1)
	expect(t, "a file directly in cmd", checkLayout, nameLayout, withFiles(clean, map[string]string{"cmd/x.go": "package cmd\n"}), 1)
}

func TestTheDependencyGraphIsTheDiagram(t *testing.T) {
	imp := func(pkg, target string) string {
		return "package " + pkg + "\n\nimport _ \"" + scratchModule + "/" + target + "\"\n"
	}
	clean := map[string]string{
		"cmd/instance/main.go":   "package main\n\nimport (\n\t_ \"" + scratchModule + "/config\"\n\t_ \"" + scratchModule + "/app\"\n)\n",
		"transport/transport.go": imp("transport", "app"),
		"app/app.go":             imp("app", "storage/schema"),
		"adapters/model/m.go":    imp("model", "ports"),
		"adapters/voice/v.go":    imp("voice", "adapters/model"),
		"storage/s.go":           imp("storage", "core"),
		"ports/ports.go":         imp("ports", "core"),
		"core/core_test.go":      imp("core_test", "core"),
		// A command may call core: the diagram's cmd → core arrow binds every command.
		"cmd/lexicon/main.go": imp("main", "core"),
	}
	expect(t, "the diagram's arrows", checkGraph, nameGraph, clean, 0)
	expect(t, "adapters → config", checkGraph, nameGraph, withFiles(clean, map[string]string{"adapters/model/m.go": imp("model", "config")}), 1)
	expect(t, "a test file is bound too", checkGraph, nameGraph, withFiles(clean, map[string]string{"adapters/model/m_test.go": imp("model", "config")}), 1)
	expect(t, "transport → storage", checkGraph, nameGraph, withFiles(clean, map[string]string{"transport/t2.go": imp("transport", "storage/dbtest")}), 1)
	expect(t, "core → ports", checkGraph, nameGraph, withFiles(clean, map[string]string{"core/x.go": imp("core", "ports")}), 1)
	expect(t, "a command importing another command", checkGraph, nameGraph, withFiles(clean, map[string]string{"cmd/other/main.go": imp("main", "cmd/instance")}), 1)
	expect(t, "a command importing ports", checkGraph, nameGraph, withFiles(clean, map[string]string{"cmd/other/main.go": imp("main", "ports")}), 1)
	expect(t, "infra imports nothing", checkGraph, nameGraph, withFiles(clean, map[string]string{"infra/mail/m.go": imp("mail", "core")}), 1)
}

func TestCoreAndConfigImportOnlyTheStandardLibrary(t *testing.T) {
	clean := map[string]string{
		"core/core.go":        "package core\n\nimport (\n\t\"context\"\n\t\"os\"\n)\n",
		"core/core_test.go":   "package core_test\n\nimport (\n\t\"testing\"\n\t\"" + scratchModule + "/core\"\n)\n",
		"config/config.go":    "package config\n\nimport \"os\"\n",
		"config/load_test.go": "package config\n\nimport \"testing\"\n",
	}
	expect(t, "standard imports and an external test importing its own package", checkStandardLibraryOnly, nameStdlibOnly, clean, 0)
	expect(t, "config imports core", checkStandardLibraryOnly, nameStdlibOnly,
		withFiles(clean, map[string]string{"config/x.go": "package config\n\nimport _ \"" + scratchModule + "/core\"\n"}), 1)
	expect(t, "a dotted host in a config test", checkStandardLibraryOnly, nameStdlibOnly,
		withFiles(clean, map[string]string{"config/x_test.go": "package config\n\nimport _ \"example.com/x\"\n"}), 1)
}

// TestANonStandardImportInCoreIsCaught is AC 5's second plant: an import from core to any
// non-standard package, whether under the module or under a dotted host, and neither on
// any deny list.
func TestANonStandardImportInCoreIsCaught(t *testing.T) {
	for _, target := range []string{scratchModule + "/ports", "golang.org/x/text/language"} {
		expect(t, "core imports "+target, checkStandardLibraryOnly, nameStdlibOnly,
			map[string]string{"core/planted.go": "package core\n\nimport _ \"" + target + "\"\n"}, 1)
	}
}

func TestCoreDoesNoIO(t *testing.T) {
	clean := map[string]string{
		"core/core.go": "package core\n\nimport (\n\t\"embed\"\n\t\"time\"\n)\n\nvar _ embed.FS\n\nfunc f(d time.Duration, at time.Time) time.Time { return at.Add(d) }\n",
		// Tests are not read, and a non-standard import is assertion 3's.
		"core/core_test.go": "package core\n\nimport (\n\t\"os\"\n\t\"time\"\n)\n\nvar _ = time.Now\nvar _ = os.Args\n",
		"core/other.go":     "package core\n\nimport _ \"example.com/x\"\n",
	}
	expect(t, "durations, times and embed as data", checkCoreDoesNoIO, nameNoIO, clean, 0)
	expect(t, "an os import", checkCoreDoesNoIO, nameNoIO, withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport _ \"os\"\n"}), 1)
	expect(t, "the clock as a value", checkCoreDoesNoIO, nameNoIO,
		withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport \"time\"\n\nvar _ = time.Now\n"}), 1)
	expect(t, "the clock under an alias", checkCoreDoesNoIO, nameNoIO,
		withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport clock \"time\"\n\nfunc f() { clock.Sleep(1) }\n"}), 1)
	expect(t, "the host's zone", checkCoreDoesNoIO, nameNoIO,
		withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport \"time\"\n\nfunc f(at time.Time) time.Time { return at.In(time.Local) }\n"}), 1)
	expect(t, "a deadline read off the clock", checkCoreDoesNoIO, nameNoIO,
		withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport \"context\"\n\nfunc f(ctx context.Context) { _, cancel := context.WithTimeout(ctx, 0); cancel() }\n"}), 1)
	expect(t, "printing", checkCoreDoesNoIO, nameNoIO,
		withFiles(clean, map[string]string{"core/planted.go": "package core\n\nimport \"fmt\"\n\nfunc f() { fmt.Println(); println() }\n"}), 2)
}

// TestAFourthInterfaceInPortsIsCaught is AC 5's first plant.
func TestAFourthInterfaceInPortsIsCaught(t *testing.T) {
	clean := map[string]string{"ports/ports.go": scratchPorts}
	expect(t, "the three ports", checkThreePorts, nameThreePorts, clean, 0)
	for _, planted := range []string{
		"type Recognition interface{ Recognise(audio []byte) (string, error) }\n",
		"type Retrieval interface{ Retrieve(query string) ([]string, error) }\n",
	} {
		expect(t, "a fourth interface", checkThreePorts, nameThreePorts, map[string]string{"ports/ports.go": scratchPorts + "\n" + planted}, 1)
	}
}

func TestPortsDeclaresExactlyTheThree(t *testing.T) {
	expect(t, "PackLoader renamed", checkThreePorts, nameThreePorts,
		map[string]string{"ports/ports.go": strings.Replace(scratchPorts, "PackLoader", "Loader", 1)}, 2)
	expect(t, "a helper function", checkThreePorts, nameThreePorts, map[string]string{"ports/ports.go": scratchPorts + "\nfunc Helper() {}\n"}, 1)
	expect(t, "a constant", checkThreePorts, nameThreePorts, map[string]string{"ports/ports.go": scratchPorts + "\nconst X = 1\n"}, 1)
	expect(t, "a struct type", checkThreePorts, nameThreePorts, map[string]string{"ports/ports.go": scratchPorts + "\ntype S struct{}\n"}, 1)
	expect(t, "a test file is not read", checkThreePorts, nameThreePorts,
		map[string]string{"ports/ports.go": scratchPorts, "ports/ports_test.go": "package ports\n\nfunc helper() {}\n"}, 0)
}

func TestPortSignaturesUseOnlyCoreTypes(t *testing.T) {
	clean := map[string]string{"ports/ports.go": scratchPorts, "core/seams.go": scratchSeams}
	expect(t, "the three ports", checkPortSignatures, nameCoreTypes, clean, 0)
	expect(t, "an array and a map of permitted types", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "Load() (core.Pack, error)", "Load() (core.Pack, error)\n\tDigest() ([32]byte, map[string]*core.Pack)", 1)}), 0)
	expect(t, "any in a signature", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "\tCapabilities(model string) core.ModelCapabilities\n", "\tCapabilities(model string) core.ModelCapabilities\n\tRaw(v any)\n", 1)}), 1)
	expect(t, "a vendor type", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "Load() (core.Pack, error)", "Load() (core.Missing, error)", 1)}), 1)
	expect(t, "another import", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "import (\n", "import (\n\t_ \"os\"\n", 1)}), 1)
	expect(t, "a core alias of a permitted type", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"core/seams.go":  scratchSeams + "\ntype Tag = string\ntype Tags []Tag\n",
		"ports/ports.go": strings.Replace(scratchPorts, "Load() (core.Pack, error)", "Load() (core.Pack, error)\n\tTagged() core.Tags", 1)}), 0)
	for label, decl := range map[string]string{"an alias": "type Blob = any\n", "a defined type": "type Blob any\n", "a slice": "type Blob []any\n"} {
		expect(t, "any through "+label+" in core", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
			"core/seams.go":  scratchSeams + "\n" + decl,
			"ports/ports.go": strings.Replace(scratchPorts, "Load() (core.Pack, error)", "Load() (core.Pack, error)\n\tRaw(v core.Blob)", 1)}), 1)
	}
	expect(t, "one capability set", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"core/seams.go": strings.Replace(scratchSeams, "\tListen ListenCapabilities\n", "", 1)}), 1)
	expect(t, "a third capability set, embedded", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"core/seams.go": strings.Replace(scratchSeams, "\tListen ListenCapabilities\n", "\tListen ListenCapabilities\n\tPack\n", 1)}), 1)
	expect(t, "a capability set that is not a set", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"core/seams.go": strings.Replace(scratchSeams, "\tSpeak  SpeakCapabilities\n", "\tSpeak  bool\n", 1)}), 1)
	expect(t, "no Voice capabilities", checkPortSignatures, nameCoreTypes, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "\tCapabilities() core.VoiceCapabilities\n", "", 1)}), 1)
}

func TestNoVendorNameInAPortOrAPortType(t *testing.T) {
	// The ordinary word core already declares (a modality) holds a vendor's name inside
	// it, and whole-word matching must leave it clean.
	clean := map[string]string{
		"ports/ports.go": scratchPorts,
		"core/seams.go":  scratchSeams + "\ntype Turn struct{ Modality string }\n\nconst RuleNamedModality = \"x\"\n",
		"core/other.go":  "package core\n\nvar AnthropicKey string\n",
	}
	expect(t, "clean ports and port types", checkNoVendorNames, nameNoVendorName, clean, 0)
	expect(t, "a vendor-named field", checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{
		"core/seams.go": strings.Replace(scratchSeams, "struct{ Model string }", "struct {\n\tModel string\n\tAnthropicBeta string\n}", 1)}), 1)
	expect(t, "a vendor-named port method", checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{
		"ports/ports.go": strings.Replace(scratchPorts, "Load() (core.Pack, error)", "LoadFromModal() (core.Pack, error)", 1)}), 1)
	expect(t, "the cloud that serves a vendor's models", checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{
		"core/seams.go": scratchSeams + "\ntype AzureDeployment string\n"}), 1)
	expect(t, "under an underscore", checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{
		"core/seams.go": scratchSeams + "\nconst gpt_mode = 1\n"}), 1)
	// Go spells two of the vendors in two capitalised parts, and a model family often
	// carries its generation.
	for _, field := range []string{"OpenAIOrg", "ElevenLabsVoice", "GPT4Mode", "Claude3Hint"} {
		expect(t, "the field "+field, checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{
			"core/seams.go": strings.Replace(scratchSeams, "struct{ Model string }", "struct {\n\tModel string\n\t"+field+" string\n}", 1)}), 1)
	}
	expect(t, "the port types' file missing", checkNoVendorNames, nameNoVendorName, withFiles(clean, map[string]string{"core/seams.go": ""}), 1)
}

func TestNoExportedInterfaceOutsidePorts(t *testing.T) {
	clean := map[string]string{
		"ports/ports.go":       scratchPorts,
		"app/app.go":           "package app\n\ntype retriever interface{ Retrieve() }\n",
		"app/app_test.go":      "package app\n\ntype Fake interface{ Retrieve() }\n",
		"cmd/instance/main.go": "package main\n\ntype Runner interface{ Run() }\n",
	}
	expect(t, "unexported, test and command interfaces", checkNoInterfaceOutsidePorts, nameNoInterface, clean, 0)
	expect(t, "a fourth seam in app", checkNoInterfaceOutsidePorts, nameNoInterface,
		withFiles(clean, map[string]string{"app/doc.go": "package app\n\ntype Retriever interface{ Retrieve() }\n"}), 1)
}

func TestVendorCallingCodeOnlyUnderAdapters(t *testing.T) {
	sdk := "github.com/anthropics/anthropic-sdk-go"
	clean := map[string]string{
		"adapters/model/m.go":      "package model\n\nimport _ \"" + sdk + "\"\n\nconst host = \"https://api.anthropic.com\"\n",
		"adapters/model/m_test.go": "package model\n\nimport _ \"" + sdk + "/option\"\n",
		"adapters/voice/v.go":      "package voice\n\nimport \"net/http\"\n\nvar c = &http.Client{}\n",
		"infra/mail/m.go":          "package mail\n\nimport \"net\"\n\nvar _ = net.Dial\n",
		"cmd/instance/main.go":     "package main\n\nimport \"net/http\"\n\nvar _ = http.DefaultClient\n",
		"transport/t.go":           "package transport\n\nimport \"net/http\"\n\nvar _ http.Handler\n",
		"transport/t_test.go":      "package transport\n\nimport \"net/http\"\n\nvar _ = http.Get\n",
		"config/config.go":         "package config\n\nconst endpoint = \"https://api.openai.com/v1\"\n",
	}
	expect(t, "vendor code under adapters", checkVendorCode, nameVendorCode, clean, 0)
	expect(t, "the SDK in app", checkVendorCode, nameVendorCode, withFiles(clean, map[string]string{"app/planted.go": "package app\n\nimport _ \"" + sdk + "\"\n"}), 1)
	expect(t, "the SDK in an app test", checkVendorCode, nameVendorCode, withFiles(clean, map[string]string{"app/planted_test.go": "package app\n\nimport _ \"" + sdk + "\"\n"}), 1)
	expect(t, "anything the second vendor publishes", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"app/planted.go": "package app\n\nimport _ \"github.com/openai/another-client\"\n"}), 1)
	expect(t, "an outbound call in transport", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"transport/t.go": "package transport\n\nimport \"net/http\"\n\nvar _ = http.DefaultClient\n"}), 1)
	expect(t, "a TLS dial in app", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"app/planted.go": "package app\n\nimport \"crypto/tls\"\n\nvar _ = tls.Dial\n"}), 1)
	expect(t, "a vendor host in app", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"app/planted.go": "package app\n\nconst host = \"api.elevenlabs.io\"\n"}), 1)
	expect(t, "the GPU host in transport", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"transport/planted.go": "package transport\n\nconst host = \"wss://someone--voice.modal.run\"\n"}), 1)
	expect(t, "a round trip on the default transport in transport", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"transport/planted.go": "package transport\n\nimport \"net/http\"\n\nfunc f(r *http.Request) { http.DefaultTransport.RoundTrip(r) }\n"}), 1)
	expect(t, "mail sent from app", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"app/planted.go": "package app\n\nimport \"net/smtp\"\n\nvar _ = smtp.SendMail\n"}), 1)
	expect(t, "an RPC dial in app", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"app/planted.go": "package app\n\nimport \"net/rpc\"\n\nvar _ = rpc.DialHTTP\n"}), 1)
	expect(t, "the cloud's model host in storage", checkVendorCode, nameVendorCode,
		withFiles(clean, map[string]string{"storage/planted.go": "package storage\n\nvar host = \"https://x.openai.azure.com\"\n"}), 1)
}

func TestTheRouteListIsPinned(t *testing.T) {
	transport := func(lines ...string) map[string]string {
		return map[string]string{"transport/transport.go": "package transport\n\nimport \"net/http\"\n\n" +
			"const TurnPath = \"POST /v1/turn\"\n\nfunc Route(mux *http.ServeMux, h http.Handler) {\n" + strings.Join(lines, "\n") + "\n}\n"}
	}
	listed := []string{
		"\tmux.Handle(TurnPath, h)",
		"\tmux.Handle(\"POST /v1/pointer/dismiss\", h)",
		"\tmux.Handle(\"POST /v1/consent/vendor\", h)",
		"\tmux.Handle(\"GET /v1/settings/transcript\", h)",
		"\tmux.HandleFunc(\"POST /v1/settings/transcript\", nil)",
		"\tmux.HandleFunc(\"GET /healthz\", nil)",
		"\tmux.HandleFunc(\"GET /readyz\", nil)",
		"\tmux.Handle(\"GET /{$}\", h)",
		"\tmux.Handle(\"GET /assets/{file}\", h)",
		"\tmux.Handle(\"GET /licences/{file}\", h)",
		"\tmux.Handle(\"GET /v1/console/state\", h)",
		"\tmux.Handle(\"POST /v1/console/enrolment/code\", h)",
		"\tmux.Handle(\"POST /v1/console/enrolment/verify\", h)",
		"\tmux.Handle(\"POST /v1/console/passkey/begin\", h)",
		"\tmux.Handle(\"POST /v1/console/passkey/finish\", h)",
		"\tmux.Handle(\"POST /v1/console/sign-in/begin\", h)",
		"\tmux.Handle(\"POST /v1/console/sign-in/finish\", h)",
		"\tmux.Handle(\"POST /v1/console/sign-out\", h)",
		"\tmux.Handle(\"GET /v1/console/overview\", h)",
		"\tmux.Handle(\"GET /v1/console/business\", h)",
		"\tmux.Handle(\"POST /v1/console/business\", h)",
		"\tmux.Handle(\"POST /v1/console/business/image\", h)",
		"\tmux.Handle(\"GET /v1/console/business/image/{file}\", h)",
		"\tmux.Handle(\"GET /v1/console/theme.css\", h)",
		"\tmux.Handle(\"GET /v1/console/markets\", h)",
		"\tmux.Handle(\"POST /v1/console/markets\", h)",
		"\tmux.Handle(\"GET /v1/console/knowledge\", h)",
		"\tmux.Handle(\"POST /v1/console/knowledge\", h)",
		"\tmux.Handle(\"POST /v1/console/knowledge/remove\", h)",
		"\tmux.Handle(\"GET /v1/console/knowledge/{file}\", h)",
		"\tmux.Handle(\"GET /v1/console/persona\", h)",
		"\tmux.Handle(\"POST /v1/console/persona\", h)",
		"\tmux.Handle(\"GET /v1/console/processors\", h)",
		"\tmux.Handle(\"POST /v1/console/processors\", h)",
		"\tmux.Handle(\"GET /v1/console/revisions\", h)",
		"\tmux.Handle(\"GET /v1/console/revisions/export\", h)",
		"\tmux.Handle(\"GET /v1/console/publish\", h)",
		"\tmux.Handle(\"POST /v1/console/publish\", h)",
		"\tmux.Handle(\"POST /v1/console/github/begin\", h)",
		"\tmux.Handle(\"POST /v1/console/github/finish\", h)",
		"\tmux.Handle(\"GET /v1/console/hosts\", h)",
		"\tmux.Handle(\"POST /v1/console/hosts\", h)",
		"\tmux.Handle(\"POST /v1/console/keys/rotate\", h)",
		"\tmux.Handle(\"POST /v1/console/keys/retire\", h)",
		"\tmux.Handle(\"GET /v1/member/state\", h)",
		"\tmux.Handle(\"GET /v1/front-door\", h)",
		"\tmux.Handle(\"POST /v1/front-door/pass\", h)",
		"\tmux.Handle(\"POST /v1/front-door/decline\", h)",
		"\tmux.Handle(\"GET /v1/privacy-notice\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/code\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/verify\", h)",
		"\tmux.Handle(\"POST /v1/sign-out\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/passkey/begin\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/passkey/finish\", h)",
		"\tmux.Handle(\"POST /v1/member/passkey/begin\", h)",
		"\tmux.Handle(\"POST /v1/member/passkey/finish\", h)",
		"\tmux.Handle(\"GET /continue\", h)",
		"\tmux.Handle(\"GET /v1/continue\", h)",
		"\tmux.Handle(\"POST /v1/continue\", h)",
		"\tmux.Handle(\"POST /v1/continue/cancel\", h)",
		"\tmux.Handle(\"GET /sign-in/return\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/provider/begin\", h)",
		"\tmux.Handle(\"POST /v1/sign-in/provider/finish\", h)",
		"\tmux.Handle(\"GET /.well-known/openid-configuration\", h)",
		"\tmux.Handle(\"GET /oidc/keys\", h)",
		"\tmux.Handle(\"GET /oidc/authorize\", h)",
		"\tmux.Handle(\"POST /oidc/token\", h)",
		"\tmux.Handle(\"GET /oidc/userinfo\", h)",
		"\tmux.HandleFunc(\"GET /v1/theme.css\", nil)",
	}
	expect(t, "the sixty-nine routes, one through a constant", checkRoutes, nameRoutes, transport(listed...), 0)
	expect(t, "a seventieth route", checkRoutes, nameRoutes, transport(append(listed, "\tmux.Handle(\"POST /v1/other\", h)")...), 1)
	expect(t, "a missing route", checkRoutes, nameRoutes, transport(listed[:len(listed)-1]...), 1)
	renamed := append([]string{}, listed...)
	renamed[1] = "\tmux.Handle(\"POST /v1/pointer/hide\", h)"
	expect(t, "a renamed route", checkRoutes, nameRoutes, transport(renamed...), 2)
	expect(t, "a route outside transport", checkRoutes, nameRoutes,
		withFiles(transport(listed...), map[string]string{"cmd/instance/main.go": "package main\n\nimport \"net/http\"\n\nfunc main() { http.HandleFunc(\"GET /health\", nil) }\n"}), 1)
	// A same-named constant in another package under transport resolves in its own
	// package, and cannot lend the listed pattern to an unlisted route.
	shadow := withFiles(transport(listed...), map[string]string{"transport/admin/admin.go": "package admin\n\nimport \"net/http\"\n\n" +
		"const TurnPath = \"POST /v1/admin/dump\"\n\nfunc Route(mux *http.ServeMux, h http.Handler) { mux.Handle(TurnPath, h) }\n"})
	expect(t, "a same-named constant in a sub-package", checkRoutes, nameRoutes, shadow, 1)
	unresolved := append([]string{}, listed[1:]...)
	unresolved = append(unresolved, "\tmux.Handle(pathFor(), h)")
	expect(t, "a pattern that does not resolve", checkRoutes, nameRoutes, transport(unresolved...), 2)
}

func TestNoPackageOutsideCmdConstructsAStore(t *testing.T) {
	store := "package storage\n\nfunc NewThing() int { return 0 }\n"
	clean := map[string]string{
		"storage/storage.go":   store,
		"cmd/instance/main.go": "package main\n\nimport \"" + scratchModule + "/storage\"\n\nvar _ = storage.NewThing()\n",
		"app/app.go":           "package app\n\nimport \"" + scratchModule + "/storage\"\n\nfunc f(s storage.Thing) { s.NewThing() }\n",
		"app/app_test.go":      "package app\n\nimport \"" + scratchModule + "/storage/dbtest\"\n\nvar _ = dbtest.Open()\n",
	}
	expect(t, "stores built only by the commands", checkNoStoreConstruction, nameStores, clean, 0)
	expect(t, "app builds a store", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"app/planted.go": "package app\n\nimport \"" + scratchModule + "/storage\"\n\nvar _ = storage.NewThing()\n"}), 1)
	expect(t, "app opens through an alias", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"app/planted.go": "package app\n\nimport st \"" + scratchModule + "/storage/schema\"\n\nvar _ = st.OpenPool()\n"}), 1)
	expect(t, "app imports the test-database helper", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"app/planted.go": "package app\n\nimport _ \"" + scratchModule + "/storage/dbtest\"\n"}), 1)
	expect(t, "a door imports the software passkey", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"identity/member/planted.go": "package member\n\nimport _ \"" + scratchModule + "/identity/passkey/passkeytest\"\n"}), 1)
	expect(t, "a door's test imports the software passkey", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"identity/member/planted_test.go": "package member\n\nimport _ \"" + scratchModule + "/identity/passkey/passkeytest\"\n"}), 0)
	// The trees the store limb skips are read for this one import: cmd is the binary.
	expect(t, "a command imports the software passkey", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"cmd/instance/planted.go": "package main\n\nimport _ \"" + scratchModule + "/identity/passkey/passkeytest\"\n"}), 1)
	expect(t, "a store imports the software passkey", checkNoStoreConstruction, nameStores, withFiles(clean, map[string]string{
		"storage/member/planted.go": "package member\n\nimport _ \"" + scratchModule + "/identity/passkey/passkeytest\"\n"}), 1)

	// The store-literal limb: a store is built only by its package's constructor, even in cmd.
	withStore := withFiles(clean, map[string]string{
		"storage/console/console.go": "package console\n\ntype Store struct{ db int }\n\nfunc New() *Store { return &Store{} }\n\ntype Options struct{ N int }\n",
		"cmd/instance/store.go":      "package main\n\nimport \"" + scratchModule + "/storage/console\"\n\nvar _ = console.New()\n\nvar _ = console.Options{N: 1}\n",
	})
	expect(t, "a store built by its constructor, and another storage type as a literal", checkNoStoreConstruction, nameStores, withStore, 0)
	for label, expr := range map[string]string{
		"a store literal in a command":             "console.Store{}",
		"a store literal's address in a command":   "&console.Store{}",
		"new of a store in a command":              "new(console.Store)",
		"new of a parenthesised store type":        "new((console.Store))",
		"an elided literal in a slice":             "[]console.Store{{}}",
		"an elided literal in a slice of pointers": "[]*console.Store{{}}",
		"an elided literal in a map":               "map[string]console.Store{\"a\": {}}",
		"an elided literal in an array":            "[1]console.Store{{}}",
	} {
		expect(t, label, checkNoStoreConstruction, nameStores, withFiles(withStore, map[string]string{
			"cmd/instance/planted.go": "package main\n\nimport \"" + scratchModule + "/storage/console\"\n\nvar _ = " + expr + "\n"}), 1)
	}
	for label, body := range map[string]string{
		"an alias over a store":             "import \"" + scratchModule + "/storage/console\"\n\ntype s = console.Store\n",
		"a defined type over a store":       "import \"" + scratchModule + "/storage/console\"\n\ntype s console.Store\n",
		"a dot-import of a storage package": "import . \"" + scratchModule + "/storage/console\"\n\nvar _ = New()\n",
	} {
		expect(t, label, checkNoStoreConstruction, nameStores, withFiles(withStore, map[string]string{
			"cmd/instance/planted.go": "package main\n\n" + body}), 1)
	}
	// An empty slice of stores, and a slice of another storage type, build no store.
	expect(t, "a slice that builds no store", checkNoStoreConstruction, nameStores, withFiles(withStore, map[string]string{
		"cmd/instance/planted.go": "package main\n\nimport \"" + scratchModule + "/storage/console\"\n\nvar _ = []console.Store{}\n\nvar _ = []console.Options{{N: 1}}\n"}), 0)
}

func TestLoadRefusesATreeWithNoModule(t *testing.T) {
	root := t.TempDir()
	if _, err := load(root); err == nil {
		t.Fatal("a tree with no go.mod loaded; no assertion can run without the module path")
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("go 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := load(root); err == nil {
		t.Fatal("a go.mod with no module line loaded")
	}
}
