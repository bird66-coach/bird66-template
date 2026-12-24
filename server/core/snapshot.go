package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// A whole snapshot, read back from its files and checked under one profile (AD-13; Stories
// 3.4 and 3.5). A save checks the one field it changes, and a switch of the profile reads
// the head's; before a snapshot is published, before it is served, and in CI over a
// checkout, every file of it is read back to its kind's value and checked again, by the one
// check of that kind.

// ManifestPath is where a published snapshot's manifest sits, beside the files it lists. It
// is not a stored file: it is made from the revision's row.
const ManifestPath = "manifest.json"

var (
	// ErrUnknownPath is returned, wrapped, for a file at a path no kind owns. Its bytes cannot
	// be checked, so the snapshot that holds it is not passed.
	ErrUnknownPath = errors.New("core: unknown content path")

	// ErrSnapshotFile is returned, wrapped with a path the registry holds or a fixed word,
	// when a snapshot's images do not stand together: one at the path of another format, or
	// two in one slot.
	ErrSnapshotFile = errors.New("core: a snapshot file cannot be read")

	// ErrSnapshotIntegrity is returned, wrapped with a fixed word, when a snapshot's parts do
	// not vouch for each other.
	ErrSnapshotIntegrity = errors.New("core: the snapshot does not hold together")
)

// Snapshot is one revision with the bytes of its files, by path.
type Snapshot struct {
	RevisionID  string
	ParentID    string // empty for the first revision
	ContentHash string
	Files       []SnapshotFile
	Bodies      map[string][]byte
}

// VerifySnapshot holds a snapshot's parts to each other: each file's bytes to its hash, the
// hashes to the content hash, and the manifest made from them to the identifier. It returns
// the manifest's bytes, which are what the identifier hashes.
func VerifySnapshot(s Snapshot) ([]byte, error) {
	fault := func(word string) ([]byte, error) { return nil, fmt.Errorf("%w: %s", ErrSnapshotIntegrity, word) }
	seen := map[string]bool{}
	for _, f := range s.Files {
		body, ok := s.Bodies[f.Path]
		switch {
		case f.Path == ManifestPath:
			return fault("a stored manifest")
		case seen[f.Path]:
			return fault("a path twice")
		case !ok:
			return fault("a file is missing")
		case HashOf(body) != f.SHA256:
			return fault("a file's hash")
		}
		seen[f.Path] = true
	}
	if len(s.Bodies) != len(s.Files) {
		return fault("a file no list names")
	}
	if hash, err := ContentHash(s.Files); err != nil || hash != s.ContentHash {
		return fault("the content hash")
	}
	m, err := Manifest(s.ParentID, s.Files)
	if err != nil || HashOf(m) != s.RevisionID {
		return fault("the identifier")
	}
	return m, nil
}

// ParseManifest reads a published manifest: the parent it names and the files it lists. It
// takes the canonical bytes and no others, so a manifest it accepts is one VerifySnapshot
// would make again.
func ParseManifest(body []byte) (parent string, files []SnapshotFile, err error) {
	fault := fmt.Errorf("%w: %s", ErrSnapshotIntegrity, ManifestPath)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var m manifest
	if err := dec.Decode(&m); err != nil || m.ManifestVersion != manifestVersion {
		return "", nil, fault
	}
	again, err := Manifest(m.Parent, m.Files)
	if err != nil || !bytes.Equal(again, body) {
		return "", nil, fault
	}
	return m.Parent, m.Files, nil
}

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
//
// An image is at the path of the format its bytes are in, or it would be served as another
// type than it is; and a slot holds one image.
//
// Whether the operator's own copy may hold the words of the approval list is read from the
// snapshot's own options, so a publish, a start and CI agree with the save that stored it.
func CheckSnapshot(l *CompiledLexicon, profile Profile, files map[string][]byte) (found []Finding, ran []CheckRun, err error) {
	if err := l.compiled(); err != nil {
		return nil, nil, err // a snapshot of no text would otherwise pass with no lists
	}
	options, err := SnapshotOptions(files)
	if err != nil {
		return nil, nil, err
	}
	var opts []CheckOption
	if options.PermitsApprovalWords() {
		opts = append(opts, ApprovalWordsPermitted)
	}
	slots := map[string]bool{}
	for _, path := range slices.Sorted(maps.Keys(files)) {
		p, err := contentPath(path)
		if err != nil {
			return nil, nil, err
		}
		value, err := p.Read(p, files[path])
		if err != nil {
			return nil, nil, err
		}
		own, err := l.CheckKind(p.Kind, profile, value, opts...)
		if err != nil {
			return nil, nil, err
		}
		if b, ok := value.(BrandImage); ok {
			if at, err := ImagePath(b); err != nil || at != p.Path {
				return nil, nil, fmt.Errorf("%w: %s", ErrSnapshotFile, p.Path)
			}
			if slots[p.Slot] {
				return nil, nil, fmt.Errorf("%w: two images in the slot %s", ErrSnapshotFile, p.Slot)
			}
			slots[p.Slot] = true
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

// CheckedUnder is the profile a whole snapshot is checked under: the one its configuration
// names, and teaching while it names none, as a draft is checked. That default is for the
// checks alone: the front door is given no profile until a snapshot names one. A profile
// file that does not read is an error, and never teaching.
func CheckedUnder(files map[string][]byte) (Profile, error) {
	setting, chosen, err := SnapshotProfile(files)
	switch {
	case err != nil:
		return "", err
	case !chosen:
		return ProfileTeaching, nil
	}
	return setting.Profile, nil
}
