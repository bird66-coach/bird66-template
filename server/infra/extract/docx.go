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

// bounded stops a read at the limit left, and at the context's end.
type bounded struct {
	ctx  context.Context
	r    io.Reader
	left *int64
}

func (b *bounded) Read(p []byte) (int, error) {
	if err := b.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := b.r.Read(p)
	if *b.left -= int64(n); *b.left < 0 {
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
func (w *wordText) read(part io.Reader) error {
	dec := xml.NewDecoder(part)
	var open []string            // the elements open here, by local name
	var texts []*strings.Builder // the paragraphs open here, the outermost first
	var held []string            // the paragraphs of its text boxes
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
			if slices.Contains(notRead, name) {
				if err := dec.Skip(); err != nil {
					return err
				}
				continue
			}
			if name == "p" {
				texts = append(texts, new(strings.Builder))
			}
			if len(open) > 0 && open[len(open)-1] == "r" { // a tab in a paragraph's settings is a tab stop
				switch name {
				case "tab":
					add("\t")
				case "br", "cr":
					add("\n")
				case "noBreakHyphen":
					add("-")
				}
			}
			open = append(open, name)
		case xml.EndElement:
			open = open[:len(open)-1]
			if t.Name.Local != "p" {
				continue
			}
			last := texts[len(texts)-1].String()
			if texts = texts[:len(texts)-1]; len(texts) > 0 {
				held = append(held, last)
				continue
			}
			for _, paragraph := range append([]string{last}, held...) {
				if err := write(paragraph); err != nil {
					return err
				}
			}
			held = nil
		case xml.CharData:
			if len(open) > 0 && open[len(open)-1] == "t" {
				add(string(t))
			}
		}
	}
}
