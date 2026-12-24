package main

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"mentor.example/server/core"
)

// The deny-list scanner is how AD-22 is enforced as absence rather than as intention.
// Until these tests existed the scanner was the only CI assertion in the tree with no
// proof that it fails when a forbidden capability is actually present, which meant a
// regression in it would have been silent.
//
// Every test below introduces a real violation and asserts it is caught. A test that
// only asserted a clean tree passes would pass just as happily against a scanner that
// had stopped looking at anything.
//
// This file is excluded from the dependency scan (main.go's self-exclusion covers every
// .go file directly in this directory), so a fixture may quote a real pattern. It is
// not excluded from the secret scan, which excludes nothing: a key-shaped value is
// always built by concatenation at run time.

// row builds a valid five-column fixture row for a pattern in a category.
func row(pattern, category string) string {
	c := categories[category]
	return strings.Join([]string{pattern, c.group, category, c.authority, "fixture only"}, "\t")
}

func denylist(t *testing.T, lines ...string) ([]rule, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "forbidden.tsv")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write deny-list: %v", err)
	}
	rules, err := readDenylist(path)
	if err != nil {
		t.Fatalf("read deny-list: %v", err)
	}
	return rules, path
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// failing returns the hits no justification dropped.
func failing(hits []hit) []hit {
	var out []hit
	for _, h := range hits {
		if h.by == nil {
			out = append(out, h)
		}
	}
	return out
}

// plantTree writes files into a fresh temporary tree beside copies of the REAL list and
// justification file, and makes it a git repository with every file staged, because
// the secret scan reads what git tracks.
func plantTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	real := repoRoot(t)
	for _, name := range []string{"forbidden-dependencies.tsv", "justified-capabilities.tsv"} {
		body, err := os.ReadFile(filepath.Join(real, "ci", name))
		if err != nil {
			t.Fatalf("read real %s: %v", name, err)
		}
		write(t, filepath.Join(root, "ci", name), string(body))
	}
	for name, body := range files {
		write(t, filepath.Join(root, filepath.FromSlash(name)), body)
	}
	gitIn(t, root, "init", "-q")
	gitIn(t, root, "add", "-A")
	return root
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// noGraph stands in for the Go build graph, so a temporary tree needs no Go module.
func noGraph(string) ([]string, []string, error) { return nil, nil, nil }

// runIn runs the whole command over root and returns its exit code and output.
func runIn(root string, extra ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(root, extra, &stdout, &stderr, noGraph)
	return code, stdout.String(), stderr.String()
}

// assertHit checks that the command reported a hit of category in file at line: the
// FORBIDDEN line names the category, and the found-in line under it names the file and
// line. Any failure is not enough; it must be this one.
func assertHit(t *testing.T, stderr, category, file string, line int) {
	t.Helper()
	if !strings.Contains(stderr, " forbidden capability match(es) against ci/forbidden-dependencies.tsv") {
		t.Errorf("no forbidden-capability summary, so the command did not fail on a hit; stderr:\n%s", stderr)
		return
	}
	want := "/" + filepath.ToSlash(file) + ":" + strconv.Itoa(line)
	ls := strings.Split(stderr, "\n")
	for i := 0; i+1 < len(ls); i++ {
		if !strings.HasPrefix(ls[i], "FORBIDDEN CAPABILITY [") || !strings.Contains(ls[i], "/"+category+"; ") {
			continue
		}
		if strings.HasSuffix(filepath.ToSlash(ls[i+1]), want) {
			return
		}
	}
	t.Errorf("no %s hit reported in %s at line %d; stderr:\n%s", category, file, line, stderr)
}

// TestBareManifestWithoutAnExtensionIsScanned is the story 1.2 case.
//
// filepath.Ext("Podfile") is "", so an extension-only scan skips the very file where an
// iOS dependency is declared. Podfile.lock has a scanned extension, so the capability
// would surface only once the lockfile happened to be regenerated and committed — a
// window in which a forbidden pod is declared and CI reports absence.
func TestBareManifestWithoutAnExtensionIsScanned(t *testing.T) {
	rules, dl := denylist(t, row("examplevendor-analytics", "analytics"))
	root := t.TempDir()
	write(t, filepath.Join(root, "ios", "Podfile"), "platform :ios, '26.0'\npod 'ExampleVendor-Analytics'\n")

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("a forbidden pod declared in a bare Podfile was not caught (AD-22)")
	}
	if !strings.Contains(hits[0].where, "Podfile") {
		t.Fatalf("hit reported against the wrong file: %s", hits[0].where)
	}
}

func TestOtherExtensionlessManifestsAreScanned(t *testing.T) {
	rules, dl := denylist(t, row("forbidden-thing", "analytics"))
	for _, name := range []string{"Gemfile", "Makefile", "Dockerfile", "Fastfile", "Cartfile"} {
		root := t.TempDir()
		write(t, filepath.Join(root, name), "something forbidden-thing here\n")
		hits, _, err := scanSource(root, dl, rules, nil)
		if err != nil {
			t.Fatalf("scan %s: %v", name, err)
		}
		if len(hits) == 0 {
			t.Fatalf("%s was not scanned", name)
		}
	}
}

// TestSymlinkedDirectoryIsFollowed proves the walk descends through a linked tree.
//
// filepath.WalkDir uses Lstat semantics and does not descend into a directory reached by
// symlink, so a vendored or shared source tree linked into the repo is invisible to an
// unaided walk. A capability behind a symlink is present.
func TestSymlinkedDirectoryIsFollowed(t *testing.T) {
	rules, dl := denylist(t, row("com.example.spyware", "analytics"))
	base := t.TempDir()
	real := filepath.Join(base, "elsewhere")
	write(t, filepath.Join(real, "Thing.swift"), "import com.example.spyware\n")

	root := filepath.Join(base, "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(real, filepath.Join(root, "linked")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("a forbidden import inside a symlinked directory was not caught (AD-22)")
	}
}

func TestSymlinkCycleTerminates(t *testing.T) {
	rules, dl := denylist(t, row("never-present", "analytics"))
	root := t.TempDir()
	inner := filepath.Join(root, "inner")
	if err := os.MkdirAll(inner, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Symlink(root, filepath.Join(inner, "loop")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, _, err := scanSource(root, dl, rules, nil); err != nil {
		t.Fatalf("a symlink cycle must terminate rather than error or hang: %v", err)
	}
}

// TestSelfExclusionIsExactNotASubstring guards the scanner's own blind spot.
//
// The two CI tools name forbidden capabilities in order to search for them, so their
// .go files are excluded. Matching that exclusion by path substring would also skip any
// file whose path merely contained "cmd/denyscan" — ordinary product code that must be
// scanned. The blind spot would widen silently as the tree grew.
func TestSelfExclusionIsExactNotASubstring(t *testing.T) {
	rules, dl := denylist(t, row("forbidden-thing", "analytics"))
	root := t.TempDir()

	// The real tool: excluded.
	write(t, filepath.Join(root, "server", "cmd", "denyscan", "main.go"), "package main // forbidden-thing\n")
	// A different directory whose path contains the tool's name: NOT excluded.
	write(t, filepath.Join(root, "server", "cmd", "denyscan-report", "main.go"), "package main // forbidden-thing\n")

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("expected exactly one hit (denyscan-report, not denyscan); got %d: %+v", len(hits), hits)
	}
	if !strings.Contains(hits[0].where, "denyscan-report") {
		t.Fatalf("the wrong file was excluded: %s", hits[0].where)
	}
}

// TestEmptyPatternIsRejected prevents a rule that forbids nothing from matching everything.
//
// strings.Contains(anything, "") is true in Go, so a malformed line would match every
// package, module and file at once: the build would fail citing a rule that forbids
// nothing, and the real state of the tree would be invisible behind the noise.
func TestEmptyPatternIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "forbidden.tsv")
	write(t, path, "\tfloor\tanalytics\tCCR-40\ta rule with no pattern\n")
	if _, err := readDenylist(path); err == nil {
		t.Fatal("a deny-list rule with an empty pattern was accepted; it would match everything")
	}
}

func TestMalformedAndEmptyDenylistsAreRejected(t *testing.T) {
	dir := t.TempDir()

	tooFewFields := filepath.Join(dir, "short.tsv")
	write(t, tooFewFields, "pattern\tfloor\n")
	if _, err := readDenylist(tooFewFields); err == nil {
		t.Fatal("a rule missing its category, cite and description was accepted")
	}

	empty := filepath.Join(dir, "empty.tsv")
	write(t, empty, "# only a comment\n\n")
	if _, err := readDenylist(empty); err == nil {
		t.Fatal("an empty deny-list was accepted; absence must be asserted against something")
	}
}

// TestTheLoaderRefusesEveryMalformedRow holds each of the loader's checks. A row the
// loader cannot trust stops the scan and names its line: a shifted column, a lost cite
// or an unknown category would otherwise pass as a row that forbids something it does
// not, or under an authority it does not have.
func TestTheLoaderRefusesEveryMalformedRow(t *testing.T) {
	good := row("good-pattern", "analytics")
	cases := []struct {
		name string
		body string
		line int // 0: the error names the file with no line
		want string
	}{
		{"two columns", "# header\npattern\tfloor\n", 2, "exactly five columns"},
		{"four columns", "# header\npattern\tfloor\tanalytics\tCCR-40\n", 2, "exactly five columns"},
		{"six columns", "# header\n" + good + "\textra\n", 2, "exactly five columns"},
		{"empty pattern", "# header\n \tfloor\tanalytics\tCCR-40\tx\n", 2, "empty pattern"},
		{"unknown group", "# header\npattern\tfloors\tanalytics\tCCR-40\tx\n", 2, "unknown group"},
		{"unknown category", "# header\npattern\tfloor\tpush\tCCR-34\tx\n", 2, "unknown category"},
		{"group is not the category's", "# header\npattern\toption\tpush-sender\tCCR-34\tx\n", 2, "belongs to group floor"},
		{"cite lacks the authority", "# header\npattern\tfloor\tpush-sender\tD-5\tx\n", 2, "does not carry CCR-34"},
		{"cite names a longer identifier", "# header\npattern\tfloor\tpush-sender\tCCR-340; D-5\tx\n", 2, "does not carry CCR-34"},
		{"empty what", "# header\npattern\tfloor\tanalytics\tCCR-40\t \n", 2, "empty description"},
		{"duplicate pattern", "# header\n" + good + "\n" + strings.Replace(good, "fixture only", "again", 1) + "\n", 3, "duplicates line 2"},
		{"empty list", "# only a comment\n\n", 0, "may not be empty"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "forbidden.tsv")
			write(t, path, c.body)
			_, err := readDenylist(path)
			if err == nil {
				t.Fatal("the loader accepted it")
			}
			where := path
			if c.line > 0 {
				where = path + ":" + strconv.Itoa(c.line) + ":"
			}
			if !strings.Contains(err.Error(), where) || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want an error naming %q and saying %q; got %v", where, c.want, err)
			}
		})
	}
}

func TestCleanTreePasses(t *testing.T) {
	rules, dl := denylist(t, row("com.example.spyware", "analytics"))
	root := t.TempDir()
	write(t, filepath.Join(root, "ios", "Podfile"), "platform :ios, '26.0'\n")
	write(t, filepath.Join(root, "app", "Thing.swift"), "import Foundation\n")

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("a clean tree reported hits: %+v", hits)
	}
}

func TestSkippedTreesAreNotScanned(t *testing.T) {
	rules, dl := denylist(t, row("forbidden-thing", "analytics"))
	root := t.TempDir()
	// Governing documents and planning artifacts name forbidden capabilities by design;
	// scanning them would fail the build for saying what is forbidden.
	write(t, filepath.Join(root, "docs", "policy.json"), "forbidden-thing is forbidden\n")
	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "forbidden-thing\n")

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("a skipped tree was scanned: %+v", hits)
	}
}

// TestProseDirectoriesAreSkippedOnlyAtTheRoot holds the prose skips to the root. A
// directory named docs deeper in the tree is product source — a web app's routes/docs/
// page — and a skip by name at any depth would hide it. Generated trees stay skipped
// wherever they are.
func TestProseDirectoriesAreSkippedOnlyAtTheRoot(t *testing.T) {
	rules, dl := denylist(t, row("forbidden-thing", "analytics"))
	root := t.TempDir()
	write(t, filepath.Join(root, "docs", "policy.json"), "forbidden-thing\n")
	write(t, filepath.Join(root, "web", "app", "src", "routes", "docs", "page.svelte"), "forbidden-thing\n")
	write(t, filepath.Join(root, "voice", "_bmad", "x.py"), "forbidden-thing\n")
	write(t, filepath.Join(root, "web", "app", "dist", "assets", "index.js"), "forbidden-thing\n")
	write(t, filepath.Join(root, "web", "app", ".svelte-kit", "output", "x.js"), "forbidden-thing\n")

	hits, _, err := scanSource(root, dl, rules, nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	var where []string
	for _, h := range hits {
		where = append(where, filepath.ToSlash(h.where))
	}
	got := strings.Join(where, "\n")
	for _, want := range []string{"web/app/src/routes/docs/page.svelte:1", "voice/_bmad/x.py:1"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s was not scanned; a prose directory name deeper than the root is product source\n%s", want, got)
		}
	}
	for _, skipped := range []string{"/docs/policy.json", "/dist/", "/.svelte-kit/"} {
		if strings.Contains(got, skipped) {
			t.Errorf("a file under %s was scanned; it should be skipped\n%s", skipped, got)
		}
	}
}

// TestCitesIdentifier holds the cite check to whole identifiers.
func TestCitesIdentifier(t *testing.T) {
	for _, c := range []struct {
		cite, id string
		want     bool
	}{
		{"CCR-34; D-5", "CCR-34", true},
		{"CCR-340; D-5", "CCR-34", false},
		{"AD-220", "AD-22", false},
		{"AD-22; FR-17", "AD-22", true},
		{"CCR-34; AD-5", "D-5", false},
		{"CCR-34; D-50", "D-5", false},
		{"CCR-34; D-5.", "D-5", true},
		{"ruling 2.21; D-5", "ruling 2.2", false},
		{"ruling 2.2; D-5; FR-66", "ruling 2.2", true},
		{"CCR-340; CCR-34", "CCR-34", true},
	} {
		if got := citesIdentifier(c.cite, c.id); got != c.want {
			t.Errorf("citesIdentifier(%q, %q) = %v, want %v", c.cite, c.id, got, c.want)
		}
	}
}

// TestMatchIsCaseInsensitive covers the build-graph half, which has no other test.
//
// This file is excluded from the dependency scan, so the invented name here is a choice,
// not a necessity: it keeps the test about matching rather than about any one vendor.
func TestMatchIsCaseInsensitive(t *testing.T) {
	rules, _ := denylist(t, row("examplevendor/telemetry", "analytics"))
	hits := match(rules, []string{"github.com/ExampleVendor/Telemetry/collect"}, "test")
	if len(hits) == 0 {
		t.Fatal("build-graph matching must be case-insensitive")
	}
	if clean := match(rules, []string{"github.com/jackc/pgx/v5"}, "test"); len(clean) != 0 {
		t.Fatalf("a permitted package was flagged: %+v", clean)
	}
}

// ---------------------------------------------------------------------------------
// The deny-list itself, checked rather than assumed.
//
// Everything above proves the SCANNER works. Nothing proved that the deny-list it reads
// still covers what it was written to cover, or that a rule reaches the file types the
// client is actually made of. Both are ways the build could report absence while looking
// at nothing: a section deleted in a merge, or a capability declared in a file type the
// walk skips.
// ---------------------------------------------------------------------------------

// repoDenylist reads the real deny-list and justification file, not fixtures.
func repoDenylist(t *testing.T) ([]rule, []justification) {
	t.Helper()
	root := repoRoot(t)
	rules, err := readDenylist(filepath.Join(root, "ci", "forbidden-dependencies.tsv"))
	if err != nil {
		t.Fatalf("read repo deny-list: %v", err)
	}
	just, err := readJustifications(filepath.Join(root, "ci", "justified-capabilities.tsv"), rules)
	if err != nil {
		t.Fatalf("read repo justifications: %v", err)
	}
	return rules, just
}

// TestEveryCategoryHasARow guards against the list quietly losing a category. A category
// with no row is a capability the scan would keep reporting absent having stopped
// looking for it; nothing else in the tree would notice.
func TestEveryCategoryHasARow(t *testing.T) {
	rules, _ := repoDenylist(t)
	covered := map[string]int{}
	for _, r := range rules {
		covered[r.category]++
	}
	for category, c := range categories {
		if covered[category] == 0 {
			t.Errorf("the deny-list has no row in %s (%s, %s); the scan would report absence having stopped looking for it",
				category, c.group, c.authority)
		}
	}
}

// The notification permission and the service that justifies it, on one line, as a
// manifest would carry them.
const (
	permission     = `<uses-permission android:name="android.permission.POST_NOTIFICATIONS"/>`
	captureService = `<service android:name=".Capture" android:foregroundServiceType="microphone"/>`
)

// TestTheJustificationIsNarrow holds D-5's one allowance to exactly what it names: the
// notification permission, in the app's own manifest, while that manifest declares the
// microphone foreground service. Any other file, place or shape fails, and a sender is
// never justified.
func TestTheJustificationIsNarrow(t *testing.T) {
	appManifest := "android/app/src/main/AndroidManifest.xml"

	t.Run("a", func(t *testing.T) {
		root := plantTree(t, map[string]string{appManifest: "<manifest>" + permission + captureService + "</manifest>\n"})
		code, stdout, stderr := runIn(root)
		if code != 0 {
			t.Fatalf("exit %d; the permission beside the capture service is justified\n%s", code, stderr)
		}
		if !strings.Contains(stdout, "denyscan: justified: android.permission.post_notifications in ") ||
			!strings.Contains(stdout, appManifest+":1 (") {
			t.Fatalf("the allowance was not printed:\n%s", stdout)
		}
	})
	t.Run("b", func(t *testing.T) {
		file := "android/app/src/main/kotlin/X.kt"
		root := plantTree(t, map[string]string{file: "// " + permission + captureService + "\n"})
		_, _, stderr := runIn(root)
		assertHit(t, stderr, "notification-permission", file, 1)
	})
	t.Run("c", func(t *testing.T) {
		file := "android/lib/src/main/AndroidManifest.xml"
		root := plantTree(t, map[string]string{file: "<manifest>" + permission + captureService + "</manifest>\n"})
		_, _, stderr := runIn(root)
		assertHit(t, stderr, "notification-permission", file, 1)
	})
	t.Run("d", func(t *testing.T) {
		root := plantTree(t, map[string]string{appManifest: "<manifest>" + permission + "</manifest>\n"})
		_, _, stderr := runIn(root)
		assertHit(t, stderr, "notification-permission", appManifest, 1)
	})
	t.Run("e", func(t *testing.T) {
		root := plantTree(t, nil)
		write(t, filepath.Join(root, "ci", "justified-capabilities.tsv"),
			"firebase-messaging\tandroid/app/\tAndroidManifest.xml\tforegroundservicetype=\"microphone\tCCR-34; D-5\tx\n")
		code, _, stderr := runIn(root)
		if code != 2 {
			t.Fatalf("exit %d, want 2: a sender may never be justified", code)
		}
		if !strings.Contains(stderr, "justified-capabilities.tsv:1:") ||
			!strings.Contains(stderr, "only the notification permission may be justified (D-5); a sender never") {
			t.Fatalf("the refusal does not say why:\n%s", stderr)
		}
	})
	t.Run("f", func(t *testing.T) {
		root := plantTree(t, nil)
		if err := os.Remove(filepath.Join(root, "ci", "justified-capabilities.tsv")); err != nil {
			t.Fatal(err)
		}
		code, _, stderr := runIn(root)
		if code != 2 {
			t.Fatalf("exit %d, want 2: a missing justification file is an input error, not a skip", code)
		}
		if !strings.Contains(stderr, "read justifications") {
			t.Fatalf("the error does not name the file:\n%s", stderr)
		}
	})
	t.Run("g", func(t *testing.T) {
		root := plantTree(t, nil)
		outside := filepath.Join(t.TempDir(), filepath.FromSlash(appManifest))
		write(t, outside, "<manifest>"+permission+captureService+"</manifest>\n")
		_, _, stderr := runIn(root, outside)
		assertHit(t, stderr, "notification-permission", appManifest, 1)
	})
	t.Run("h", func(t *testing.T) {
		root := plantTree(t, map[string]string{
			appManifest: "<manifest>" + permission + "<!-- " + captureService + " --></manifest>\n",
		})
		_, _, stderr := runIn(root)
		assertHit(t, stderr, "notification-permission", appManifest, 1)
	})
}

// TestTheDenyListReachesEveryFileTypeTheClientIsMadeOf plants a real rule in each file
// type the iOS project actually consists of, and asserts every one is caught.
//
// A pattern only forbids what the walk can read. An iOS capability is declared in five
// different kinds of file — a source file, the Info.plist, an entitlements file, the
// Xcode project, and whichever dependency manifest is in use — and a gap in any one of
// them is a place to put a capability where CI will never see it.
func TestTheDenyListReachesEveryFileTypeTheClientIsMadeOf(t *testing.T) {
	rules, just := repoDenylist(t)
	pattern := rules[0].pattern

	files := []string{
		filepath.Join("ios", "Mentor", "Thing.swift"),
		filepath.Join("ios", "Info.plist"),
		filepath.Join("ios", "Mentor.entitlements"),
		filepath.Join("ios", "Mentor.xcodeproj", "project.pbxproj"),
		filepath.Join("ios", "Package.resolved"),
		filepath.Join("ios", "Podfile"),
		filepath.Join("ios", "Cartfile"),
		// A GitHub Action is a dependency by another name, and `uses:` pulls third-party
		// code into the build as surely as go.mod does.
		filepath.Join(".github", "workflows", "ci.yml"),
	}
	for _, name := range files {
		root := t.TempDir()
		write(t, filepath.Join(root, name), "something "+pattern+" here\n")

		hits, _, err := scanSource(root, filepath.Join(root, "nonexistent.tsv"), rules, just)
		if err != nil {
			t.Fatalf("scan %s: %v", name, err)
		}
		if len(failing(hits)) == 0 {
			t.Errorf("a forbidden capability declared in %s was not caught; the scan cannot read that file type, "+
				"so it is a place to put a capability CI will never see (AD-22)", name)
		}
	}
}

// TestEveryDenyListRuleIsReachableInTheClientTree runs the whole list rather than a
// sample: each of the patterns is planted in a client source file and must be caught.
//
// It reads as tautological against a substring matcher, and it is not: it fails the day
// someone adds a rule the reader cannot reach — a pattern with a stray tab, trailing
// whitespace that survives trimming, or an upper-case letter in a list matched in
// lower-case. Those are the ways a rule joins the file and forbids nothing.
func TestEveryDenyListRuleIsReachableInTheClientTree(t *testing.T) {
	rules, just := repoDenylist(t)
	for _, r := range rules {
		root := t.TempDir()
		write(t, filepath.Join(root, "ios", "Mentor", "Planted.swift"), "import "+r.pattern+"\n")
		hits, _, err := scanSource(root, filepath.Join(root, "nonexistent.tsv"), rules, just)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		matched := false
		for _, h := range failing(hits) {
			if h.rule.pattern == r.pattern {
				matched = true
			}
		}
		if !matched {
			t.Errorf("deny-list rule %q (%s/%s) matches nothing even when planted verbatim; it forbids nothing",
				r.pattern, r.group, r.category)
		}
	}
}

// ---------------------------------------------------------------------------------
// Every language and manifest (AD-22; FR-66, FR-87). Each plant goes into a temporary
// tree beside the REAL list, never into a file committed here, and each asserts the
// category, the file and the line it expects: red on the wrong row is not a result.
// ---------------------------------------------------------------------------------

type plant struct {
	name, file, content, category string
}

func assertPlantsCaught(t *testing.T, plants []plant) {
	t.Helper()
	for _, p := range plants {
		t.Run(p.name, func(t *testing.T) {
			root := plantTree(t, map[string]string{p.file: p.content + "\n"})
			_, _, stderr := runIn(root)
			assertHit(t, stderr, p.category, p.file, 1)
		})
	}
}

func TestAPlantedImportInEachLanguageTurnsTheScanRed(t *testing.T) {
	assertPlantsCaught(t, []plant{
		{"Go", "server/x/x.go", `import _ "firebase.google.com/go/v4/messaging"`, "push-sender"},
		{"Python", "voice/x.py", `import firebase_admin`, "push-sender"},
		{"requirements", "voice/requirements.txt", `sherpa-onnx==1.12.9`, "voiceprint"},
		{"Swift", "ios/Mentor/X.swift", `import UserNotifications`, "contact-scheduler"},
		{"Kotlin", "android/app/src/main/kotlin/Y.kt", `import com.google.firebase.messaging.FirebaseMessagingService`, "push-sender"},
		{"TypeScript", "web/app/src/x.ts", `import { getMessaging } from "firebase/messaging";`, "push-sender"},
		{"JavaScript", "web/app/src/x.mjs", `import posthog from "posthog-js";`, "analytics"},
		{"Svelte", "web/app/src/App.svelte", `<script src="https://www.googletagmanager.com/gtag/js"></script>`, "analytics"},
		{"HTML", "web/app/index.html", `<script src="https://connect.facebook.net/en_US/fbevents.js"></script>`, "analytics"},
		{"JSX", "web/app/src/x.jsx", `import * as Sentry from "@sentry/react";`, "analytics"},
		{"TSX", "web/app/src/x.tsx", `import { useStripe } from "@stripe/stripe-react-native";`, "purchase"},
	})
}

func TestAPlantedManifestEntryTurnsTheScanRed(t *testing.T) {
	assertPlantsCaught(t, []plant{
		{"Android manifest outside the prefix", "android/lib/src/main/AndroidManifest.xml",
			"<manifest>" + permission + captureService + "</manifest>", "notification-permission"},
		{"npm manifest", "web/app/package.json", `"@sentry/svelte": "8.0.0"`, "analytics"},
		{"Gradle catalog", "android/gradle/libs.versions.toml", `fcm = { module = "com.google.firebase:firebase-messaging" }`, "push-sender"},
		{"SwiftPM", "ios/Package.resolved", `"location" : "https://github.com/stripe/stripe-ios"`, "purchase"},
		{"Python project", "voice/pyproject.toml", `dependencies = ["nemo-toolkit"]`, "voiceprint"},
		{"Info.plist", "ios/Info.plist", `<key>aps-environment</key>`, "push-sender"},
		{"xcconfig", "ios/Dev.xcconfig", `OTHER_LDFLAGS = -framework HealthKit`, "health"},
		{"Web app manifest", "web/app/static/app.webmanifest", `"gcm_sender_id": "103953800507"`, "push-sender"},
	})
}

// TestEveryScannedTypeIsRead holds the scanned set to a list written out here. A type
// added to the set without this test fails the comparison; a type removed fails both
// the comparison and its plant. Either way the change has to be made on purpose.
func TestEveryScannedTypeIsRead(t *testing.T) {
	extensions := []string{
		".go", ".mod", ".sum", ".work",
		".swift", ".m", ".mm", ".h", ".pbxproj", ".xcconfig", ".xcprivacy",
		".kt", ".kts", ".java", ".gradle", ".properties",
		".xml", ".plist", ".entitlements",
		".json", ".lock", ".toml", ".podspec", ".cfg",
		".py", ".pyi",
		".js", ".ts", ".mjs", ".cjs", ".mts", ".cts", ".jsx", ".tsx", ".svelte", ".html", ".htm", ".css",
		".webmanifest", ".sh", ".dockerfile", ".modulemap", ".ipynb", ".yml", ".yaml",
	}
	basenames := []string{
		"podfile", "gemfile", "rakefile", "makefile", "dockerfile", "fastfile", "appfile", "brewfile",
		"cartfile", "cartfile.resolved", "package.resolved", "pipfile", "requirements.in", "containerfile",
	}
	byRule := []string{
		"requirements-dev.txt", "test-requirements.txt", "dev-requirements.txt", "requirements-dev.in",
		"constraints.txt", "requirements/base.txt", "requirements.d/base.txt",
		"Dockerfile.prod", "Containerfile.prod", "api.Dockerfile",
	}

	compare := func(kind string, listed []string, set map[string]bool) {
		want := map[string]bool{}
		for _, e := range listed {
			want[e] = true
			if !set[e] {
				t.Errorf("%s %q is listed here but not scanned", kind, e)
			}
		}
		for e := range set {
			if !want[e] {
				t.Errorf("%s %q is scanned but not listed here; add it here, with its plant", kind, e)
			}
		}
	}
	compare("extension", extensions, scannedExtensions)
	compare("base name", basenames, scannedBasenames)

	files := byRule
	for _, e := range extensions {
		files = append(files, "x/file"+e)
	}
	for _, b := range basenames {
		files = append(files, "x/"+b)
	}
	for _, f := range files {
		t.Run(f, func(t *testing.T) {
			root := plantTree(t, map[string]string{f: "import posthog\n"})
			_, _, stderr := runIn(root)
			assertHit(t, stderr, "analytics", f, 1)
		})
	}
}

// TestThePinnedStackIsNotForbidden holds the stack's own identifiers clear of every row.
// A pattern broad enough to match one would fail the build on the day that component
// lands, and the fix would be a changeset to narrow a governing row under pressure.
func TestThePinnedStackIsNotForbidden(t *testing.T) {
	permitted := []string{
		// Recogniser and turn detection.
		"nemo-parakeet-tdt-0.6b-v2", "istupakov/parakeet-tdt-0.6b-v2-onnx", "pipecat-ai/smart-turn-v3",
		"models--pipecat-ai--smart-turn-v3", "smart-turn-v3.2-gpu.onnx",
		// Voice-service packages (onnx-asr at 0.10.2: Story 1.5, Ruling 1 option A).
		"chatterbox-tts==0.1.7", "resemble-perth==1.0.1", "onnx-asr[gpu]==0.10.2",
		"onnxruntime-gpu==1.24.4", "silero-vad==6.2.3", "elevenlabs==2.69.0", "modal==1.5.5",
		"gradio==6.8.0", "huggingface-hub==1.28.0",
		// Voice-service code.
		"from librosa import amplitude_to_db", `wave.open(buf, "wb")`,
		// Stripe, for web checkout through the operator's account.
		"github.com/stripe/stripe-go/v86", "@stripe/stripe-js",
		// The Go stack.
		"github.com/zitadel/oidc/v3", "github.com/go-webauthn/webauthn", "github.com/wneessen/go-mail",
		"github.com/oschwald/maxminddb-golang/v2", "github.com/anthropics/anthropic-sdk-go",
		"github.com/openai/openai-go/v3", "github.com/jackc/pgx/v5",
		// Modules the Go module graph lists but the build does not compile.
		"go.opentelemetry.io/otel", "github.com/segmentio/asm",
		// The web stack.
		"svelte", "vite", "vite-plugin-pwa", "workbox-build", `"node_modules/workbox-google-analytics"`,
		"@playwright/test", "@sveltejs/vite-plugin-svelte", "svelte-check", "typescript", "@phosphor-icons/core",
		// Android.
		"NotificationCompat", "NotificationChannel", "android.permission.FOREGROUND_SERVICE_MICROPHONE",
		"MediaRecorder.AudioSource.VOICE_RECOGNITION",
		// Names the product will use.
		"UIBackgroundModes", "VoiceProfile", "create_session(", "WebSearchToolResultBlock",
		"val amplitude = s / 32768f",
	}
	rules, _ := repoDenylist(t)
	for _, h := range match(rules, permitted, "pinned stack") {
		t.Errorf("row %q (%s/%s) forbids %q, which the stack uses", h.rule.pattern, h.rule.group, h.rule.category, h.where)
	}
}

// mixedCase alternates the case of s, so a hash carrying it looks like a real one.
func mixedCase(s string) string {
	b := []byte(s)
	for i := range b {
		if i%2 == 0 && b[i] >= 'a' && b[i] <= 'z' {
			b[i] -= 'a' - 'A'
		}
	}
	return string(b)
}

// payload builds a base64 run of exactly n characters that carries pattern.
func payload(pattern string, n int) string {
	p := mixedCase(pattern) + "7Qx"
	if len(p) < n {
		p += strings.Repeat("A", n-len(p))
	}
	return p
}

// TestHashesDoNotMatchShortPatterns is deterministic where chance is not: for every row
// whose pattern could occur inside a base64 hash, it builds a go.sum line and an npm
// integrity value that carry the pattern, and asserts neither hits. Without the
// blanking, every one of them would. A pip hash is hex, and is held by the rows instead:
// none may be hex digits alone.
func TestHashesDoNotMatchShortPatterns(t *testing.T) {
	rules, just := repoDenylist(t)
	base64Class := func(s string) bool {
		for _, c := range s {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '/') {
				return false
			}
		}
		return true
	}
	// pip's --hash=sha256:<hex> is not blanked, and need not be while no row is made of hex
	// digits alone: such a row could match inside a hash by chance (Story 5.6; the voice
	// service's locks hold thousands of them).
	hexAlone := func(s string) bool { return s != "" && strings.Trim(s, "0123456789abcdef") == "" }
	if !hexAlone("feed42") || hexAlone("feeds") {
		t.Fatal("control: hexAlone does not tell hex digits from other letters")
	}
	checked := 0
	for _, r := range rules {
		if hexAlone(r.pattern) {
			t.Errorf("row %q is hex digits alone, and would match inside a pip hash: blank --hash=sha256: payloads first", r.pattern)
		}
		if !base64Class(r.pattern) {
			continue
		}
		checked++
		lines := []string{
			"golang.org/x/text v0.3.0 h1:" + payload(r.pattern, 43) + "=",
			`"integrity": "sha512-` + payload(r.pattern, 86) + `=="`,
		}
		for _, l := range lines {
			for _, h := range failing(matchText("/", "go.sum", l, "test", rules, just)) {
				t.Errorf("row %q matched inside a hash payload: %s", h.rule.pattern, l)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no row has a base64-class pattern; this test has stopped asserting anything")
	}
}

// TestBlankingKeepsDeclarations holds the blanking to hash payloads: a long identifier
// with no hash prefix, and a path that looks like base64, are still read.
func TestBlankingKeepsDeclarations(t *testing.T) {
	rules, just := repoDenylist(t)
	for _, c := range []struct{ text, category string }{
		{"TestPosthog2IsNeverImportedByTheWebAppFixtureAtAll", "analytics"},
		{"com/google/firebase/messaging/FirebaseMessaging", "push-sender"},
		// A hash prefix inside a word is not a hash prefix.
		{`{"batch1:posthog": true}`, "analytics"},
		{`"https://x/sha1-posthog/lib.js"`, "analytics"},
	} {
		found := false
		for _, h := range failing(matchText("/", "x.kt", c.text, "test", rules, just)) {
			if h.rule.category == c.category {
				found = true
			}
		}
		if !found {
			t.Errorf("%q no longer hits %s; the blanking has reached beyond hash payloads", c.text, c.category)
		}
	}
}

// ---------------------------------------------------------------------------------
// The secret scan (FR-66, FR-87). No value below is written out: each is built by
// concatenation at run time, because the secret scan reads this file like every other
// tracked file and no tracked file may carry a key-shaped string.
// ---------------------------------------------------------------------------------

// varied returns n characters from a fixed mixed alphabet, so a built key looks real
// and no 12-character piece of it is a run of one letter.
func varied(alphabet string, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(alphabet[(i*7+3)%len(alphabet)])
	}
	return b.String()
}

const (
	alnum = "Zq9xLm3PwR7tKc2VbN8hJd4FgS6yHa5Ue"
	hex   = "0123456789abcdef"
	upper = "QXMWRTKCVBNHJDFGSYAUE234567"
)

func secretCases() map[string][]string {
	return map[string][]string{
		"anthropic-api-key": {"sk-ant-" + "api03-" + varied(alnum+"_-", 93) + "AA"},
		"openai-api-key": {
			"sk-" + "proj-" + varied(alnum, 24) + "T3Blbk" + "FJ" + varied(alnum, 24),
			"sk-" + "proj-" + varied(alnum+"_-", 120),
			"sk-" + varied(alnum, 20) + "T3Blbk" + "FJ" + varied(alnum, 20),
		},
		"aws-access-key-id":       {"AK" + "IA" + varied(upper, 16)},
		"github-token":            {"gh" + "p_" + varied(alnum, 36)},
		"github-fine-grained-pat": {"github" + "_pat_" + varied(alnum+"_", 82)},
		"stripe-secret-key":       {"sk" + "_live_" + varied(alnum, 24)},
		"stripe-webhook-secret":   {"wh" + "sec_" + varied(alnum, 32)},
		"google-api-key":          {"AI" + "za" + varied(alnum+"_-", 35)},
		"slack-token":             {"xo" + "xb-" + varied(alnum+"-", 40)},
		"huggingface-token":       {"hf" + "_" + varied("qXmWtCbNhJdFgSyAuEzRkP", 34)},
		"modal-token":             {"a" + "k-" + varied(alnum, 22), "w" + "s-" + varied(alnum, 22)},
		"elevenlabs-api-key":      {"sk" + "_" + varied(hex, 48)},
		"private-key":             {"-----BEGIN" + " RSA PRIVATE" + " KEY-----"},
		"database-url-password": {
			"postgres" + "://app:" + varied(alnum, 16) + "@db.example.internal:5432/app",
			"mongodb+srv" + "://svc:" + varied(alnum, 20) + "@cluster0.example.net/app",
		},
	}
}

func matchesRule(id, text string) bool {
	for _, r := range core.KeyRules {
		if r.ID == id {
			return len(r.Find([]byte(text))) > 0
		}
	}
	return false
}

func TestEverySecretRuleFindsItsKey(t *testing.T) {
	cases := secretCases()
	for _, r := range core.KeyRules {
		values, ok := cases[r.ID]
		if !ok {
			t.Errorf("secret rule %s has no positive case", r.ID)
			continue
		}
		for i, v := range values {
			if len(r.Find([]byte("key = "+v+"\n"))) == 0 {
				t.Errorf("secret rule %s missed its key (case %d)", r.ID, i)
			}
		}
	}
	for id := range cases {
		if !matchesRule(id, cases[id][0]) {
			t.Errorf("case %s names no rule that finds it", id)
		}
	}
}

func TestTheSecretIsNeverPrinted(t *testing.T) {
	value := secretCases()["anthropic-api-key"][0]
	root := plantTree(t, map[string]string{"config/notes.txt": "key: " + value + "\n"})
	code, stdout, stderr := runIn(root)
	if code != 1 {
		t.Fatalf("exit %d, want 1: a planted key was not found\n%s", code, stderr)
	}
	if !strings.Contains(stderr, "SECRET [anthropic-api-key] config/notes.txt:1") {
		t.Fatalf("the hit does not name its rule and line:\n%s", stderr)
	}
	out := stdout + stderr
	for i := 0; i+12 <= len(value); i++ {
		if strings.Contains(out, value[i:i+12]) {
			t.Fatalf("the output carries a piece of the key (%d..%d)", i, i+12)
		}
	}
}

func TestDigestsAreNotSecrets(t *testing.T) {
	sha256 := varied(hex, 64)
	for _, line := range []string{
		"| `core/prompts/coach.md` | " + sha256 + " | 2026-09-28 |",
		"golang.org/x/text v0.3.0 h1:" + varied(alnum+"+/", 43) + "=",
		"distributionSha256Sum=" + sha256,
		"- `voices/stock.wav`: SHA-256 `" + sha256 + "`",
		"revision " + varied(hex, 40),
		"md5 " + varied(hex, 32),
	} {
		for _, r := range core.KeyRules {
			if len(r.Find([]byte(line))) > 0 {
				t.Errorf("secret rule %s matches a digest: %s", r.ID, line)
			}
		}
	}
}

// TestDatabaseURLsThatAreNotSecrets holds the database rule to a hosted database's
// password: a URL with no password, a placeholder, or a local host is not a leak.
func TestDatabaseURLsThatAreNotSecrets(t *testing.T) {
	for _, line := range []string{
		"postgres://dev@localhost:5432/scratch?sslmode=disable",
		"DATABASE_URL: postgres://mentor:mentor@localhost:5432/mentor_test?sslmode=disable",
		"postgresql://app:hunter2x@127.0.0.1/app",
		"postgres://user:password@db.example.com/app",
		"postgres://u:${PGPASSWORD}@db.example.com/app",
		"mysql://root:<password>@db.example.com/app",
		"redis://default:xxxx@cache.example.com:6379",
		"postgres://u:$DB_PASS@db.example.com/app",
	} {
		if matchesRule("database-url-password", line) {
			t.Errorf("a URL that holds no hosted secret was reported: %s", line)
		}
	}
}

func TestTrackedFilesFailsOutsideARepository(t *testing.T) {
	if _, _, err := trackedFiles(t.TempDir()); err == nil ||
		!strings.Contains(err.Error(), "the secret scan must not pass by not running") {
		t.Fatalf("a directory git does not track passed the secret scan's listing: %v", err)
	} else if !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("the error drops git's own reason: %v", err)
	}
	empty := t.TempDir()
	gitIn(t, empty, "init", "-q")
	if _, _, err := trackedFiles(empty); err == nil {
		t.Fatal("a repository tracking no file passed the secret scan's listing")
	}
}

func TestAMissingTrackedFileFails(t *testing.T) {
	root := t.TempDir()
	if _, _, err := scanSecrets(root, []string{"gone.txt"}, map[string]bool{}); err == nil {
		t.Fatal("a tracked file missing from disk, and not deleted, was skipped")
	}
	if _, read, err := scanSecrets(root, []string{"gone.txt"}, map[string]bool{"gone.txt": true}); err != nil || read != 0 {
		t.Fatalf("a deleted tracked file must be skipped; read %d, err %v", read, err)
	}
}

func TestAGitFailureDoesNotHideAHit(t *testing.T) {
	root := t.TempDir()
	real := repoRoot(t)
	for _, name := range []string{"forbidden-dependencies.tsv", "justified-capabilities.tsv"} {
		body, err := os.ReadFile(filepath.Join(real, "ci", name))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(root, "ci", name), string(body))
	}
	write(t, filepath.Join(root, "voice", "x.py"), "import firebase_admin\n")

	code, _, stderr := runIn(root)
	if code != 2 {
		t.Fatalf("exit %d, want 2: the secret scan could not run", code)
	}
	assertReportedBefore(t, stderr, "cannot list tracked files")
}

// assertReportedBefore checks that the planted push-sender hit in voice/x.py, line 1,
// is reported before the input error that ended the run.
func assertReportedBefore(t *testing.T, stderr, inputError string) {
	t.Helper()
	hit := strings.Index(stderr, "FORBIDDEN CAPABILITY [floor/push-sender;")
	found := strings.Index(stderr, "/voice/x.py:1\n")
	failure := strings.Index(stderr, inputError)
	if hit < 0 || found < 0 || failure < 0 || hit > failure || found > failure {
		t.Fatalf("the hit in voice/x.py:1 must be reported before %q:\n%s", inputError, stderr)
	}
}

// TestAnInputErrorDoesNotHideAHit is the same guarantee for an explicitly named path
// that cannot be read: the run fails with exit 2, and the hit already found is printed.
func TestAnInputErrorDoesNotHideAHit(t *testing.T) {
	root := plantTree(t, map[string]string{"voice/x.py": "import firebase_admin\n"})
	code, _, stderr := runIn(root, filepath.Join(root, "missing", "AndroidManifest.xml"))
	if code != 2 {
		t.Fatalf("exit %d, want 2: a named path that is missing is an input error", code)
	}
	assertReportedBefore(t, stderr, "cannot read the explicitly named path")
}

// ---------------------------------------------------------------------------------
// The history scan (Story 1.6, decision 10): each commit's own patch, over the commits
// a push or pull request brings.
//
// Every repository below is built by git under a fixed configuration, and the product's
// own git runs under it too: CI's runners have no git identity, and a developer's global
// settings (a default branch, signing, hooks, a diff prefix) must not change a result.
// Every key is built at run time from fragments.
// ---------------------------------------------------------------------------------

// cleanGit is the environment every git command in these tests runs under.
var cleanGit = []string{
	"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
	"GIT_AUTHOR_NAME=denyscan test", "GIT_AUTHOR_EMAIL=denyscan@example.invalid",
	"GIT_COMMITTER_NAME=denyscan test", "GIT_COMMITTER_EMAIL=denyscan@example.invalid",
}

// historyEnv puts the product's own git under the clean configuration for this test.
func historyEnv(t *testing.T) {
	t.Helper()
	for _, kv := range cleanGit {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
}

type scratchRepo struct {
	t   *testing.T
	dir string
}

func newScratchRepo(t *testing.T) *scratchRepo {
	t.Helper()
	historyEnv(t)
	r := &scratchRepo{t: t, dir: t.TempDir()}
	r.git("init", "-q", "-b", "main")
	return r
}

// git runs a git command in the repository under the clean configuration, whatever the
// test has set for the product's git, and returns its trimmed output.
func (r *scratchRepo) git(args ...string) string {
	r.t.Helper()
	cmd := exec.Command("git", append([]string{"-C", r.dir}, args...)...)
	cmd.Env = append(os.Environ(), cleanGit...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit writes files (a nil-free map of path to content), stages everything and
// commits, and returns the commit's sha.
func (r *scratchRepo) commit(message string, files map[string]string) string {
	r.t.Helper()
	for name, body := range files {
		write(r.t, filepath.Join(r.dir, filepath.FromSlash(name)), body)
	}
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", message)
	return r.git("rev-parse", "HEAD")
}

// history runs the command's history scan and returns its exit code and output.
func history(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := cli(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// aKey is a key-shaped value the github-token rule finds.
func aKey() string { return secretCases()["github-token"][0] }

// wantSecret checks for the hit line naming rule, commit and path.
func wantSecret(t *testing.T, stderr, commit, path string) {
	t.Helper()
	want := "SECRET [github-token] " + commit[:12] + " " + path
	for _, l := range strings.Split(stderr, "\n") {
		if l == want {
			return
		}
	}
	t.Errorf("no line %q in:\n%s", want, stderr)
}

func wantExit(t *testing.T, code, want int, stdout, stderr string) {
	t.Helper()
	if code != want {
		t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", code, want, stdout, stderr)
	}
}

func TestHistoryFindsAKeyRemovedInALaterCommit(t *testing.T) {
	r := newScratchRepo(t)
	added := r.commit("add a key", map[string]string{"config.env": "TOKEN=" + aKey() + "\n"})
	r.commit("remove it", map[string]string{"config.env": "TOKEN=\n"})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, added, "config.env")
	if strings.Count(stderr, "SECRET [") != 1 {
		t.Errorf("want exactly one hit:\n%s", stderr)
	}
}

func TestHistoryReadsASideBranchKeyRemovedBeforeTheMerge(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("start", map[string]string{"README": "hello\n"})
	r.git("checkout", "-q", "-b", "side")
	added := r.commit("side: add a key", map[string]string{"side.env": "TOKEN=" + aKey() + "\n"})
	r.commit("side: remove it", map[string]string{"side.env": "TOKEN=\n"})
	r.git("checkout", "-q", "main")
	r.commit("main moves on", map[string]string{"README": "hello again\n"})
	r.git("merge", "-q", "--no-ff", "-m", "merge side", "side")

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, added, "side.env")
}

func TestAnExclusionLimitsTheScan(t *testing.T) {
	r := newScratchRepo(t)
	before := r.commit("an old key", map[string]string{"old.env": "TOKEN=" + aKey() + "\n"})
	after := r.commit("a new key", map[string]string{"new.env": "TOKEN=" + aKey() + "\n"})

	code, stdout, stderr := history("-history", "HEAD", "-exclude", before, r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, after, "new.env")
	if strings.Contains(stderr, before[:12]) {
		t.Errorf("a commit the exclusion holds was scanned:\n%s", stderr)
	}
	if !strings.Contains(stdout, "denyscan: 1 commits and 1 added lines scanned for secrets") {
		t.Errorf("the scan did not stop at the exclusion:\n%s", stdout)
	}
}

func TestAnExclusionThatBringsNothingPasses(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("clean", map[string]string{"README": "hello\n"})

	code, stdout, stderr := history("-history", "HEAD", "-exclude", "HEAD", r.dir)
	wantExit(t, code, 0, stdout, stderr)
	if !strings.Contains(stdout, "denyscan: 0 commits and 0 added lines scanned for secrets; none found") {
		t.Errorf("a push that brings no commit did not pass by name:\n%s", stdout)
	}
}

func TestAnUnresolvableExclusionWidensTheScan(t *testing.T) {
	r := newScratchRepo(t)
	root := r.commit("a key at the root", map[string]string{"root.env": "TOKEN=" + aKey() + "\n"})
	r.commit("clean", map[string]string{"README": "hello\n"})

	zeros := strings.Repeat("0", 40)
	code, stdout, stderr := history("-history", "HEAD", "-exclude", zeros, r.dir)
	wantExit(t, code, 1, stdout, stderr)
	if !strings.Contains(stdout, "denyscan: exclusion "+zeros+" does not resolve; scanning every commit reachable from HEAD instead") {
		t.Errorf("the dropped exclusion is not said:\n%s", stdout)
	}
	wantSecret(t, stderr, root, "root.env")
}

func TestHistoryRefusesAShallowClone(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("one", map[string]string{"a.txt": "a\n"})
	r.commit("two", map[string]string{"b.txt": "b\n"})
	clone := filepath.Join(t.TempDir(), "clone")
	r.git("clone", "-q", "--depth", "1", "file://"+r.dir, clone)

	code, stdout, stderr := history("-history", "HEAD", clone)
	wantExit(t, code, 2, stdout, stderr)
	if !strings.Contains(stderr, "a shallow clone hides history; the history scan must not pass by not scanning") {
		t.Errorf("the refusal does not say why:\n%s", stderr)
	}
}

func TestHistoryReadsBinaryFiles(t *testing.T) {
	r := newScratchRepo(t)
	sha := r.commit("binary files", map[string]string{
		".gitattributes": "*.dat binary\n",
		"blob.bin":       "\x00\x01\x02 key " + aKey() + "\n",
		"k.dat":          "TOKEN=" + aKey() + "\n",
	})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, sha, "blob.bin")
	wantSecret(t, stderr, sha, "k.dat")
}

func TestHistoryReadsAnAddedLineThatLooksLikeAHeader(t *testing.T) {
	r := newScratchRepo(t)
	sha := r.commit("a line that looks like a header", map[string]string{
		"notes.txt": "first\n++ token " + aKey() + "\nlast\n",
		"zz.env":    "TOKEN=" + aKey() + "\n",
	})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, sha, "notes.txt")
	wantSecret(t, stderr, sha, "zz.env")
}

func TestHistoryReadsALongLine(t *testing.T) {
	r := newScratchRepo(t)
	sha := r.commit("a long line", map[string]string{
		"long.txt": strings.Repeat("x", 100*1024) + " " + aKey() + "\n",
	})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, sha, "long.txt")
}

func TestHistoryNamesOddPaths(t *testing.T) {
	r := newScratchRepo(t)
	line := "TOKEN=" + aKey() + "\n"
	sha := r.commit("odd paths", map[string]string{
		"sp ace.env":   line,
		"café.txt":     line,
		`qu"ote.env`:   line,
		"dir/tab\tx.e": line,
		// A space AND a quoted character: git puts the trailing tab outside the quotes
		// (code review of 30 September 2026).
		"café x.txt":   line,
		`qu"ote x.env`: line,
	})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, sha, "sp ace.env")
	wantSecret(t, stderr, sha, "café.txt")
	wantSecret(t, stderr, sha, `qu"ote.env`)
	wantSecret(t, stderr, sha, `"dir/tab\tx.e"`)
	wantSecret(t, stderr, sha, "café x.txt")
	wantSecret(t, stderr, sha, `qu"ote x.env`)
}

// TestHistoryFindsAKeyInACommitMessage: a key in a message reaches the host as surely as
// one in a file (code review of 30 September 2026). The message also carries patch-shaped
// lines, which must not reach the patch parser.
func TestHistoryFindsAKeyInACommitMessage(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("clean", map[string]string{"README": "hello\n"})
	value := aKey()
	sha := r.commit("token "+value+"\n\ndiff --git a/x b/x\n@@ -1 +1 @@\n+not a patch", nil)

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	want := "SECRET [github-token] " + sha[:12] + " (commit message)"
	if !strings.Contains(stderr, want+"\n") {
		t.Errorf("no line %q in:\n%s", want, stderr)
	}
	if strings.Count(stderr, "SECRET [") != 1 {
		t.Errorf("want exactly one hit:\n%s", stderr)
	}
	out := stdout + stderr
	for i := 0; i+12 <= len(value); i++ {
		if strings.Contains(out, value[i:i+12]) {
			t.Fatalf("the output carries a piece of the key (%d..%d):\n%s", i, i+12, out)
		}
	}
}

// TestHistoryIgnoresGitEnvironment: GIT_DIFF_OPTS overrides -U0 and GIT_DIR redirects git
// to another repository; the product's git runs without them (code review of
// 30 September 2026).
func TestHistoryIgnoresGitEnvironment(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("lines", map[string]string{"lines.txt": "1\n2\n3\n4\n5\n6\n7\n8\n"})
	sha := r.commit("a key three lines from another change", map[string]string{
		"lines.txt": "1\ntwo\n3\n4\n5\nsix " + aKey() + "\n7\n8\n",
	})
	t.Setenv("GIT_DIFF_OPTS", "-u3")
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "no-such-repository"))
	t.Setenv("GIT_WORK_TREE", t.TempDir())

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, sha, "lines.txt")
}

// TestAHunkCountTheParserCannotReadIsRefused reaches counts' error path, which git's own
// output never does, with a crafted patch.
func TestAHunkCountTheParserCannotReadIsRefused(t *testing.T) {
	patch := "commit 0123456789abcdef0123456789abcdef01234567\n\ndiff --git a/x b/x\n--- a/x\n+++ b/x\n@@ -1,99999999999999999999 +1,99999999999999999999 @@\n+line\n"
	_, _, err := parsePatches(bufio.NewReader(strings.NewReader(patch)), func(string, string, []byte) {})
	if err == nil || !strings.Contains(err.Error(), "a hunk count the scan cannot read") {
		t.Fatalf("a hunk count too large to hold was not refused: %v", err)
	}
}

// TestHistoryIgnoresLocalGitConfig runs the product's git under a global configuration
// that changes git log's patch output in every way round one found (fact 15).
func TestHistoryIgnoresLocalGitConfig(t *testing.T) {
	r := newScratchRepo(t)
	line := "TOKEN=" + aKey() + "\n"
	root := r.commit("a key at the root", map[string]string{"root.env": line})
	second := r.commit("odd names", map[string]string{
		"café.txt":     line,
		"b/k.env":      line,
		"lines.txt":    "1\n2\n3\n4\n5\n6\n7\n8\n",
		"plain/ok.txt": "ok\n",
	})
	third := r.commit("two changes three lines apart", map[string]string{
		"lines.txt": "1\ntwo\n3\n4\n5\nsix " + aKey() + "\n7\n8\n",
	})

	hostile := filepath.Join(t.TempDir(), "gitconfig")
	write(t, hostile, "[diff]\n\tnoprefix = true\n\tinterHunkContext = 5\n[log]\n\tshowRoot = false\n")
	t.Setenv("GIT_CONFIG_GLOBAL", hostile)

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	wantSecret(t, stderr, root, "root.env")
	wantSecret(t, stderr, second, "café.txt")
	wantSecret(t, stderr, second, "b/k.env")
	wantSecret(t, stderr, third, "lines.txt")
}

func TestHistoryNeverPrintsTheValue(t *testing.T) {
	r := newScratchRepo(t)
	value := aKey()
	r.commit("a key", map[string]string{"config.env": "TOKEN=" + value + "\n"})

	code, stdout, stderr := history("-history", "HEAD", r.dir)
	wantExit(t, code, 1, stdout, stderr)
	out := stdout + stderr
	for i := 0; i+12 <= len(value); i++ {
		if strings.Contains(out, value[i:i+12]) {
			t.Fatalf("the output carries a piece of the key (%d..%d):\n%s", i, i+12, out)
		}
	}
}

func TestHistoryRefusesBadArguments(t *testing.T) {
	r := newScratchRepo(t)
	r.commit("clean", map[string]string{"README": "hello\n"})
	for name, args := range map[string][]string{
		"an empty -history":          {"-history", "", r.dir},
		"a named path with -history": {"-history", "HEAD", r.dir, filepath.Join(r.dir, "README")},
		"-exclude alone":             {"-exclude", "HEAD", r.dir},
		"an empty -exclude":          {"-history", "HEAD", "-exclude", "", r.dir},
		"an unresolvable -history":   {"-history", "no-such-revision", r.dir},
	} {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := history(args...)
			wantExit(t, code, 2, stdout, stderr)
		})
	}
}
