package main

import (
	"errors"
	"regexp"
)

// buildIdentity names the code this binary was built from: the SHA-256 that
// ci/build-identity.sh prints over every tracked file outside content/ (AD-13). The
// Dockerfile's linker flag, -X main.buildIdentity, is the one thing that sets it: no flag,
// no argument and no configuration variable can. A plain `go build` leaves it empty. The
// linker drops the flag without a word when nothing reads the variable, so it must be read
// on the way to the "starting" line, where the deploy check reads it back.
var buildIdentity string

// noIdentity is what a build that carries no identity logs. It equals no identity, so it
// can match no conformance report.
const noIdentity = "none"

var identityForm = regexp.MustCompile(`^[0-9a-f]{64}$`)

// errIdentity is an identity the linker set to something that is not one: a broken build.
var errIdentity = errors.New("instance: the build identity is not 64 lowercase hexadecimal characters")

// checkedIdentity returns the identity as it is logged and compared: the value itself, or
// "none" when the build carries none. Anything else is refused rather than read as none.
func checkedIdentity(value string) (string, error) {
	if value == "" {
		return noIdentity, nil
	}
	if !identityForm.MatchString(value) {
		return "", errIdentity
	}
	return value, nil
}
