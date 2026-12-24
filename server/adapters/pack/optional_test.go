package pack

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// lexiconWith is a lexicon file of one list per given body. Each body is the inside of a
// list object, written by hand so a test controls which fields are present.
func lexiconWith(lists ...string) []byte {
	return []byte(`{"lists":[{` + strings.Join(lists, `},{`) + `}]}`)
}

const oneTerm = `"terms":[{"term":"cure","profiles":["core","teaching_profile"],"claim_phrase_only":false}]`

// TestTheOptionalListFieldIsCarried holds a list's operator_option through the loader and
// the signer: true is carried and written between rule and terms; absent and an explicit
// false both load false and are written back as absent; and the two fields a list must
// carry are still refused when missing.
func TestTheOptionalListFieldIsCarried(t *testing.T) {
	priv := testKey("optional field")
	issuedAt := day(2026, 10, 4)

	data := testData(t)
	data[fileLexicon] = lexiconWith(
		`"id":"list_with_it","rule":"CCR-12","operator_option":true,`+oneTerm,
		`"id":"list_without_it","rule":"CCR-11",`+oneTerm,
		`"id":"list_with_false","rule":"CCR-10","operator_option":false,`+oneTerm,
	)
	files, err := Sign(data, priv, versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	p, err := load(files, keysFor(priv))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(p.Lexicon) != 3 {
		t.Fatalf("loaded %d lists, want 3", len(p.Lexicon))
	}
	for i, want := range []bool{true, false, false} {
		if got := p.Lexicon[i].OperatorOption; got != want {
			t.Errorf("list %s: OperatorOption is %v, want %v", p.Lexicon[i].ID, got, want)
		}
	}

	out := string(files[fileLexicon])
	if n := strings.Count(out, "operator_option"); n != 1 {
		t.Errorf("the canonical file names operator_option %d times, want once, on the list that carries it:\n%s", n, out)
	}
	between := "\"rule\": \"CCR-12\",\n      \"operator_option\": true,\n      \"terms\": ["
	if !strings.Contains(out, between) {
		t.Errorf("operator_option is not written between rule and terms:\n%s", out)
	}
	// The canonical form of a list without the field is the form it had before the field.
	var doc struct {
		Lists []map[string]json.RawMessage `json:"lists"`
	}
	if err := json.Unmarshal(files[fileLexicon], &doc); err != nil {
		t.Fatal(err)
	}
	for _, i := range []int{1, 2} {
		if _, ok := doc.Lists[i]["operator_option"]; ok {
			t.Errorf("list %d is written with operator_option, though it is false", i)
		}
	}

	// A planted control for the refusals below: the same shape with both fields loads.
	control := testData(t)
	control[fileLexicon] = lexiconWith(`"id":"a_list","rule":"CCR-11",` + oneTerm)
	if _, err := Sign(control, priv, versionFor(issuedAt), "draft", issuedAt); err != nil {
		t.Fatalf("the control list is refused: %v", err)
	}
	for name, body := range map[string]string{
		"rule":  `"id":"a_list",` + oneTerm,
		"terms": `"id":"a_list","rule":"CCR-11"`,
		"id":    `"rule":"CCR-11",` + oneTerm,
	} {
		bad := testData(t)
		bad[fileLexicon] = lexiconWith(body)
		_, err := Sign(bad, priv, versionFor(issuedAt), "draft", issuedAt)
		if !errors.Is(err, ErrSign) || !strings.Contains(err.Error(), "."+name+" is missing") {
			t.Errorf("Sign on a list with no %s: %v, want a refusal naming the missing field", name, err)
		}
		// And the loader, on a pack signed round the signer's own check.
		refused := resign(t, signed(t, priv, issuedAt), priv, func(f map[string][]byte) { f[fileLexicon] = lexiconWith(body) }, nil)
		_, err = load(refused, keysFor(priv))
		if !errors.Is(err, ErrMalformed) || !strings.Contains(err.Error(), "."+name+" is missing") {
			t.Errorf("Load on a list with no %s: %v, want ErrMalformed naming the missing field", name, err)
		}
	}

	// An unknown field beside the optional one is still refused.
	extra := testData(t)
	extra[fileLexicon] = lexiconWith(`"id":"a_list","rule":"CCR-11","operator_choice":true,` + oneTerm)
	if _, err := Sign(extra, priv, versionFor(issuedAt), "draft", issuedAt); !errors.Is(err, ErrSign) {
		t.Errorf("Sign on a list with an unknown field: %v, want a refusal", err)
	}
	if bytes.Contains(files[fileLexicon], []byte("operator_choice")) {
		t.Error("the control is not a control")
	}
}
