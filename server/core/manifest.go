package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"slices"
	"strings"
)

// A revision's files, its manifest and its identifier (AD-13).
//
// A revision is a snapshot of all operator content and configuration, as canonical files.
// Its manifest lists the files with their hashes and names the revision it came from, and
// its identifier is the manifest's hash: so an identifier vouches for the content and its
// ancestry, as a commit's does, and a value changed and changed back is a new revision. The
// manifest is not stored: it is a function of the revision's rows, and anyone who reads the
// rows can make it again and compare.

// ContentPath is one file a snapshot may hold: its path under content/, the kind whose
// canonical form it is, and for an image its slot and the type it is served with.
type ContentPath struct {
	Path string
	Kind Kind
	Slot string
	Type string
}

// The paths of the files that are text.
const (
	PathBusiness        = "branding/business.json"
	PathIntendedPurpose = "intended-purpose.txt"
)

// contentPaths is every path, in byte order. A story that brings a kind adds its path. A
// slot has a path for each of its formats and a snapshot holds at most one of them.
var contentPaths = []ContentPath{
	{Path: "branding/backdrop.jpg", Kind: KindBrandImage, Slot: SlotBackdrop, Type: "image/jpeg"},
	{Path: "branding/backdrop.png", Kind: KindBrandImage, Slot: SlotBackdrop, Type: "image/png"},
	{Path: PathBusiness, Kind: KindBusiness},
	{Path: "branding/logo.jpg", Kind: KindBrandImage, Slot: SlotLogo, Type: "image/jpeg"},
	{Path: "branding/logo.png", Kind: KindBrandImage, Slot: SlotLogo, Type: "image/png"},
	{Path: PathIntendedPurpose, Kind: KindIntendedPurpose},
}

// ContentPaths returns every path a snapshot may hold.
func ContentPaths() []ContentPath { return slices.Clone(contentPaths) }

// ImagePaths returns a slot's paths, one for each format.
func ImagePaths(slot string) []ContentPath {
	var out []ContentPath
	for _, p := range contentPaths {
		if p.Slot != "" && p.Slot == slot {
			out = append(out, p)
		}
	}
	return out
}

// ImagePath returns the path a stored image is written at, by its slot and the format its
// bytes are in.
func ImagePath(b BrandImage) (string, error) {
	_, format, err := image.DecodeConfig(bytes.NewReader(b.Bytes))
	if err == nil {
		for _, p := range ImagePaths(b.Slot) {
			if p.Type == "image/"+format {
				return p.Path, nil
			}
		}
	}
	return "", fmt.Errorf("%w: an image with no path", ErrKindValue)
}

// SnapshotFile is one file of a snapshot by its path and the hash of its bytes.
type SnapshotFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// HashOf is the SHA-256 of a file's bytes, in lowercase hex.
func HashOf(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// manifestVersion is the manifest's own. It is in no row, so a second version means that a
// rebuild tries each.
const manifestVersion = 1

type manifest struct {
	ManifestVersion int            `json:"manifest_version"`
	Parent          string         `json:"parent"`
	Files           []SnapshotFile `json:"files"`
}

// inPathOrder returns the files sorted by path in byte order, in a slice that is never nil.
// The order is made here and not left to whoever read the rows: a database's own collation
// sorts paths another way.
func inPathOrder(files []SnapshotFile) []SnapshotFile {
	out := append(make([]SnapshotFile, 0, len(files)), files...)
	slices.SortFunc(out, func(a, b SnapshotFile) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// Manifest is a snapshot's manifest: its version, the parent's identifier (empty for the
// first revision), and the files with their hashes.
func Manifest(parent string, files []SnapshotFile) ([]byte, error) {
	return canonicalJSON(manifest{ManifestVersion: manifestVersion, Parent: parent, Files: inPathOrder(files)})
}

// RevisionID is a revision's identifier: its manifest's hash.
func RevisionID(parent string, files []SnapshotFile) (string, error) {
	m, err := Manifest(parent, files)
	if err != nil {
		return "", err
	}
	return HashOf(m), nil
}

// ContentHash is the hash of a snapshot's files alone, without the parent: two revisions
// that hold the same content have the same one.
func ContentHash(files []SnapshotFile) (string, error) {
	list, err := canonicalJSON(inPathOrder(files))
	if err != nil {
		return "", err
	}
	return HashOf(list), nil
}

// The checks a save can record.
const (
	CheckShape     = "shape"
	CheckKeyShapes = "key_shapes"
	CheckLexicon   = "lexicon"
	CheckContrast  = "contrast"
)

const checksVersion = 1

// CheckRun is one check a save ran over the field it changed. Every stored result reads
// "passed", since a refused save stores nothing: what the record says is which checks ran.
type CheckRun struct {
	Check  string `json:"check"`
	Kind   Kind   `json:"kind"`
	Result string `json:"result"`
}

type checksRecord struct {
	ChecksVersion int        `json:"checks_version"`
	Profile       Profile    `json:"profile"`
	PackVersion   string     `json:"pack_version"`
	PackHash      string     `json:"pack_hash"`
	Field         string     `json:"field"`
	Results       []CheckRun `json:"results"`
}

// ChecksRecord is the record of a save that passed: the profile and the pack it was checked
// under, the field it changed, and the checks that ran over it, in order.
func ChecksRecord(profile Profile, packVersion, packHash, field string, kind Kind, checks ...string) ([]byte, error) {
	r := checksRecord{
		ChecksVersion: checksVersion, Profile: profile, PackVersion: packVersion, PackHash: packHash,
		Field: field, Results: make([]CheckRun, 0, len(checks)),
	}
	for _, c := range checks {
		r.Results = append(r.Results, CheckRun{Check: c, Kind: kind, Result: "passed"})
	}
	return canonicalJSON(r)
}

// ReadChecks returns the checks a stored record holds, and none for a record that cannot
// be read: it is shown, and nothing turns on it.
func ReadChecks(record []byte) []CheckRun {
	var r checksRecord
	if json.Unmarshal(record, &r) != nil {
		return nil
	}
	return r.Results
}
