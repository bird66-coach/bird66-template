// Package extract reads the text out of a document an operator uploads: a PDF, a Word file,
// Markdown or plain text. It keeps nothing and calls nobody. A PDF is read by a library
// compiled to WebAssembly and run in a sandbox with no files, no network and a deadline
// (pdf.go); the rest is the standard library's.
//
// Its errors are the reasons a file is refused, each one fixed: no error of a library's is
// handed on, since one can quote the file.
package extract

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// The reasons a file is not read.
var (
	ErrUnsupported = errors.New("extract: not one of the four formats")
	ErrOldWord     = errors.New("extract: an older Word file")
	ErrLocked      = errors.New("extract: the file is locked with a password")
	ErrUnreadable  = errors.New("extract: the file cannot be read")
	ErrTooSlow     = errors.New("extract: reading the file took too long")
	ErrTooMuch     = errors.New("extract: the file holds more text than is asked for")
)

// Limit is how long one file may take. An ordinary file takes a second or two; the reader
// needs about a minute for as much text as half a million tokens hold.
const Limit = 120 * time.Second

// Result is a file's text, and how many of a PDF's pages held none.
type Result struct {
	Text       string
	EmptyPages int
}

// Text reads a file's text. The format is told by the content alone. It stops with
// ErrTooMuch once the text is longer than maxText bytes, a line ending counted as one, and
// with ErrTooSlow at Limit or at the context's own deadline.
func Text(ctx context.Context, data []byte, maxText int) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, Limit)
	defer cancel()
	r, err := read(ctx, data, maxText)
	switch {
	case err == nil:
		return r, nil // it was read, though the time may just have run out
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return Result{}, ErrTooSlow // whatever the reader made of being stopped
	case ctx.Err() != nil:
		return Result{}, ctx.Err()
	}
	return Result{}, err
}

var (
	pdfMark       = []byte("%PDF-")
	zipMark       = []byte("PK\x03\x04")
	oldOfficeMark = []byte{0xd0, 0xcf, 0x11, 0xe0, 0xa1, 0xb1, 0x1a, 0xe1}
)

// pdfMarkWithin is how far into a file a PDF's header may stand.
const pdfMarkWithin = 1024

func read(ctx context.Context, data []byte, maxText int) (Result, error) {
	switch {
	case bytes.Contains(data[:min(len(data), pdfMarkWithin)], pdfMark):
		r, err := pdf(ctx, data, maxText)
		if errors.Is(err, ErrUnreadable) && !bytes.HasPrefix(data, pdfMark) {
			// A PDF may have bytes before its header, and a text may quote the header. What
			// the PDF reader cannot read and plain can is text.
			if text, textErr := plain(data); textErr == nil {
				return sized(text, maxText)
			}
		}
		return r, err
	case bytes.HasPrefix(data, zipMark):
		text, err := docx(ctx, data, maxText, maxUnpacked)
		return Result{Text: text}, err
	case bytes.HasPrefix(data, oldOfficeMark):
		if bytes.Contains(data, encryptedPackage) {
			return Result{}, ErrLocked
		}
		return Result{}, ErrOldWord
	}
	text, err := plain(data)
	if err != nil {
		return Result{}, err
	}
	return sized(text, maxText)
}

// sized is a text as a result, unless it is longer than was asked for.
func sized(text string, maxText int) (Result, error) {
	if len(text) > maxText {
		return Result{}, ErrTooMuch
	}
	return Result{Text: text}, nil
}

// encryptedPackage is the name of the stream that a Word file saved with a password holds
// its content in. Such a file wears the old signature whatever its age.
var encryptedPackage = utf16LE("EncryptedPackage")

func utf16LE(s string) []byte {
	var out []byte
	for _, u := range utf16.Encode([]rune(s)) {
		out = binary.LittleEndian.AppendUint16(out, u)
	}
	return out
}

// plain reads a text file: UTF-16 when it opens with that mark, and otherwise UTF-8. Text
// that is another format's source is not taken for a document's.
func plain(data []byte) (string, error) {
	var text string
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		text = decode16(data[2:], binary.LittleEndian)
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		text = decode16(data[2:], binary.BigEndian)
	case utf8.Valid(data):
		text = strings.TrimPrefix(string(data), "\ufeff")
	default:
		return "", ErrUnsupported
	}
	if strings.ContainsRune(text, 0) {
		return "", ErrUnsupported
	}
	opening := strings.TrimSpace(text)
	opening = strings.ToLower(opening[:min(len(opening), 16)])
	for _, mark := range []string{`{\rtf`, "<!doctype html", "<html"} {
		if strings.HasPrefix(opening, mark) {
			return "", ErrUnsupported
		}
	}
	return oneLineFeed(text), nil
}

// decode16 reads UTF-16. A half pair is read as U+FFFD, and a last odd byte is left out.
func decode16(data []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = order.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units))
}

// oneLineFeed makes the two-byte line ending one, so that it counts as one.
func oneLineFeed(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
