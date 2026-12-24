package app

import (
	"context"
	"encoding/base32"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/infra/extract"
	"mentor.example/server/storage/console"
)

// The knowledge base (FR-36, FR-37). An upload is a save like any other: write.go runs it,
// and what is a document's own is here. The file is read to text, the text is cleaned and
// checked, and the text alone is kept.

// ErrBusy is an upload while another one's file is being read. One is read at a time: a
// reader holds a quarter of a gigabyte.
var ErrBusy = errors.New("app: another file is being read")

// The bounds of an upload.
const (
	maxDocumentFile = 10 << 20
	maxDocuments    = 200

	// maxDocumentFindings is how many findings a refused upload carries. The operator mends
	// the file elsewhere and each try is a whole upload, so it is given the list and not the
	// first twelve.
	maxDocumentFindings = 200
)

// The reason words of a document that are not a core.ShapeFault.
const (
	reasonNameInUse       = "name_in_use"
	reasonFileTooLarge    = "file_too_large"
	reasonUnsupported     = "unsupported_format"
	reasonOldWord         = "old_word_format"
	reasonPassword        = "password_needed"
	reasonUnreadable      = "unreadable_file"
	reasonTooSlow         = "took_too_long"
	reasonTooMuchText     = "too_much_text"
	reasonOverBudget      = "over_budget"
	reasonTooMany         = "too_many_documents"
	reasonUnknownDocument = "unknown_document"
)

// Document is a file an operator uploads and the name it is to be kept under.
type Document struct {
	Name string
	Data []byte
}

// DocumentSettings is what the knowledge base needs of the composition root.
type DocumentSettings struct {
	// Extract reads a file's text, no more than so many bytes of it: extract.Text.
	Extract func(ctx context.Context, data []byte, maxText int) (extract.Result, error)
	// Random is where a document's identifier comes from.
	Random io.Reader
}

// reading holds the settings and the one place a file is read in.
type reading struct {
	DocumentSettings
	one sync.Mutex
}

// kept is a document the head holds, by what a list says of it.
type kept struct {
	id     core.DocumentID
	name   string
	tokens int
}

// upload is a document on its way into the draft.
type upload struct {
	id     core.DocumentID
	value  core.Document
	tokens int
}

var documentAdd = field{
	name: core.FieldDocumentAdd, kind: core.KindKnowledgeDocument, takes: takesDocument, checks: textChecks,
	value: func(v values) any { return v.upload.value },
	fault: func(w *Writer, v values) *Invalid {
		used := 0
		for _, d := range v.documents {
			if strings.EqualFold(d.name, v.upload.value.Name) {
				return &Invalid{Reason: reasonNameInUse}
			}
			used += d.tokens
		}
		if len(v.documents) >= maxDocuments {
			return &Invalid{Reason: reasonTooMany}
		}
		if room := max(0, w.budget(v.pin)-used); v.upload.tokens > room {
			return &Invalid{Reason: reasonOverBudget, Size: core.Words(v.upload.tokens), Room: core.Words(room)}
		}
		return nil
	},
}

// A draft over its budget, or over the count, can always have a document removed.
var documentRemove = field{
	name: core.FieldDocumentRemove, kind: core.KindKnowledgeDocument, checks: []string{core.CheckShape},
	shape: func(c Change, _ time.Time) (func(*values), error) {
		return func(v *values) { v.upload.id = core.DocumentID(c.Text) }, nil
	},
	value: func(values) any { return nil },
	fault: func(_ *Writer, v values) *Invalid {
		if !slices.ContainsFunc(v.documents, func(d kept) bool { return d.id == v.upload.id }) {
			return &Invalid{Reason: reasonUnknownDocument}
		}
		return nil
	},
}

// budget is what the documents of a draft that names a model may hold, in tokens.
func (w *Writer) budget(pin core.ModelPin) int { return core.Budget(w.window(pin)) }

// windowOf is the context of a stored pin's model, or of the default's when the draft names
// none: the model its next save would give it.
func windowOf(pin core.ModelPin) int {
	if pin == (core.ModelPin{}) {
		pin = core.DefaultModelPin()
	}
	row, _ := core.LookupModel(pin.Vendor, pin.Model) // a stored pin has read, so it has a row
	return row.Window
}

// headPin is the newest revision with no body but its model's, and that model.
func (w *Writer) headPin(ctx context.Context) (console.Head, core.ModelPin, error) {
	head, err := w.store.Head(ctx, []string{core.PathModel})
	if err != nil {
		return console.Head{}, core.ModelPin{}, fmt.Errorf("%w: %w", ErrStore, err)
	}
	pin, _, err := core.SnapshotModel(head.Bodies)
	if err != nil {
		return console.Head{}, core.ModelPin{}, failed("stored model file")
	}
	return head, pin, nil
}

// open reads an uploaded file into the document it would be kept as, and counts the pages
// that held nothing. A fault is a core.ShapeFault or an *Invalid with its reason alone: the
// reader's own error goes no further than here.
func (w *Writer) open(ctx context.Context, file Document) (upload, int, error) {
	name, err := core.DocumentName(file.Name)
	if err != nil {
		return upload{}, 0, err
	}
	if len(file.Data) > maxDocumentFile {
		return upload{}, 0, &Invalid{Reason: reasonFileTooLarge}
	}
	_, pin, err := w.headPin(ctx)
	if gone := ctx.Err(); gone != nil {
		return upload{}, 0, gone // the caller went away: the store did not fail
	}
	if err != nil {
		return upload{}, 0, err
	}
	budget := w.budget(pin)
	read, err := w.extract(ctx, file.Data, budget)
	if err != nil {
		return upload{}, 0, err
	}
	text, err := core.DocumentText(read.Text)
	if err != nil {
		return upload{}, 0, err
	}
	doc := upload{value: core.Document{Name: name, Text: text}}
	body, err := core.Canonical(core.KindKnowledgeDocument, doc.value)
	if err != nil {
		return upload{}, 0, err
	}
	if doc.tokens = core.Tokens(len(body)); doc.tokens > budget {
		return upload{}, 0, &Invalid{Reason: reasonTooMuchText}
	}
	if doc.id, err = newDocumentID(w.documents.Random); err != nil {
		return upload{}, 0, err
	}
	return doc, read.EmptyPages, nil
}

func (w *Writer) extract(ctx context.Context, data []byte, budget int) (extract.Result, error) {
	if !w.documents.one.TryLock() {
		return extract.Result{}, ErrBusy
	}
	defer w.documents.one.Unlock()
	read, err := w.documents.Extract(ctx, data, core.TokenBytes(budget))
	for sentinel, reason := range map[error]string{
		extract.ErrUnsupported: reasonUnsupported, extract.ErrOldWord: reasonOldWord, extract.ErrLocked: reasonPassword,
		extract.ErrUnreadable: reasonUnreadable, extract.ErrTooSlow: reasonTooSlow, extract.ErrTooMuch: reasonTooMuchText,
	} {
		if errors.Is(err, sentinel) {
			return extract.Result{}, &Invalid{Reason: reason}
		}
	}
	return read, err
}

// newDocumentID is 128 random bits in lowercase base32.
func newDocumentID(random io.Reader) (core.DocumentID, error) {
	bits := make([]byte, 16)
	if _, err := io.ReadFull(random, bits); err != nil {
		return "", err
	}
	id := core.DocumentID(strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(bits)))
	if !id.Valid() {
		return "", core.ErrKindValue
	}
	return id, nil
}

// keptIn is the documents a revision holds, in the order of their identifiers.
func (w *Writer) keptIn(ctx context.Context, revisionID string) ([]kept, error) {
	files, err := w.store.Documents(ctx, revisionID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStore, err)
	}
	return keptOf(files)
}

func keptOf(files []console.Document) ([]kept, error) {
	var out []kept
	for _, f := range files {
		id, ok := core.DocumentAt(f.Path)
		name, err := core.DocumentNameIn(f.Opening)
		if !ok || err != nil {
			return nil, failed("stored document")
		}
		out = append(out, kept{id: id, name: name, tokens: core.Tokens(f.Size)})
	}
	return out, nil
}

// Knowledge is what the Knowledge base tab shows. Every size is in words, and an estimate.
type Knowledge struct {
	RevisionID  string
	Documents   []KeptDocument // by name
	Words       int            // of all of them
	BudgetWords int
	ModelKnown  bool // always: a draft names a model of the list, or none, and then the default's budget holds
	// OverBudget is a draft that no longer fits: the model was changed for a smaller one.
	OverBudget   bool
	FileBytes    int
	MaxDocuments int
}

// KeptDocument is one document as the tab lists it.
type KeptDocument struct {
	ID    string
	Name  string
	Words int
}

// Knowledge reads the head draft's documents and what room they leave.
func (w *Writer) Knowledge(ctx context.Context) (Knowledge, error) {
	head, pin, err := w.headPin(ctx)
	if err != nil {
		return Knowledge{}, err
	}
	budget := w.budget(pin)
	documents, err := w.keptIn(ctx, head.RevisionID)
	if err != nil {
		return Knowledge{}, err
	}
	slices.SortStableFunc(documents, func(a, b kept) int {
		return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
	})
	k := Knowledge{
		RevisionID: head.RevisionID, BudgetWords: core.Words(budget), ModelKnown: true,
		FileBytes: maxDocumentFile, MaxDocuments: maxDocuments,
	}
	used := 0
	for _, d := range documents {
		used += d.tokens
		k.Documents = append(k.Documents, KeptDocument{ID: string(d.id), Name: d.name, Words: core.Words(d.tokens)})
	}
	k.Words, k.OverBudget = core.Words(used), used > budget
	return k, nil
}

// DocumentText is the text of one of the head draft's documents, as it is stored, and
// whether the head holds it. The file it came from is gone, so this is how an operator sees
// what was kept.
func (w *Writer) DocumentText(ctx context.Context, id string) (string, bool, error) {
	if !core.DocumentID(id).Valid() {
		return "", false, nil
	}
	path, body, err := w.store.HeadFile(ctx, []string{core.DocumentID(id).Path()})
	if err != nil {
		return "", false, fmt.Errorf("%w: %w", ErrStore, err)
	}
	if path == "" {
		return "", false, nil
	}
	d, err := core.ParseDocument(body)
	if err != nil {
		return "", false, failed("stored document")
	}
	return d.Text, true, nil
}
