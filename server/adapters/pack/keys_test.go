package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"
)

// keyProblems holds every entry of a key table to its invariants and lists what breaks.
func keyProblems(keys []Key) []string {
	var out []string
	ids := map[string]bool{}
	for i, k := range keys {
		b, err := hex.DecodeString(k.Public)
		if err != nil || len(b) != 32 || hex.EncodeToString(b) != k.Public {
			out = append(out, fmt.Sprintf("key %d: Public is not 64 lowercase hex characters", i))
			continue
		}
		sum := sha256.Sum256(b)
		if want := hex.EncodeToString(sum[:])[:16]; k.ID != want {
			out = append(out, fmt.Sprintf("key %d: ID is %q, but its public half gives %q", i, k.ID, want))
		}
		if ids[k.ID] {
			out = append(out, fmt.Sprintf("key %d: ID %q appears twice", i, k.ID))
		}
		ids[k.ID] = true
		if !k.Retired.IsZero() && (k.Retired.Location() != time.UTC || !k.Retired.Equal(k.Retired.Truncate(24*time.Hour))) {
			out = append(out, fmt.Sprintf("key %d: Retired is not a UTC midnight", i))
		}
	}
	return out
}

func TestTheSupplierKeysHoldTheirInvariants(t *testing.T) {
	for _, p := range keyProblems(SupplierKeys) {
		t.Error(p)
	}
}

func TestTheKeyInvariantsHoldOnABuiltTable(t *testing.T) {
	keys := keysFor(testKey("one"), testKey("two"))
	keys[1].Retired = day(2030, 1, 1)
	for _, p := range keyProblems(keys) {
		t.Error(p)
	}

	for name, bad := range map[string][]Key{
		"id not derived":  {{ID: "0000000000000000", Public: keys[0].Public}},
		"short public":    {{ID: keys[0].ID, Public: keys[0].Public[:62]}},
		"repeated id":     {keys[0], keys[0]},
		"retired at noon": {{ID: keys[0].ID, Public: keys[0].Public, Retired: day(2030, 1, 1).Add(12 * time.Hour)}},
	} {
		if len(keyProblems(bad)) == 0 {
			t.Errorf("%s: the invariant check passed a broken table", name)
		}
	}
}
