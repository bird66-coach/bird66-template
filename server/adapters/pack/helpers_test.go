package pack

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"testing"
	"testing/fstest"
	"time"

	"mentor.example/server/core"
)

// testKey makes a key from a fixed phrase, so no key, seed or signature is a literal.
func testKey(phrase string) ed25519.PrivateKey {
	seed := sha256.Sum256([]byte(phrase))
	return ed25519.NewKeyFromSeed(seed[:])
}

func pub(priv ed25519.PrivateKey) ed25519.PublicKey { return priv.Public().(ed25519.PublicKey) }

// keysFor is a key table trusting each key, none retired.
func keysFor(privs ...ed25519.PrivateKey) []Key {
	var out []Key
	for _, p := range privs {
		out = append(out, PublicKey(pub(p)))
	}
	return out
}

// testData is a valid set of the five data files, unsigned. Its dates are long past, so a
// test may issue a pack at any later time.
func testData(t *testing.T) map[string][]byte {
	t.Helper()
	enc := func(v any) []byte {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var statements []map[string]any
	for _, locale := range []string{"en-US", "en"} {
		for _, id := range []core.Statement{core.StatementRiskToSelf, core.StatementRiskToAnother, core.StatementMedicalAlcohol, core.StatementMedicalSedative, core.StatementBeyondScope} {
			statements = append(statements, map[string]any{"id": id, "locale": locale, "revision": 1, "text": "Test words for " + string(id) + ".", "key_id": "", "signature": ""})
		}
	}
	// A fixed order, so two calls give the same bytes.
	var routes []map[string]any
	for _, rm := range [][2]string{
		{string(core.RouteClear), "coach"}, {string(core.RouteSelfHarm), "none"}, {string(core.RouteThirdPartyRisk), "none"},
		{string(core.RouteAcuteTrauma), "escalation"}, {string(core.RoutePsychosisOrDissociation), "escalation"},
		{string(core.RouteAlcoholCessation), "coach"}, {string(core.RouteSedativeCessation), "coach"},
	} {
		routes = append(routes, map[string]any{"route": rm[0], "model": rm[1]})
	}
	resource := func(name, phone string) map[string]any {
		return map[string]any{"name": name, "phone": phone, "text": "", "url": "https://example.org", "hours": "", "verified_on": "2000-01-01"}
	}
	return map[string][]byte{
		fileResources: enc(map[string]any{"entries": []any{
			map[string]any{"country": "US", "language": "en", "age_bands": []string{"18_24", "25_plus"}, "resources": []any{resource("A line", "555-0142")}},
			map[string]any{"country": "ZZ", "language": "en", "age_bands": []string{"18_24", "25_plus"}, "resources": []any{
				map[string]any{"name": "Your local emergency services", "phone": "", "text": "", "url": "", "hours": "", "verified_on": "2000-01-01"},
			}},
		}}),
		fileJurisdictions: enc(map[string]any{"entries": []any{map[string]any{
			"code": "US-IL", "decision": "do_not_enter", "profiles": []string{"teaching_profile"}, "conditions": "",
			"provisions": []any{map[string]any{"citation": "an act", "verified_on": "2000-01-01"}},
		}}}),
		fileLexicon: enc(map[string]any{"lists": []any{map[string]any{"id": "outcome_terms", "rule": "CCR-11", "terms": []any{
			map[string]any{"term": "cure", "profiles": []string{"core", "teaching_profile"}, "claim_phrase_only": false},
		}}}}),
		fileRouting:    enc(map[string]any{"classifier": "classifier", "routes": routes}),
		fileStatements: enc(map[string]any{"statements": statements}),
	}
}

// day is a UTC midnight.
func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// versionFor is a pack version dated issuedAt.
func versionFor(issuedAt time.Time) string { return issuedAt.UTC().Format(time.DateOnly) + ".1" }

// signed signs testData with priv at issuedAt.
func signed(t *testing.T, priv ed25519.PrivateKey, issuedAt time.Time) map[string][]byte {
	t.Helper()
	files, err := Sign(testData(t), priv, versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	return files
}

func mapFS(files map[string][]byte) fstest.MapFS {
	out := fstest.MapFS{}
	for name, b := range files {
		out[name] = &fstest.MapFile{Data: b, Mode: 0o644}
	}
	return out
}

func load(files map[string][]byte, keys []Key) (core.Pack, error) {
	return Loader{FS: mapFS(files), Keys: keys}.Load()
}

// rehash recomputes the manifest's file hashes as a map the caller may edit further.
func rehash(t *testing.T, files map[string][]byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(files[fileManifest], &m); err != nil {
		t.Fatal(err)
	}
	var list []any
	for _, name := range DataFiles {
		sum := sha256.Sum256(files[name])
		list = append(list, map[string]any{"path": name, "sha256": hex.EncodeToString(sum[:])})
	}
	m["files"] = list
	return m
}

// resign rebuilds a pack Sign cannot make. It copies files, applies editData to the data
// files, re-hashes them, applies editManifest to the manifest as a map (which sorts its
// keys, which is harmless), re-encodes it and signs ManifestMessage with priv directly.
func resign(t *testing.T, files map[string][]byte, priv ed25519.PrivateKey, editData func(map[string][]byte), editManifest func(map[string]any)) map[string][]byte {
	t.Helper()
	out := maps.Clone(files)
	if editData != nil {
		editData(out)
	}
	m := rehash(t, out)
	if editManifest != nil {
		editManifest(m)
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return signRaw(out, priv, append(b, '\n'))
}

// signRaw sets the manifest's bytes and signs them with priv.
func signRaw(files map[string][]byte, priv ed25519.PrivateKey, manifest []byte) map[string][]byte {
	out := maps.Clone(files)
	out[fileManifest] = manifest
	out[fileSignature] = []byte(hex.EncodeToString(ed25519.Sign(priv, ManifestMessage(manifest))) + "\n")
	return out
}

// editStatements decodes statements.json, lets edit change it, and re-encodes it.
func editStatements(t *testing.T, edit func(s []map[string]any)) func(map[string][]byte) {
	return func(files map[string][]byte) {
		t.Helper()
		var doc struct {
			Statements []map[string]any `json:"statements"`
		}
		if err := json.Unmarshal(files[fileStatements], &doc); err != nil {
			t.Fatal(err)
		}
		edit(doc.Statements)
		b, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		files[fileStatements] = append(b, '\n')
	}
}

// signStatement signs one statement's fields with priv into s.
func signStatement(priv ed25519.PrivateKey, s map[string]any) {
	rev := int(s["revision"].(float64))
	s["key_id"] = KeyID(pub(priv))
	s["signature"] = hex.EncodeToString(ed25519.Sign(priv, StatementMessage(s["id"].(string), s["locale"].(string), rev, s["text"].(string))))
}
