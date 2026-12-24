package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// A whole snapshot, read back and checked (AD-13; Story 3.4). A save checks the one field it
// changes; before a snapshot is published, before it is served, and in CI over a checkout,
// every file of it is read back to its kind's value and checked again, by the one check of
// that kind.

// ManifestPath is where a published snapshot's manifest sits, beside the files it lists. It
// is not a stored file: it is made from the revision's row.
const ManifestPath = "manifest.json"

var (
	// ErrSnapshotFile is returned, wrapped with a path the registry holds or a fixed word,
	// when a snapshot holds a file no kind reads, or one that does not read back.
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

// reader reads a kind's file back to the value its check takes.
type reader func(p ContentPath, body []byte) (any, error)

// readers is a reader for each kind that has a path. A story that brings a path for a new
// kind adds its reader: a snapshot that holds a file with none cannot be published.
var readers = map[Kind]reader{
	KindBusiness:        func(_ ContentPath, body []byte) (any, error) { return ParseBusiness(body) },
	KindIntendedPurpose: func(_ ContentPath, body []byte) (any, error) { return PurposeText(string(body)), nil },
	KindBrandImage: func(p ContentPath, body []byte) (any, error) {
		b := BrandImage{Slot: p.Slot, Bytes: body}
		// An image is at the path of the format its bytes are in, or it would be served as
		// another type than it is.
		if at, err := ImagePath(b); err != nil || at != p.Path {
			return nil, ErrSnapshotFile
		}
		return b, nil
	},
}

// soleFields is the field name a finding carries for a kind that is one text, and so names
// none itself.
var soleFields = map[Kind]string{KindIntendedPurpose: "intended_purpose"}

// SnapshotProfile is the profile a snapshot is checked under: the one it holds. No path
// holds a profile until Story 3.5, and a snapshot without one is checked as teaching, as the
// write path checks a save.
func SnapshotProfile(map[string][]byte) Profile { return ProfileTeaching }

// CheckSnapshot reads every file of a snapshot back and checks it, in path order. It returns
// every finding, each with its field named; an error means a file could not be read, and
// says which only by a path the registry holds.
func CheckSnapshot(l *CompiledLexicon, profile Profile, bodies map[string][]byte) ([]Finding, error) {
	if err := l.compiled(); err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(bodies))
	for path := range bodies {
		paths = append(paths, path)
	}
	slices.SortFunc(paths, strings.Compare)

	var out []Finding
	slots := map[string]bool{}
	for _, path := range paths {
		i := slices.IndexFunc(contentPaths, func(p ContentPath) bool { return p.Path == path })
		if i < 0 {
			return nil, fmt.Errorf("%w: a path no kind has", ErrSnapshotFile)
		}
		p := contentPaths[i]
		read, ok := readers[p.Kind]
		if !ok {
			return nil, fmt.Errorf("%w: %s has no reader", ErrSnapshotFile, p.Path)
		}
		if p.Slot != "" && slots[p.Slot] {
			return nil, fmt.Errorf("%w: two images in the slot %s", ErrSnapshotFile, p.Slot)
		}
		slots[p.Slot] = true
		value, err := read(p, bodies[path])
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrSnapshotFile, p.Path)
		}
		found, err := l.CheckKind(p.Kind, profile, value)
		if err != nil {
			return nil, fmt.Errorf("%w: %s", ErrSnapshotFile, p.Path)
		}
		for _, f := range found {
			if f.Field == "" {
				f.Field = soleFields[p.Kind]
			}
			out = append(out, f)
		}
	}
	return out, nil
}
