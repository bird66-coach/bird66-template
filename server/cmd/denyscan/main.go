// Command denyscan asserts that no forbidden capability is present in the build.
//
// AD-22: the scan covers Go, Python, Swift, Kotlin, web code and every manifest, plus
// a secret scan, and each row of ci/forbidden-dependencies.tsv cites a CCR, a ruling or
// an AD. FR-87 rebuilds the list from the 61 requirements; D-5 sorts its rows into
// floor, operator-option and engineering groups. What a row forbids is set by the list's
// own header: what the product declares, calls or ships in a build. This command is
// that scan.
//
// # Two scans, because there are two ways a forbidden capability arrives
//
//  1. THE TRANSITIVE BUILD GRAPH. A forbidden capability can arrive as a
//     dependency-of-a-dependency, which a scan of go.mod's direct requires would never
//     see. This scan reads `go list -deps ./...` — every package compiled into the
//     binaries — and `go mod graph` — every module the graph admits. A module the graph
//     lists but the build does not compile is not a violation (the list's header), so no
//     row is written to match one; a new match there still fails, and goes to the owner.
//
//  2. SOURCE IMPORTS AND MANIFESTS, in every language in the tree. A manifest scan
//     alone does not catch an OS-framework import, because an OS framework is not a
//     dependency and appears in no manifest. `import HealthKit` in the iOS client and a
//     Health Connect permission in the Android manifest are both caught here and nowhere
//     else.
//
// A third scan reads every file git tracks for a secret: a vendor key, a token or a
// private key (FR-66, FR-87). It reads the tip, and reports the rule and the line, never
// the value. The tip scan is joined by a history scan, run on its own with -history, over
// the added lines of each commit a push or pull request brings (history.go): a key added
// in one commit and removed in the next is gone from the tip but not from the history.
//
// One forbidden pattern may be carried by a named file: ci/justified-capabilities.tsv
// ties Android's notification permission to the foreground capture service, and never
// to a sender (D-5). Every hit a justification allows is printed, on every run; a
// justification row that allows nothing prints nothing.
//
// The deny-list is a governing document (FR-91). Nothing is removed from it without the
// owner's approval (FR-87).
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type rule struct {
	pattern  string
	group    string
	category string
	cite     string
	what     string
}

type hit struct {
	rule   rule
	source string
	where  string
	// by is the justification row that allows this hit, or nil for a hit that fails.
	by *justification
}

// categoryRule is what the list may say about one category: the group it belongs to,
// the identifier its cite must carry, and whether a named file may carry it (D-5).
type categoryRule struct {
	group       string
	authority   string
	justifiable bool
}

// categories is the table every row is checked against at load. A row whose group or
// cite disagrees with its category stops the scan, so a shifted column or a dropped
// authority cannot pass as a valid row.
var categories = map[string]categoryRule{
	"push-sender":             {group: "floor", authority: "CCR-34"},
	"notification-permission": {group: "floor", authority: "CCR-34", justifiable: true},
	"contact-scheduler":       {group: "floor", authority: "CCR-34"},
	"gamification":            {group: "floor", authority: "CCR-29"},
	"analytics":               {group: "floor", authority: "CCR-40"},
	"screening":               {group: "floor", authority: "CCR-28"},
	"purchase":                {group: "floor", authority: "ruling 2.2"},
	"web-search":              {group: "floor", authority: "AD-22"},
	"affect":                  {group: "option", authority: "AD-22"},
	"voiceprint":              {group: "option", authority: "AD-22"},
	"audio-persistence":       {group: "option", authority: "AD-22"},
	"orm-migration":           {group: "engineering", authority: "AD-22"},
	"webrtc":                  {group: "engineering", authority: "AD-22"},
	"orchestration":           {group: "engineering", authority: "AD-22"},
	"health":                  {group: "engineering", authority: "AD-22"},
}

var groups = map[string]bool{"floor": true, "option": true, "engineering": true}

// justification is one row of ci/justified-capabilities.tsv.
type justification struct {
	pattern  string
	prefix   string
	name     string
	requires string
	cite     string
	why      string
}

// scannedExtensions are the file types that can carry an import or a manifest entry,
// in every language the tree holds or will hold (AD-22): Go, Python, Swift, Kotlin, web
// code, and every manifest and build setting those languages declare through.
// Prose is not scanned: the governing documents and the story files name every
// forbidden capability by design, and scanning them would fail the build for saying so.
// That is why .md and plain .txt are absent; the requirement files a .txt can be are
// named by scannable instead.
var scannedExtensions = map[string]bool{
	".go": true, ".mod": true, ".sum": true, ".work": true,
	".swift": true, ".m": true, ".mm": true, ".h": true, ".pbxproj": true,
	".xcconfig": true, ".xcprivacy": true,
	".kt": true, ".kts": true, ".java": true, ".gradle": true, ".properties": true,
	".xml": true, ".plist": true, ".entitlements": true,
	".json": true, ".lock": true, ".toml": true, ".podspec": true, ".cfg": true,
	".py": true, ".pyi": true,
	".js": true, ".ts": true, ".mjs": true, ".cjs": true, ".mts": true, ".cts": true,
	".jsx": true, ".tsx": true, ".svelte": true, ".html": true, ".htm": true, ".css": true,
	".webmanifest": true,
	".sh":          true, ".dockerfile": true, ".modulemap": true, ".ipynb": true,
	// CI definitions. A GitHub Action is a dependency by another name: `uses:` pulls
	// third-party code into the build, and an analytics or telemetry action would be as
	// present as one in go.mod. It is also where a platform capability gets declared for
	// a build.
	".yml": true, ".yaml": true,
}

// scannedBasenames are dependency manifests that carry no file extension.
//
// filepath.Ext("Podfile") is "", which is in no extension set, so a bare manifest is
// invisible to an extension-only scan. That is not a small gap: a Podfile is where an
// iOS dependency is *declared*, and Podfile.lock — which does have a scanned extension —
// only catches it once the lockfile happens to be regenerated and committed. The
// declaration is what has to be readable.
var scannedBasenames = map[string]bool{
	"podfile": true, "gemfile": true, "rakefile": true, "makefile": true,
	"dockerfile": true, "fastfile": true, "appfile": true, "brewfile": true,
	"cartfile": true, "cartfile.resolved": true, "package.resolved": true, "pipfile": true,
	"requirements.in": true, "containerfile": true,
}

// scannable reports whether a file can carry an import, a dependency declaration or a
// platform permission.
//
// Two families are named by shape rather than by one extension or name: Python's
// requirement and constraint files (any .txt or .in whose name contains "requirements"
// or "constraints", such as requirements-dev.txt, dev-requirements.txt,
// requirements-dev.in, and any .txt or .in in a requirements*/ directory, such as
// requirements.d/), and container-file variants (Dockerfile.prod, Containerfile.prod;
// api.Dockerfile is caught by its extension). No other .txt is scanned: the tree's
// other .txt files are licences and prose.
func scannable(path string) bool {
	if scannedExtensions[strings.ToLower(filepath.Ext(path))] {
		return true
	}
	base := strings.ToLower(filepath.Base(path))
	if scannedBasenames[base] {
		return true
	}
	if ext := filepath.Ext(base); ext == ".txt" || ext == ".in" {
		if strings.Contains(base, "requirements") || strings.Contains(base, "constraints") ||
			strings.HasPrefix(strings.ToLower(filepath.Base(filepath.Dir(path))), "requirements") {
			return true
		}
	}
	return strings.HasPrefix(base, "dockerfile.") || strings.HasPrefix(base, "containerfile.")
}

// hashPayload is the base64 that follows a hash or data prefix: go.sum's h1:, a lockfile's
// sha1-, sha256-, sha384- or sha512- integrity value, and a data URI's base64,. It is
// matched in lowercased text, as every pattern is. The prefix must start a token — at
// the start of the text, or after whitespace, a quote, or one of ;=,( — which is where a
// hash stands in go.sum, npm, yarn and pnpm lockfiles and a data URI. Inside a word
// (batch1:, /sha1-) it is not a hash prefix, and nothing after it is blanked.
var hashPayload = regexp.MustCompile(`(^|[\s"';=,(])(h1:|sha1-|sha256-|sha384-|sha512-|base64,)([a-z0-9+/]+={0,2})`)

// blankHashes replaces each hash payload with spaces of the same length, keeping its
// prefix and every line number. A hash cannot be edited and is random, so a short
// pattern matched case-insensitively appears in one by chance: a bare three-letter row
// would fail a 300-line go.sum about a third of the time. Nothing else is touched, so a
// declaration never hides behind this; the build-graph strings are never blanked, and
// the secret scan reads the unblanked bytes.
func blankHashes(lower string) string {
	return hashPayload.ReplaceAllStringFunc(lower, func(m string) string {
		sub := hashPayload.FindStringSubmatch(m)
		return sub[1] + sub[2] + strings.Repeat(" ", len(sub[3]))
	})
}

// rootSkipDirs hold documents, planning artifacts and tooling rather than product
// source. They are skipped only directly under the root: a directory of the same name
// deeper in the tree (a web app's routes/docs/, say) is product source, and is scanned.
var rootSkipDirs = map[string]bool{
	"docs": true, "_bmad": true, "_bmad-output": true, "_to_delete": true, ".claude": true,
}

// skipDirs are skipped at any depth: version control, and trees an installer or a build
// generates.
// Installed dependency trees (.venv, node_modules, vendor) are skipped for the same
// reason the Go module cache is: what the list puts under change control is the
// *declaration*. go.mod, go.sum, requirements.txt, package.json and their lockfiles are
// scanned; the thousands of files an installer then materialises from them are not, and
// scanning them would drown a real finding in a vendored library's own vocabulary.
// Generated build output (build, .gradle, .kotlin, DerivedData) is skipped on the same
// principle, and the omission is worth naming because it costs something real. A
// MERGED Android manifest holds permissions declared by libraries rather than by us,
// which is precisely the transitive capability the list is about — but it exists only on
// a machine that has just built, never in a fresh CI checkout, so scanning it by walking
// would be a check that passes for the wrong reason and runs nowhere that matters. CI
// builds the Android app and names the merged manifest explicitly instead.
var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	".venv": true, "venv": true, "__pycache__": true, ".mypy_cache": true,
	"build": true, ".gradle": true, ".kotlin": true, "DerivedData": true,
	"dist": true, ".svelte-kit": true,
}

func main() {
	os.Exit(cli(os.Args[1:], os.Stdout, os.Stderr))
}

// cli reads the arguments and runs one scan: the tip scans, or, with -history, the
// history scan alone. Flags come before the root.
func cli(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("denyscan", flag.ContinueOnError)
	flags.SetOutput(stderr)
	historyRev := flags.String("history", "", "scan the added lines and the message of every commit reachable from this revision for secrets, and nothing else")
	exclude := flags.String("exclude", "", "with -history: leave out the commits reachable from this revision")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: denyscan [-history REV [-exclude REV]] ROOT [PATH…]   (flags come before the root)")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	set := map[string]bool{}
	flags.Visit(func(f *flag.Flag) { set[f.Name] = true })

	root := "."
	var extra []string
	if flags.NArg() > 0 {
		root = flags.Arg(0)
		// Additional paths scanned EXPLICITLY, even inside a directory the walk skips.
		//
		// This exists for one thing: the MERGED Android manifest. It holds the
		// permissions declared by every library in the graph, not only ours, which is
		// exactly the transitive capability the list is about — a health or analytics
		// SDK three levels down declaring its own permission would appear there and
		// nowhere else we scan. It is generated into `build/`, which the walk skips
		// because generated output is not a declaration and is absent from a fresh
		// checkout.
		//
		// Naming it explicitly is the honest way to have both: the walk still ignores
		// generated output, and CI — where the Android app is actually built — points at
		// the one generated file that carries a declaration nothing else does.
		extra = flags.Args()[1:]
	}

	refuse := func(why string) int {
		fmt.Fprintln(stderr, "denyscan:", why)
		flags.Usage()
		return 2
	}
	if !set["history"] {
		if set["exclude"] {
			return refuse("-exclude is read only with -history")
		}
		return run(root, extra, stdout, stderr, goGraph)
	}
	if *historyRev == "" {
		return refuse("-history names no revision")
	}
	if len(extra) > 0 {
		return refuse("-history scans commits, not named paths")
	}
	var excluded *string
	if set["exclude"] {
		// An empty exclusion is refused, not dropped: dropping it would scan every commit
		// since the root on every push, with the widening only a line on stdout.
		if *exclude == "" {
			return refuse("-exclude names no revision")
		}
		excluded = exclude
	}
	return runHistory(root, *historyRev, excluded, stdout, stderr)
}

// run is the whole command. It returns the exit code: 0 for a clean tree, 1 for a
// forbidden capability, 2 for an input the scan cannot trust. The build graph is a
// parameter so a test can scan a temporary tree that holds no Go module.
func run(root string, extra []string, stdout, stderr io.Writer,
	graph func(dir string) (packages, modules []string, err error)) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "denyscan:", err)
		return 2
	}

	// Every FORBIDDEN line is printed before any later input error ends the run, so an
	// unreadable named path, a walk error or a git failure never hides a hit already
	// found. report prints them once.
	var hits []hit
	failed, reported := 0, false
	report := func() {
		if reported {
			return
		}
		reported = true
		for _, h := range hits {
			if h.by != nil {
				fmt.Fprintf(stdout, "denyscan: justified: %s in %s (%s)\n", h.rule.pattern, h.where, h.by.cite)
				continue
			}
			// Every hit no justification dropped is reported here, and only here.
			failed++
			fmt.Fprintf(stderr, "FORBIDDEN CAPABILITY [%s/%s; %s] %s — %s\n  found in %s: %s\n",
				h.rule.group, h.rule.category, h.rule.cite, h.rule.what, h.rule.pattern, h.source, h.where)
		}
	}
	failAfterReport := func(err error) int {
		report()
		return fail(err)
	}

	denylistPath := filepath.Join(root, "ci", "forbidden-dependencies.tsv")
	rules, err := readDenylist(denylistPath)
	if err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "denyscan: %d deny-list rules loaded from %s\n", len(rules), denylistPath)

	just, err := readJustifications(filepath.Join(root, "ci", "justified-capabilities.tsv"), rules)
	if err != nil {
		return fail(err)
	}

	packages, modules, err := graph(filepath.Join(root, "server"))
	if err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "denyscan: %d packages in the transitive build graph (go list -deps ./...)\n", len(packages))
	fmt.Fprintf(stdout, "denyscan: %d modules in the module graph (go mod graph)\n", len(modules))
	hits = append(hits, match(rules, packages, "transitive build graph (go list -deps ./...)")...)
	hits = append(hits, match(rules, modules, "module graph (go mod graph)")...)

	sourceHits, scanned, err := scanSource(root, denylistPath, rules, just)
	if err != nil {
		return failAfterReport(err)
	}
	fmt.Fprintf(stdout, "denyscan: %d source files scanned for forbidden imports and platform permissions\n", scanned)
	hits = append(hits, sourceHits...)

	for _, path := range extra {
		// A named path that is not there is a FAILURE, not a skip. The whole point of
		// naming it is that CI has just built the thing; if it is missing, the build
		// moved or the step ran in the wrong order, and a scan that quietly passes
		// because it found nothing to read is the failure mode this repository keeps
		// meeting.
		body, err := os.ReadFile(path)
		if err != nil {
			return failAfterReport(fmt.Errorf("cannot read the explicitly named path %s: %w", path, err))
		}
		hits = append(hits, matchText(root, path, string(body), "explicitly named path", rules, just)...)
		fmt.Fprintf(stdout, "denyscan: scanned the explicitly named %s\n", path)
	}

	report()

	files, deleted, err := trackedFiles(root)
	if err != nil {
		return failAfterReport(err)
	}
	secrets, read, err := scanSecrets(root, files, deleted)
	if err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "denyscan: %d tracked files scanned for secrets\n", read)
	for _, s := range secrets {
		fmt.Fprintf(stderr, "SECRET [%s] %s:%d\n", s.rule, s.path, s.line)
	}

	if failed > 0 || len(secrets) > 0 {
		if failed > 0 {
			fmt.Fprintf(stderr, "denyscan: %d forbidden capability match(es) against ci/forbidden-dependencies.tsv (AD-22)\n", failed)
		}
		if len(secrets) > 0 {
			fmt.Fprintf(stderr, "denyscan: %d secret(s) in tracked files; revoke each key and remove it from the tree\n", len(secrets))
		}
		return 1
	}
	fmt.Fprintln(stdout, "denyscan: no forbidden capability present in the build graph or in source, and no secret in a tracked file (AD-22)")
	return 0
}

// secretRule is one key format the secret scan looks for. There is no entropy rule, so
// a digest never matches: the tree holds thousands of them (go.sum, lockfiles, the
// lineage and licence records), and each is meant to be there.
type secretRule struct {
	id string
	re *regexp.Regexp
	// skip, when set, is given the match's submatches and reports a match that is not a
	// secret: an example value, or a throwaway local credential.
	skip func(groups [][]byte) bool
}

// find returns the start of every match that skip does not excuse.
func (r secretRule) find(body []byte) []int {
	var starts []int
	for _, m := range r.re.FindAllSubmatchIndex(body, -1) {
		if r.skip != nil {
			groups := make([][]byte, 0, len(m)/2)
			for i := 0; i+1 < len(m); i += 2 {
				if m[i] < 0 {
					groups = append(groups, nil)
					continue
				}
				groups = append(groups, body[m[i]:m[i+1]])
			}
			if r.skip(groups) {
				continue
			}
		}
		starts = append(starts, m[0])
	}
	return starts
}

// placeholderPassword is an example value written where a password goes.
var placeholderPassword = regexp.MustCompile(`^(?:password|pass|passwd|pw|secret|x+|\*+|\$\{[^}]*\}|\$[a-z_][a-z0-9_]*|<[^>]*>)$`)

// localDatabaseHosts are hosts whose credentials are a throwaway local database's, such
// as CI's service container and a developer's scratch database. A password for one is
// not a hosted database's secret.
var localDatabaseHosts = map[string]bool{"localhost": true, "127.0.0.1": true, "[::1]": true}

func notADatabaseSecret(groups [][]byte) bool {
	password, host := bytes.ToLower(groups[1]), strings.ToLower(string(groups[2]))
	return placeholderPassword.Match(password) || localDatabaseHosts[host]
}

// secretRules are adapted from gitleaks v8.30.1 and the vendors' own formats (decision
// 5), plus a database URL carrying a password. They catch keys with a recognisable
// shape. A key with none is not caught: a legacy 32-hex ElevenLabs or Azure key (it
// cannot be told from an MD5), an AWS secret access key, an SMTP password, an OIDC
// client secret.
var secretRules = []secretRule{
	{"anthropic-api-key", regexp.MustCompile(`\bsk-ant-(?:api|admin)\d{2}-[A-Za-z0-9_-]{93}AA`), nil},
	{"openai-api-key", regexp.MustCompile(`\bsk-(?:proj|svcacct|admin)-[A-Za-z0-9_-]{20,}T3BlbkFJ[A-Za-z0-9_-]{20,}|\bsk-(?:proj|svcacct|admin)-[A-Za-z0-9_-]{80,}|\bsk-[A-Za-z0-9]{20}T3BlbkFJ[A-Za-z0-9]{20}`), nil},
	{"aws-access-key-id", regexp.MustCompile(`\b(?:A3T[A-Z0-9]|AKIA|ASIA|ABIA|ACCA)[A-Z2-7]{16}\b`), nil},
	{"github-token", regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{36}\b`), nil},
	{"github-fine-grained-pat", regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{82}\b`), nil},
	{"stripe-secret-key", regexp.MustCompile(`\b(?:sk|rk)_(?:test|live|prod)_[A-Za-z0-9]{20,}`), nil},
	{"stripe-webhook-secret", regexp.MustCompile(`\bwhsec_[A-Za-z0-9]{24,}`), nil},
	{"google-api-key", regexp.MustCompile(`\bAIza[A-Za-z0-9_-]{35}`), nil},
	{"slack-token", regexp.MustCompile(`\bxox[abeoprs]-[A-Za-z0-9-]{10,}`), nil},
	{"huggingface-token", regexp.MustCompile(`\bhf_[A-Za-z]{34}\b`), nil},
	{"modal-token", regexp.MustCompile(`\b(?:ak|as|wk|ws)-[A-Za-z0-9]{20,}\b`), nil},
	{"elevenlabs-api-key", regexp.MustCompile(`\bsk_[a-f0-9]{48}(?:_residency_[a-z0-9]+)?\b`), nil},
	{"private-key", regexp.MustCompile(`-----BEGIN[ A-Z0-9_-]{0,100}PRIVATE KEY(?: BLOCK)?-----`), nil},
	// A connection URL with user:password@, the likeliest leak on a hosted database. A
	// URL with no password does not match; a placeholder password, or a local host, is
	// skipped.
	{"database-url-password",
		regexp.MustCompile(`\b(?:postgres(?:ql)?|mysql|mariadb|rediss?|amqps?|mongodb(?:\+srv)?)://[^:/?#@\s]+:([^@/?#\s]+)@(\[[^\]\s]*\]|[^:/?#\s]+)`),
		notADatabaseSecret},
}

// secretHit names where a key is and which rule found it. It holds no matched text, so
// no printer, no %+v and no log line can reveal the value.
type secretHit struct {
	rule string
	path string
	line int
}

// trackedFiles lists every file git tracks under root, skipping submodules and symlinks,
// and the set of tracked files deleted from the working tree. It reads git's stdout
// only: a hint on stderr is not a failure. A git failure, or nothing tracked at all, is
// an error: the secret scan must not pass by not running.
func trackedFiles(root string) ([]string, map[string]bool, error) {
	failed := func(err error) error {
		return fmt.Errorf("cannot list tracked files; the secret scan must not pass by not running: %w", err)
	}
	staged, err := command(root, "git", "ls-files", "-s", "-z")
	if err != nil {
		return nil, nil, failed(err)
	}
	var files []string
	seen := map[string]bool{}
	for _, entry := range strings.Split(staged, "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		if !ok {
			continue
		}
		mode, _, _ := strings.Cut(meta, " ")
		// A submodule (160000) is another repository's tree; a symlink (120000) is a
		// path, not content.
		if mode == "160000" || mode == "120000" || seen[path] {
			continue
		}
		seen[path] = true // an unmerged path has an entry per stage; read it once
		files = append(files, path)
	}
	if len(files) == 0 {
		return nil, nil, failed(fmt.Errorf("git lists no tracked file under %s", root))
	}
	gone, err := command(root, "git", "ls-files", "--deleted", "-z")
	if err != nil {
		return nil, nil, failed(err)
	}
	deleted := map[string]bool{}
	for _, path := range strings.Split(gone, "\x00") {
		if path != "" {
			deleted[path] = true
		}
	}
	return files, deleted, nil
}

// scanSecrets reads every tracked file as bytes, unblanked, and applies every secret
// rule. Nothing is excluded, not even this command's own tests: a key-shaped value in a
// test is still a key in the tree. A tracked file missing from disk is skipped only when
// git lists it as deleted; otherwise, as for any other read error, the scan fails, so a
// sparse checkout cannot pass by not reading. It returns the number of files read.
func scanSecrets(root string, files []string, deleted map[string]bool) ([]secretHit, int, error) {
	var hits []secretHit
	read := 0
	for _, path := range files {
		body, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			if os.IsNotExist(err) && deleted[path] {
				continue
			}
			return nil, read, fmt.Errorf("secret scan: cannot read the tracked file %s: %w", path, err)
		}
		read++
		for _, r := range secretRules {
			for _, start := range r.find(body) {
				hits = append(hits, secretHit{rule: r.id, path: path, line: 1 + bytes.Count(body[:start], []byte("\n"))})
			}
		}
	}
	return hits, read, nil
}

// goGraph reads the real Go build graph and module graph.
func goGraph(moduleDir string) (packages, modules []string, err error) {
	deps, err := command(moduleDir, "go", "list", "-deps", "-f", "{{.ImportPath}}", "./...")
	if err != nil {
		return nil, nil, fmt.Errorf("go list -deps: %w", err)
	}
	graph, err := command(moduleDir, "go", "mod", "graph")
	if err != nil {
		return nil, nil, fmt.Errorf("go mod graph: %w", err)
	}
	seen := map[string]bool{}
	for _, l := range lines(graph) {
		for _, field := range strings.Fields(l) {
			if !seen[field] {
				seen[field] = true
				modules = append(modules, field)
			}
		}
	}
	return lines(deps), modules, nil
}

// readDenylist loads the list and refuses any row it cannot trust. Every refusal names
// the file and line, and the command exits 2: a malformed row is an input error, never
// a row silently skipped.
func readDenylist(path string) ([]rule, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read deny-list: %w", err)
	}
	defer f.Close()

	var out []rule
	seen := map[string]int{}
	s := bufio.NewScanner(f)
	line := 0
	for s.Scan() {
		line++
		text := strings.TrimSpace(s.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		at := fmt.Sprintf("%s:%d", path, line)
		parts := strings.Split(s.Text(), "\t")
		if len(parts) != 5 {
			return nil, fmt.Errorf("%s: expected exactly five columns (pattern, group, category, cite, what); found %d", at, len(parts))
		}
		r := rule{
			pattern:  strings.ToLower(strings.TrimSpace(parts[0])),
			group:    strings.TrimSpace(parts[1]),
			category: strings.TrimSpace(parts[2]),
			cite:     strings.TrimSpace(parts[3]),
			what:     strings.TrimSpace(parts[4]),
		}
		// strings.Contains(anything, "") is true in Go, so an empty pattern would match
		// every package, module and source file at once — the build would fail citing a
		// rule that forbids nothing, and the real reason would be invisible.
		if r.pattern == "" {
			return nil, fmt.Errorf("%s: empty pattern; a rule that matches everything forbids nothing", at)
		}
		if !groups[r.group] {
			return nil, fmt.Errorf("%s: unknown group %q; a row is floor, option or engineering (AD-22)", at, r.group)
		}
		c, ok := categories[r.category]
		if !ok {
			return nil, fmt.Errorf("%s: unknown category %q", at, r.category)
		}
		if r.group != c.group {
			return nil, fmt.Errorf("%s: category %s belongs to group %s, not %s", at, r.category, c.group, r.group)
		}
		if !citesIdentifier(r.cite, c.authority) {
			return nil, fmt.Errorf("%s: the cite %q does not carry %s, the authority for %s (FR-87)", at, r.cite, c.authority, r.category)
		}
		if r.what == "" {
			return nil, fmt.Errorf("%s: empty description; a row says what it forbids", at)
		}
		if first, dup := seen[r.pattern]; dup {
			return nil, fmt.Errorf("%s: pattern %q duplicates line %d", at, r.pattern, first)
		}
		seen[r.pattern] = line
		out = append(out, r)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s is empty; the deny-list may not be empty", path)
	}
	return out, nil
}

// citesIdentifier reports whether cite names id as a whole identifier: CCR-34 is not
// cited by CCR-340, AD-22 not by AD-220, D-5 not by AD-5 or D-50, ruling 2.2 not by
// ruling 2.21. A substring test would accept each of those as a different rule's cite.
func citesIdentifier(cite, id string) bool {
	word := func(b byte) bool {
		return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9'
	}
	for from := 0; ; {
		i := strings.Index(cite[from:], id)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(id)
		before := start == 0 || !(word(cite[start-1]) || cite[start-1] == '-')
		after := end == len(cite) || !(word(cite[end]) ||
			(cite[end] == '.' || cite[end] == '-') && end+1 < len(cite) && word(cite[end+1]))
		if before && after {
			return true
		}
		from = start + 1
	}
}

// readJustifications loads ci/justified-capabilities.tsv. The file must exist: it is a
// named input, and a named input that is missing is a failure, not a skip. A file of
// comments only is valid, and justifies nothing.
func readJustifications(path string, rules []rule) ([]justification, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read justifications: %w", err)
	}
	defer f.Close()

	byPattern := map[string]rule{}
	for _, r := range rules {
		byPattern[r.pattern] = r
	}

	var out []justification
	s := bufio.NewScanner(f)
	line := 0
	for s.Scan() {
		line++
		text := strings.TrimSpace(s.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		at := fmt.Sprintf("%s:%d", path, line)
		parts := strings.Split(s.Text(), "\t")
		if len(parts) != 6 {
			return nil, fmt.Errorf("%s: expected exactly six columns (pattern, path prefix, file name, requires, cite, justification); found %d", at, len(parts))
		}
		j := justification{
			pattern:  strings.ToLower(strings.TrimSpace(parts[0])),
			prefix:   strings.TrimSpace(parts[1]),
			name:     strings.TrimSpace(parts[2]),
			requires: strings.ToLower(strings.TrimSpace(parts[3])),
			cite:     strings.TrimSpace(parts[4]),
			why:      strings.TrimSpace(parts[5]),
		}
		r, ok := byPattern[j.pattern]
		if !ok {
			return nil, fmt.Errorf("%s: %q is not a deny-list pattern", at, j.pattern)
		}
		if !categories[r.category].justifiable {
			return nil, fmt.Errorf("%s: %q is in category %s; only the notification permission may be justified (D-5); a sender never", at, j.pattern, r.category)
		}
		if j.prefix == "" || !strings.HasSuffix(j.prefix, "/") {
			return nil, fmt.Errorf("%s: the path prefix must be a directory ending in /", at)
		}
		if j.name == "" {
			return nil, fmt.Errorf("%s: empty file name", at)
		}
		if j.requires == "" {
			return nil, fmt.Errorf("%s: empty requires; a justification is tied to what makes the capability necessary", at)
		}
		if !citesIdentifier(j.cite, "D-5") {
			return nil, fmt.Errorf("%s: the cite %q does not carry D-5", at, j.cite)
		}
		if j.why == "" {
			return nil, fmt.Errorf("%s: empty justification", at)
		}
		out = append(out, j)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// xmlComment matches one XML comment, across lines. A requirement met only inside a
// comment is not met: a commented-out service captures nothing.
var xmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// relToRoot returns path relative to root in slash form, with both resolved through
// symlinks so a root reached through one (/tmp → /private/tmp) does not push every path
// outside it. ok is false for a path outside the root, which is never justified.
func relToRoot(root, path string) (string, bool) {
	resolve := func(p string) (string, error) {
		abs, err := filepath.Abs(p)
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(abs)
	}
	r, err := resolve(root)
	if err != nil {
		return "", false
	}
	p, err := resolve(path)
	if err != nil {
		return "", false
	}
	rel, err := filepath.Rel(r, p)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	return rel, true
}

// matchText applies the deny-list to one file's text and reports the line of each hit.
// A hit is justified only when a justification row names its pattern, the file's path
// under the root starts with the row's prefix, its name is the row's file name, and its
// text outside XML comments contains the row's requirement. Every hit is returned; run
// reports each one that no row justified.
func matchText(root, path, body, source string, rules []rule, just []justification) []hit {
	var hits []hit
	lower := blankHashes(strings.ToLower(body))
	var rel, uncommented string
	inside, resolved := false, false
	for _, r := range rules {
		idx := strings.Index(lower, r.pattern)
		if idx < 0 {
			continue
		}
		h := hit{
			rule:   r,
			source: source,
			where:  fmt.Sprintf("%s:%d", path, 1+strings.Count(lower[:idx], "\n")),
		}
		for i := range just {
			j := &just[i]
			if j.pattern != r.pattern {
				continue
			}
			if !resolved {
				rel, inside = relToRoot(root, path)
				uncommented = xmlComment.ReplaceAllString(lower, "")
				resolved = true
			}
			if inside && strings.HasPrefix(rel, j.prefix) && filepath.Base(path) == j.name &&
				strings.Contains(uncommented, j.requires) {
				h.by = j
				break
			}
		}
		hits = append(hits, h)
	}
	return hits
}

func match(rules []rule, subjects []string, source string) []hit {
	var hits []hit
	for _, subject := range subjects {
		lower := strings.ToLower(subject)
		for _, r := range rules {
			if strings.Contains(lower, r.pattern) {
				hits = append(hits, hit{rule: r, source: source, where: subject})
			}
		}
	}
	return hits
}

// scanSource catches what no manifest holds: OS framework imports and platform
// permissions. It returns every hit, justified or not, and the number of files read.
func scanSource(root, denylistPath string, rules []rule, just []justification) ([]hit, int, error) {
	var hits []hit
	denylistAbs, _ := filepath.Abs(denylistPath)
	scanned := 0

	// The deny-list scanner and the seam checker both name forbidden things in order to
	// look for them. Excluding them is not a loophole: neither is linked into the server
	// binaries, and both are covered by the build-graph scan above if they ever were.
	//
	// The exclusion is an exact directory match, not a path substring. A substring test
	// would also skip anything whose path merely contained "cmd/denyscan" — a future
	// cmd/denyscan-report/main.go, or a mirrored tree — which is ordinary product code
	// that must be scanned.
	//
	// It covers every .go file directly in those two directories, test files included,
	// and nothing else: a non-Go file committed there is scanned. Story 1.3 grew
	// seamcheck a second file — the capture-isolation assertion, which necessarily names
	// the microphone and recogniser APIs it forbids — and the narrower rule failed the
	// build for a checker doing its job. The exclusion is still exactly two directories
	// deep and does not reach a subdirectory.
	selfExcluded := map[string]bool{}
	for _, tool := range []string{"cmd/denyscan", "cmd/seamcheck"} {
		if abs, err := filepath.Abs(filepath.Join(root, "server", tool)); err == nil {
			selfExcluded[abs] = true
		}
	}

	// visited holds resolved directories so a symlink cycle cannot loop forever.
	visited := map[string]bool{}

	scanFile := func(path string) error {
		if abs, _ := filepath.Abs(path); abs == denylistAbs {
			return nil
		}
		if filepath.Ext(path) == ".go" {
			if abs, err := filepath.Abs(filepath.Dir(path)); err == nil && selfExcluded[abs] {
				return nil
			}
		}
		if !scannable(path) {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		scanned++
		hits = append(hits, matchText(root, path, string(body), "source scan", rules, just)...)
		return nil
	}

	// filepath.WalkDir uses Lstat semantics and does not descend through a symlink, so a
	// source tree linked into the repo would be invisible to an unaided walk. A
	// capability behind a symlink is present.
	var walk func(dir string) error
	walk = func(dir string) error {
		return filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skipDirs[d.Name()] || (rootSkipDirs[d.Name()] && filepath.Clean(filepath.Dir(path)) == filepath.Clean(root)) {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				target, err := filepath.EvalSymlinks(path)
				if err != nil {
					return nil // a broken link points at nothing to scan
				}
				info, err := os.Stat(target)
				if err != nil {
					return nil
				}
				if !info.IsDir() {
					return scanFile(path)
				}
				if visited[target] || skipDirs[filepath.Base(target)] {
					return nil
				}
				visited[target] = true
				return walk(target)
			}
			return scanFile(path)
		})
	}

	err := walk(root)
	return hits, scanned, err
}

func command(dir, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(bytes.TrimSpace(exit.Stderr)) > 0 {
			return "", fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, bytes.TrimSpace(exit.Stderr))
		}
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return string(out), nil
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}
