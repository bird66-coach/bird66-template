package app

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"unicode"

	"mentor.example/server/core"
	"mentor.example/server/infra/github"
)

// The judgement of a commit (AD-13; FR-57): whether the repository's own CI passed that
// exact commit with the build that is running, and whether the commit holds that exact
// snapshot. It only reads. What is missing, late, unclear or somebody else's is never a
// pass: it is waited for.

// judgement is what a judgement comes to.
type judgement uint8

const (
	waits judgement = iota
	passes
	fails
)

// Why a revision waits or failed, where GitHub's own sentence does not say.
const (
	reasonNoStatus      = "no_status"
	reasonNotCI         = "status_not_ci"
	reasonPending       = "status_pending"
	reasonOtherBuild    = "other_build"
	reasonReportMissing = "report_missing"
	reasonReportDiffers = "report_differs"
	reasonCommitDiffers = "commit_differs"
	reasonChecksFailed  = "checks_failed"
	reasonTagRefused    = "tag_refused"
	reasonNotRead       = "not_read"
)

// verdict is one judgement: the outcome, the word of why, GitHub's own sentence where the
// checks failed, and whether what failed was only that a check was skipped.
type verdict struct {
	outcome judgement
	reason  string
	detail  string
	skipped bool
}

const (
	// statusContext and statusCreator are the one status that counts: the workflow's last
	// job posts it, as GitHub Actions (Story 3.3).
	statusContext = "conformance"
	statusCreator = "github-actions[bot]"

	reportSchema = 1
	// maxDetail is the longest description GitHub takes for a status.
	maxDetail = 140
)

var (
	buildForm   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	buildSuffix = regexp.MustCompile(`; build ([0-9a-f]{64})$`)
)

// buildNamed is the build identity at the end of a status's description, empty when it
// names none.
func buildNamed(description string) string {
	if m := buildSuffix.FindStringSubmatch(description); m != nil {
		return m[1]
	}
	return ""
}

// detailOf is a description as the console shows it: without the identity at its end,
// without control characters, and no longer than GitHub's own bound.
func detailOf(description string) string {
	text := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, buildSuffix.ReplaceAllString(description, ""))
	if runes := []rune(text); len(runes) > maxDetail {
		text = string(runes[:maxDetail])
	}
	return text
}

// stateOf reads the newest conformance status. One that GitHub Actions did not post says
// nothing, whatever it says, and hides nothing older: nobody looks past it.
func stateOf(s github.Status) judgement {
	if s.Creator.Login != statusCreator || s.Creator.Type != "Bot" {
		return waits
	}
	switch s.State {
	case "success":
		return passes
	case "failure", "error":
		return fails
	}
	return waits
}

// report is what the instance reads of a commit's conformance report. A later story adds
// keys to it, and they are let by.
type report struct {
	Schema        int    `json:"schema"`
	Commit        string `json:"commit"`
	BuildIdentity string `json:"build_identity"`
	State         string `json:"state"`
	Checks        []struct {
		Result string `json:"result"`
	} `json:"checks"`
}

// onlySkipped reports whether a check was skipped and nothing else went wrong.
func (r report) onlySkipped() bool {
	skipped := false
	for _, c := range r.Checks {
		switch c.Result {
		case "skipped":
			skipped = true
		case "success":
		default:
			return false
		}
	}
	return skipped
}

// judge says whether a commit is evidence for a snapshot. An error is GitHub's, and is no
// judgement.
func (p *Publisher) judge(ctx context.Context, commit github.Commit, snap core.Snapshot, manifest []byte) (verdict, error) {
	wait := func(reason string) (verdict, error) { return verdict{outcome: waits, reason: reason}, nil }

	s, found, err := p.GitHub.NewestStatus(ctx, commit.SHA, statusContext)
	if err != nil {
		return verdict{}, err
	}
	if !found {
		return wait(reasonNoStatus)
	}
	switch stateOf(s) {
	case waits:
		if s.Creator.Login != statusCreator || s.Creator.Type != "Bot" {
			return wait(reasonNotCI)
		}
		return wait(reasonPending)
	case fails:
		v := verdict{outcome: fails, reason: reasonChecksFailed, detail: detailOf(s.Description)}
		r, ok, err := p.report(ctx, commit.SHA)
		if err != nil {
			return verdict{}, err
		}
		v.skipped = ok && r.Commit == commit.SHA && r.onlySkipped()
		return v, nil
	}

	// The status is the one thing of the two that the App itself could not have written, so
	// the identity in it is the one trusted, and the report is held to it.
	if !identityOf(p.Build) || buildNamed(s.Description) != p.Build {
		return wait(reasonOtherBuild)
	}
	r, ok, err := p.report(ctx, commit.SHA)
	switch {
	case err != nil:
		return verdict{}, err
	case !ok:
		return wait(reasonReportMissing)
	case r.Schema != reportSchema || r.Commit != commit.SHA || r.BuildIdentity != p.Build || r.State != "success":
		return wait(reasonReportDiffers)
	}

	same, err := p.carries(ctx, commit.Tree, snap, manifest)
	if err != nil {
		return verdict{}, err
	}
	if !same {
		return verdict{outcome: fails, reason: reasonCommitDiffers}, nil
	}
	return verdict{outcome: passes}, nil
}

// report reads a commit's report. One that is not JSON is a report that says nothing.
func (p *Publisher) report(ctx context.Context, commit string) (report, bool, error) {
	body, ok, err := p.GitHub.Report(ctx, commit)
	var r report
	if err == nil && ok && json.Unmarshal(body, &r) != nil {
		r = report{}
	}
	return r, ok, err
}

// carries reports whether a commit's content/ is exactly a snapshot: its files and its
// manifest and nothing else, each a plain file, each of the stored bytes by their SHA-256.
func (p *Publisher) carries(ctx context.Context, root string, snap core.Snapshot, manifest []byte) (bool, error) {
	top, err := p.GitHub.Tree(ctx, root, false)
	if err != nil {
		return false, err
	}
	content := ""
	for _, e := range top.Entries {
		if e.Path == contentDir && e.Type == github.TypeTree {
			content = e.SHA
		}
	}
	if content == "" {
		return false, nil
	}
	tree, err := p.GitHub.Tree(ctx, content, true)
	if err != nil {
		return false, err
	}
	want := map[string]string{core.ManifestPath: core.HashOf(manifest)}
	for _, f := range snap.Files {
		want[f.Path] = f.SHA256
	}
	files := map[string]string{}
	for _, e := range tree.Entries {
		if e.Type == github.TypeTree {
			continue
		}
		if want[e.Path] == "" || e.Type != github.TypeBlob || e.Mode != github.ModeFile {
			return false, nil
		}
		files[e.Path] = e.SHA
	}
	if tree.Truncated || len(files) != len(want) {
		return false, nil
	}
	for path, sha := range files {
		body, err := p.GitHub.Blob(ctx, sha)
		if err != nil {
			return false, err
		}
		if core.HashOf(body) != want[path] {
			return false, nil
		}
	}
	return true, nil
}
