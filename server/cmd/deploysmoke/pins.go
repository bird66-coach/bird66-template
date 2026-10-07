package main

import (
	"fmt"
	"regexp"
	"strings"
)

// The images the check runs, each pinned by digest. runtimeImage is also the Dockerfile's
// runtime base: the recorder, the probe and the counters run on the same reference.
const (
	postgresImage = "postgres:18.6-trixie@sha256:6737476511d43c91c7cee9aa027b5d30458b7ed0f3af663ff8715c14ce4355b6"
	runtimeImage  = "gcr.io/distroless/static-debian13:nonroot@sha256:e2e927ec666bae08560abb3c55d0659eceabb657f56b6782ab500a9fc7f555e3"
)

var (
	pinned = regexp.MustCompile(`@sha256:[0-9a-f]{64}$`)
	// A cache mount, whatever the order of its options and however type is quoted.
	cacheMount = regexp.MustCompile(`(?i)--mount=\S*\btype="?cache`)
)

// dockerfileProblems lists what the Dockerfile may not hold: a FROM without a digest, a
// cache mount (whose id a new platform service could not name), or an ENTRYPOINT (which a
// platform's start command would not replace whole). A FROM naming an earlier stage is
// pinned by that stage's base. It also returns the last FROM's image, the runtime base.
func dockerfileProblems(dockerfile string) (runtime string, problems []string) {
	froms := 0
	stages := map[string]bool{}
	for n, raw := range strings.Split(dockerfile, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		switch strings.ToUpper(fields[0]) {
		case "FROM":
			froms++
			image := ""
			for k, f := range fields[1:] {
				if strings.EqualFold(f, "as") && k+2 < len(fields) {
					stages[fields[k+2]] = true
				}
				if image == "" && !strings.HasPrefix(f, "--") {
					image = f
				}
			}
			if stages[image] {
				break
			}
			if !pinned.MatchString(image) {
				problems = append(problems, fmt.Sprintf("line %d: FROM %s is not pinned by digest", n+1, image))
			}
			runtime = image
		case "ENTRYPOINT":
			problems = append(problems, fmt.Sprintf("line %d: an ENTRYPOINT", n+1))
		}
		if cacheMount.MatchString(line) {
			problems = append(problems, fmt.Sprintf("line %d: a cache mount", n+1))
		}
	}
	if froms == 0 {
		problems = append(problems, "no FROM")
	}
	return runtime, problems
}
