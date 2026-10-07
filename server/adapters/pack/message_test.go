package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"
)

// statementSignatureDigest is the SHA-256 of the first statement's signature as Sign
// writes it for testData under the key from "golden vector". Ed25519 is deterministic, so
// the digest is stable. It is a digest, not a signature.
const statementSignatureDigest = "358506bdc667c45f62339518ce81f235df13d7d08af3327127c16b9bc3a67709"

func TestTheMessagesArePinned(t *testing.T) {
	if got, want := string(ManifestMessage([]byte("{}\n"))), "mentor-pack-manifest-v1\n{}\n"; got != want {
		t.Errorf("ManifestMessage = %q, want %q", got, want)
	}
	for _, c := range []struct {
		id, locale string
		revision   int
		text, want string
	}{
		{"a", "en", 3, "hi", "mentor-pack-statement-v1\n1:a\n2:en\n1:3\n2:hi\n"},
		{"risk_to_self", "en-US", 12, "One.\nTwo é", "mentor-pack-statement-v1\n12:risk_to_self\n5:en-US\n2:12\n11:One.\nTwo é\n"},
	} {
		if got := string(StatementMessage(c.id, c.locale, c.revision, c.text)); got != c.want {
			t.Errorf("StatementMessage(%q, %q, %d, %q) = %q, want %q", c.id, c.locale, c.revision, c.text, got, c.want)
		}
	}

	issuedAt := time.Date(2026, 10, 5, 3, 0, 0, 0, time.UTC)
	files, err := Sign(testData(t), testKey("golden vector"), versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatal(err)
	}
	var doc statementsWire
	if err := json.Unmarshal(files[fileStatements], &doc); err != nil || len(doc.Statements) == 0 {
		t.Fatalf("Sign wrote no statements: %v", err)
	}
	sum := sha256.Sum256([]byte(doc.Statements[0].Signature))
	if got := hex.EncodeToString(sum[:]); got != statementSignatureDigest {
		t.Errorf("the first statement's signature digest is %s, want %s", got, statementSignatureDigest)
	}
}
