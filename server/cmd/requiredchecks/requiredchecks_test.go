package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// The verdict is the one place the conformance status is decided (AD-21). Every test below
// builds its own required-checks file and its own needs JSON, and asserts the exact line
// that says why a run passed or failed.

// theSixteen are the rows ci/required-checks.tsv holds: the first seven checks, the boundary
// gate, the schema gate, the isolation gate, the pack signature check, the protocol drift
// check, the voice service check, the web build and the deploy check.
var theSixteen = []string{"format", "vet", "test", "seams", "denyscan", "ios", "android", "boundary", "schema", "isolation", "pack", "floor", "protocol", "voice", "web", "deploy"}

// checksFile writes a required-checks file of the given lines into a fresh directory.
func checksFile(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "required-checks.tsv")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatalf("write the file: %v", err)
	}
	return path
}

// rowFor is a valid row for job.
func rowFor(job string) string { return job + "\tchecks " + job + "\tfixture only" }

// sixteenRows is a file holding the sixteen real job names.
func sixteenRows(t *testing.T) string {
	t.Helper()
	lines := []string{"# the sixteen jobs"}
	for _, j := range theSixteen {
		lines = append(lines, rowFor(j))
	}
	return checksFile(t, lines...)
}

// needsJSON is a needs context giving each job the result named.
func needsJSON(t *testing.T, results map[string]string) string {
	t.Helper()
	needs := map[string]any{}
	for job, result := range results {
		needs[job] = map[string]any{"result": result, "outputs": map[string]string{}}
	}
	b, err := json.Marshal(needs)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

// allPassing is every one of the sixteen jobs at success.
func allPassing() map[string]string {
	out := map[string]string{}
	for _, j := range theSixteen {
		out[j] = "success"
	}
	return out
}

type result struct {
	code           int
	stdout, stderr string
	output         string // the -output file's contents; "" when it was never written
	outputWritten  bool
	report         string // the -report file's contents; "" when it was never written
	reportWritten  bool
}

// The commit and the build identity every fixture is run with.
var (
	fixtureCommit   = strings.Repeat("0123456789", 4)
	fixtureIdentity = strings.Repeat("0123456789abcdef", 4)
	buildEnding     = "; build " + fixtureIdentity
)

// verdict runs the command over file with needs as NEEDS_JSON, the three required flags
// and an -output file.
func verdict(t *testing.T, file, needs string) result {
	t.Helper()
	return verdictWith(t, []string{"-commit", fixtureCommit, "-build-identity", fixtureIdentity, "-report", ""}, needs, file)
}

// verdictWith runs the command with the flags given and an -output file. A -report given
// as "" is replaced with a path in a fresh directory.
func verdictWith(t *testing.T, flags []string, needs string, files ...string) result {
	t.Helper()
	dir := t.TempDir()
	out, rep := filepath.Join(dir, "github-output"), filepath.Join(dir, "report.json")
	args := append([]string{"-output", out}, flags...)
	for i, a := range args {
		if a == "-report" && i+1 < len(args) && args[i+1] == "" {
			args[i+1] = rep
		}
	}
	var stdout, stderr bytes.Buffer
	code := run(append(args, files...), needs, &stdout, &stderr)
	r := result{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if b, err := os.ReadFile(out); err == nil {
		r.output, r.outputWritten = string(b), true
	}
	if b, err := os.ReadFile(rep); err == nil {
		r.report, r.reportWritten = string(b), true
	}
	return r
}

// wroteNothing fails when an input error left an output or a report behind.
func wroteNothing(t *testing.T, r result) {
	t.Helper()
	if r.outputWritten {
		t.Errorf("an input error wrote the output file:\n%s", r.output)
	}
	if r.reportWritten {
		t.Errorf("an input error wrote the report:\n%s", r.report)
	}
}

func wantCode(t *testing.T, r result, code int) {
	t.Helper()
	if r.code != code {
		t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", r.code, code, r.stdout, r.stderr)
	}
}

func wantLine(t *testing.T, text, line string) {
	t.Helper()
	for _, l := range strings.Split(text, "\n") {
		if l == line {
			return
		}
	}
	t.Errorf("no line %q in:\n%s", line, text)
}

func wantContains(t *testing.T, text, part string) {
	t.Helper()
	if !strings.Contains(text, part) {
		t.Errorf("%q is not in:\n%s", part, text)
	}
}

// description reads the description the -output file carries.
func description(t *testing.T, r result) string {
	t.Helper()
	for _, l := range strings.Split(r.output, "\n") {
		if d, ok := strings.CutPrefix(l, "description="); ok {
			return d
		}
	}
	t.Fatalf("no description line in the output:\n%s", r.output)
	return ""
}

func TestEveryListedJobPassing(t *testing.T) {
	r := verdict(t, sixteenRows(t), needsJSON(t, allPassing()))
	wantCode(t, r, 0)
	for _, j := range theSixteen {
		wantLine(t, r.stdout, "PASS "+j)
	}
	wantLine(t, r.stdout, "16 of 16 required checks passed")
	wantLine(t, r.output, "state=success")
	wantLine(t, r.output, "description=16 of 16 required checks passed"+buildEnding)
}

func TestAMissingJobFails(t *testing.T) {
	results := allPassing()
	delete(results, "denyscan")
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "MISSING denyscan")
	wantLine(t, r.output, "state=failure")
	wantLine(t, r.output, "description=15 of 16 required checks passed; missing: denyscan"+buildEnding)
}

func TestASkippedJobFails(t *testing.T) {
	results := allPassing()
	results["seams"] = "skipped"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "SKIPPED seams")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "skipped: seams")
}

func TestACancelledJobFails(t *testing.T) {
	results := allPassing()
	results["ios"] = "cancelled"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "CANCELLED ios")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "cancelled: ios")
}

func TestAFailedJobFails(t *testing.T) {
	results := allPassing()
	results["test"] = "failure"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "FAILED test")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "failed: test")
}

func TestAnUnknownResultFails(t *testing.T) {
	results := allPassing()
	results["vet"] = "neutral"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "UNKNOWN vet (neutral)")
	wantLine(t, r.output, "state=failure")
}

func TestAnUnlistedJobFails(t *testing.T) {
	results := allPassing()
	results["extra"] = "success"
	results["another"] = "success"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	// Sorted, so the output does not change between runs.
	if i, j := strings.Index(r.stdout, "UNLISTED another"), strings.Index(r.stdout, "UNLISTED extra"); i < 0 || j < 0 || i > j {
		t.Errorf("the unlisted jobs are not both reported, in order:\n%s", r.stdout)
	}
	wantLine(t, r.output, "state=failure")
	// Every row passed, so the count alone would read 16 of 16: the reason must be there too.
	// The summary, 80 characters, is cut to the 68 the build identity leaves it.
	wantLine(t, r.stdout, "16 of 16 required checks passed; not in the required-checks file: another, extra")
	wantLine(t, r.output, "description=16 of 16 required checks passed; not in the required-checks file: a…"+buildEnding)
}

// malformedFiles are the loader's refusals: each file, and the message that names it.
func malformedFiles() []struct {
	name, body, want string
} {
	return []struct{ name, body, want string }{
		{"two columns", "format\tgofmt\nvet\tgo vet\n", ":2: expected exactly three tab-separated columns (job, what, cite); found 2"},
		{"four columns", "format\tgofmt\tcite\textra\n", ":2: expected exactly three tab-separated columns (job, what, cite); found 4"},
		{"a bad job key", "Format\tgofmt\tcite\n", `:2: job "Format" is not a workflow job key`},
		{"a job key with a space", "go vet\tvet\tcite\n", `:2: job "go vet" is not a workflow job key`},
		{"an empty what", "format\t \tcite\n", ":2: empty what; a row says what its job checks"},
		{"an empty cite", "format\tgofmt\t\n", ":2: empty cite; a row cites what its job serves"},
		{"a job named twice", "format\tgofmt\tcite\nvet\tvet\tcite\nformat\tagain\tcite\n", `:4: job "format" duplicates line 2`},
		{"no rows", "\n# only comments\n", ": no required checks: a status over nothing is not a pass"},
	}
}

func TestTheLoaderRefusesEveryMalformedFile(t *testing.T) {
	for _, c := range malformedFiles() {
		t.Run(c.name, func(t *testing.T) {
			path := checksFile(t, "# header\n"+strings.TrimSuffix(c.body, "\n"))
			r := verdict(t, path, needsJSON(t, allPassing()))
			wantCode(t, r, 2)
			wantContains(t, r.stderr, path+c.want)
			wroteNothing(t, r)
		})
	}
}

// badNeeds are the needs values the command refuses.
func badNeeds() map[string]string {
	return map[string]string{
		"unset or empty": "",
		"null":           "null",
		"a JSON array":   `[{"result":"success"}]`,
		"a JSON string":  `"success"`,
		"not JSON":       `{format: success}`,
		"a bare result":  `{"format":"success"}`,
	}
}

func TestBadNeedsJSONIsRefused(t *testing.T) {
	for name, needs := range badNeeds() {
		t.Run(name, func(t *testing.T) {
			r := verdict(t, sixteenRows(t), needs)
			wantCode(t, r, 2)
			wantContains(t, r.stderr, "NEEDS_JSON")
			wroteNothing(t, r)
		})
	}
}

func TestBadArgumentsAreRefused(t *testing.T) {
	good := []string{"-commit", fixtureCommit, "-build-identity", fixtureIdentity, "-report", ""}
	for name, c := range map[string]struct {
		flags, files []string
	}{
		"no file":      {good, nil},
		"two files":    {good, []string{"a.tsv", "b.tsv"}},
		"unknown flag": {append([]string{"-nope"}, good...), []string{"a.tsv"}},
	} {
		t.Run(name, func(t *testing.T) {
			r := verdictWith(t, append([]string(nil), c.flags...), needsJSON(t, allPassing()), c.files...)
			wantCode(t, r, 2)
			wroteNothing(t, r)
		})
	}
}

// TestTheFlagsComeTogether: the commit, the identity and the report are required, each in
// its own form, and a missing or malformed one is a usage error with nothing written.
func TestTheFlagsComeTogether(t *testing.T) {
	good := map[string]string{"-commit": fixtureCommit, "-build-identity": fixtureIdentity, "-report": ""}
	with := func(name, value string, drop bool) []string {
		var out []string
		for _, f := range []string{"-commit", "-build-identity", "-report"} {
			switch {
			case f != name:
				out = append(out, f, good[f])
			case !drop:
				out = append(out, f+"="+value)
			}
		}
		return out
	}
	needs, file := needsJSON(t, allPassing()), sixteenRows(t)
	for _, c := range []struct {
		name  string
		flags []string
		want  string
	}{
		{"no commit", with("-commit", "", true), "-commit must be 40"},
		{"an empty commit", with("-commit", "", false), "-commit must be 40"},
		{"a short commit", with("-commit", fixtureCommit[:39], false), "-commit must be 40"},
		{"a long commit", with("-commit", fixtureCommit+"0", false), "-commit must be 40"},
		{"a commit in capitals", with("-commit", strings.Repeat("ABCDEF0123", 4), false), "-commit must be 40"},
		{"a commit with a line break", with("-commit", fixtureCommit+"\n", false), "-commit must be 40"},
		{"no identity", with("-build-identity", "", true), "-build-identity must be 64"},
		{"an empty identity", with("-build-identity", "", false), "-build-identity must be 64"},
		{"a short identity", with("-build-identity", fixtureIdentity[:63], false), "-build-identity must be 64"},
		{"an identity in capitals", with("-build-identity", strings.ToUpper(fixtureIdentity), false), "-build-identity must be 64"},
		{"no report", with("-report", "", true), "-report must name a file"},
		{"an empty report", with("-report", "", false), "-report must name a file"},
		{"none of the three", nil, "-commit must be 40"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := verdictWith(t, c.flags, needs, file)
			wantCode(t, r, 2)
			wantContains(t, r.stderr, c.want)
			wantContains(t, r.stderr, "usage: requiredchecks -commit")
			wroteNothing(t, r)
			if r.stdout != "" {
				t.Errorf("a usage error printed a verdict:\n%s", r.stdout)
			}
		})
	}
	// Control: the three in their forms are taken.
	wantCode(t, verdictWith(t, with("", "", false), needs, file), 0)
}

// everyKind is one verdict of each kind of failure, and one that passes.
func everyKind(t *testing.T) map[string]result {
	t.Helper()
	out := map[string]result{"passing": verdict(t, sixteenRows(t), needsJSON(t, allPassing()))}
	for _, word := range []string{"skipped", "cancelled", "failure", "neutral"} {
		one, all := allPassing(), allPassing()
		one["seams"] = word
		for j := range all {
			all[j] = word
		}
		out["one "+word] = verdict(t, sixteenRows(t), needsJSON(t, one))
		out["all "+word] = verdict(t, sixteenRows(t), needsJSON(t, all))
	}
	missing := allPassing()
	delete(missing, "ios")
	out["one missing"] = verdict(t, sixteenRows(t), needsJSON(t, missing))
	missing["extra"] = "success"
	out["one missing, one unlisted"] = verdict(t, sixteenRows(t), needsJSON(t, missing))
	return out
}

func TestTheDescriptionCarriesTheBuildIdentity(t *testing.T) {
	all := everyKind(t)
	for name, r := range longCases(t) {
		all[name] = r
	}
	for name, r := range all {
		d := description(t, r)
		summary, whole := strings.CutSuffix(d, buildEnding)
		if !whole {
			t.Errorf("%s: the description does not end in the whole build identity: %q", name, d)
		}
		if summary == "" {
			t.Errorf("%s: the description says nothing before the build identity: %q", name, d)
		}
		t.Logf("%s: %d characters, %d before the identity", name, utf8.RuneCountInString(d), utf8.RuneCountInString(summary))
	}
}

func TestTheReportIsTheVerdict(t *testing.T) {
	results := allPassing()
	results["vet"], results["test"], results["seams"], results["denyscan"] = "failure", "skipped", "cancelled", "neutral"
	delete(results, "ios")
	results["zeta"], results["extra"] = "success", "failure"
	r := verdict(t, sixteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	want := `{
  "schema": 1,
  "commit": "` + fixtureCommit + `",
  "build_identity": "` + fixtureIdentity + `",
  "state": "failure",
  "checks": [
`
	given := map[string]string{"vet": "failure", "test": "skipped", "seams": "cancelled", "denyscan": "neutral", "ios": "missing"}
	for i, j := range theSixteen {
		word, comma := "success", ","
		if g, ok := given[j]; ok {
			word = g
		}
		if i == len(theSixteen)-1 {
			comma = ""
		}
		want += "    {\n      \"job\": \"" + j + "\",\n      \"result\": \"" + word + "\"\n    }" + comma + "\n"
	}
	want += `  ],
  "unlisted": [
    "extra",
    "zeta"
  ]
}
`
	if r.report != want {
		t.Errorf("the report is\n%s\nwant\n%s", r.report, want)
	}

	// A pass: the state agrees with the output's, and no list is null.
	r = verdict(t, sixteenRows(t), needsJSON(t, allPassing()))
	wantCode(t, r, 0)
	wantLine(t, r.output, "state=success")
	wantLine(t, r.report, `  "state": "success",`)
	wantLine(t, r.report, `  "unlisted": []`)
	if n := strings.Count(r.report, `"result": "success"`); n != len(theSixteen) {
		t.Errorf("the report holds %d passing checks, want %d:\n%s", n, len(theSixteen), r.report)
	}

	// A second run writes the same bytes, a second or more later: no date is in them.
	time.Sleep(1100 * time.Millisecond)
	if again := verdict(t, sixteenRows(t), needsJSON(t, allPassing())); again.report != r.report {
		t.Errorf("a second run wrote other bytes:\n%s\nthe first wrote\n%s", again.report, r.report)
	}

	// Nothing is written on exit 2, for a file or a needs value that cannot be trusted.
	for name, bad := range map[string]result{
		"a bad checks file": verdict(t, checksFile(t, "format\tgofmt"), needsJSON(t, allPassing())),
		"a bad NEEDS_JSON":  verdict(t, sixteenRows(t), "null"),
	} {
		t.Run(name, func(t *testing.T) {
			wantCode(t, bad, 2)
			wroteNothing(t, bad)
		})
	}

	// An output file that cannot be written is exit 2, and takes the report back.
	rep := filepath.Join(t.TempDir(), "report.json")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-commit", fixtureCommit, "-build-identity", fixtureIdentity, "-report", rep, "-output", t.TempDir(), sixteenRows(t)}, needsJSON(t, allPassing()), &stdout, &stderr)
	if _, err := os.Stat(rep); code != 2 || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an output file that cannot be written: exit %d, the report's stat %v; want 2 and no report", code, err)
	}
}

// longCases are verdicts whose description is longer than a status accepts.
func longCases(t *testing.T) map[string]result {
	t.Helper()
	var lines []string
	for i := 0; i < 50; i++ {
		lines = append(lines, rowFor("a-required-check-with-a-long-job-name-"+string(rune('a'+i%26))+strings.Repeat("x", i)))
	}
	unlisted := allPassing()
	for i := 0; i < 20; i++ {
		unlisted["jöb-ünlisted-漢字-"+strings.Repeat("é", i)] = "success"
	}
	return map[string]result{
		"fifty missing rows":     verdict(t, checksFile(t, lines...), "{}"),
		"multi-byte unlisted":    verdict(t, sixteenRows(t), needsJSON(t, unlisted)),
		"a control character":    verdict(t, sixteenRows(t), needsJSON(t, map[string]string{"format": "success", "x\ny": "success"})),
		"every row not success":  verdict(t, sixteenRows(t), needsJSON(t, map[string]string{"format": "failure", "vet": "skipped", "test": "cancelled", "seams": "neutral"})),
		"one row passing of two": verdict(t, checksFile(t, rowFor("a"), rowFor("b")), needsJSON(t, map[string]string{"a": "success"})),
	}
}

func TestTheDescriptionFits(t *testing.T) {
	for name, r := range longCases(t) {
		t.Run(name, func(t *testing.T) {
			wantCode(t, r, 1)
			d := description(t, r)
			if !utf8.ValidString(d) {
				t.Errorf("the description is not valid UTF-8: %q", d)
			}
			if n := utf8.RuneCountInString(d); n > 140 {
				t.Errorf("the description is %d runes; a status takes at most 140: %q", n, d)
			}
			summary := strings.TrimSuffix(d, buildEnding)
			if n := utf8.RuneCountInString(summary); n > 68 {
				t.Errorf("the summary is %d runes; the build identity leaves it 68: %q", n, summary)
			}
			if strings.ContainsAny(d, "\n\r") {
				t.Errorf("the description carries a line break, which would break the output file: %q", d)
			}
			cut := name == "fifty missing rows" || name == "multi-byte unlisted"
			if cut && (utf8.RuneCountInString(d) != 140 || !strings.HasSuffix(summary, "…")) {
				t.Errorf("a cut summary does not end in an ellipsis at the 68th character: %q", d)
			}
		})
	}
}

// TestTheCopyClaimsNothing runs every case itself, so -run on it alone still checks every
// output the command can write (spine:278; FR-89).
func TestTheCopyClaimsNothing(t *testing.T) {
	var outs []result
	for _, r := range everyKind(t) {
		outs = append(outs, r)
	}
	for _, c := range malformedFiles() {
		outs = append(outs, verdict(t, checksFile(t, c.body), needsJSON(t, allPassing())))
	}
	for _, needs := range badNeeds() {
		outs = append(outs, verdict(t, sixteenRows(t), needs))
	}
	for _, r := range longCases(t) {
		outs = append(outs, r)
	}
	outs = append(outs, verdictWith(t, nil, needsJSON(t, allPassing()), sixteenRows(t)))
	// The workflow's own sentences, which the status carries when the verdict does not.
	sentences := fixedSentences(t)
	for _, s := range sentences {
		if n := utf8.RuneCountInString(s); n > 140 {
			t.Errorf("the workflow's sentence is %d runes; a status takes at most 140: %q", n, s)
		}
		outs = append(outs, result{output: s})
	}
	if len(sentences) != 3 {
		t.Errorf("the workflow's DESCRIPTION holds %d fixed sentences, want 3: %q", len(sentences), sentences)
	}
	for _, r := range outs {
		text := strings.ToLower(r.stdout + r.stderr + r.output + r.report)
		for _, word := range []string{"compliant", "safe", "certified", "%"} {
			if strings.Contains(text, word) {
				t.Errorf("the output says %q:\n%s", word, text)
			}
		}
	}
}

func TestTheRealFileLoads(t *testing.T) {
	rows, err := load(filepath.Join("..", "..", "..", "ci", "required-checks.tsv"))
	if err != nil {
		t.Fatalf("the real file does not load: %v", err)
	}
	var jobs []string
	for _, r := range rows {
		jobs = append(jobs, r.job)
	}
	if got, want := strings.Join(jobs, " "), strings.Join(theSixteen, " "); got != want {
		t.Errorf("the real file's rows are %q, want %q", got, want)
	}
}
