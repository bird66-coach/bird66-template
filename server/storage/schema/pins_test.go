package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"strings"
	"testing"
)

// pins is every migration file's SHA-256 over its bytes. A row is added with each
// migration, and never changed: every database that applied a file refuses to start once
// its bytes change.
var pins = map[string]string{
	"0001_schema_applied.sql":              "3ba3fbce85860178c178de871c6d8360fb62755390ef18a5620c10497ea62fe1",
	"0002_scheduled_tables.sql":            "4b6f34135a153b3ddcd5735d330d7beabdbcc021e95284b850df09d426f39f13",
	"0003_append_only_logs.sql":            "9bbf3aedd8dbf4422bb97af3f9c397c589442d1b448f69cf0ef2e59819bfa5ab",
	"0004_log_lock_bound_and_verifier.sql": "090e8254c79b20bbdeea0f612f818d3c6543b9e793cf2912af7d60dec61c8242",
	"0005_revision_guards.sql":             "587022f494100d5aa3bff533a3f6584dca3ba6d40d37fa2aaf8a34a9bb67865c",
	"0006_configuration_vocabulary.sql":    "845bed9f4b901b617f5a97b018b403abf2ca9161971be17a60232bb0e2ce37e6",
	"0007_published_commit.sql":            "10f2ba94a54bd5fd9afad45fcf0347ea9bd965f8569aae06e51d803ada99b9ba",
	"0008_processor_terms_vocabulary.sql":  "cf346a78d4fdd3f3cbbbc6b75f2e4e279033551633742fd7849f9afdf266054a",
	"0009_overlay_vocabulary.sql":          "b7ff53a9075fcdaf7c4b80bfbabd386b42c3e0165b9584196f017a138d8ccc78",
	"0010_member_sign_in.sql":              "d4eb3f07d310d3c78072360080c3bbc64b524449df2f9f0e0221e4027ac41d74",
	"0011_member_passkeys.sql":             "e8c81cf3646be0c50f4ddf511c601e599fa50e24b04034987d7f24b28327ddb6",
	"0012_identity_provider.sql":           "611882000a38484a7b191c0cfb0ac24b46afe09d353726bad850879bca79a86a",
	"0013_front_door.sql":                  "98a3f8c6d08e6491e7c620e1784470f58c264b3578f4c18ec37c7b78eadd878b",
}

func TestEveryMigrationIsPinned(t *testing.T) {
	entries, err := fs.ReadDir(files, "sql")
	if err != nil {
		t.Fatal(err)
	}
	embedded := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		embedded[e.Name()] = true
		body, err := fs.ReadFile(files, "sql/"+e.Name())
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		pin, ok := pins[e.Name()]
		if !ok {
			t.Errorf("%s has no pin", e.Name())
			continue
		}
		if got := hex.EncodeToString(sum[:]); got != pin {
			t.Errorf("%s's bytes have changed: its digest is %s, its pin %s", e.Name(), got, pin)
		}
	}
	for name := range pins {
		if !embedded[name] {
			t.Errorf("the pin %s names no embedded file", name)
		}
	}
}
