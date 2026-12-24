package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// The build identity (AD-13) is computed twice: by the image build, over the context it was
// sent, and by CI, over what git tracks. This check is where the two answers meet.

var identityForm = regexp.MustCompile(`^[0-9a-f]{64}$`)

// treeIdentity is the script's answer over the files git tracks in root, as CI computes it.
func treeIdentity(ctx context.Context, root string) (string, error) {
	for _, tool := range []string{"bash", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			return "", fmt.Errorf("%w: no %s on the path", errCannotRun, tool)
		}
	}
	cmd := exec.CommandContext(ctx, "bash", "ci/build-identity.sh", "git")
	cmd.Dir = root
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("the tree's build identity: %v\n%s", err, stderr.String())
	}
	id := strings.TrimSuffix(stdout.String(), "\n")
	if !identityForm.MatchString(id) {
		return "", fmt.Errorf("the tree's build identity is %q, not 64 lowercase hexadecimal characters", id)
	}
	return id, nil
}

var (
	startingLine  = regexp.MustCompile(`(?m)^.* msg=starting( .*)?$`)
	identityField = regexp.MustCompile(` build_identity=(\S*)`)
)

// loggedIdentity reads the identity an instance was built with off its own log: the one
// line whose message is "starting". A build that carries none says so, and is an error here.
func loggedIdentity(log string) (string, error) {
	lines := startingLine.FindAllString(log, -1)
	if len(lines) != 1 {
		return "", fmt.Errorf("the instance's log holds %d starting lines, want one", len(lines))
	}
	fields := identityField.FindAllStringSubmatch(lines[0], -1)
	if len(fields) != 1 {
		return "", fmt.Errorf("the instance's starting line holds %d build_identity fields, want one", len(fields))
	}
	id := fields[0][1]
	if id == "none" {
		return "", errors.New("the instance logged build_identity=none: the image was built without the linker's flag")
	}
	if !identityForm.MatchString(id) {
		return "", fmt.Errorf("the instance logged build_identity=%s, not 64 lowercase hexadecimal characters", id)
	}
	return id, nil
}

// sameIdentity holds the image's identity, read off the instance's log, to the tree's.
func sameIdentity(log, tree string) error {
	image, err := loggedIdentity(log)
	if err != nil {
		return fmt.Errorf("%v; the tree's is %s", err, tree)
	}
	if image != tree {
		return fmt.Errorf("the image's build identity is %s and the tree's is %s: the build context is not the tracked files outside content/ (compare `ci/build-identity.sh git list` with `walk list`; an untracked file that .dockerignore does not name is the usual cause)", image, tree)
	}
	return nil
}
