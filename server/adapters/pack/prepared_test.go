package pack

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// The lexicon lists as the owner ruled them wait beside the pack for the owner's
// signature. Until it lands, these two tests hold the waiting file to the five approved
// edits and to the signer's exact bytes. Both leave with the file, when the signed pack
// arrives.

const preparedLexicon = "../../../pack-awaiting-signature/lexicon.json"

func readLexicon(t *testing.T, path string) lexiconWire {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var lex lexiconWire
	if err := strictDecode(b, &lex); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return lex
}

func listByID(lex lexiconWire, id string) (listWire, bool) {
	for _, l := range lex.Lists {
		if l.ID == id {
			return l, true
		}
	}
	return listWire{}, false
}

func termNames(l listWire) []string {
	var out []string
	for _, t := range l.Terms {
		out = append(out, t.Term)
	}
	return out
}

// TestThePreparedListsAreTheFiveEdits holds the waiting file to the signed lists with the
// five approved edits made and nothing else changed: the condition list's rule, the
// approval list's rule, "certified" added, "stage" removed, and the approval list split
// in two with operator_option on the second alone.
func TestThePreparedListsAreTheFiveEdits(t *testing.T) {
	signed := readLexicon(t, "../../../pack/lexicon.json")
	prepared := readLexicon(t, preparedLexicon)

	// Apply the five edits to the signed lists, here, and expect exactly the waiting file.
	const (
		oldApproval = "approval_terms_for_marks_and_copy"
		fixedID     = "approval_terms_fixed"
		optionID    = "approval_terms_operator_option"
	)
	fixedTerms := []string{"certified safe", "clinically proven", "evidence-based treatment", "guaranteed", "risk-free"}
	optionTerms := []string{"safe", "approved", "compliant", "endorsed"}

	var want []listWire
	for _, l := range signed.Lists {
		switch l.ID {
		case "outcome_terms":
			before := len(l.Terms)
			l.Terms = slices.DeleteFunc(slices.Clone(l.Terms), func(t termWire) bool { return t.Term == "stage" }) // edit (iv)
			if len(l.Terms) != before-1 {
				t.Fatalf("the signed outcome list holds %q %d times, want once", "stage", before-len(l.Terms))
			}
			want = append(want, l)
		case "condition_terms":
			l.Rule = "CCR-24" // edit (iii)
			want = append(want, l)
		case oldApproval:
			fixed := listWire{ID: fixedID, Rule: "CCR-12"}                         // edits (i) and (v)
			option := listWire{ID: optionID, Rule: "CCR-12", OperatorOption: true} // edits (i) and (v)
			for _, term := range l.Terms {
				switch {
				case slices.Contains(fixedTerms, term.Term):
					fixed.Terms = append(fixed.Terms, term)
				case slices.Contains(optionTerms, term.Term):
					option.Terms = append(option.Terms, term)
				default:
					t.Fatalf("the signed approval list holds %q, which neither new list takes", term.Term)
				}
			}
			last := l.Terms[0]
			last.Term = "certified" // edit (ii)
			option.Terms = append(option.Terms, last)
			want = append(want, fixed, option)
		default:
			want = append(want, l)
		}
	}
	if _, ok := listByID(signed, oldApproval); !ok {
		t.Fatalf("the signed lists hold no %s: the comparison read the wrong file", oldApproval)
	}

	if len(prepared.Lists) != len(want) {
		t.Fatalf("the waiting file holds %d lists, want %d", len(prepared.Lists), len(want))
	}
	for i, w := range want {
		got := prepared.Lists[i]
		if got.ID != w.ID || got.Rule != w.Rule || got.OperatorOption != w.OperatorOption {
			t.Errorf("list %d is %s (rule %q, operator_option %v), want %s (rule %q, operator_option %v)",
				i, got.ID, got.Rule, got.OperatorOption, w.ID, w.Rule, w.OperatorOption)
		}
		if !slices.EqualFunc(got.Terms, w.Terms, func(a, b termWire) bool {
			return a.Term == b.Term && a.ClaimPhraseOnly == b.ClaimPhraseOnly && slices.Equal(a.Profiles, b.Profiles)
		}) {
			t.Errorf("list %s holds %q, want %q (or a term's profiles or claim_phrase_only differ)", got.ID, termNames(got), termNames(w))
		}
	}

	// The count the record gives: one term out and one in.
	count := func(lex lexiconWire) (n int) {
		for _, l := range lex.Lists {
			n += len(l.Terms)
		}
		return n
	}
	if count(signed) != count(prepared) {
		t.Errorf("the signed lists hold %d terms and the waiting file %d: want the same, one out and one in", count(signed), count(prepared))
	}
}

// TestThePreparedListsAreCanonicalAndLoad holds the waiting file to the bytes Sign writes,
// and shows that a pack carrying it loads under the key that signed it and under no other.
func TestThePreparedListsAreCanonicalAndLoad(t *testing.T) {
	data := map[string][]byte{}
	for _, name := range DataFiles {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "pack", name))
		if err != nil {
			t.Fatal(err)
		}
		data[name] = b
	}
	prepared, err := os.ReadFile(preparedLexicon)
	if err != nil {
		t.Fatal(err)
	}
	data[fileLexicon] = prepared

	priv := testKey("the prepared lists")
	issuedAt := time.Now().UTC().Truncate(time.Second)
	files, err := Sign(data, priv, versionFor(issuedAt), "draft", issuedAt)
	if err != nil {
		t.Fatalf("Sign on the prepared lists: %v", err)
	}
	if !bytes.Equal(files[fileLexicon], prepared) {
		t.Errorf("Sign rewrote the waiting file: it is not in the signer's canonical form\n got %d bytes, the file is %d", len(files[fileLexicon]), len(prepared))
	}

	p, err := load(files, keysFor(priv))
	if err != nil {
		t.Fatalf("the pack carrying the prepared lists does not load under its own key: %v", err)
	}
	if len(p.Lexicon) != 5 {
		t.Errorf("loaded %d lists, want 5", len(p.Lexicon))
	}
	if _, err := load(files, SupplierKeys); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("under the compiled keys: %v, want ErrUnknownKey: the test's key must never be the supplier's", err)
	}
}
