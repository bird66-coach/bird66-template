package extract

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"

	"mentor.example/server/infra/extract/extracttest"
)

// The three PDFs in testdata are the ones a test cannot write simply, each of made-up words.
// typeset.pdf was printed by a browser, with a word broken at a line's end at a soft hyphen
// and another at its own. locked.pdf wants a password. scanned.pdf is a page that is only an
// image.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// plenty is more text than any test's file holds.
const plenty = 1 << 20

func utf16Text(order binary.AppendByteOrder, s string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune("\ufeff" + s)) {
		out = order.AppendUint16(out, u)
	}
	return out
}

func TestEachFormatIsRead(t *testing.T) {
	const one, two = "The first page is about rowing.", "The second is about bread."
	for name, data := range map[string][]byte{
		"a PDF":                extracttest.PDF(one, two),
		"a Word file":          extracttest.Word(one, two),
		"Markdown":             []byte("# " + one + "\n\n" + two + "\n"),
		"plain text":           []byte(one + "\r\n" + two),
		"UTF-8 with a mark":    []byte("\ufeff" + one + "\n" + two),
		"UTF-16, little first": utf16Text(binary.LittleEndian, one+"\r\n"+two),
		"UTF-16, big first":    utf16Text(binary.BigEndian, one+"\n"+two),
	} {
		got, err := Text(context.Background(), data, plenty)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if words := strings.Join(strings.Fields(strings.TrimPrefix(got.Text, "# ")), " "); words != one+" "+two {
			t.Errorf("%s: read %q", name, got.Text)
		}
		if strings.Contains(got.Text, "\r\n") || strings.HasPrefix(got.Text, "\ufeff") {
			t.Errorf("%s: a line ending or a mark is left in %q", name, got.Text)
		}
	}
	if got, err := Text(context.Background(), []byte("# A *heading*\n"), plenty); err != nil || got.Text != "# A *heading*\n" {
		t.Errorf("Markdown is not kept as it is written: %q, %v", got.Text, err)
	}
	if got, err := Text(context.Background(), nil, plenty); err != nil || got != (Result{}) {
		t.Errorf("an empty file: %+v, %v", got, err)
	}
}

func TestAFormatIsToldByItsContent(t *testing.T) {
	old := string(oldOfficeMark)
	for _, c := range []struct {
		name string
		data []byte
		want error
	}{
		{"a PDF after some other bytes", append([]byte(strings.Repeat("x", 1000)+"\n"), extracttest.PDF("Rowing.")...), nil},
		{"an old Word file", []byte(old + strings.Repeat("\x00", 600)), ErrOldWord},
		{"a Word file saved with a password", []byte(old + "\x00\x00" + string(encryptedPackage) + "\x00"), ErrLocked},
		{"a spreadsheet", extracttest.WordParts(map[string]string{"xl/workbook.xml": "<workbook/>"}), ErrUnsupported},
		{"RTF", []byte(`{\rtf1\ansi Rowing.}`), ErrUnsupported},
		{"HTML", []byte("\n <!DOCTYPE HTML><p>Rowing.</p>"), ErrUnsupported},
		{"HTML with no doctype", []byte("<HTML><p>Rowing.</p>"), ErrUnsupported},
		{"HTML in UTF-16", utf16Text(binary.LittleEndian, "<html><p>Rowing.</p>"), ErrUnsupported},
		{"zero bytes", []byte("Row\x00ing."), ErrUnsupported},
		{"neither encoding", []byte("Row\xff\xfeing."), ErrUnsupported},
		{"text that names a format further in", []byte("A page about <html> and PK\x03\x04."), nil},
		{"text that quotes a PDF's header", []byte("# Notes on files\n\nA PDF opens with the bytes %PDF-1.4 and ends with %%EOF.\n"), nil},
		{"bytes that quote a PDF's header and are no text", []byte("x %PDF-1.4 \x00\x01\x02"), ErrUnreadable},
	} {
		got, err := Text(context.Background(), c.data, plenty)
		if !errors.Is(err, c.want) || (c.want != nil && got != (Result{})) || (c.want == nil && got.Text == "") {
			t.Errorf("%s: %+v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

func TestABadFileIsRefusedByItsReason(t *testing.T) {
	whole := extracttest.PDF("Rowing.")
	word := extracttest.Word("Rowing.")
	for _, c := range []struct {
		name string
		data []byte
		want error
	}{
		{"a PDF cut short", whole[:120], ErrUnreadable},
		{"noise after a PDF's mark", append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0xfe, 1, 0x80, '<'}, 500)...), ErrUnreadable},
		{"a locked PDF", fixture(t, "locked.pdf"), ErrLocked},
		{"a zip cut short", word[:len(word)-30], ErrUnreadable},
		{"a Word file with broken XML", extracttest.WordParts(map[string]string{mainPart: "<w:document><w:p>Rowing"}), ErrUnreadable},
	} {
		if got, err := Text(context.Background(), c.data, plenty); !errors.Is(err, c.want) || got != (Result{}) {
			t.Errorf("%s: %+v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

func TestWordTextIsWhatAReaderSees(t *testing.T) {
	run := func(s string) string { return "<w:r><w:t>" + s + "</w:t></w:r>" }
	p := func(s string) string { return "<w:p>" + s + "</w:p>" }
	body := p(`<w:pPr><w:tabs><w:tab w:val="left" w:pos="720"/></w:tabs></w:pPr>`+run("Kept,")+`<w:ins>`+run(" and put in.")+`</w:ins>`+
		`<w:del><w:r><w:delText>Deleted.</w:delText></w:r></w:del><w:moveFrom>`+run("Moved away.")+`</w:moveFrom>`) +
		p(`<w:r><w:instrText>HYPERLINK</w:instrText></w:r>`+run("One")+`<w:r><w:tab/><w:t>two</w:t><w:br/><w:t>three</w:t></w:r>`) +
		p(`<w:pPr><w:rPr><w:vanish/></w:rPr></w:pPr>`+run("tr")+`<w:r><w:rPr><w:b/><w:vanish/></w:rPr><w:t>x</w:t><w:tab/></w:r><w:r><w:rPr><w:vanish w:val="0"/></w:rPr><w:t>ue</w:t><w:sym w:font="Wingdings" w:char="F0E0"/><w:t>so</w:t></w:r>`) +
		p(run("well")+`<w:r><w:noBreakHyphen/><w:t>made, anx</w:t><w:softHyphen/><w:t>ious</w:t></w:r>`) +
		p(run("Before the box")+`<w:r><mc:AlternateContent><mc:Choice><wps:txbx><w:txbxContent>`+p(run("In the box."))+
			`</w:txbxContent></wps:txbx></mc:Choice><mc:Fallback>`+p(run("In the box, again."))+`</mc:Fallback></mc:AlternateContent></w:r>`+run(" and after it.")) +
		`<w:tbl><w:tr><w:tc>` + p(run("A cell.")) + `</w:tc><w:tc>` + p(run("Another.")) + `</w:tc></w:tr></w:tbl>` + p("")
	data := extracttest.WordParts(map[string]string{
		mainPart:             extracttest.WordPart(body),
		"word/footnotes.xml": extracttest.WordPart(p(run("A footnote."))),
		"word/endnotes.xml":  extracttest.WordPart(p(run("An endnote."))),
		"word/header1.xml":   extracttest.WordPart(p(run("A header."))),
		"word/comments.xml":  extracttest.WordPart(p(run("A comment."))),
	})
	const want = "Kept, and put in.\n\nOne\ttwo\nthree\n\ntrue so\n\nwell-made, anxious\n\nBefore the box and after it.\n\nIn the box.\n\n" +
		"A cell.\n\nAnother.\n\nA footnote.\n\nAn endnote.\n\n"
	got, err := Text(context.Background(), data, plenty)
	if err != nil || got.Text != want {
		t.Errorf("read %q, %v; want %q", got.Text, err, want)
	}
}

func TestTheReaderIsBounded(t *testing.T) {
	near, cancel := context.WithDeadline(context.Background(), time.Now().Add(5*time.Millisecond))
	defer cancel()
	if got, err := Text(near, extracttest.PDF("Rowing."), plenty); !errors.Is(err, ErrTooSlow) || got != (Result{}) {
		t.Errorf("a PDF at its deadline: %+v, %v", got, err)
	}
	past, end := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer end()
	if _, err := Text(past, extracttest.Word("Rowing."), plenty); !errors.Is(err, ErrTooSlow) {
		t.Errorf("a Word file past its deadline: %v", err)
	}
	if got, err := Text(past, []byte("Rowing."), plenty); err != nil || got.Text != "Rowing." {
		t.Errorf("text that was read as the time ran out: %+v, %v", got, err)
	}
	gone, stop := context.WithCancel(context.Background())
	stop()
	if _, err := Text(gone, extracttest.Word("Rowing."), plenty); !errors.Is(err, context.Canceled) {
		t.Errorf("a caller that has gone: %v", err)
	}

	const line = "Twenty letters here."
	for name, data := range map[string][]byte{
		"a PDF": extracttest.PDF(line, line, line), "a Word file": extracttest.Word(line, line, line), "text": []byte(line + line + line),
	} {
		if got, err := Text(context.Background(), data, 2*len(line)); !errors.Is(err, ErrTooMuch) || got != (Result{}) {
			t.Errorf("%s past the bound: %+v, %v", name, got, err)
		}
	}
	if _, err := Text(context.Background(), []byte("a\r\nb"), 3); err != nil {
		t.Errorf("a line ending counts for more than one: %v", err)
	}

	// bulk is a Word file with n bytes of comments, none longer than a mebibyte.
	const rowing = "<w:p><w:r><w:t>Rowing.</w:t></w:r></w:p>"
	comments := func(n int) string {
		var out strings.Builder
		for left := n; left > 0; {
			one := min(left, 1<<20)
			if rest := left - one; rest > 0 && rest < len("<!---->") {
				one -= len("<!---->")
			}
			out.WriteString("<!--" + strings.Repeat("x", one-len("<!---->")) + "-->")
			left -= one
		}
		return out.String()
	}
	bulk := func(n int) []byte {
		return extracttest.WordParts(map[string]string{mainPart: extracttest.WordPart(comments(n) + rowing)})
	}
	if got, err := Text(context.Background(), bulk(maxUnpacked), plenty); !errors.Is(err, ErrUnreadable) || got != (Result{}) {
		t.Errorf("a part past the limit: %+v, %v", got, err)
	}
	// The two sides of the limit, at a small one: 64 MiB of XML is some twenty seconds under
	// the race detector, so it is read once.
	const small = 1 << 20
	outside := len(extracttest.WordPart(rowing))
	if got, err := docx(context.Background(), bulk(small-outside), plenty, small); err != nil || got != "Rowing.\n\n" {
		t.Errorf("a part of the limit's size: %q, %v", got, err)
	}
	if got, err := docx(context.Background(), bulk(small-outside+1), plenty, small); !errors.Is(err, ErrUnreadable) || got != "" {
		t.Errorf("a part one byte past it: %q, %v", got, err)
	}
	two := extracttest.WordParts(map[string]string{
		mainPart: extracttest.WordPart(comments(small/2) + rowing), "word/footnotes.xml": extracttest.WordPart(comments(small / 2)),
	})
	if got, err := docx(context.Background(), two, plenty, small); !errors.Is(err, ErrUnreadable) || got != "" {
		t.Errorf("two parts past it together: %q, %v", got, err)
	}

	// A small file that would be gigabytes in memory: one tag without end, and tags in tags.
	deep := func(n int) string { return strings.Repeat("<w:x>", n) + strings.Repeat("</w:x>", n) }
	for name, c := range map[string]struct {
		body string
		want error
	}{
		"one long tag":              {"<w:x " + strings.Repeat(`b="" `, maxToken/4) + "/>" + rowing, ErrUnreadable},
		"tags too deep":             {deep(maxDepth) + rowing, ErrUnreadable},
		"tags too deep, not read":   {"<w:del>" + deep(maxDepth) + "</w:del>" + rowing, ErrUnreadable},
		"tags as deep as they come": {deep(maxDepth-2) + rowing, nil},
	} {
		got, err := docx(context.Background(), extracttest.WordParts(map[string]string{mainPart: extracttest.WordPart(c.body)}), plenty, maxUnpacked)
		if !errors.Is(err, c.want) || (err == nil) != (got == "Rowing.\n\n") {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}

// loop is a WebAssembly module whose one export, "f", never returns.
var loop = []byte{
	0, 'a', 's', 'm', 1, 0, 0, 0,
	1, 4, 1, 0x60, 0, 0, // one type: no parameter, no result
	3, 2, 1, 0, // one function of it
	7, 5, 1, 1, 'f', 0, 0, // exported
	10, 9, 1, 7, 0, 3, 0x40, 0x0c, 0, 0x0b, 0x0b, // loop, branch to the loop, end
}

func TestADeadlineReachesTheSandbox(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	sandboxed := wazero.NewRuntimeWithConfig(context.Background(), sandbox(ctx).RuntimeConfig)
	mod, err := sandboxed.Instantiate(ctx, loop)
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan error, 1)
	go func() {
		_, err := mod.ExportedFunction("f").Call(ctx)
		stopped <- err
	}()
	select {
	case err := <-stopped:
		if err == nil {
			t.Error("a loop with no end returned")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the deadline did not stop a loop with no end")
	}
}

func TestAHyphenAtALinesEnd(t *testing.T) {
	got, err := Text(context.Background(), fixture(t, "typeset.pdf"), plenty)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"reduces anx\u2010\niety.", "self\u0002harm"} {
		if !strings.Contains(got.Text, want) {
			t.Errorf("%q is not in %q: core.CleanDocument reads both forms, so a change here is a change to make there", want, got.Text)
		}
	}
}

func TestTheSandboxHasNothing(t *testing.T) {
	c := sandbox(context.Background())
	if c.FSConfig == nil || !reflect.DeepEqual(c.FSConfig, wazero.NewFSConfig()) {
		t.Errorf("the sandbox is given a file system: %+v; left out, it is the whole machine's", c.FSConfig)
	}
	if c.Stdout != io.Discard || c.Stderr != io.Discard {
		t.Error("the sandbox writes somewhere")
	}

	// And nothing reaches the process's own output while a damaged file is read.
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = write, write
	_, err = Text(context.Background(), append(extracttest.PDF("Rowing.")[:200], "endobj trailer <<"...), plenty)
	os.Stdout, os.Stderr = stdout, stderr
	write.Close()
	said, readErr := io.ReadAll(read)
	if !errors.Is(err, ErrUnreadable) || readErr != nil || len(said) != 0 {
		t.Errorf("a damaged file: %v, and %q was written (%v)", err, said, readErr)
	}
}

func TestEmptyPagesAreCounted(t *testing.T) {
	got, err := Text(context.Background(), extracttest.PDF("", "Rowing.", ""), plenty)
	if err != nil || got != (Result{Text: "Rowing.", EmptyPages: 2}) {
		t.Errorf("one page of text and two without: %+v, %v", got, err)
	}
	got, err = Text(context.Background(), fixture(t, "scanned.pdf"), plenty)
	if err != nil || got != (Result{EmptyPages: 1}) {
		t.Errorf("a page that is only an image: %+v, %v", got, err)
	}
}

// TestACancelledSandboxReadsNothing holds that the sandbox is made on the caller's context,
// so that a deadline reaches the PDF reader itself and not only the loop of the test above:
// once the context is done, a reader that was ready reads nothing. A release of the library
// that no longer derives its workers' context from the one it is given goes red here.
func TestACancelledSandboxReadsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	pool, err := webassembly.Init(sandbox(ctx))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	reader, err := pool.GetInstanceWithContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if got, err := pages(reader, extracttest.PDF("Rowing."), plenty); err == nil || got != (Result{}) {
		t.Errorf("a reader whose context is done read %+v, %v", got, err)
	}
}
