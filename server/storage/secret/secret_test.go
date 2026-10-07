package secret

import (
	"bytes"
	"errors"
	"regexp"
	"testing"
)

var (
	secretA = []byte("SECRET-TEST-A-0001-xxxxxxxxxxxxxxxxxxxx")
	secretB = []byte("SECRET-TEST-B-0001-xxxxxxxxxxxxxxxxxxxx")
	secretC = []byte("SECRET-TEST-C-0001-xxxxxxxxxxxxxxxxxxxx")
)

var verifierShape = regexp.MustCompile(`^SCRAM-SHA-256\$4096:[A-Za-z0-9+/=]+\$[A-Za-z0-9+/=]+:[A-Za-z0-9+/=]+$`)

func TestEachRoleHasItsOwnPassword(t *testing.T) {
	kinds := []string{"owner", "conversation", "identity", "console", "export", "deletion"}
	seen := map[string]string{}
	for _, k := range kinds {
		role := "t1_1_" + k
		p := Password(secretA, role)
		if other, dup := seen[p]; dup {
			t.Errorf("%s and %s have the same password", role, other)
		}
		seen[p] = role
	}
	if Password(secretA, "t1_1_console") == Password(secretB, "t1_1_console") {
		t.Error("one role has the same password under two secrets")
	}
}

func TestThePasswordIsASCII(t *testing.T) {
	p := Password(secretA, "instance_console")
	if len(p) != 43 {
		t.Errorf("the password is %d characters, want 43", len(p))
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(p) {
		t.Error("the password holds a character outside [A-Za-z0-9_-]")
	}
}

func TestTheVerifierIsAFunctionOfTheSecretAndTheRole(t *testing.T) {
	v := Verifier(secretA, "instance_console")
	if v != Verifier(secretA, "instance_console") {
		t.Error("two calls with one secret and role disagree")
	}
	if v == Verifier(secretA, "instance_identity") {
		t.Error("another role has the same verifier")
	}
	if v == Verifier(secretB, "instance_console") {
		t.Error("another secret gives the same verifier")
	}
	if !verifierShape.MatchString(v) {
		t.Error("the verifier does not have a SCRAM-SHA-256 verifier's shape")
	}
}

// The expected values were computed once by a separate implementation (HMAC, SHA-256 and
// PBKDF2 from another language's standard library, with HKDF written out), from the same
// labels and steps.
func TestTheVerifierMatchesAnIndependentComputation(t *testing.T) {
	secret := []byte("KNOWN-ANSWER-SECRET-0001-xxxxxxxxxxxxxxxx")
	const role = "instance_console"
	const wantPassword = "vh6NcV2WhgcWsB7rt7WHd8pt_mxnhANh74ePMoA9Kdw"
	const wantVerifier = "SCRAM-SHA-256$4096:" +
		"iWNHKnGbTnjP2N4UPa6v9w==" + "$" +
		"X/cmpntXdVRTbVZWCPwl+UJTnn+1M25KftILTO/v1ng=" + ":" +
		"oixYHuTp3ea9U7RJ6arzyS+dlVhZBp9ji6qrbLRC+V8="
	if got := Password(secret, role); got != wantPassword {
		t.Errorf("Password = %q, want the independent computation's", got)
	}
	if got := Verifier(secret, role); got != wantVerifier {
		t.Errorf("Verifier = %q, want the independent computation's", got)
	}
}

func TestASealedValueOpensOnlyForItsColumn(t *testing.T) {
	s := Secrets{Current: secretA}
	sealed, err := Seal(s, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open(s, "a.b_sealed", sealed)
	if err != nil || string(got) != "plain" {
		t.Errorf("Open for its own column = %q, %v", got, err)
	}
	if _, err := Open(s, "a.c_sealed", sealed); !errors.Is(err, ErrOpen) {
		t.Errorf("Open for another column = %v, want ErrOpen", err)
	}
}

func TestAValueSealedUnderThePreviousSecretOpens(t *testing.T) {
	sealed, err := Seal(Secrets{Current: secretA}, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := Open(Secrets{Current: secretB, Previous: secretA}, "a.b_sealed", sealed)
	if err != nil || string(got) != "plain" {
		t.Errorf("Open under {B, A} = %q, %v", got, err)
	}
}

func TestAValueUnderAnUnknownSecretIsRefused(t *testing.T) {
	sealed, err := Seal(Secrets{Current: secretA}, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(Secrets{Current: secretC}, "a.b_sealed", sealed); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("Open under {C} = %v, want ErrUnknownKey", err)
	}
	if _, err := Open(Secrets{Current: secretC, Previous: secretB}, "a.b_sealed", sealed); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("Open under {C, B} = %v, want ErrUnknownKey", err)
	}
}

func TestATamperedValueDoesNotOpen(t *testing.T) {
	s := Secrets{Current: secretA}
	sealed, err := Seal(s, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(sealed)
	flipped[headerSize] ^= 0x01
	if _, err := Open(s, "a.b_sealed", flipped); !errors.Is(err, ErrOpen) {
		t.Errorf("a flipped ciphertext byte = %v, want ErrOpen", err)
	}
	if _, err := Open(s, "a.b_sealed", sealed[:36]); !errors.Is(err, ErrMalformed) {
		t.Errorf("36 bytes = %v, want ErrMalformed", err)
	}
	other := bytes.Clone(sealed)
	other[0] = 0x02
	if _, err := Open(s, "a.b_sealed", other); !errors.Is(err, ErrMalformed) {
		t.Errorf("a first byte of 0x02 = %v, want ErrMalformed", err)
	}
}

func TestResealLeavesACurrentValueAlone(t *testing.T) {
	s := Secrets{Current: secretA}
	sealed, err := Seal(s, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	out, changed, err := Reseal(s, "a.b_sealed", sealed)
	if err != nil {
		t.Fatal(err)
	}
	if changed || !bytes.Equal(out, sealed) {
		t.Errorf("Reseal of a current value: changed %v, same bytes %v", changed, bytes.Equal(out, sealed))
	}
}

func TestResealMovesAPreviousValueToTheCurrentSecret(t *testing.T) {
	sealed, err := Seal(Secrets{Current: secretA}, "a.b_sealed", []byte("plain"))
	if err != nil {
		t.Fatal(err)
	}
	out, changed, err := Reseal(Secrets{Current: secretB, Previous: secretA}, "a.b_sealed", sealed)
	if err != nil {
		t.Errorf("Reseal: %v", err)
		return
	}
	if !changed {
		t.Error("Reseal of a previous value reports no change")
	}
	if len(out) < minSealed || !bytes.Equal(out[1:1+keyIDSize], KeyID(secretB)) {
		t.Error("the re-sealed value does not carry the current secret's key identifier")
	}
	if got, err := Open(Secrets{Current: secretB}, "a.b_sealed", out); err != nil || string(got) != "plain" {
		t.Errorf("the re-sealed value under {B} = %q, %v", got, err)
	}
}

func TestEachSecretHasItsOwnKeyID(t *testing.T) {
	if bytes.Equal(KeyID(secretA), KeyID(secretB)) {
		t.Error("two secrets have one key identifier")
	}
	if len(KeyID(secretA)) != keyIDSize {
		t.Errorf("the key identifier is %d bytes, want %d", len(KeyID(secretA)), keyIDSize)
	}
}
