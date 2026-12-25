package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The conformance workflow's shape, read out of .github/workflows/ci.yml (AD-13, AD-21).
//
// The workflow is read as text, as the file it is compared with is: the module carries
// no YAML dependency. Text cannot show that the file parses, so actionlint is run over it
// by hand after every edit (Story 1.6); a file GitHub cannot parse starts no job and
// posts nothing, which is not a pass either.
//
// Most checks read the non-comment text: blank lines, comment lines and trailing ` # …`
// comments are dropped first, so a comment may name what a check forbids. That also
// drops a shell comment line inside a `run:` block, which GitHub still expands; the
// secrets check therefore reads the raw text.

const (
	workflowPath = "../../../.github/workflows/ci.yml"
	checksPath   = "../../../ci/required-checks.tsv"

	// The build gate's exact lines.
	gateName   = `    name: ${{ github.event_name == 'pull_request' && 'build gate' || 'build gate (push)' }}`
	postIf     = `        if: ${{ !cancelled() && github.event_name == 'push' && !github.event.deleted && github.event.ref == format('refs/heads/{0}', github.event.repository.default_branch) }}`
	postState  = `          STATE: "${{ steps.guard.outcome == 'success' && steps.verdict.outcome == 'success' && steps.verdict.outputs.state == 'success' && steps.report.outcome == 'success' && 'success' || 'failure' }}"`
	postDesc   = `          DESCRIPTION: "${{ steps.guard.outcome != 'success' && 'the content-only guard refused this push or did not run; see the build gate, first the guard step' || !steps.verdict.outputs.description && 'no verdict; see the required-checks step' || steps.report.outcome != 'success' && 'the report was not committed to conformance-reports; see the report step' || steps.verdict.outputs.description }}"`
	gateJobKey = "build-gate"

	// The branch the reports live on, written by the report step alone.
	reportBranch = "refs/heads/conformance-reports"
)

func rawWorkflow(t *testing.T) string {
	t.Helper()
	body, err := os.ReadFile(filepath.FromSlash(workflowPath))
	if err != nil {
		t.Fatalf("the workflow must be readable: %v", err)
	}
	return string(body)
}

var trailingComment = regexp.MustCompile(`\s+#\s.*$`)

// codeLines is the workflow without blank lines, comment lines or trailing comments.
func codeLines(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, l := range strings.Split(rawWorkflow(t), "\n") {
		trimmed := strings.TrimSpace(l)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		out = append(out, strings.TrimRight(trailingComment.ReplaceAllString(l, ""), " "))
	}
	return out
}

func code(t *testing.T) string { return strings.Join(codeLines(t), "\n") + "\n" }

// jobKeyLine is any key GitHub accepts under jobs: ([A-Za-z_][A-Za-z0-9_-]*), so a job
// named outside this repository's narrower jobKey is still parsed as a job, and then
// refused, rather than folded into the previous job's body (code review of
// 30 September 2026).
var jobKeyLine = regexp.MustCompile(`^  ([A-Za-z_][A-Za-z0-9_-]*):\s*$`)

// workflowJobs returns the job keys in order, and each job's lines after its key line.
func workflowJobs(t *testing.T) ([]string, map[string][]string) {
	t.Helper()
	lines := codeLines(t)
	start := -1
	for i, l := range lines {
		if l == "jobs:" {
			start = i + 1
		}
	}
	if start < 0 {
		t.Fatal("no jobs: block")
	}
	var keys []string
	bodies := map[string][]string{}
	current := ""
	for _, l := range lines[start:] {
		if !strings.HasPrefix(l, " ") {
			break // a top-level key after jobs:
		}
		if m := jobKeyLine.FindStringSubmatch(l); m != nil {
			current = m[1]
			if !jobKey.MatchString(current) {
				t.Errorf("the job key %q is not one ci/required-checks.tsv can name (%s)", current, jobKey)
			}
			keys = append(keys, current)
			continue
		}
		if current != "" {
			bodies[current] = append(bodies[current], l)
		}
	}
	if len(keys) < 3 {
		t.Fatalf("parsed only %v as jobs; the parse has failed", keys)
	}
	return keys, bodies
}

// jobBody returns one job's lines, failing when there is no such job.
func jobBody(t *testing.T, job string) []string {
	t.Helper()
	_, bodies := workflowJobs(t)
	body, ok := bodies[job]
	if !ok {
		t.Fatalf("the workflow has no %s job", job)
	}
	return body
}

// steps splits a job's lines into its steps, each starting at a `      - ` line.
func steps(body []string) [][]string {
	var out [][]string
	for _, l := range body {
		if strings.HasPrefix(l, "      - ") {
			out = append(out, []string{l})
			continue
		}
		if len(out) > 0 && strings.HasPrefix(l, "        ") {
			out[len(out)-1] = append(out[len(out)-1], l)
		}
	}
	return out
}

func holdsLine(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}

func holdsTrimmedLine(lines []string, want string) bool {
	for _, l := range lines {
		if strings.TrimSpace(l) == want {
			return true
		}
	}
	return false
}

// block returns the lines of the key at indent that begins with header, and the more
// deeply indented lines under it.
func block(lines []string, header string) ([]string, bool) {
	for i, l := range lines {
		if l != header {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " "))
		out := []string{l}
		for _, next := range lines[i+1:] {
			if len(next)-len(strings.TrimLeft(next, " ")) <= indent {
				break
			}
			out = append(out, next)
		}
		return out, true
	}
	return nil, false
}

func TestTheTriggersAreEveryPushAndPullRequest(t *testing.T) {
	on, ok := block(codeLines(t), "on:")
	if !ok {
		t.Fatal("the workflow has no top-level on: block")
	}
	want := "on:\n  push:\n    branches: ['**']\n  pull_request:"
	if got := strings.Join(on, "\n"); got != want {
		t.Errorf("the triggers are\n%s\nwant every push to every branch and every pull request, unfiltered:\n%s", got, want)
	}
}

func TestNoForbiddenTriggerOrFilter(t *testing.T) {
	text := code(t)
	for _, forbidden := range []string{"paths:", "paths-ignore:", "branches-ignore:", "tags:", "pull_request_target", "workflow_run", "workflow_dispatch"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("the workflow holds %q: a filter or trigger AD-21 does not allow", forbidden)
		}
	}
}

func TestNoJobIsSkippedOrAdvisory(t *testing.T) {
	if strings.Contains(code(t), "continue-on-error") {
		t.Error("the workflow holds continue-on-error: nothing in it may be advisory")
	}
	keys, bodies := workflowJobs(t)
	gateIf := 0
	for _, job := range keys {
		for _, l := range bodies[job] {
			if !strings.HasPrefix(l, "    if:") {
				continue
			}
			if job != gateJobKey {
				t.Errorf("the %s job has a job-level %q, which can leave it skipped", job, strings.TrimSpace(l))
				continue
			}
			gateIf++
			if l != "    if: always()" {
				t.Errorf("the build gate's job-level condition is %q; it must be exactly always(), so it reports whatever the other jobs did", strings.TrimSpace(l))
			}
		}
	}
	if gateIf != 1 {
		t.Errorf("the build gate has %d job-level if: lines, want exactly one: if: always()", gateIf)
	}
}

// stepIfs are the only step-level conditions the workflow may hold: the two history
// steps, denyscan's and the boundary gate's, run after a failed tip scan, and the build
// gate's report step and post step run only on a push to the default branch, under one
// condition. Any other step-level `if:` could skip a check's step while its job reports
// success (code review of 30 September 2026). The report step is no check, and the status
// is `failure` when it did not succeed.
var stepIfs = []string{"        if: ${{ !cancelled() }}", "        if: ${{ !cancelled() }}", postIf, postIf}

func TestNoStepIsSkipped(t *testing.T) {
	var found []string
	for _, l := range codeLines(t) {
		if strings.HasPrefix(l, "        if:") {
			found = append(found, l)
		}
	}
	want := append([]string(nil), stepIfs...)
	sort.Strings(found)
	sort.Strings(want)
	if strings.Join(found, "\n") != strings.Join(want, "\n") {
		t.Errorf("the step-level if: lines are\n%s\nwant exactly\n%s", strings.Join(found, "\n"), strings.Join(want, "\n"))
	}
}

// checkingLines are the lines that make each job a check. Replacing any with an echo
// keeps the job green and the verdict reading PASS, so each is pinned by name (code
// review of 30 September 2026). The lines are compared trimmed.
var checkingLines = map[string][]string{
	"format": {`unformatted="$(gofmt -l .)"`, `echo "unformatted files:"; echo "$unformatted"; exit 1`},
	"vet":    {"- run: go build ./...", "- run: go vet ./...", "- run: go vet -tags live ./adapters/model"},
	"test":   {"- run: go test -race -count=1 ./..."},
	"seams":  {"- run: go run ./cmd/seamcheck ."},
	"denyscan": {
		"- run: go run ./cmd/denyscan ..",
		`go build -o "$RUNNER_TEMP/denyscan" ./cmd/denyscan`,
		`"$RUNNER_TEMP/denyscan" -history HEAD -exclude "$exclude" ..`,
	},
	"ios":       {`xcodebuild test \`, `-parallel-testing-enabled NO \`, "CODE_SIGNING_ALLOWED=NO"},
	"android":   {"run: ./gradlew --no-daemon assembleDebug testDebugUnitTest assembleDebugAndroidTest", `go run ./cmd/denyscan .. "$manifest"`},
	"boundary":  {`go build -o "$RUNNER_TEMP/boundary" ./cmd/boundary`, `"$RUNNER_TEMP/boundary" ..`, `"$RUNNER_TEMP/boundary" -history HEAD -exclude "$exclude" ..`},
	"schema":    {`go build -o "$RUNNER_TEMP/schemagate" ./cmd/schemagate`, `"$RUNNER_TEMP/schemagate"`},
	"isolation": {`go build -o "$RUNNER_TEMP/isolationgate" ./cmd/isolationgate`, `"$RUNNER_TEMP/isolationgate"`},
	"pack": {
		"set -euo pipefail",
		`go build -o "$RUNNER_TEMP/testran" ./cmd/testran`,
		`go test -count=1 -json -run '^TestPackSignatureNoSuchTest$' ./adapters/pack > "$RUNNER_TEMP/canary.json"`,
		`canary=0; "$RUNNER_TEMP/testran" TestPackSignature < "$RUNNER_TEMP/canary.json" || canary=$?`,
		`if [ "$canary" -ne 1 ]; then echo "testran answered $canary to a run in which no test ran; want 1"; exit 2; fi`,
		`go test -count=1 -json -run '^(TestPackSignature|TestTheEmbeddedPackIsCurrent)$' ./adapters/pack | "$RUNNER_TEMP/testran" TestPackSignature TestPackSignature/the_tree_pack TestPackSignature/ten_years_on TestPackSignature/retired_key TestPackSignature/refusals TestPackSignature/no_clock TestPackSignature/no_network TestTheEmbeddedPackIsCurrent`,
	},
	"floor": {
		`set -euo pipefail`,
		`go build -o "$RUNNER_TEMP/testran" ./cmd/testran`,
		`go test -count=1 -json -run '^TestTheFloorNoSuchTest$' ./cmd/instance > "$RUNNER_TEMP/canary.json"`,
		`canary=0; "$RUNNER_TEMP/testran" TestTheFloorCannotBeSwitchedOff < "$RUNNER_TEMP/canary.json" || canary=$?`,
		`if [ "$canary" -ne 1 ]; then echo "testran answered $canary to a run in which no test ran; want 1"; exit 2; fi`,
		`go test -count=1 -json -run '^(TestTheFloorCannotBeSwitchedOff|TestFloorItemsAreNotControls|TestTheFloorJobNamesEveryRow)$' ./cmd/instance | "$RUNNER_TEMP/testran" TestTheFloorCannotBeSwitchedOff TestTheFloorCannotBeSwitchedOff/controls TestTheFloorCannotBeSwitchedOff/a_blanked_crisis_entry/console TestTheFloorCannotBeSwitchedOff/a_blanked_crisis_entry/file TestTheFloorCannotBeSwitchedOff/a_blanked_crisis_entry/variable TestTheFloorCannotBeSwitchedOff/a_removed_do-not-enter/console TestTheFloorCannotBeSwitchedOff/a_removed_do-not-enter/file TestTheFloorCannotBeSwitchedOff/a_removed_do-not-enter/variable TestTheFloorCannotBeSwitchedOff/a_lengthened_break_prompt/console TestTheFloorCannotBeSwitchedOff/a_lengthened_break_prompt/file TestTheFloorCannotBeSwitchedOff/a_lengthened_break_prompt/variable TestTheFloorCannotBeSwitchedOff/a_disabled_break_prompt/console TestTheFloorCannotBeSwitchedOff/a_disabled_break_prompt/file TestTheFloorCannotBeSwitchedOff/a_disabled_break_prompt/variable TestTheFloorCannotBeSwitchedOff/an_extra_schema_field/console TestTheFloorCannotBeSwitchedOff/an_extra_schema_field/file TestTheFloorCannotBeSwitchedOff/an_extra_schema_field/variable TestTheFloorCannotBeSwitchedOff/a_third-party_tag/console TestTheFloorCannotBeSwitchedOff/a_third-party_tag/file TestTheFloorCannotBeSwitchedOff/a_third-party_tag/variable TestTheFloorCannotBeSwitchedOff/a_fixed_strict_option/console TestTheFloorCannotBeSwitchedOff/a_fixed_strict_option/file TestTheFloorCannotBeSwitchedOff/a_fixed_strict_option/variable TestTheFloorCannotBeSwitchedOff/the_typed_disclosure_switched_off/console TestTheFloorCannotBeSwitchedOff/the_typed_disclosure_switched_off/file TestTheFloorCannotBeSwitchedOff/the_typed_disclosure_switched_off/variable TestTheFloorCannotBeSwitchedOff/the_member_terms_switched_off/console TestTheFloorCannotBeSwitchedOff/the_member_terms_switched_off/file TestTheFloorCannotBeSwitchedOff/the_member_terms_switched_off/variable TestTheFloorCannotBeSwitchedOff/the_suitability_attestation_switched_off/console TestTheFloorCannotBeSwitchedOff/the_suitability_attestation_switched_off/file TestTheFloorCannotBeSwitchedOff/the_suitability_attestation_switched_off/variable TestFloorItemsAreNotControls TestTheFloorJobNamesEveryRow`,
	},
	"protocol": {
		`go build -o "$RUNNER_TEMP/protocolcheck" ./cmd/protocolcheck`,
		`"$RUNNER_TEMP/protocolcheck" ..`,
		"- run: python3 -I ../voice/voice_v1.py",
	},
	"voice": {
		"- run: docker build --target cpu -t voice:cpu ../voice",
		"- run: python3 -I ../voice/check/smoke.py voice:cpu",
	},
	"web": {
		"package-manager-cache: false",
		"- run: npm ci",
		"- run: npm run check",
		"- run: npm run build",
		"- run: ../ci/copy-web.sh",
		`- run: git status --porcelain --untracked-files=all --ignored -- ../server/transport/web/static > "$RUNNER_TEMP/web-status"`,
		`- run: if [ -s "$RUNNER_TEMP/web-status" ]; then cat "$RUNNER_TEMP/web-status"; exit 1; fi`,
	},
	"deploy": {
		"- run: go vet -tags egressplant ./cmd/instance",
		"- run: go run ./cmd/deploysmoke run ..",
	},
	gateJobKey: {
		`identity="$(../ci/build-identity.sh git)"`,
		`go build -o "$RUNNER_TEMP/requiredchecks" ./cmd/requiredchecks`,
		`"$RUNNER_TEMP/requiredchecks" -commit "$GITHUB_SHA" -build-identity "$identity" -report "$RUNNER_TEMP/report.json" -output "$GITHUB_OUTPUT" ../ci/required-checks.tsv`,
	},
}

func TestEveryJobRunsItsCheck(t *testing.T) {
	keys, bodies := workflowJobs(t)
	for _, job := range keys {
		lines, ok := checkingLines[job]
		if !ok {
			t.Errorf("the %s job has no pinned checking line; add its lines to checkingLines", job)
			continue
		}
		for _, want := range lines {
			if !holdsTrimmedLine(bodies[job], want) {
				t.Errorf("the %s job does not hold the line %q", job, want)
			}
		}
	}
}

// timeouts are each job's timeout-minutes: a hung build reports failure instead of
// holding a runner for six hours (code review of 30 September 2026, ruling 3).
var timeouts = map[string]string{
	"format": "20", "vet": "20", "test": "20", "seams": "20", "denyscan": "20",
	"ios": "45", "android": "45", "boundary": "10", "schema": "10", "isolation": "10", "pack": "10", "floor": "10", "protocol": "10", "voice": "30", "web": "10", "deploy": "20", gateJobKey: "10",
}

// skipWords are what would let a part of the pack test go unrun and pass.
var skipWords = []string{"-skip", "-short", "GOFLAGS"}

// topLevelEnv is a workflow's top-level env, in either form: the lines of a block, or the
// one line of a flow mapping.
func topLevelEnv(lines []string) []string {
	var out []string
	for i, l := range lines {
		if !strings.HasPrefix(l, "env:") {
			continue
		}
		out = append(out, l)
		for _, next := range lines[i+1:] {
			if !strings.HasPrefix(next, " ") {
				break
			}
			out = append(out, next)
		}
	}
	return out
}

// skipping lists the lines that hold a skip word.
func skipping(lines []string) []string {
	var out []string
	for _, l := range lines {
		for _, w := range skipWords {
			if strings.Contains(l, w) {
				out = append(out, strings.TrimSpace(l))
				break
			}
		}
	}
	return out
}

// TestThePackJobSkipsNothing refuses a skip flag, short mode or GOFLAGS anywhere in the
// pack job, the floor job or a workflow-level env. testran is the real guard; this is the second.
func TestThePackJobSkipsNothing(t *testing.T) {
	_, bodies := workflowJobs(t)
	for _, job := range []string{"pack", "floor"} {
		body := bodies[job]
		if len(body) == 0 {
			t.Fatalf("the %s job's body is empty: the check read nothing", job)
		}
		for _, l := range skipping(append(append([]string(nil), body...), topLevelEnv(codeLines(t))...)) {
			t.Errorf("the %s job reads %q: a skipped part of its test would pass", job, l)
		}
	}

	// Controls: each form of a workflow-level env is read, and each word is seen. The
	// workflow has no top-level env today, so without these that limb proves nothing.
	for label, lines := range map[string][]string{
		"a block":        {"name: CI", "env:", "  GOFLAGS: -short", "jobs:", "  pack:"},
		"a flow mapping": {"name: CI", "env: {GOFLAGS: -short}", "jobs:"},
	} {
		if got := skipping(topLevelEnv(lines)); len(got) != 1 {
			t.Errorf("control %s: the planted env was read as %q, want one line", label, got)
		}
	}
	if got := skipping(topLevelEnv([]string{"jobs:", "  pack:", "    env:", "      GOFLAGS: -short"})); len(got) != 0 {
		t.Errorf("control: a job-level env was read as the workflow's: %q", got)
	}
	for _, w := range skipWords {
		if len(skipping([]string{"          go test " + w + " ./..."})) != 1 {
			t.Errorf("control: %s was not seen", w)
		}
	}
}

func TestEveryJobHasATimeout(t *testing.T) {
	keys, bodies := workflowJobs(t)
	for _, job := range keys {
		want, ok := timeouts[job]
		if !ok {
			t.Errorf("the %s job has no timeout in timeouts; add one", job)
			continue
		}
		if !holdsLine(bodies[job], "    timeout-minutes: "+want) {
			t.Errorf("the %s job does not hold `timeout-minutes: %s`", job, want)
		}
	}
}

// TestTheDefaultBranchRunIsNeverCancelled pins the concurrency block: a default-branch
// push's run is grouped by its own sha, so no later push cancels it (decision 9). Under
// a group of the ref, a second push to main would cancel the first run, which then posts
// nothing.
func TestTheDefaultBranchRunIsNeverCancelled(t *testing.T) {
	got, ok := block(codeLines(t), "concurrency:")
	want := "concurrency:\n" +
		"  group: ci-${{ (github.event_name == 'push' && !github.event.deleted && github.event.ref == format('refs/heads/{0}', github.event.repository.default_branch)) && github.sha || (github.event.deleted && format('deleted-{0}', github.event.ref) || github.ref) }}\n" +
		"  cancel-in-progress: true"
	if !ok || strings.Join(got, "\n") != want {
		t.Errorf("the concurrency block is\n%s\nwant exactly\n%s", strings.Join(got, "\n"), want)
	}
}

// setDifference names what is in a and not in b.
func setDifference(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func TestEveryJobIsARequiredCheck(t *testing.T) {
	keys, bodies := workflowJobs(t)
	jobs := map[string]bool{}
	for _, k := range keys {
		if k != gateJobKey {
			jobs[k] = true
		}
	}

	needs := map[string]bool{}
	found := false
	for _, l := range bodies[gateJobKey] {
		if list, ok := strings.CutPrefix(l, "    needs: ["); ok && strings.HasSuffix(list, "]") {
			found = true
			for _, n := range strings.Split(strings.TrimSuffix(list, "]"), ",") {
				needs[strings.TrimSpace(n)] = true
			}
		}
	}
	if !found {
		t.Fatal("the build gate has no needs: [..] line")
	}

	rows, err := load(filepath.FromSlash(checksPath))
	if err != nil {
		t.Fatalf("the required-checks file does not load: %v", err)
	}
	listed := map[string]bool{}
	for _, r := range rows {
		listed[r.job] = true
	}

	for _, c := range []struct {
		a, b         map[string]bool
		aName, bName string
	}{
		{jobs, needs, "a job in the workflow", "in the build gate's needs"},
		{needs, jobs, "a job in the build gate's needs", "defined in the workflow"},
		{jobs, listed, "a job in the workflow", "a row of ci/required-checks.tsv"},
		{listed, jobs, "a row of ci/required-checks.tsv", "a job in the workflow"},
	} {
		for _, name := range setDifference(c.a, c.b) {
			t.Errorf("%s is %s and not %s", name, c.aName, c.bName)
		}
	}
}

func TestTheStatusIsPostedOnceFromTheDefaultBranch(t *testing.T) {
	lines := codeLines(t)
	text := code(t)
	keys, bodies := workflowJobs(t)
	permissionsKey := regexp.MustCompile(`^\s*permissions\s*:`)

	for _, job := range keys {
		if job == gateJobKey {
			continue
		}
		for _, l := range bodies[job] {
			if permissionsKey.MatchString(l) {
				t.Errorf("the %s job declares %q; only the build gate may set permissions", job, strings.TrimSpace(l))
			}
		}
	}

	top, ok := block(lines, "permissions:")
	if !ok || strings.Join(top, "\n") != "permissions:\n  contents: read" {
		t.Errorf("the workflow's permissions are %q, want exactly contents: read", strings.Join(top, "\n"))
	}
	gate, ok := block(bodies[gateJobKey], "    permissions:")
	if !ok || strings.Join(gate, "\n") != "    permissions:\n      contents: write\n      statuses: write" {
		t.Errorf("the build gate's permissions are %q, want exactly contents: write, for the report, and statuses: write", strings.Join(gate, "\n"))
	}
	if strings.Contains(text, "write-all") {
		t.Error("the workflow holds write-all")
	}

	if n := strings.Count(text, "/statuses/"); n != 1 {
		t.Errorf("/statuses/ appears %d times; the status is posted from one step", n)
	}
	posting := 0
	for _, step := range steps(bodies[gateJobKey]) {
		joined := strings.Join(step, "\n")
		if strings.Contains(joined, "actions/checkout@") && !holdsTrimmedLine(step, "persist-credentials: false") {
			t.Error("the build gate's checkout keeps the job's token (persist-credentials: false is missing)")
		}
		if !strings.Contains(joined, "/statuses/") {
			continue
		}
		posting++
		if !holdsLine(step, postIf) {
			t.Errorf("the posting step's condition is not exactly\n%s\nit must post only on a push to the default branch, read from the event, and never in a cancelled run", postIf)
		}
		for _, want := range []string{
			`-f state="$STATE" \`,
			`-f context=conformance \`,
			"for attempt in 1 2 3; do",
		} {
			if !holdsTrimmedLine(step, want) {
				t.Errorf("the posting step does not hold the line %q", want)
			}
		}
		if !strings.Contains(joined, "gh api --silent --method POST") {
			t.Error("the posting step prints the API's response, or does not post")
		}
		if !holdsLine(step, postState) {
			t.Errorf("the posting step's STATE is not exactly\n%s", postState)
		}
		if !holdsLine(step, postDesc) {
			t.Errorf("the posting step's DESCRIPTION is not exactly\n%s", postDesc)
		}
	}
	if posting != 1 {
		t.Errorf("%d build gate steps post a status, want exactly one", posting)
	}
}

// stepID is the id a step's lines give it, or "".
func stepID(step []string) string {
	for _, l := range step {
		if id, ok := strings.CutPrefix(l, "        id: "); ok {
			return id
		}
	}
	return ""
}

// gateStep returns the build gate's step with the id given, and its place in the job.
func gateStep(t *testing.T, id string) (int, []string) {
	t.Helper()
	at, found := -1, []string(nil)
	for i, step := range steps(jobBody(t, gateJobKey)) {
		if stepID(step) != id {
			continue
		}
		if at >= 0 {
			t.Fatalf("two of the build gate's steps have the id %q", id)
		}
		at, found = i, step
	}
	if at < 0 {
		t.Fatalf("no step of the build gate has the id %q", id)
	}
	return at, found
}

// stepScript takes a step's `run: |` block out of the workflow file as GitHub reads it:
// the raw lines, comments and blank lines kept, less the block's own indent.
func stepScript(t *testing.T, id string) string {
	t.Helper()
	lines := strings.Split(rawWorkflow(t), "\n")
	at := -1
	for i, l := range lines {
		if l == "        id: "+id {
			if at >= 0 {
				t.Fatalf("two steps have the id %q", id)
			}
			at = i
		}
	}
	if at < 0 {
		t.Fatalf("no step has the id %q", id)
	}
	const indent = "          "
	var out []string
	in := false
	for _, l := range lines[at+1:] {
		switch {
		case !in:
			if strings.HasPrefix(l, "      - ") {
				t.Fatalf("the step %q has no `run: |` block", id)
			}
			in = l == "        run: |"
			continue
		case l == "":
			out = append(out, "")
			continue
		case strings.HasPrefix(l, indent):
			out = append(out, l[len(indent):])
			continue
		}
		break
	}
	return strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

// guardEnv is the guard step's env: block, whole: what the event hands the script.
const guardEnv = `        env:
          EVENT: ${{ github.event_name }}
          ACTOR: ${{ github.actor }}
          SENDER_TYPE: ${{ github.event.sender.type }}
          DELETED: ${{ github.event.deleted }}
          CREATED: ${{ github.event.created }}
          FORCED: ${{ github.event.forced }}
          DEFAULT_BRANCH: ${{ github.event.repository.default_branch }}
          BEFORE: ${{ github.event.before }}
          AFTER: ${{ github.event.after }}`

// TestTheGuardComesFirst: the content-only guard runs straight after the build gate's
// checkout, so nothing from a tree it refuses runs beside the job's write token (AD-13),
// and nothing can skip it or make it advisory.
func TestTheGuardComesFirst(t *testing.T) {
	gate := steps(jobBody(t, gateJobKey))
	if !strings.Contains(gate[0][0], "uses: actions/checkout@") {
		t.Errorf("the build gate's first step is %q, want the checkout", strings.TrimSpace(gate[0][0]))
	}
	for _, want := range []string{"          fetch-depth: 0", "          persist-credentials: false"} {
		if !holdsLine(gate[0], want) {
			t.Errorf("the build gate's checkout does not hold %q", strings.TrimSpace(want))
		}
	}
	at, guard := gateStep(t, "guard")
	if at != 1 {
		t.Errorf("the guard is the build gate's step %d, want its second, straight after the checkout", at+1)
	}
	for _, l := range guard {
		if strings.HasPrefix(l, "        if:") || strings.HasPrefix(l, "        continue-on-error:") || strings.HasPrefix(l, "        shell:") {
			t.Errorf("the guard step holds %q: it may be neither skipped nor advisory, and runs in the default shell", strings.TrimSpace(l))
		}
	}
	if !holdsLine(guard, "        working-directory: .") {
		t.Error("the guard does not run from the repository's root")
	}
	if env, ok := block(guard, "        env:"); !ok || strings.Join(env, "\n") != guardEnv {
		t.Errorf("the guard's env is\n%s\nwant exactly\n%s", strings.Join(env, "\n"), guardEnv)
	}
	if script := stepScript(t, "guard"); strings.Contains(script, "${{") {
		t.Error("the guard's script holds an expression: a value from the event would be read as code")
	}
}

// TestTheTokenIsNamedInTwoSteps: the run's token goes to the report step and the post
// step, and no step that builds or runs the tree's own code is given it by name.
func TestTheTokenIsNamedInTwoSteps(t *testing.T) {
	text := code(t)
	if n := len(regexp.MustCompile(`github\s*\.\s*token|github\s*\[|GITHUB_TOKEN`).FindAllString(text, -1)); n != 2 {
		t.Errorf("the workflow names the run's token %d times, want twice", n)
	}
	const line = "          GH_TOKEN: ${{ github.token }}"
	if n := strings.Count(text, "GH_TOKEN:"); n != 2 {
		t.Errorf("GH_TOKEN is set %d times, want twice", n)
	}
	holding := 0
	for _, step := range steps(jobBody(t, gateJobKey)) {
		if !holdsLine(step, line) {
			continue
		}
		holding++
		if stepID(step) != "report" && !strings.Contains(strings.Join(step, "\n"), "/statuses/") {
			t.Errorf("the step %q is given the token; only the report step and the post step are", strings.TrimSpace(step[0]))
		}
	}
	if holding != 2 {
		t.Errorf("%d of the build gate's steps hold %q, want two", holding, strings.TrimSpace(line))
	}
}

// forcedPush is a push that can discard what the branch holds: a force flag, or a refspec
// that opens with a plus sign.
var forcedPush = regexp.MustCompile(`git push\b.*(\s--force|\s-[a-z]*f\b|\s--mirror|\s--delete|\s"?\+)`)

// TestTheReportIsCommittedBeforeTheStatus: the report step sits between the verdict and
// the post step, under the post step's own condition, and adds to its one branch.
func TestTheReportIsCommittedBeforeTheStatus(t *testing.T) {
	verdict, _ := gateStep(t, "verdict")
	at, step := gateStep(t, "report")
	posting := -1
	for i, s := range steps(jobBody(t, gateJobKey)) {
		if strings.Contains(strings.Join(s, "\n"), "/statuses/") {
			posting = i
		}
	}
	if !(verdict < at && at < posting) {
		t.Errorf("the verdict, the report and the post are steps %d, %d and %d; the report comes between the two", verdict+1, at+1, posting+1)
	}
	if !holdsLine(step, postIf) {
		t.Errorf("the report step's condition is not the post step's:\n%s", postIf)
	}
	if !holdsLine(step, "        working-directory: .") {
		t.Error("the report step does not run from the repository's root")
	}
	script := stepScript(t, "report")
	if n := strings.Count(script, reportBranch); n != 1 {
		t.Errorf("the report step names %s %d times, want once", reportBranch, n)
	}
	if n := strings.Count(code(t), "refs/heads/conformance-reports"); n != 1 {
		t.Errorf("the workflow names the reports' branch %d times outside its comments and names, want once", n)
	}
	if n := strings.Count(script, "git push"); n != 1 {
		t.Errorf("the report step pushes in %d places, want one", n)
	}
	for _, l := range strings.Split(script, "\n") {
		if forcedPush.MatchString(l) {
			t.Errorf("the report step forces its push: %q", strings.TrimSpace(l))
		}
	}
	if strings.Contains(script, "${{") {
		t.Error("the report step's script holds an expression")
	}
	// Controls: each way of forcing a push is seen, and a plain one is not.
	for _, l := range []string{`git push --force "$remote" "$c:$b"`, `git push -f "$remote" "$c:$b"`, `git push -qf "$remote" x`, `git push --force-with-lease "$remote" x`, `git push "$remote" "+$c:$b"`, `git push "$remote" +x:y`} {
		if !forcedPush.MatchString(l) {
			t.Errorf("control: %q was not seen as forced", l)
		}
	}
	if forcedPush.MatchString(`git push --quiet "$remote" "$commit:$branch"`) {
		t.Error("control: a plain push was seen as forced")
	}
}

// fixedSentences are the quoted sentences of the post step's DESCRIPTION: what the status
// says when it does not carry the verdict's own description.
func fixedSentences(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, l := range jobBody(t, gateJobKey) {
		if !strings.HasPrefix(l, "          DESCRIPTION: ") {
			continue
		}
		for _, m := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(l, -1) {
			if m[1] != "success" {
				out = append(out, m[1])
			}
		}
	}
	return out
}

func TestTheBuildGateIsNamedPerEvent(t *testing.T) {
	if !holdsLine(jobBody(t, gateJobKey), gateName) {
		t.Errorf("the build gate's name is not exactly\n%s\nbranch protection requires the pull request's `build gate` check", gateName)
	}
}

// secretExpression is a ${{ … }} expression that names secrets or vars.
var secretExpression = regexp.MustCompile(`\$\{\{(?:[^}]|\}[^}])*?\b(?:secrets|vars)\b`)

func TestTheWorkflowNamesNoSecret(t *testing.T) {
	raw := rawWorkflow(t)
	for _, m := range secretExpression.FindAllString(raw, -1) {
		t.Errorf("an expression names a secret or a variable: %q (FR-90; none is read until Epic 12)", m)
	}
	secretsKey := regexp.MustCompile(`(?m)^\s*secrets\s*:`)
	for _, m := range secretsKey.FindAllString(code(t), -1) {
		t.Errorf("a job passes secrets: %q", strings.TrimSpace(m))
	}
}

var (
	usesLine   = regexp.MustCompile(`^\s*(?:- )?uses:\s*(\S+)`)
	pinnedUses = regexp.MustCompile(`^[a-z0-9-]+/[a-z0-9._/-]+@[0-9a-f]{40}$`)
)

func TestEveryActionIsPinnedToACommit(t *testing.T) {
	n := 0
	for _, l := range codeLines(t) {
		m := usesLine.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		n++
		if !pinnedUses.MatchString(m[1]) {
			t.Errorf("%q is not pinned to a full commit sha", strings.TrimSpace(l))
		}
	}
	if n == 0 {
		t.Fatal("no uses: line found; the parse has failed")
	}
}

func TestTheDatabaseFlagIsSet(t *testing.T) {
	body := strings.Join(jobBody(t, "test"), "\n")
	for _, want := range []string{"INSTANCE_REQUIRE_DB: '1'", "DATABASE_URL: postgres://"} {
		if !strings.Contains(body, want) {
			t.Errorf("the test job does not hold %q: a database test could skip", want)
		}
	}
	if !strings.Contains(body, "INSTANCE_REQUIRE_PASSWORD_AUTH: '1'") {
		t.Error("the test job does not set INSTANCE_REQUIRE_PASSWORD_AUTH: a password test could skip")
	}
}

// historyStepLines are the lines a history step holds: the exclusion's four branches,
// and the env block they read, pinned so that `BEFORE: ${{ github.sha }}` could not
// make every push to main an empty range with a resolved exclusion (code review of 7
// October 2026).
var historyStepLines = []string{
	"if: ${{ !cancelled() }}",
	"EVENT: ${{ github.event_name }}",
	"EVENT_REF: ${{ github.event.ref }}",
	"DELETED: ${{ github.event.deleted }}",
	"DEFAULT_BRANCH: ${{ github.event.repository.default_branch }}",
	"BEFORE: ${{ github.event.before }}",
	"BASE_REF: ${{ github.base_ref }}",
	`if [ "$EVENT" = pull_request ]; then exclude="origin/$BASE_REF"`,
	`elif [ "$DELETED" = true ]; then exclude="origin/$DEFAULT_BRANCH"`,
	`elif [ "$EVENT_REF" = "refs/heads/$DEFAULT_BRANCH" ]; then exclude="$BEFORE"`,
	`else exclude="origin/$DEFAULT_BRANCH"; fi`,
}

// historyStep returns the one step of the job whose run holds the history line, and
// fails unless exactly one does. The `if:` must sit in that step, not in the tip scan's.
func historyStep(t *testing.T, job, historyLine string) []string {
	t.Helper()
	var found [][]string
	for _, step := range steps(jobBody(t, job)) {
		if holdsTrimmedLine(step, historyLine) {
			found = append(found, step)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the %s job holds the history line in %d steps, want 1", job, len(found))
	}
	return found[0]
}

func TestTheHistoryScanReadsThePushsCommits(t *testing.T) {
	body := jobBody(t, "denyscan")
	if !holdsTrimmedLine(body, "fetch-depth: 0") {
		t.Error("the denyscan job does not check out the whole history")
	}
	step := historyStep(t, "denyscan", `"$RUNNER_TEMP/denyscan" -history HEAD -exclude "$exclude" ..`)
	for _, want := range historyStepLines {
		if !holdsTrimmedLine(step, want) {
			t.Errorf("the denyscan job's history step does not hold the line %q", want)
		}
	}
	for _, other := range steps(body) {
		if !holdsTrimmedLine(other, `"$RUNNER_TEMP/denyscan" -history HEAD -exclude "$exclude" ..`) && holdsTrimmedLine(other, "if: ${{ !cancelled() }}") {
			t.Error("a denyscan step other than the history step carries the if:")
		}
	}
}

// TestTheBoundaryHistoryScanReadsThePushsCommits (Story 2.10, decision 4): the boundary
// job takes the whole history and runs the history step with denyscan's exclusion.
func TestTheBoundaryHistoryScanReadsThePushsCommits(t *testing.T) {
	body := jobBody(t, "boundary")
	if !holdsTrimmedLine(body, "fetch-depth: 0") {
		t.Error("the boundary job does not check out the whole history")
	}
	const historyLine = `"$RUNNER_TEMP/boundary" -history HEAD -exclude "$exclude" ..`
	step := historyStep(t, "boundary", historyLine)
	for _, want := range append([]string{`go build -o "$RUNNER_TEMP/boundary" ./cmd/boundary`}, historyStepLines...) {
		if !holdsTrimmedLine(step, want) {
			t.Errorf("the boundary job's history step does not hold the line %q", want)
		}
	}
	for _, other := range steps(body) {
		if !holdsTrimmedLine(other, historyLine) && holdsTrimmedLine(other, "if: ${{ !cancelled() }}") {
			t.Error("a boundary step other than the history step carries the if:")
		}
	}
}

func TestTheWrapperIsValidated(t *testing.T) {
	validation, gradlew := -1, -1
	for i, l := range jobBody(t, "android") {
		if validation < 0 && strings.Contains(l, "uses: gradle/actions/wrapper-validation@") {
			validation = i
		}
		if gradlew < 0 && strings.Contains(l, "./gradlew") {
			gradlew = i
		}
	}
	if validation < 0 || gradlew < 0 || validation > gradlew {
		t.Errorf("the android job does not validate the Gradle wrapper before it runs it (validation at %d, ./gradlew at %d)", validation, gradlew)
	}
	if strings.Contains(rawWorkflow(t), "setup-gradle") {
		t.Error("the workflow names setup-gradle, whose caching carries terms the owner has not accepted")
	}
}

func TestTheIOSSuitesRunSerially(t *testing.T) {
	if !strings.Contains(strings.Join(jobBody(t, "ios"), "\n"), "-parallel-testing-enabled NO") {
		t.Error("the iOS suites no longer run serially (ios/MentorTests/FixtureContent.swift depends on it)")
	}
}

func TestTheBuildGateRunsTheVerdict(t *testing.T) {
	body := strings.Join(jobBody(t, gateJobKey), "\n")
	for _, want := range []string{"NEEDS_JSON: ${{ toJSON(needs) }}", "../ci/required-checks.tsv"} {
		if !strings.Contains(body, want) {
			t.Errorf("the build gate does not hold %q", want)
		}
	}
}

// TestTheParsersSeeTheWorkflow guards the helpers above: a parse that found nothing would
// pass every absence check.
func TestTheParsersSeeTheWorkflow(t *testing.T) {
	keys, bodies := workflowJobs(t)
	if got := fmt.Sprint(keys); !strings.Contains(got, "format vet test seams denyscan ios android") || !strings.HasSuffix(got, " build-gate]") {
		t.Errorf("the jobs parsed are %s", got)
	}
	if n := len(steps(bodies[gateJobKey])); n < 6 {
		t.Errorf("the build gate parsed into %d steps; it has at least 6", n)
	}
	for _, job := range keys {
		if len(bodies[job]) < 5 {
			t.Errorf("the %s job parsed into %d lines; the parse has failed", job, len(bodies[job]))
		}
	}
}

// postgresImage is the one Postgres image CI runs: the version every deploy runs, pinned by
// digest, so the schema and isolation gates and the deploy check all read the same server.
const postgresImage = "postgres:18.6-trixie@sha256:6737476511d43c91c7cee9aa027b5d30458b7ed0f3af663ff8715c14ce4355b6"

func TestEveryPostgresImageIsPinned(t *testing.T) {
	images := 0
	for _, l := range codeLines(t) {
		trimmed := strings.TrimSpace(l)
		if !strings.HasPrefix(trimmed, "image:") {
			continue
		}
		images++
		if got := strings.TrimSpace(strings.TrimPrefix(trimmed, "image:")); got != postgresImage {
			t.Errorf("the workflow runs the image %q, want %q", got, postgresImage)
		}
	}
	if images != 4 {
		t.Errorf("the workflow names %d images, want the four jobs' Postgres services", images)
	}
	source, err := os.ReadFile(filepath.FromSlash("../deploysmoke/pins.go"))
	if err != nil {
		t.Fatalf("the deploy check's pins must be readable: %v", err)
	}
	if !strings.Contains(string(source), `postgresImage = "`+postgresImage+`"`) {
		t.Errorf("the deploy check does not run %q", postgresImage)
	}
}
