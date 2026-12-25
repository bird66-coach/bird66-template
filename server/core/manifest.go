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

// ContentPath is one file a snapshot may hold, or one form of path that any number of its
// files may stand at: its path under content/, the kind whose
// canonical form it is, and for an image its slot and the type it is served with. The rest is
// what a stored file is read back and checked by (snapshot.go).
type ContentPath struct {
	Path string
	// Holds is set for a form of path and reports whether a path is of it. Path is then the
	// form as it is written down, and no file's.
	Holds func(path string) bool
	Kind  Kind
	Slot  string
	Type  string
	Table string // the file table the path lives in

	// Field is the field a finding in the file names. It is empty for the business file and
	// the persona's, whose findings name their own.
	Field string
	// Checks are the checks the kind's own check runs over the stored file.
	Checks []string
	// Read is the file's bytes as the kind's value.
	Read func(p ContentPath, body []byte) (any, error)
}

// The file tables a snapshot is stored in. Every path under configuration/ lives in the
// second, every path under overlays/ in the third, every path under processor-terms/ in the
// fourth, and no other path in any of the three.
const (
	TableContent        = "content_file"
	TableConfiguration  = "configuration_file"
	TableOverlay        = "overlay_file"
	TableProcessorTerms = "processor_terms_file"
)

// The paths of the files that are text.
const (
	PathBusiness        = "branding/business.json"
	PathModel           = "configuration/model.json"
	PathProfile         = "configuration/profile.json"
	PathIntendedPurpose = "intended-purpose.txt"
	PathMemberTerms     = "member-terms.txt"
	PathPersona         = "persona/persona.json"
	PathPrivacyNotice   = "privacy-notice.txt"
	PathProcessorTerms  = "processor-terms/records.json"

	PathSuitabilityStatement = "suitability-statement.txt"

	PathLimits  = "configuration/limits.json"
	PathMarkets = "configuration/markets.json"
	PathOptions = "configuration/options.json"

	PathFederation  = "configuration/federation.json"
	PathOIDCClients = "configuration/oidc-clients.json"

	PathClosures         = "overlays/jurisdictions.json"
	PathCrisisResources  = "overlays/resources.json"
	PathCrisisStatements = "overlays/statements.json"
)

// contentPaths is every path, in byte order. A story that brings a kind adds its path, with
// the reader that takes its file back: a switch of the profile reads every stored file. A
// slot has a path for each of its formats and a snapshot holds at most one of them.
var contentPaths = []ContentPath{
	imagePath("branding/backdrop.jpg", SlotBackdrop, "image/jpeg"),
	imagePath("branding/backdrop.png", SlotBackdrop, "image/png"),
	{Path: PathBusiness, Kind: KindBusiness, Table: TableContent, Checks: []string{CheckLexicon, CheckContrast}, Read: readBusiness},
	imagePath("branding/logo.jpg", SlotLogo, "image/jpeg"),
	imagePath("branding/logo.png", SlotLogo, "image/png"),
	{Path: PathFederation, Kind: KindFederation, Table: TableConfiguration, Field: FieldFederation, Checks: []string{CheckShape}, Read: readFederation},
	{Path: PathLimits, Kind: KindLimits, Table: TableConfiguration, Field: FieldBreakPrompt, Checks: []string{CheckShape}, Read: readLimits},
	{Path: PathMarkets, Kind: KindMarkets, Table: TableConfiguration, Field: FieldMarkets, Checks: []string{CheckShape}, Read: readMarkets},
	{Path: PathModel, Kind: KindModel, Table: TableConfiguration, Field: FieldModel, Checks: []string{CheckShape}, Read: readModel},
	{Path: PathOIDCClients, Kind: KindOIDCClients, Table: TableConfiguration, Field: FieldOIDCClients, Checks: []string{CheckShape}, Read: readClients},
	{Path: PathOptions, Kind: KindOptions, Table: TableConfiguration, Field: FieldApprovalWords, Checks: []string{CheckShape}, Read: readOptions},
	{Path: PathProfile, Kind: KindProfile, Table: TableConfiguration, Field: FieldProfile, Checks: []string{CheckShape}, Read: readProfile},
	{Path: PathIntendedPurpose, Kind: KindIntendedPurpose, Table: TableContent, Field: FieldPurpose, Checks: []string{CheckLexicon}, Read: readPurpose},
	{
		Path: documentDir + "<id>" + documentExt, Holds: func(path string) bool { _, ok := DocumentAt(path); return ok },
		Kind: KindKnowledgeDocument, Table: TableContent, Field: FieldDocument, Checks: []string{CheckLexicon}, Read: readDocument,
	},
	{Path: PathMemberTerms, Kind: KindMemberTerms, Table: TableContent, Field: FieldMemberTerms, Checks: []string{CheckShape, CheckLexicon}, Read: readMemberDocument},
	{Path: PathClosures, Kind: KindClosures, Table: TableOverlay, Field: FieldClosures, Checks: []string{CheckShape}, Read: readClosures},
	{Path: PathCrisisResources, Kind: KindCrisisResources, Table: TableOverlay, Field: FieldCrisisResources, Checks: []string{CheckShape}, Read: readResourceFile},
	{Path: PathCrisisStatements, Kind: KindCrisisStatements, Table: TableOverlay, Field: FieldCrisisStatements, Checks: []string{CheckShape}, Read: readStatementFile},
	{Path: PathPersona, Kind: KindPersona, Table: TableContent, Checks: []string{CheckLexicon, CheckPersonaRules}, Read: readPersona},
	{Path: PathPrivacyNotice, Kind: KindPrivacyNotice, Table: TableContent, Field: FieldPrivacyNotice, Checks: []string{CheckShape, CheckLexicon}, Read: readMemberDocument},
	{Path: PathProcessorTerms, Kind: KindProcessorTerms, Table: TableProcessorTerms, Field: FieldProcessorTerms, Checks: []string{CheckShape}, Read: readProcessorTerms},
	{Path: PathSuitabilityStatement, Kind: KindSuitabilityStatement, Table: TableContent, Field: FieldSuitabilityStatement, Checks: []string{CheckShape, CheckLexicon}, Read: readMemberDocument},
}

func imagePath(path, slot, contentType string) ContentPath {
	return ContentPath{
		Path: path, Kind: KindBrandImage, Slot: slot, Type: contentType,
		Table: TableContent, Field: slot, Checks: []string{CheckShape}, Read: readBrandImage,
	}
}

// ContentPaths returns every path a snapshot may hold, and every form of one.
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
	CheckShape        = "shape"
	CheckKeyShapes    = "key_shapes"
	CheckLexicon      = "lexicon"
	CheckContrast     = "contrast"
	CheckCompose      = "compose"
	CheckCoverage     = "coverage"
	CheckPersonaRules = "persona_rules"
)

const checksVersion = 1

// CheckRun is one check a save ran: over the field it changed, or on a switch of the profile
// over a stored file. Every stored result reads "passed", since a refused save stores
// nothing: what the record says is which checks ran.
type CheckRun struct {
	Check  string `json:"check"`
	Kind   Kind   `json:"kind"`
	Result string `json:"result"`
}

// Passed is the runs of checks that passed over one kind's value, in order.
func Passed(kind Kind, checks ...string) []CheckRun {
	out := make([]CheckRun, 0, len(checks))
	for _, c := range checks {
		out = append(out, CheckRun{Check: c, Kind: kind, Result: "passed"})
	}
	return out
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
// under, the field it changed, and the checks that ran, in order.
func ChecksRecord(profile Profile, packVersion, packHash, field string, ran []CheckRun) ([]byte, error) {
	return canonicalJSON(checksRecord{
		ChecksVersion: checksVersion, Profile: profile, PackVersion: packVersion, PackHash: packHash,
		Field: field, Results: append(make([]CheckRun, 0, len(ran)), ran...),
	})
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
