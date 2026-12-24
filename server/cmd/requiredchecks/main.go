// Command requiredchecks decides the conformance verdict: whether every required check ran
// and passed (AD-21).
//
// The build gate job runs it with the run's `needs` context, as JSON, in NEEDS_JSON, and
// the required-checks file, ci/required-checks.tsv. It prints one line per row, in the
// file's order, and a summary:
//
//	PASS <job>                 the job's result is success
//	MISSING <job>              the run holds no such job
//	SKIPPED <job>              the job was skipped
//	CANCELLED <job>            the job was cancelled
//	FAILED <job>               the job failed
//	UNKNOWN <job> (<result>)   any other result
//	UNLISTED <job>             the run holds a job the file does not name: the two drifted
//
// It exits 0 only when every row passed and nothing is unlisted, 1 otherwise, and 2 for an
// input it cannot trust: a malformed file, an empty one, or a needs value that is not a
// JSON object of jobs. A check missing from the run or skipped fails the verdict, never
// passes it (AD-21: "a missing or skipped check fails the status closed").
//
// Three flags are required with the file: -commit, the commit the run tested; -build-identity,
// what ci/build-identity.sh printed for its tree; and -report, where to write the report.
//
// With -output FILE it appends `state=` and `description=` to FILE, in GitHub's step
// output format, on exit 0 and 1 and never on exit 2. The build gate posts the
// `conformance` status from those two values, so the verdict on the checks is decided
// by this one command. The status is a success only if the content-only guard and the
// report's commit, which are steps of the workflow, succeeded as well. The description is the summary, cut to fit, then "; build " and the
// build identity, which is always whole: the 64 characters that end it (AD-13).
//
// The report is one JSON object: the commit, the build identity, the state, and every
// required check with its result. It is written on exit 0 and 1 and never on exit 2, and
// it holds no date and no run number, so the same results write the same bytes. The build
// gate commits it to the conformance-reports branch (AD-13, AD-21).
//
// The copy states a count and the jobs that did not pass. It never calls the build
// compliant, safe or certified, and gives no percentage (spine conventions; FR-89).
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// maxDescription is the most a commit status's description may hold. The REST
// documentation does not say; the API refuses a longer one with 422 "Description is too
// long (maximum is 140 characters)". It counts characters, so the cut counts runes.
const maxDescription = 140

// buildMark sits between the summary and the build identity that ends the description.
const buildMark = "; build "

// maxSummary is what the identity, 64 characters, leaves the summary.
const maxSummary = maxDescription - len(buildMark) - 64

// jobKey is what a workflow job key may be in this repository's workflow.
var jobKey = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// The forms of a commit and of a build identity.
var (
	commitForm   = regexp.MustCompile(`^[0-9a-f]{40}$`)
	identityForm = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// row is one required check: a job in the workflow.
type row struct {
	job, what, cite string
	line            int
}

// report is what the build gate commits for a commit. Its keys are written in this order.
type report struct {
	Schema        int      `json:"schema"`
	Commit        string   `json:"commit"`
	BuildIdentity string   `json:"build_identity"`
	State         string   `json:"state"`
	Checks        []check  `json:"checks"`   // one per row, in the file's order
	Unlisted      []string `json:"unlisted"` // jobs the run holds and the file does not name, sorted
}

// check is one required check's result: the run's own word for it, or "missing".
type check struct {
	Job    string `json:"job"`
	Result string `json:"result"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Getenv("NEEDS_JSON"), os.Stdout, os.Stderr))
}

// run is the whole command. It returns the exit code.
func run(args []string, needsJSON string, stdout, stderr io.Writer) int {
	fail := func(err error) int {
		fmt.Fprintln(stderr, "requiredchecks:", err)
		return 2
	}

	flags := flag.NewFlagSet("requiredchecks", flag.ContinueOnError)
	flags.SetOutput(stderr)
	output := flags.String("output", "", "append state= and description= to this file (GitHub's step output)")
	commit := flags.String("commit", "", "the commit the run tested, 40 lowercase hexadecimal characters")
	identity := flags.String("build-identity", "", "the build identity of its tree, 64 lowercase hexadecimal characters")
	reportPath := flags.String("report", "", "write the report to this file")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "usage: requiredchecks -commit SHA -build-identity IDENTITY -report FILE [-output FILE] REQUIRED_CHECKS_TSV   (the run's needs context, as JSON, in NEEDS_JSON)")
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	for _, f := range []struct {
		wrong bool
		want  string
	}{
		{!commitForm.MatchString(*commit), "-commit must be 40 lowercase hexadecimal characters"},
		{!identityForm.MatchString(*identity), "-build-identity must be 64 lowercase hexadecimal characters"},
		{*reportPath == "", "-report must name a file"},
	} {
		if f.wrong {
			fmt.Fprintln(stderr, "requiredchecks:", f.want)
			flags.Usage()
			return 2
		}
	}

	rows, err := load(flags.Arg(0))
	if err != nil {
		return fail(err)
	}
	needs, err := parseNeeds(needsJSON)
	if err != nil {
		return fail(err)
	}

	passed := 0
	checks := make([]check, 0, len(rows))
	var missing, skipped, cancelled, failed, unknown []string
	listed := map[string]bool{}
	for _, r := range rows {
		listed[r.job] = true
		n, ok := needs[r.job]
		if !ok {
			fmt.Fprintf(stdout, "MISSING %s\n", r.job)
			missing = append(missing, r.job)
			checks = append(checks, check{r.job, "missing"})
			continue
		}
		checks = append(checks, check{r.job, n.Result})
		switch n.Result {
		case "success":
			fmt.Fprintf(stdout, "PASS %s\n", r.job)
			passed++
		case "skipped":
			fmt.Fprintf(stdout, "SKIPPED %s\n", r.job)
			skipped = append(skipped, r.job)
		case "cancelled":
			fmt.Fprintf(stdout, "CANCELLED %s\n", r.job)
			cancelled = append(cancelled, r.job)
		case "failure":
			fmt.Fprintf(stdout, "FAILED %s\n", r.job)
			failed = append(failed, r.job)
		default:
			fmt.Fprintf(stdout, "UNKNOWN %s (%s)\n", r.job, printable(n.Result))
			unknown = append(unknown, r.job)
		}
	}

	unlisted := []string{} // written as [], never null
	for job := range needs {
		if !listed[job] {
			unlisted = append(unlisted, printable(job))
		}
	}
	sort.Strings(unlisted)
	for _, job := range unlisted {
		fmt.Fprintf(stdout, "UNLISTED %s\n", job)
	}

	summary := fmt.Sprintf("%d of %d required checks passed", passed, len(rows))
	for _, kind := range []struct {
		name string
		jobs []string
	}{
		{"missing", missing},
		{"skipped", skipped},
		{"cancelled", cancelled},
		{"failed", failed},
		{"unknown result", unknown},
		{"not in the required-checks file", unlisted},
	} {
		if len(kind.jobs) > 0 {
			summary += "; " + kind.name + ": " + strings.Join(kind.jobs, ", ")
		}
	}
	fmt.Fprintln(stdout, summary)

	state, code := "success", 0
	if passed != len(rows) || len(unlisted) > 0 {
		state, code = "failure", 1
	}
	if err := writeReport(*reportPath, report{1, *commit, *identity, state, checks, unlisted}); err != nil {
		return fail(err)
	}
	if *output != "" {
		if err := appendOutput(*output, state, cut(summary, maxSummary)+buildMark+*identity); err != nil {
			os.Remove(*reportPath) // exit 2 leaves no report
			return fail(err)
		}
	}
	return code
}

// load reads the required-checks file and refuses any line it cannot trust. Every
// refusal names the file and line; a file with no rows is refused by name.
func load(path string) ([]row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read the required-checks file: %w", err)
	}
	defer f.Close()

	var rows []row
	seen := map[string]int{}
	s := bufio.NewScanner(f)
	line := 0
	for s.Scan() {
		line++
		text := s.Text()
		if t := strings.TrimSpace(text); t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		at := fmt.Sprintf("%s:%d", path, line)
		parts := strings.Split(text, "\t")
		// column returns "" for a column the line does not have, so no malformed line can
		// panic here, whatever the column-count refusal below does.
		column := func(i int) string {
			if i < len(parts) {
				return strings.TrimSpace(parts[i])
			}
			return ""
		}
		if len(parts) != 3 {
			return nil, fmt.Errorf("%s: expected exactly three tab-separated columns (job, what, cite); found %d", at, len(parts))
		}
		r := row{job: column(0), what: column(1), cite: column(2), line: line}
		if !jobKey.MatchString(r.job) {
			return nil, fmt.Errorf("%s: job %q is not a workflow job key (%s)", at, r.job, jobKey)
		}
		if r.what == "" {
			return nil, fmt.Errorf("%s: empty what; a row says what its job checks", at)
		}
		if r.cite == "" {
			return nil, fmt.Errorf("%s: empty cite; a row cites what its job serves", at)
		}
		if first, dup := seen[r.job]; dup {
			return nil, fmt.Errorf("%s: job %q duplicates line %d", at, r.job, first)
		}
		seen[r.job] = line
		rows = append(rows, r)
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s: no required checks: a status over nothing is not a pass", path)
	}
	return rows, nil
}

// need is one job's entry in the run's needs context.
type need struct {
	Result string `json:"result"`
}

// parseNeeds reads the needs context. Anything but a JSON object of job objects is an
// input the verdict cannot trust.
func parseNeeds(text string) (map[string]need, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("NEEDS_JSON is unset or empty; the build gate passes the run's needs context as JSON")
	}
	var needs map[string]need
	if err := json.Unmarshal([]byte(text), &needs); err != nil {
		return nil, fmt.Errorf("NEEDS_JSON is not a JSON object of jobs: %w", err)
	}
	if needs == nil {
		return nil, errors.New("NEEDS_JSON is null, not a JSON object of jobs")
	}
	return needs, nil
}

// printable replaces control characters, so a name the run supplies cannot break a line
// of this output or of GitHub's output file.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return '?'
		}
		return r
	}, s)
}

// cut shortens s to at most max runes, ending in an ellipsis when it cuts.
func cut(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max-1]) + "…"
}

// writeReport writes the report as indented JSON ending in a newline. A write that fails
// part-way leaves no file.
func writeReport(path string, r report) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("write the report: %w", err)
	}
	if err := os.WriteFile(path, append(b, '\n'), 0o644); err != nil {
		os.Remove(path)
		return fmt.Errorf("write the report: %w", err)
	}
	return nil
}

// appendOutput appends the state and description to GitHub's step output file.
func appendOutput(path, state, description string) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "state=%s\ndescription=%s\n", state, description)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("open the output file: %w", err)
	}
	if _, err := f.Write(b.Bytes()); err != nil {
		f.Close()
		return fmt.Errorf("write the output file: %w", err)
	}
	return f.Close()
}
