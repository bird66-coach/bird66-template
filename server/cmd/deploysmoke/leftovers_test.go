package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The output of a build without BuildKit: two stages, one cached step, and a line in a
// step's own output that looks like the builder's.
const buildSteps = `Step 1/6 : FROM golang AS build
 ---> aaaaaaaaaaaa
Step 2/6 : WORKDIR /src
 ---> Using cache
 ---> bbbbbbbbbbbb
Step 3/6 : RUN go build
 ---> Running in 999999999999
 ---> not an image
 ---> Removed intermediate container 999999999999
 ---> cccccccccccc
Step 4/6 : FROM scratch
 ---> dddddddddddd
Step 5/6 : COPY --from=build /out /
 ---> eeeeeeeeeeee
Step 6/6 : LABEL deploysmoke.check=t
 ---> Running in 888888888888
 ---> Removed intermediate container 888888888888
 ---> ffffffffffff
Successfully built ffffffffffff
Successfully tagged deploysmoke-t-release:latest
`

func TestMadeImagesNamesOnlyWhatTheBuildMade(t *testing.T) {
	want := []string{"cccccccccccc", "eeeeeeeeeeee", "ffffffffffff"}
	if got := madeImages(buildSteps); !slices.Equal(got, want) {
		t.Errorf("made %v, want %v: neither a base image nor a cached step's is this run's", got, want)
	}
	if got := madeImages(strings.ReplaceAll(buildSteps, "\n", "\r\n")); !slices.Equal(got, want) {
		t.Errorf("with CRLF: made %v, want %v", got, want)
	}
	if got := madeImages("#5 [build 2/9] RUN go build\n#5 DONE 1.2s\n"); len(got) != 0 {
		t.Errorf("BuildKit's output names no image left behind, and %v was read from it", got)
	}
}

// fakeDocker puts a docker on the path that writes each call to a file and runs body.
func fakeDocker(t *testing.T, body string) (calls func() []string) {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	script := "#!/bin/sh\necho \"$*\" >> '" + log + "'\n" + body + "\n"
	if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return func() []string {
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatalf("no docker call was made: %v", err)
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n")
	}
}

func TestContainersGoWithTheirVolumes(t *testing.T) {
	calls := fakeDocker(t, `if [ "$1" = ps ]; then echo c1; echo c2; fi`)
	(&check{tag: "t", out: &bytes.Buffer{}}).removeContainers(context.Background(), "k=t")
	if got := calls(); !slices.Contains(got, "rm -f -v c1 c2") {
		t.Errorf("the containers were not removed with their volumes: %q", got)
	}
}

func TestMadeImagesGoNewestFirstAndUnforced(t *testing.T) {
	// aaa is in use elsewhere, bbb is already gone, ccc goes.
	calls := fakeDocker(t, `case "$*" in "image inspect bbb"|"rmi aaa") exit 1;; esac`)
	var out bytes.Buffer
	c := &check{tag: "t", out: &out, made: []string{"aaa", "bbb", "ccc"}}
	c.removeMade(context.Background())
	want := []string{"image inspect ccc", "rmi ccc", "image inspect bbb", "image inspect aaa", "rmi aaa"}
	if got := calls(); !slices.Equal(got, want) {
		t.Errorf("docker was called with %q, want %q", got, want)
	}
	if !strings.Contains(out.String(), "left 1 image(s)") || !strings.Contains(out.String(), "aaa") {
		t.Errorf("an image left behind is not reported: %q", out.String())
	}
}
