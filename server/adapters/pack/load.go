package pack

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/ports"
)

// The refusals. Load returns the first, wrapped; each has its own reason word at the
// composition root.
var (
	ErrUnsigned      = errors.New("pack: unsigned")
	ErrUnknownKey    = errors.New("pack: signed by an unknown key")
	ErrRetiredKey    = errors.New("pack: signed by a key retired before it was issued")
	ErrAltered       = errors.New("pack: altered")
	ErrUnknownSchema = errors.New("pack: unknown schema version")
	ErrMalformed     = errors.New("pack: malformed")
	ErrExtraFile     = errors.New("pack: extra file")
	ErrMissingFile   = errors.New("pack: missing file")
)

var (
	hex16RE       = regexp.MustCompile(`^[0-9a-f]{16}$`)
	hex64RE       = regexp.MustCompile(`^[0-9a-f]{64}$`)
	hex128RE      = regexp.MustCompile(`^[0-9a-f]{128}$`)
	packVersionRE = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}\.[1-9][0-9]{0,5}$`)
	issuedAtRE    = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	dataFileRE    = regexp.MustCompile(`^[a-z]+\.json$`)
	dateRE        = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
)

// maxManifest bounds the manifest, which is read before its signature verifies. A real
// one is under a kilobyte.
const maxManifest = 64 << 10

// Loader reads and verifies the pack in FS against Keys. It meets ports.PackLoader.
type Loader struct {
	FS   fs.FS
	Keys []Key
}

var _ ports.PackLoader = Loader{}

// Load verifies the pack and presents its tables. It reads only FS, names no clock and
// opens no network: nothing expires. Before the manifest's signature verifies, its tokens
// are walked, within a bounded size and depth, and nothing in it but its key id is used.
func (l Loader) Load() (core.Pack, error) {
	p, err := l.load()
	if err != nil {
		return core.Pack{}, fmt.Errorf("pack: load: %w", err)
	}
	return p, nil
}

func (l Loader) load() (core.Pack, error) {
	// 1. The signature and the manifest.
	sig, err := fs.ReadFile(l.FS, fileSignature)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(sig) == 0) {
		return core.Pack{}, ErrUnsigned
	}
	if err != nil {
		return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, fileSignature, err)
	}
	manifest, err := fs.ReadFile(l.FS, fileManifest)
	if errors.Is(err, fs.ErrNotExist) {
		return core.Pack{}, ErrUnsigned
	}
	if err != nil {
		return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, fileManifest, err)
	}
	if len(manifest) > maxManifest {
		return core.Pack{}, fmt.Errorf("%w: %s is larger than %d bytes", ErrMalformed, fileManifest, maxManifest)
	}
	if len(sig) != 129 || sig[128] != '\n' || !hex128RE.Match(sig[:128]) {
		return core.Pack{}, fmt.Errorf("%w: %s is not 128 lowercase hex and a newline", ErrMalformed, fileSignature)
	}
	signature, _ := hex.DecodeString(string(sig[:128]))

	// 2. The token pass, then the key id alone.
	if err := tokenPass(manifest); err != nil {
		return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, fileManifest, err)
	}
	var head struct {
		KeyID string `json:"key_id"`
	}
	if err := laxDecode(manifest, &head); err != nil || !hex16RE.MatchString(head.KeyID) {
		return core.Pack{}, fmt.Errorf("%w: %s: key_id is not 16 lowercase hex", ErrMalformed, fileManifest)
	}

	// 3, 4. The key, and the signature over the bytes read.
	key, pub, err := l.key(head.KeyID)
	if err != nil {
		return core.Pack{}, err
	}
	if !ed25519.Verify(pub, ManifestMessage(manifest), signature) {
		return core.Pack{}, fmt.Errorf("%w: the manifest signature does not verify", ErrAltered)
	}

	// 5. The schema version alone.
	var schema struct {
		SchemaVersion rawJSON `json:"schema_version"`
	}
	if err := laxDecode(manifest, &schema); err != nil || string(schema.SchemaVersion) != "1" {
		return core.Pack{}, fmt.Errorf("%w: %s", ErrUnknownSchema, schema.SchemaVersion)
	}

	// 6. The whole manifest, strictly, and its form rules.
	var m manifestWire
	if err := strictDecode(manifest, &m); err != nil {
		return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, fileManifest, err)
	}
	issuedAt, err := manifestForm(m)
	if err != nil {
		return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, fileManifest, err)
	}

	// 7. The manifest key's retirement.
	if retired(key, issuedAt) {
		return core.Pack{}, fmt.Errorf("%w: key %s", ErrRetiredKey, key.ID)
	}

	// 8. The directory against the manifest's list.
	entries, err := fs.ReadDir(l.FS, ".")
	if err != nil {
		return core.Pack{}, fmt.Errorf("%w: the pack's directory cannot be listed: %v", ErrMalformed, err)
	}
	listed := map[string]bool{fileManifest: true, fileSignature: true}
	for _, f := range m.Files {
		listed[f.Path] = true
	}
	present := map[string]bool{}
	for _, e := range entries {
		// A directory, a symbolic link or any other non-regular entry is refused, even
		// under a listed name.
		if !e.Type().IsRegular() || !listed[e.Name()] {
			return core.Pack{}, fmt.Errorf("%w: %s", ErrExtraFile, e.Name())
		}
		present[e.Name()] = true
	}
	data := map[string][]byte{}
	for _, f := range m.Files {
		if !present[f.Path] {
			return core.Pack{}, fmt.Errorf("%w: %s", ErrMissingFile, f.Path)
		}
		b, err := fs.ReadFile(l.FS, f.Path)
		if err != nil {
			return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMissingFile, f.Path, err)
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != f.SHA256 {
			return core.Pack{}, fmt.Errorf("%w: %s does not match its hash", ErrAltered, f.Path)
		}
		data[f.Path] = b
	}

	// 9. Each data file, strictly.
	var (
		res  resourcesWire
		jur  jurisdictionsWire
		lex  lexiconWire
		rout routingWire
		stm  statementsWire
	)
	into := map[string]any{fileResources: &res, fileJurisdictions: &jur, fileLexicon: &lex, fileRouting: &rout, fileStatements: &stm}
	for _, name := range DataFiles {
		v := into[name]
		if err := tokenPass(data[name]); err != nil {
			return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, name, err)
		}
		if err := strictDecode(data[name], v); err != nil {
			return core.Pack{}, fmt.Errorf("%w: %s: %v", ErrMalformed, name, err)
		}
	}
	for i, s := range stm.Statements {
		if !hex16RE.MatchString(s.KeyID) || !hex128RE.MatchString(s.Signature) {
			return core.Pack{}, fmt.Errorf("%w: %s: statement %d: key_id or signature is not lowercase hex", ErrMalformed, fileStatements, i)
		}
	}

	// 10. Each statement's own signature, under the manifest's issued_at.
	for i, s := range stm.Statements {
		k, pub, err := l.key(s.KeyID)
		if err != nil {
			return core.Pack{}, fmt.Errorf("statement %d: %w", i, err)
		}
		sig, _ := hex.DecodeString(s.Signature)
		if !ed25519.Verify(pub, StatementMessage(s.ID, s.Locale, s.Revision, s.Text), sig) {
			return core.Pack{}, fmt.Errorf("%w: statement %d does not verify", ErrAltered, i)
		}
		if retired(k, issuedAt) {
			return core.Pack{}, fmt.Errorf("%w: statement %d: key %s", ErrRetiredKey, i, k.ID)
		}
	}

	// 11. The typed tables, and core's checks.
	sum := sha256.Sum256(manifest)
	p := core.Pack{
		Version:    m.PackVersion,
		Hash:       hex.EncodeToString(sum[:]),
		IssuedAt:   issuedAt,
		Draft:      m.Status == "draft",
		Classifier: rout.Classifier,
	}
	if err := fillTables(&p, res, jur, lex, rout, stm); err != nil {
		return core.Pack{}, fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	if err := core.CheckPack(p); err != nil {
		return core.Pack{}, fmt.Errorf("%w: %w", ErrMalformed, err)
	}
	return p, nil
}

// key finds id in the loader's keys. A table holding the id twice answers for neither
// entry: which one decided retirement would be an accident of order.
func (l Loader) key(id string) (Key, ed25519.PublicKey, error) {
	var found []Key
	for _, k := range l.Keys {
		if k.ID == id {
			found = append(found, k)
		}
	}
	switch len(found) {
	case 0:
		return Key{}, nil, fmt.Errorf("%w: %s", ErrUnknownKey, id)
	case 1:
	default:
		return Key{}, nil, fmt.Errorf("%w: the key table holds %s %d times", ErrUnknownKey, id, len(found))
	}
	k := found[0]
	b, err := hex.DecodeString(k.Public)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return Key{}, nil, fmt.Errorf("%w: %s has no usable public half", ErrUnknownKey, id)
	}
	return k, ed25519.PublicKey(b), nil
}

// retired reports whether k may not verify a manifest issued at issuedAt.
func retired(k Key, issuedAt time.Time) bool {
	return !k.Retired.IsZero() && !issuedAt.Before(k.Retired)
}

// manifestForm checks the manifest's value rules and returns its issued_at.
func manifestForm(m manifestWire) (time.Time, error) {
	if !issuedAtRE.MatchString(m.IssuedAt) {
		return time.Time{}, fmt.Errorf("issued_at %q is not whole UTC seconds", m.IssuedAt)
	}
	issuedAt, err := time.Parse(time.RFC3339, m.IssuedAt)
	if err != nil {
		return time.Time{}, fmt.Errorf("issued_at: %v", err)
	}
	issuedAt = issuedAt.UTC()
	if err := versionForm(m.PackVersion, issuedAt); err != nil {
		return time.Time{}, err
	}
	if m.Status != "draft" && m.Status != "final" {
		return time.Time{}, fmt.Errorf("status %q is not draft or final", m.Status)
	}
	var paths []string
	for _, f := range m.Files {
		if !dataFileRE.MatchString(f.Path) || !hex64RE.MatchString(f.SHA256) {
			return time.Time{}, fmt.Errorf("file entry %q is malformed", f.Path)
		}
		paths = append(paths, f.Path)
	}
	if !slices.Equal(paths, DataFiles) {
		return time.Time{}, fmt.Errorf("files are %q, not exactly %q in order", paths, DataFiles)
	}
	return issuedAt, nil
}

// versionForm checks a pack version: the signing date and a counter.
func versionForm(version string, issuedAt time.Time) error {
	if !packVersionRE.MatchString(version) {
		return fmt.Errorf("pack_version %q is not a date and a counter", version)
	}
	if version[:10] != issuedAt.UTC().Format(time.DateOnly) {
		return fmt.Errorf("pack_version %q is not dated %s", version, issuedAt.UTC().Format(time.DateOnly))
	}
	return nil
}

func parseDate(s string) (time.Time, error) {
	if !dateRE.MatchString(s) {
		return time.Time{}, fmt.Errorf("date %q is not YYYY-MM-DD", s)
	}
	return time.Parse(time.DateOnly, s)
}

func fillTables(p *core.Pack, res resourcesWire, jur jurisdictionsWire, lex lexiconWire, rout routingWire, stm statementsWire) error {
	for _, e := range res.Entries {
		ce := core.CrisisEntry{Country: e.Country, Language: e.Language, AgeBands: e.AgeBands}
		for _, r := range e.Resources {
			d, err := parseDate(r.VerifiedOn)
			if err != nil {
				return fmt.Errorf("%s: %v", fileResources, err)
			}
			ce.Resources = append(ce.Resources, core.CrisisResource{Name: r.Name, Phone: r.Phone, Text: r.Text, URL: r.URL, Hours: r.Hours, VerifiedOn: d})
		}
		p.Resources = append(p.Resources, ce)
	}
	for _, j := range jur.Entries {
		cj := core.Jurisdiction{Code: j.Code, Decision: j.Decision, Profiles: j.Profiles, Conditions: j.Conditions}
		for _, pr := range j.Provisions {
			d, err := parseDate(pr.VerifiedOn)
			if err != nil {
				return fmt.Errorf("%s: %v", fileJurisdictions, err)
			}
			cj.Provisions = append(cj.Provisions, core.Provision{Citation: pr.Citation, VerifiedOn: d})
		}
		p.Register = append(p.Register, cj)
	}
	for _, l := range lex.Lists {
		cl := core.LexiconList{ID: l.ID, Rule: l.Rule, OperatorOption: l.OperatorOption}
		for _, t := range l.Terms {
			cl.Terms = append(cl.Terms, core.LexiconTerm{Term: t.Term, Profiles: t.Profiles, ClaimPhraseOnly: t.ClaimPhraseOnly})
		}
		p.Lexicon = append(p.Lexicon, cl)
	}
	for _, r := range rout.Routes {
		p.Routing = append(p.Routing, core.RoutingRule{Route: core.Route(r.Route), Model: r.Model})
	}
	for _, s := range stm.Statements {
		p.Statements = append(p.Statements, core.PackStatement{
			ID: core.Statement(s.ID), Locale: s.Locale, Revision: s.Revision, Text: s.Text,
			KeyID: s.KeyID, Signature: s.Signature,
		})
	}
	return nil
}

// rawJSON holds a value's bytes as read, so the schema version is compared as written.
type rawJSON []byte

func (r *rawJSON) UnmarshalJSON(b []byte) error {
	*r = bytes.Clone(b)
	return nil
}
