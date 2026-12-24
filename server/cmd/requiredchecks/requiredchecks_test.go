package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// The verdict is the one place the conformance status is decided (AD-21). Every test below
// builds its own required-checks file and its own needs JSON, and asserts the exact line
// that says why a run passed or failed.

// theFourteen are the rows ci/required-checks.tsv holds: the first seven checks, the boundary
// gate, the schema gate, the isolation gate, the pack signature check, the protocol drift
// check, the web build and the deploy check.
var theFourteen = []string{"format", "vet", "test", "seams", "denyscan", "ios", "android", "boundary", "schema", "isolation", "pack", "protocol", "web", "deploy"}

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

// fourteenRows is a file holding the fourteen real job names.
func fourteenRows(t *testing.T) string {
	t.Helper()
	lines := []string{"# the fourteen jobs"}
	for _, j := range theFourteen {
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

// allPassing is every one of the fourteen jobs at success.
func allPassing() map[string]string {
	out := map[string]string{}
	for _, j := range theFourteen {
		out[j] = "success"
	}
	return out
}

type result struct {
	code           int
	stdout, stderr string
	output         string // the -output file's contents; "" when it was never written
	outputWritten  bool
}

// verdict runs the command over file with needs as NEEDS_JSON and an -output file.
func verdict(t *testing.T, file, needs string) result {
	t.Helper()
	out := filepath.Join(t.TempDir(), "github-output")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-output", out, file}, needs, &stdout, &stderr)
	r := result{code: code, stdout: stdout.String(), stderr: stderr.String()}
	if b, err := os.ReadFile(out); err == nil {
		r.output, r.outputWritten = string(b), true
	}
	return r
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
	r := verdict(t, fourteenRows(t), needsJSON(t, allPassing()))
	wantCode(t, r, 0)
	for _, j := range theFourteen {
		wantLine(t, r.stdout, "PASS "+j)
	}
	wantLine(t, r.stdout, "14 of 14 required checks passed")
	wantLine(t, r.output, "state=success")
	wantLine(t, r.output, "description=14 of 14 required checks passed")
}

func TestAMissingJobFails(t *testing.T) {
	results := allPassing()
	delete(results, "denyscan")
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "MISSING denyscan")
	wantLine(t, r.output, "state=failure")
	wantLine(t, r.output, "description=13 of 14 required checks passed; missing: denyscan")
}

func TestASkippedJobFails(t *testing.T) {
	results := allPassing()
	results["seams"] = "skipped"
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "SKIPPED seams")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "skipped: seams")
}

func TestACancelledJobFails(t *testing.T) {
	results := allPassing()
	results["ios"] = "cancelled"
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "CANCELLED ios")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "cancelled: ios")
}

func TestAFailedJobFails(t *testing.T) {
	results := allPassing()
	results["test"] = "failure"
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "FAILED test")
	wantLine(t, r.output, "state=failure")
	wantContains(t, description(t, r), "failed: test")
}

func TestAnUnknownResultFails(t *testing.T) {
	results := allPassing()
	results["vet"] = "neutral"
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	wantLine(t, r.stdout, "UNKNOWN vet (neutral)")
	wantLine(t, r.output, "state=failure")
}

func TestAnUnlistedJobFails(t *testing.T) {
	results := allPassing()
	results["extra"] = "success"
	results["another"] = "success"
	r := verdict(t, fourteenRows(t), needsJSON(t, results))
	wantCode(t, r, 1)
	// Sorted, so the output does not change between runs.
	if i, j := strings.Index(r.stdout, "UNLISTED another"), strings.Index(r.stdout, "UNLISTED extra"); i < 0 || j < 0 || i > j {
		t.Errorf("the unlisted jobs are not both reported, in order:\n%s", r.stdout)
	}
	wantLine(t, r.output, "state=failure")
	// Every row passed, so the count alone would read 14 of 14: the reason must be there too.
	wantLine(t, r.output, "description=14 of 14 required checks passed; not in the required-checks file: another, extra")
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
			if r.outputWritten {
				t.Errorf("an input error wrote the output file:\n%s", r.output)
			}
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
			r := verdict(t, fourteenRows(t), needs)
			wantCode(t, r, 2)
			wantContains(t, r.stderr, "NEEDS_JSON")
			if r.outputWritten {
				t.Errorf("an input error wrote the output file:\n%s", r.output)
			}
		})
	}
}

func TestBadArgumentsAreRefused(t *testing.T) {
	for name, args := range map[string][]string{
		"no file":      {},
		"two files":    {"a.tsv", "b.tsv"},
		"unknown flag": {"-nope", "a.tsv"},
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := run(args, needsJSON(t, allPassing()), &stdout, &stderr); code != 2 {
				t.Errorf("exit %d, want 2\n%s", code, stderr.String())
			}
		})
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
		"multi-byte unlisted":    verdict(t, fourteenRows(t), needsJSON(t, unlisted)),
		"a control character":    verdict(t, fourteenRows(t), needsJSON(t, map[string]string{"format": "success", "x\ny": "success"})),
		"every row not success":  verdict(t, fourteenRows(t), needsJSON(t, map[string]string{"format": "failure", "vet": "skipped", "test": "cancelled", "seams": "neutral"})),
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
			if strings.ContainsAny(d, "\n\r") {
				t.Errorf("the description carries a line break, which would break the output file: %q", d)
			}
			cut := name == "fifty missing rows" || name == "multi-byte unlisted"
			if cut && !strings.HasSuffix(d, "…") {
				t.Errorf("a cut description does not end in an ellipsis: %q", d)
			}
		})
	}
}

// TestTheCopyClaimsNothing runs every case itself, so -run on it alone still checks every
// output the command can write (spine:278; FR-89).
func TestTheCopyClaimsNothing(t *testing.T) {
	var outs []result
	outs = append(outs, verdict(t, fourteenRows(t), needsJSON(t, allPassing())))
	for _, result := range []string{"skipped", "cancelled", "failure", "neutral"} {
		results := allPassing()
		results["seams"] = result
		outs = append(outs, verdict(t, fourteenRows(t), needsJSON(t, results)))
	}
	missing := allPassing()
	delete(missing, "ios")
	missing["extra"] = "success"
	outs = append(outs, verdict(t, fourteenRows(t), needsJSON(t, missing)))
	for _, c := range malformedFiles() {
		outs = append(outs, verdict(t, checksFile(t, c.body), needsJSON(t, allPassing())))
	}
	for _, needs := range badNeeds() {
		outs = append(outs, verdict(t, fourteenRows(t), needs))
	}
	for _, r := range longCases(t) {
		outs = append(outs, r)
	}
	for _, r := range outs {
		text := strings.ToLower(r.stdout + r.stderr + r.output)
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
	if got, want := strings.Join(jobs, " "), strings.Join(theFourteen, " "); got != want {
		t.Errorf("the real file's rows are %q, want %q", got, want)
	}
}
