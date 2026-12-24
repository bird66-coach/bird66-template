package extract

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/klippa-app/go-pdfium"
	pdfiumerrors "github.com/klippa-app/go-pdfium/errors"
	"github.com/klippa-app/go-pdfium/requests"
	"github.com/klippa-app/go-pdfium/webassembly"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/experimental"
)

// The PDF reader: PDFium, compiled to WebAssembly and run by wazero's interpreter. This is
// the one file that names either library.

// maxPages is the sandbox's memory, in pages of 64 KiB: 256 MiB.
const maxPages = 4096

// runtime is how the sandbox runs. The interpreter and not the compiler: it needs a third of
// the memory, and reads a whole budget's text inside Limit. Without the last setting a
// deadline would stop nothing.
func runtime() wazero.RuntimeConfig {
	return wazero.NewRuntimeConfigInterpreter().
		WithCoreFeatures(api.CoreFeaturesV2 | experimental.CoreFeaturesExceptionHandling).
		WithMemoryLimitPages(maxPages).
		WithCloseOnContextDone(true)
}

// sandbox is what a PDF is read in. An empty file system is said outright: left out, the
// library mounts the whole of this machine's. Its output is thrown away, since it can quote
// the file.
func sandbox(ctx context.Context) webassembly.Config {
	return webassembly.Config{
		Context: ctx, MaxTotal: 1,
		RuntimeConfig: runtime(), FSConfig: wazero.NewFSConfig(),
		Stdout: io.Discard, Stderr: io.Discard,
	}
}

// pdf reads a PDF's pages in order, one line feed between two. The sandbox is made for the
// one file and closed after it.
func pdf(ctx context.Context, data []byte, maxText int) (r Result, err error) {
	defer func() {
		if recover() != nil {
			r, err = Result{}, ErrUnreadable
		}
	}()
	pool, err := webassembly.Init(sandbox(ctx))
	if err != nil {
		return Result{}, ErrUnreadable
	}
	defer pool.Close()
	reader, err := pool.GetInstanceWithContext(ctx)
	if err != nil {
		return Result{}, ErrUnreadable
	}
	return pages(reader, data, maxText)
}

func pages(reader pdfium.Pdfium, data []byte, maxText int) (Result, error) {
	doc, err := reader.OpenDocument(&requests.OpenDocument{File: &data})
	switch {
	case errors.Is(err, pdfiumerrors.ErrPassword), errors.Is(err, pdfiumerrors.ErrSecurity):
		return Result{}, ErrLocked
	case err != nil:
		return Result{}, ErrUnreadable
	}
	count, err := reader.FPDF_GetPageCount(&requests.FPDF_GetPageCount{Document: doc.Document})
	if err != nil || count.PageCount == 0 {
		return Result{}, ErrUnreadable
	}
	var r Result
	var text strings.Builder
	for i := range count.PageCount {
		page, err := reader.GetPageText(&requests.GetPageText{
			Page: requests.Page{ByIndex: &requests.PageByIndex{Document: doc.Document, Index: i}},
		})
		if err != nil {
			return Result{}, ErrUnreadable
		}
		read := oneLineFeed(page.Text)
		if strings.TrimSpace(read) == "" {
			r.EmptyPages++
			continue
		}
		if text.Len() > 0 {
			text.WriteByte('\n')
		}
		text.WriteString(read)
		if text.Len() > maxText {
			return Result{}, ErrTooMuch
		}
	}
	r.Text = text.String()
	return r, nil
}
