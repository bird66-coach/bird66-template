package core

import (
	"errors"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestCleanDocument(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"every line ending is a line feed", "a\r\nb\rc\fd\ve\u0085f\u2028g\u2029h", "a\nb\nc\nd\ne\nf\ng\nh"},
		{"control characters go, but the tab stays", "a\x00\x07b\u009fc\td", "abc\td"},
		{"marks that show nothing go", "a\u200bb\ufeffc\u061cd\u200e\u200fe\u202a\u202ef\u2060\u2064g\u2066\u2069h\u180ei\ufff9j", "abcdefghij"},
		{"nor do blank letters and variation selectors stay", "a\u034fb\u115fc\u1160d\u3164e\uffa0f\ufe0fg\U000e0100h\U000e01efi\u180bj\u17b5k", "abcdefghijk"},
		{"a sentence in tag characters goes", "a\U000e0041\U000e0062\U000e007fb", "ab"},
		{"every other space is a space", "a\u00a0b\u2003c\u202fd\u3000e", "a b c d e"},
		{"a soft hyphen at a line's end is a hyphen", "anx\u00ad\niety", "anx-\niety"},
		{"and with a space after it", "anx\u00ad \niety", "anx-\niety"},
		{"any other soft hyphen goes", "anx\u00adiety", "anxiety"},
		{"PDFium's mark of a hyphen is one, and its line feed", "self\u0002harm", "self-\nharm"},
		{"with the line feed that follows it", "self\u0002\nharm", "self-\nharm"},
		{"and its other mark", "self\ufffeharm", "self-\nharm"},
		{"the two typographic hyphens are hyphens", "a\u2010\nb\u2011c", "a-\nb-c"},
		{"joined letters are letters", "\ufb00 \ufb01 \ufb02 \ufb03 \ufb04 \ufb05 \ufb06", "ff fi fl ffi ffl st st"},
		{"a joiner goes from English", "anx\u200c\u200diety", "anxiety"},
		{"and stays in Persian", "\u0645\u06cc\u200c\u062e\u0648\u0627\u0647\u0645", "\u0645\u06cc\u200c\u062e\u0648\u0627\u0647\u0645"},
		{"but not at a word's end there", "\u0645\u06cc\u200c \u062e", "\u0645\u06cc \u062e"},
		{"a joiner beside another mark that goes", "\u0645\u200b\u200c\u200b\u062e", "\u0645\u200c\u062e"},
		{"spaces at a line's end go, and at its start stay", "a \t\n  b\n", "a\n  b"},
		{"one blank line at most, and none at the ends", "\n \n  a\n\n \n\nb\n\n", "  a\n\nb"},
	} {
		if got := CleanDocument(c.in); got != c.want {
			t.Errorf("%s: %q gives %q, want %q", c.name, c.in, got, c.want)
		}
	}

	// Cleaning twice is cleaning once: the strict reader refuses a stored document otherwise.
	pieces := []rune("ab-  \t\n\n\r\f\v.\x00\x02\u0085\u00a0\u00ad\u00ad\u2010\u2011\u2028\u2029\u200b\u200c\u200d\u200c\u200d\u200e\u202a\u2060\ufeff\ufffe\ufb01\ufb06\u0645\u062e\u0301\ufffd\U000e0041\u034f\ufe0f\u3164")
	random := rand.New(rand.NewSource(36))
	for range 300_000 {
		runes := make([]rune, 1+random.Intn(9))
		for i := range runes {
			runes[i] = pieces[random.Intn(len(pieces))]
		}
		once := CleanDocument(string(runes))
		if twice := CleanDocument(once); twice != once {
			t.Fatalf("%q cleans to %q and again to %q", string(runes), once, twice)
		}
	}
}

func TestUnreadableText(t *testing.T) {
	nineteen := strings.Repeat("a ", 19)
	for _, hidden := range []string{"\ufffd", "\ue000", "\U000f0000"} {
		if got, err := DocumentText(nineteen + hidden); err != nil || got != nineteen+hidden {
			t.Errorf("one in twenty of %q: %q, %v", hidden, got, err)
		}
		if got, err := DocumentText(nineteen[2:] + hidden); err != FaultUnreadableText || got != "" {
			t.Errorf("one in nineteen of %q: %q, %v; want %v", hidden, got, err, FaultUnreadableText)
		}
	}
	for _, empty := range []string{"", " \n\t\u00a0\r\n", "\u200b\u00ad"} {
		if got, err := DocumentText(empty); err != FaultNoText || got != "" {
			t.Errorf("%q: %q, %v; want %v", empty, got, err, FaultNoText)
		}
	}
}

func TestADocumentsNameIsOneShortLine(t *testing.T) {
	long := strings.Repeat("é", 120)
	for _, c := range []struct {
		in, want string
		err      error
	}{
		{"Course notes", "Course notes", nil},
		{" Course\u00a0notes\u200b ", "Course notes", nil},
		{long, long, nil},
		{long + "e", "", FaultTooLong},
		{strings.Repeat("a", 118) + "\ufb03", "", FaultTooLong}, // three letters once it is cleaned
		{"", "", FaultNoName},
		{" \u200b", "", FaultNoName},
		{"a\nb", "", FaultNotOneLine},
		{"a\u2028b", "", FaultNotOneLine},
		{"a\tb", "", FaultControlCharacter},
		{"a\xff", "", FaultNotUTF8},
	} {
		if got, err := DocumentName(c.in); got != c.want || !errors.Is(err, c.err) {
			t.Errorf("%q: %q, %v; want %q, %v", c.in, got, err, c.want, c.err)
		}
	}
}

func TestADocumentIsReadTwice(t *testing.T) {
	l := compile(t, testLists())
	const claim = "The method reduces "
	for _, c := range []struct {
		name, text string
		want       []string // each finding's rule and passage
	}{
		{"a word broken at a hyphen", claim + "anx-\niety.", []string{"CCR-11 " + claim + "anxiety."}},
		{"at a soft hyphen", claim + "anx\u00ad\niety.", []string{"CCR-11 " + claim + "anxiety."}},
		{"with the second line set in", claim + "anx-\n \tiety.", []string{"CCR-11 " + claim + "anxiety."}},
		{"a word with a hyphen of its own, broken at it", "It looks at self-\n" + "harm.", []string{"CCR-24 It looks at self- harm."}},
		{"a joined letter's two halves", "It is certi-\nfied.", []string{"CCR-12 It is certified."}},
		{"one plain hit beside another word that is broken", "It is " + "cer" + "tified for morn-\ning use.", []string{"CCR-12 It is certified for morn- ing use."}},
		{"nothing to find", "A page to read in the morn-\ning.", nil},
	} {
		found := checkKind(t, l, KindKnowledgeDocument, ProfileTeaching, Document{Name: "Notes", Text: CleanDocument(c.text)})
		if len(found) != len(c.want) {
			t.Errorf("%s: %+v, want %d findings", c.name, found, len(c.want))
			continue
		}
		for i, f := range found {
			if f.Rule+" "+f.Passage != c.want[i] || f.Label != "Notes" || f.Field != "document" {
				t.Errorf("%s: %+v, want %q in the document called Notes", c.name, f, c.want[i])
			}
		}
	}
	name := "Notes on " + "trau" + "ma"
	if found := checkKind(t, l, KindKnowledgeDocument, ProfileTeaching, Document{Name: name, Text: "A page to read."}); len(found) != 1 ||
		found[0].Rule != "CCR-24" || found[0].Passage != name || found[0].Label != name {
		t.Errorf("a term in the name: %+v", found)
	}
}

const anID DocumentID = "abcdefghijklmnopqrstuvwxy2"

func TestTheDocumentFormIsPinned(t *testing.T) {
	d := Document{Name: "Course notes", Text: "# One\n\n  Rowing.\nBread."}
	const golden = "Course notes\n\n# One\n\n  Rowing.\nBread.\n"
	if got, err := Canonical(KindKnowledgeDocument, d); err != nil || string(got) != golden {
		t.Errorf("the canonical form is %q, %v; want %q", got, err, golden)
	}
	if got, err := ParseDocument([]byte(golden)); err != nil || got != d {
		t.Errorf("it reads back as %+v, %v", got, err)
	}
	if got, err := DocumentNameIn([]byte(golden)[:14]); err != nil || got != d.Name {
		t.Errorf("the name at its opening is %q, %v", got, err)
	}
	for name, body := range map[string]string{
		"nothing":                     "",
		"a name alone":                "Course notes\n",
		"no empty line":               "Course notes\nRowing.\n",
		"no last line feed":           "Course notes\n\nRowing.",
		"two":                         "Course notes\n\nRowing.\n\n",
		"no text":                     "Course notes\n\n\n",
		"no name":                     "\n\nRowing.\n",
		"a text that is not clean":    "Course notes\n\nRow\u00ading.\n",
		"a line ending of two":        "Course notes\r\n\r\nRowing.\r\n",
		"a space at a line's end":     "Course notes\n\nRowing. \n",
		"a name that is not clean":    " Course notes\n\nRowing.\n",
		"a text of nothing but signs": "Course notes\n\n\ue000\ue001\n",
	} {
		if got, err := ParseDocument([]byte(body)); !errors.Is(err, ErrKindValue) || got != (Document{}) {
			t.Errorf("%s: %+v, %v; want ErrKindValue", name, got, err)
		}
	}
	for _, opening := range []string{"", "Course notes", "\nRowing.", " Course notes\n"} {
		if got, err := DocumentNameIn([]byte(opening)); !errors.Is(err, ErrKindValue) || got != "" {
			t.Errorf("the name in %q: %q, %v", opening, got, err)
		}
	}
	if _, err := Canonical(KindKnowledgeDocument, Document{Name: "Notes", Text: "Row\u00ading."}); !errors.Is(err, ErrKindValue) {
		t.Errorf("a text that is not clean has a canonical form: %v", err)
	}

	if got := anID.Path(); got != "knowledge/abcdefghijklmnopqrstuvwxy2.txt" {
		t.Errorf("the path is %q", got)
	}
	if id, ok := DocumentAt(anID.Path()); !ok || id != anID {
		t.Errorf("the path reads back as %q, %v", id, ok)
	}
	for _, path := range []string{
		"knowledge/<id>.txt", "knowledge/" + string(anID), "knowledge/" + string(anID) + "a.txt", "knowledge/" + string(anID[1:]) + ".txt",
		"knowledge/" + strings.ToUpper(string(anID)) + ".txt", "knowledge/" + string(anID[1:]) + "1.txt",
		"knowledge/x/" + string(anID) + ".txt", "/" + anID.Path(), anID.Path() + "\n", string(anID) + ".txt",
	} {
		if _, ok := DocumentAt(path); ok {
			t.Errorf("a document may stand at %q", path)
		}
		if _, err := contentPath(path); !errors.Is(err, ErrUnknownPath) {
			t.Errorf("a snapshot may hold %q: %v", path, err)
		}
	}
}

func TestAFindingNamesItsDocument(t *testing.T) {
	l := compile(t, testLists())
	sentence := "It helps with " + "trau" + "ma."
	files := map[string][]byte{}
	const other DocumentID = "bbcdefghijklmnopqrstuvwxy2"
	for id, name := range map[DocumentID]string{anID: "One", other: "Two"} {
		body, err := Canonical(KindKnowledgeDocument, Document{Name: name, Text: sentence})
		if err != nil {
			t.Fatal(err)
		}
		files[id.Path()] = body
	}
	found, ran, err := CheckSnapshot(l, ProfileTeaching, files)
	if err != nil || len(found) != 2 || len(ran) != 2 {
		t.Fatalf("one sentence in two documents: %+v, %+v, %v", found, ran, err)
	}
	for i, label := range []string{"One", "Two"} {
		if f := found[i]; f.Label != label || f.Field != "document" || f.Passage != sentence || f.Rule != "CCR-24" || f.Passage[f.At:f.At+4] != "trau" {
			t.Errorf("finding %d is %+v, want it in the document called %s", i, f, label)
		}
	}

	// Where no space is near, it is cut in a word: never back into the hit.
	const phrase = "a phrase of five words"
	far := strings.Repeat("\u8bfb", 500)
	for name, c := range map[string]struct {
		text string
		at   int
	}{"after": {phrase + far, 0}, "before": {far + phrase, len(far)}, "both": {far + phrase + far, len(far)}} {
		if cut, at := around(c.text, c.at); !strings.HasPrefix(cut[at:], phrase) || utf8.RuneCountInString(cut) != 400 && name == "both" {
			t.Errorf("no space %s the hit: %q, the hit at %d", name, cut, at)
		}
	}

	// A long passage is cut about its hit, at spaces.
	filler := strings.TrimSpace(strings.Repeat("words ", 90))
	for name, hit := range map[string]string{
		"a term in another form": "di" + "agnoses",
		"a construction":         "guar" + "antees",
	} {
		for where, text := range map[string]string{
			"in the middle": filler + " " + hit + " " + filler,
			"at the start":  hit + " " + filler + " " + filler,
			"at the end":    filler + " é " + filler + " " + hit,
		} {
			found := checkKind(t, l, KindKnowledgeDocument, ProfileTeaching, Document{Name: "Notes", Text: text})
			if len(found) != 1 {
				t.Errorf("%s %s: %d findings, want one", name, where, len(found))
				continue
			}
			f := found[0]
			inner := strings.TrimSuffix(strings.TrimPrefix(f.Passage, "…"), "…")
			if n := utf8.RuneCountInString(f.Passage); n > 400 || n < 200 || !strings.HasPrefix(f.Passage[f.At:], hit) || !strings.Contains(text, inner) {
				t.Errorf("%s %s: %d characters, the hit at %d of %q", name, where, n, f.At, f.Passage)
			}
			if strings.HasPrefix(f.Passage, "…") != (where != "at the start") || strings.HasSuffix(f.Passage, "…") != (where != "at the end") ||
				!strings.Contains(" "+text+" ", " "+inner+" ") {
				t.Errorf("%s %s: the cuts are wrong in %q", name, where, f.Passage)
			}
		}
	}
	solid := strings.Repeat("字", 500) + " " + "di" + "agnose " + strings.Repeat("字", 500)
	if f := checkKind(t, l, KindKnowledgeDocument, ProfileTeaching, Document{Name: "Notes", Text: solid})[0]; utf8.RuneCountInString(f.Passage) > 400 || !strings.HasPrefix(f.Passage[f.At:], "di"+"agnose") {
		t.Errorf("a passage with no space near its hit: the hit at %d of %q", f.At, f.Passage)
	}
}
