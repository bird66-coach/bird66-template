package schema_test

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"mentor.example/server/storage/lifetime"
)

// chainTrigger is one chain trigger in the migration: its log and its lock key, in decimal.
var chainTrigger = regexp.MustCompile(`CREATE TRIGGER chain BEFORE INSERT ON ([a-z_]+)\s+FOR EACH ROW EXECUTE FUNCTION log_chain\('(-?[0-9]+)'\)`)

// TestTheChainTriggersTakeTheDeclaredKeys holds the migration's lock-key literals to the
// keys lifetime declares: every advisory lock key is declared there, and none of the four
// may be the instance's or the migrator's. lifetime imports schema, so this test lives
// outside the package.
func TestTheChainTriggersTakeTheDeclaredKeys(t *testing.T) {
	body, err := os.ReadFile("sql/0003_append_only_logs.sql")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, m := range chainTrigger.FindAllStringSubmatch(string(body), -1) {
		key, err := strconv.ParseInt(m[2], 10, 64)
		if err != nil {
			t.Fatalf("the chain trigger on %s takes %q, not a bigint", m[1], m[2])
		}
		if _, dup := got[m[1]]; dup {
			t.Errorf("%s has two chain triggers", m[1])
		}
		got[m[1]] = key
	}
	if len(got) != len(lifetime.ChainKeys) {
		t.Errorf("the migration has %d chain triggers; lifetime declares %d keys", len(got), len(lifetime.ChainKeys))
	}
	for log, want := range lifetime.ChainKeys {
		if got[log] != want {
			t.Errorf("the chain trigger on %s takes %d; lifetime declares %d", log, got[log], want)
		}
	}
}

var revocationLock = regexp.MustCompile(`pg_advisory_xact_lock\((-?[0-9]+)\)`)

// TestTheRevocationNumberTakesTheDeclaredKey holds next_revocation_seq's one lock to the key
// lifetime declares, and that key apart from every other.
func TestTheRevocationNumberTakesTheDeclaredKey(t *testing.T) {
	body, err := os.ReadFile("sql/0012_identity_provider.sql")
	if err != nil {
		t.Fatal(err)
	}
	got := revocationLock.FindAllStringSubmatch(string(body), -1)
	if len(got) != 1 || got[0][1] != strconv.FormatInt(lifetime.RevocationSeqKey, 10) {
		t.Errorf("the migration takes %v; lifetime declares %d", got, lifetime.RevocationSeqKey)
	}
	others := []int64{lifetime.InstanceKey, lifetime.MigratorKey}
	for _, k := range lifetime.ChainKeys {
		others = append(others, k)
	}
	for _, k := range others {
		if k == lifetime.RevocationSeqKey {
			t.Errorf("the key %d is another lock's as well", k)
		}
	}
}
