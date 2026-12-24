package extract

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"slices"
	"strings"
)

// The Word reader: a .docx is a zip of XML parts, and its text is in three of them.

const mainPart = "word/document.xml"

// wordParts are the parts read, in the order a reader meets them. Headers, footers and
// comments are not a document's own words.
var wordParts = []string{mainPart, "word/footnotes.xml", "word/endnotes.xml"}

// maxUnpacked is how much of the parts is read, measured as it is unpacked: what the
// archive says of itself is the file's own claim.
const maxUnpacked = 64 << 20

// Sixty-four megabytes of XML can be a small file and, held at once, gigabytes of memory. So
// one tag, comment or stretch of text is no longer than maxToken, and no element is deeper
// than maxDepth: a written document comes near neither.
const (
	maxToken = 4 << 20
	maxDepth = 1000
)

func docx(ctx context.Context, data []byte, maxText int, left int64) (string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", ErrUnreadable
	}
	files := map[string]*zip.File{}
	for _, f := range archive.File {
		files[f.Name] = f
	}
	if files[mainPart] == nil {
		return "", ErrUnsupported
	}
	w := wordText{max: maxText}
	for _, name := range wordParts {
		f := files[name]
		if f == nil {
			continue
		}
		part, err := f.Open()
		if err != nil {
			return "", ErrUnreadable
		}
		err = w.read(&bounded{ctx: ctx, r: part, left: &left})
		part.Close()
		if errors.Is(err, ErrTooMuch) {
			return "", err
		}
		if err != nil {
			return "", ErrUnreadable
		}
	}
	return w.out.String(), nil
}

// bounded stops a read at the limit left, at the length of one token, and at the context's
// end. What reads it sets token anew before each.
type bounded struct {
	ctx   context.Context
	r     io.Reader
	left  *int64
	token int64
}

func (b *bounded) Read(p []byte) (int, error) {
	if err := b.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := b.r.Read(p)
	*b.left -= int64(n)
	b.token -= int64(n)
	if *b.left < 0 || b.token < 0 {
		return 0, ErrUnreadable
	}
	return n, err
}

// notRead are the elements whose whole content a reader does not see: text deleted or moved
// away, a field's instructions, and the copy of a drawing kept for older programs.
var notRead = []string{"del", "moveFrom", "delText", "instrText", "delInstrText", "Fallback"}

// wordText gathers the text of a Word file's parts.
type wordText struct {
	out strings.Builder
	max int
}

// read reads one part. A paragraph's text is gathered until it ends and written with a blank
// line after it. A text box stands inside another paragraph's run, so its paragraphs are
// held back until that one ends: written where they stand, they would cut its sentence.
//
// A run marked as hidden is not read: no reader sees it, and three hidden letters inside a
// word would carry the word past the check. One hidden by a named style is read.
func (w *wordText) read(part *bounded) error {
	dec := xml.NewDecoder(part)
	var open []string            // the elements open here, by local name
	var texts []*strings.Builder // the paragraphs open here, the outermost first
	var held []string            // the paragraphs of its text boxes
	unseen := 0                  // how deep the element stands that is not read, or zero
	parent := func(up int) string {
		if len(open) < up {
			return ""
		}
		return open[len(open)-up]
	}
	write := func(paragraph string) error {
		if strings.TrimSpace(paragraph) == "" {
			return nil
		}
		w.out.WriteString(paragraph)
		w.out.WriteString("\n\n")
		if w.out.Len() > w.max+len("\n\n") {
			return ErrTooMuch
		}
		return nil
	}
	add := func(s string) {
		if len(texts) > 0 {
			texts[len(texts)-1].WriteString(s)
		}
	}
	for {
		part.token = maxToken
		token, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case xml.StartElement:
			name := t.Name.Local
			if len(open) == maxDepth {
				return ErrUnreadable
			}
			switch {
			case unseen > 0:
			case slices.Contains(notRead, name):
				unseen = len(open) + 1
			case name == "vanish" && parent(1) == "rPr" && parent(2) == "r" && on(t):
				unseen = len(open) - 1 // the run
			case name == "p":
				texts = append(texts, new(strings.Builder))
			case parent(1) == "r": // a tab in a paragraph's settings is a tab stop
				switch name {
				case "tab":
					add("\t")
				case "br", "cr":
					add("\n")
				case "noBreakHyphen":
					add("-")
				case "sym": // a character of a symbol font, which has no letter of its own
					add(" ")
				}
			}
			open = append(open, name)
		case xml.EndElement:
			open = open[:len(open)-1]
			if unseen > 0 {
				if len(open) < unseen {
					unseen = 0
				}
				continue
			}
			if t.Name.Local != "p" {
				continue
			}
			last := texts[len(texts)-1].String()
			if texts = texts[:len(texts)-1]; len(texts) > 0 {
				if strings.TrimSpace(last) != "" {
					held = append(held, last)
				}
				continue
			}
			for _, paragraph := range append([]string{last}, held...) {
				if err := write(paragraph); err != nil {
					return err
				}
			}
			held = nil
		case xml.CharData:
			if unseen == 0 && parent(1) == "t" {
				add(string(t))
			}
		}
	}
}

// on reports whether a setting that is there is on: it is, unless its value says not.
func on(setting xml.StartElement) bool {
	for _, a := range setting.Attr {
		if a.Name.Local == "val" {
			return a.Value != "0" && a.Value != "false" && a.Value != "off"
		}
	}
	return true
}
