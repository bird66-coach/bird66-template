package core

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// A whole snapshot, read back from its files and checked under one profile. A switch of the
// profile reads the head's; the check of a published snapshot is the same one.

// ErrUnknownPath is returned, wrapped, for a file at a path no kind owns. Its bytes cannot be
// checked, so the snapshot that holds it is not passed.
var ErrUnknownPath = errors.New("core: unknown content path")

func contentPath(path string) (ContentPath, error) {
	for _, p := range contentPaths {
		if p.Holds == nil && p.Path == path || p.Holds != nil && p.Holds(path) {
			return p, nil
		}
	}
	return ContentPath{}, fmt.Errorf("%w: %q", ErrUnknownPath, path)
}

// CheckSnapshot reads every file back as its path's kind and checks it under profile, in
// byte order of the paths. files is each file's bytes by its path. Every finding names its
// field. ran is the checks that ran, for the record of a snapshot that passed. An error means
// that some file could not be read or checked, and then nothing is said of the rest.
func CheckSnapshot(l *CompiledLexicon, profile Profile, files map[string][]byte) (found []Finding, ran []CheckRun, err error) {
	if err := l.compiled(); err != nil {
		return nil, nil, err // a snapshot of no text would otherwise pass with no lists
	}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		p, err := contentPath(path)
		if err != nil {
			return nil, nil, err
		}
		value, err := p.Read(p, files[path])
		if err != nil {
			return nil, nil, err
		}
		own, err := l.CheckKind(p.Kind, profile, value)
		if err != nil {
			return nil, nil, err
		}
		for _, f := range own {
			if f.Field == "" {
				f.Field = p.Field
			}
			found = append(found, f)
		}
		ran = append(ran, Passed(p.Kind, p.Checks...)...)
	}
	return found, ran, nil
}

// SnapshotProfile is the profile a snapshot's configuration names, and whether it names one.
// A profile file that does not read is an error, and never "none".
func SnapshotProfile(files map[string][]byte) (ProfileSetting, bool, error) {
	body, ok := files[PathProfile]
	if !ok {
		return ProfileSetting{}, false, nil
	}
	s, err := ParseProfile(body)
	return s, err == nil, err
}
