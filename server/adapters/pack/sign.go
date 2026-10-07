package pack

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"mentor.example/server/core"
)

// ErrSign is returned, wrapped, when Sign refuses its inputs.
var ErrSign = errors.New("pack: sign")

// Sign signs a pack in memory. data holds the five data files' bytes; the result holds all
// seven files' bytes, ready to write. It holds the files to the loader's shape and table
// checks first, so it signs nothing the loader would refuse as malformed. It fills each
// statement's key id and signature, writes every file in its one canonical form, hashes
// the five, and signs the manifest. It does no I/O.
func Sign(data map[string][]byte, priv ed25519.PrivateKey, version, status string, issuedAt time.Time) (map[string][]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: the private key is not an Ed25519 key", ErrSign)
	}
	if issuedAt.Nanosecond() != 0 {
		return nil, fmt.Errorf("%w: issued_at has a fraction of a second", ErrSign)
	}
	issuedAt = issuedAt.UTC()
	if err := versionForm(version, issuedAt); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSign, err)
	}
	if status != "draft" && status != "final" {
		return nil, fmt.Errorf("%w: status %q is not draft or final", ErrSign, status)
	}
	var names []string
	for name := range data {
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, DataFiles) {
		return nil, fmt.Errorf("%w: the data files are %q, not %q", ErrSign, names, DataFiles)
	}

	var (
		res  resourcesWire
		jur  jurisdictionsWire
		lex  lexiconWire
		rout routingWire
		stm  statementsWire
	)
	into := map[string]any{fileResources: &res, fileJurisdictions: &jur, fileLexicon: &lex, fileRouting: &rout, fileStatements: &stm}
	for _, name := range DataFiles {
		// The same shape checks the loader makes, so nothing is dropped or rewritten
		// in silence: invalid UTF-8, a repeated key, data after the value.
		if err := tokenPass(data[name]); err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrSign, name, err)
		}
		if err := strictDecode(data[name], into[name]); err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrSign, name, err)
		}
	}
	// The tables the loader would refuse are refused here, before anything is signed.
	check := core.Pack{Version: version, IssuedAt: issuedAt, Draft: status == "draft", Classifier: rout.Classifier}
	if err := fillTables(&check, res, jur, lex, rout, stm); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrSign, err)
	}
	if err := core.CheckPack(check); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSign, err)
	}

	pub := priv.Public().(ed25519.PublicKey)
	keyID := KeyID(pub)
	for i := range stm.Statements {
		s := &stm.Statements[i]
		s.KeyID = keyID
		s.Signature = hex.EncodeToString(ed25519.Sign(priv, StatementMessage(s.ID, s.Locale, s.Revision, s.Text)))
	}

	out := map[string][]byte{}
	m := manifestWire{
		SchemaVersion: 1,
		PackVersion:   version,
		Status:        status,
		IssuedAt:      issuedAt.Format(time.RFC3339),
		KeyID:         keyID,
	}
	for _, name := range DataFiles {
		b, err := canonical(into[name])
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %v", ErrSign, name, err)
		}
		out[name] = b
		sum := sha256.Sum256(b)
		m.Files = append(m.Files, fileWire{Path: name, SHA256: hex.EncodeToString(sum[:])})
	}
	manifest, err := canonical(m)
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrSign, fileManifest, err)
	}
	out[fileManifest] = manifest
	out[fileSignature] = []byte(hex.EncodeToString(ed25519.Sign(priv, ManifestMessage(manifest))) + "\n")
	return out, nil
}

// canonical writes v in the pack's one form: two-space indent, fields in declaration
// order, no HTML escaping, one trailing newline.
func canonical(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
