package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"mentor.example/server/core"
	"mentor.example/server/storage/console"
)

// The checked write path (AD-13). Save is the only way a revision is written: whoever the
// author is and whatever field changes, the value passes the one core check of its kind, or
// nothing is stored.

var (
	// ErrChecksUnavailable is a save on an instance that holds no compiled lexicon. A check
	// with no lists would pass everything, so nothing is read and nothing is stored.
	ErrChecksUnavailable = errors.New("app: the checks are unavailable")

	// ErrDraftMoved is a save whose parent is not the head: another save landed since the
	// caller read.
	ErrDraftMoved = errors.New("app: the draft has moved")

	// ErrStore is every other failure to read or to save. It wraps the store's own error, or
	// a fixed word for the step, and never a value.
	ErrStore = errors.New("app: the draft could not be read or stored")
)

// Author is who saves: a kind of author and its identifier.
type Author struct{ Kind, ID string }

// Change is one field and its new value. A field takes one of the three members: a text
// field Text, "colours" Colours, an image slot Image. An empty value clears the field, and
// for the last two "empty" is a made, empty map or slice: nil is a member not handed in.
type Change struct {
	Field   string
	Text    string
	Colours map[string]string
	Image   []byte
}

// Saved is a save that passed. Unchanged is one that would have stored what is stored
// already: RevisionID is then the head's, and empty when there is none.
type Saved struct {
	RevisionID string
	Unchanged  bool
}

// Finding is one passage a check refused, the rule that refused it, and that rule stated.
// Withheld is a passage that is not repeated, because it is shaped like a key.
type Finding struct {
	Field     string
	Passage   string
	Rule      string
	Statement string
	Withheld  bool
}

// Refusal is a value the checks refused: at most twelve findings, and the count of the rest.
type Refusal struct {
	Findings []Finding
	More     int
}

// Error names no passage and no field: a refusal's text can reach a log.
func (r *Refusal) Error() string { return "app: the checks refused the value" }

// Invalid is a value that is not of its field's shape: the field and one fixed word.
type Invalid struct{ Field, Reason string }

func (i *Invalid) Error() string { return "app: invalid value: " + i.Reason }

// The two reason words that are not a core.ShapeFault.
const (
	reasonUnknownField = "unknown_field"
	reasonWrongValue   = "wrong_value"
)

// maxFindings is how many findings a refusal carries.
const maxFindings = 12

// profile is the profile every save is checked under until an instance stores its own
// (Story 3.5).
const profile = core.ProfileTeaching

// values is what a change is laid over: the head's texts, and the image a save hands in.
type values struct {
	business core.Business
	purpose  string
	image    core.BrandImage
}

type member uint8

const (
	takesText member = iota
	takesColours
	takesImage
)

// field is one field an operator can save: the kind it is checked as, the slot it fills when
// that kind is an image, the member of a Change it takes, and the checks a save of it runs.
type field struct {
	name   string
	kind   core.Kind
	slot   string
	takes  member
	checks []string

	// shape holds the value to its field's shape and returns how it is laid over the head's.
	shape func(c Change) (func(v *values), error)
	// value is the kind's value once laid, or nil when nothing is left to store.
	value func(v values) any
}

var textChecks = []string{core.CheckShape, core.CheckKeyShapes, core.CheckLexicon}

// fields is every field. A story that brings one adds its line here and its kind's path to
// core.ContentPaths; Save does not change.
var fields = []field{
	{
		name: core.FieldName, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change) (func(*values), error) {
			return func(v *values) { v.business.Name = c.Text }, core.NameShape(c.Text)
		},
	},
	{
		name: core.FieldTagline, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change) (func(*values), error) {
			return func(v *values) { v.business.Tagline = c.Text }, core.TaglineShape(c.Text)
		},
	},
	{
		name: core.FieldDomain, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change) (func(*values), error) {
			var host string
			var err error
			if c.Text != "" {
				host, err = core.HostName(c.Text)
			}
			return func(v *values) { v.business.Domain = host }, err
		},
	},
	{
		name: core.FieldColours, kind: core.KindBusiness, takes: takesColours, value: businessValue,
		checks: []string{core.CheckShape, core.CheckContrast},
		shape: func(c Change) (func(*values), error) {
			colours, err := core.StoredColours(c.Colours)
			return func(v *values) { v.business.Colours = colours }, err
		},
	},
	{
		name: fieldPurpose, kind: core.KindIntendedPurpose, checks: textChecks,
		shape: func(c Change) (func(*values), error) {
			return func(v *values) { v.purpose = core.PurposeText(c.Text) }, core.PurposeShape(c.Text)
		},
		value: func(v values) any {
			if v.purpose == "" {
				return nil
			}
			return v.purpose
		},
	},
	imageField(core.SlotLogo),
	imageField(core.SlotBackdrop),
}

const fieldPurpose = "intended_purpose"

func businessValue(v values) any {
	if v.business.Empty() {
		return nil
	}
	return v.business
}

func imageField(slot string) field {
	return field{
		name: slot, kind: core.KindBrandImage, slot: slot, takes: takesImage, checks: []string{core.CheckShape},
		shape: func(c Change) (func(*values), error) {
			var stored core.BrandImage
			var err error
			if len(c.Image) > 0 {
				stored, err = core.RewriteImage(slot, c.Image)
			}
			return func(v *values) { v.image = stored }, err
		},
		value: func(v values) any {
			if len(v.image.Bytes) == 0 {
				return nil
			}
			return v.image
		},
	}
}

// fits reports whether the member the change fills is the one the field takes.
func (f field) fits(c Change) bool {
	switch f.takes {
	case takesColours:
		return c.Colours != nil && c.Text == "" && c.Image == nil
	case takesImage:
		return c.Image != nil && c.Text == "" && c.Colours == nil
	default:
		return c.Colours == nil && c.Image == nil
	}
}

// paths is every path the field's value may be stored at, all in one file table: one path,
// but for an image slot's two.
func (f field) paths() (paths []string, table string) {
	for _, p := range core.ContentPaths() {
		if p.Kind == f.kind && p.Slot == f.slot {
			paths, table = append(paths, p.Path), p.Table
		}
	}
	return paths, table
}

// ran is the checks a save of the field ran: every one of its checks when a value was
// checked, and for a value cleared only those that read the empty value. Clearing a text
// reads its shape and its key shapes; clearing the colours reads their shape; clearing an
// image decodes nothing. The kind's check, the lexicon or the contrast, never runs over a
// value that is no longer there, and the record says so (decision 7).
func (f field) ran(checked bool) []string {
	if checked {
		return f.checks
	}
	var out []string
	for _, c := range f.checks {
		switch {
		case c == core.CheckLexicon || c == core.CheckContrast:
		case c == core.CheckShape && f.takes == takesImage:
		default:
			out = append(out, c)
		}
	}
	return out
}

// Writer is the write path and what the console reads of it.
type Writer struct {
	store   *console.Store
	lexicon func() *core.CompiledLexicon
	pack    func() (version, hash string)
	now     func() time.Time
}

// NewWriter returns the write path over the console role's store. lexicon returns the lists
// compiled from the loaded pack, or nil while there are none; pack returns the loaded pack's
// version and hash.
func NewWriter(store *console.Store, lexicon func() *core.CompiledLexicon, pack func() (version, hash string), now func() time.Time) *Writer {
	return &Writer{store: store, lexicon: lexicon, pack: pack, now: now}
}

// Save checks one field's new value and stores a draft revision that holds it: the whole of
// the operator's content, with that one field changed. parent is the head the caller last
// read, empty when there was none. A failure is *Invalid, *Refusal or one of this package's
// errors, and on every failure nothing is stored.
func (w *Writer) Save(ctx context.Context, author Author, parent string, change Change) (Saved, error) {
	lexicon := w.lexicon()
	if lexicon == nil {
		return Saved{}, ErrChecksUnavailable
	}

	i := slices.IndexFunc(fields, func(f field) bool { return f.name == change.Field })
	if i < 0 {
		return Saved{}, &Invalid{Reason: reasonUnknownField}
	}
	f := fields[i]
	if !f.fits(change) {
		return Saved{}, &Invalid{Field: f.name, Reason: reasonWrongValue}
	}
	lay, err := f.shape(change)
	if err != nil {
		var fault core.ShapeFault
		if errors.As(err, &fault) {
			return Saved{}, &Invalid{Field: f.name, Reason: string(fault)}
		}
		return Saved{}, failed("shape")
	}

	if f.takes == takesText {
		if found := keyShapes(f.name, change.Text); len(found) > 0 {
			return Saved{}, refusal(found)
		}
	}

	head, held, err := w.head(ctx)
	if err != nil {
		return Saved{}, err
	}
	if parent != head.RevisionID {
		return Saved{}, ErrDraftMoved
	}

	lay(&held)
	value := f.value(held)
	if value != nil {
		found, err := lexicon.CheckKind(f.kind, profile, value)
		if err != nil {
			return Saved{}, failed("check")
		}
		if own := ownFindings(f, found); len(own) > 0 {
			return Saved{}, refusal(own)
		}
	}

	paths, table := f.paths()
	draft := console.Draft{ParentID: head.RevisionID, NotCarried: paths}
	var files []core.SnapshotFile
	for _, have := range head.Files {
		if !slices.Contains(draft.NotCarried, have.Path) {
			files = append(files, have)
		}
	}
	if value != nil {
		written, err := f.file(value)
		if err != nil {
			return Saved{}, failed("canonical form")
		}
		draft.Written = []console.File{written}
		files = append(files, written.SnapshotFile)
	}
	if draft.ContentHash, err = core.ContentHash(files); err != nil {
		return Saved{}, failed("content hash")
	}
	before, err := core.ContentHash(head.Files)
	if err != nil {
		return Saved{}, failed("content hash")
	}
	if draft.ContentHash == before {
		return Saved{RevisionID: head.RevisionID, Unchanged: true}, nil
	}

	if draft.RevisionID, err = core.RevisionID(head.RevisionID, files); err != nil {
		return Saved{}, failed("manifest")
	}
	version, hash := w.pack()
	if draft.Checks, err = core.ChecksRecord(profile, version, hash, f.name, core.Passed(f.kind, f.ran(value != nil)...)); err != nil {
		return Saved{}, failed("checks record")
	}
	draft.Author = author.Kind + ":" + author.ID
	draft.ChangeKind = changeKind(table)
	draft.CreatedAt = w.now().UTC()
	switch err := w.store.SaveDraft(ctx, draft); {
	case errors.Is(err, console.ErrParentTaken):
		return Saved{}, ErrDraftMoved
	case err != nil:
		return Saved{}, fmt.Errorf("%w: %w", ErrStore, err)
	}
	return Saved{RevisionID: draft.RevisionID}, nil
}

// changeKind is the kind of change a revision records, by the table its save wrote to.
func changeKind(table string) string {
	if table == core.TableConfiguration {
		return "configuration"
	}
	return "content"
}

// file is the value's canonical file at its path.
func (f field) file(value any) (console.File, error) {
	body, err := core.Canonical(f.kind, value)
	if err != nil {
		return console.File{}, err
	}
	paths, table := f.paths()
	path := paths[0]
	if stored, ok := value.(core.BrandImage); ok {
		if path, err = core.ImagePath(stored); err != nil {
			return console.File{}, err
		}
	}
	return console.File{SnapshotFile: core.SnapshotFile{Path: path, SHA256: core.HashOf(body)}, Table: table, Body: body}, nil
}

// head reads the newest revision and the text values it holds.
func (w *Writer) head(ctx context.Context) (console.Head, values, error) {
	var texts []string
	for _, p := range core.ContentPaths() {
		if p.Slot == "" {
			texts = append(texts, p.Path)
		}
	}
	head, err := w.store.Head(ctx, texts)
	if err != nil {
		return console.Head{}, values{}, fmt.Errorf("%w: %w", ErrStore, err)
	}
	var v values
	if body, ok := head.Bodies[core.PathBusiness]; ok {
		if v.business, err = core.ParseBusiness(body); err != nil {
			return console.Head{}, values{}, failed("stored business file")
		}
	}
	v.purpose = core.PurposeText(string(head.Bodies[core.PathIntendedPurpose]))
	return head, v, nil
}

// failed is a step of this package that went wrong. The word is fixed: the core error it
// stands for can quote a value, and an error's text can reach a log.
func failed(step string) error { return fmt.Errorf("%w: %s", ErrStore, step) }

// ownFindings keeps the findings in the field being saved. A finding in another field of the
// same kind passed when that field was saved and fails now because the lists or the pairs
// have changed: refusing for it would leave two such fields each barring the other's mending.
func ownFindings(f field, found []core.Finding) []Finding {
	var out []Finding
	for _, c := range found {
		if f.kind != core.KindBusiness {
			c.Field = f.name // a kind that is one field names none
		}
		if c.Field != f.name {
			continue
		}
		statement, _ := core.RuleStatement(c.Rule)
		out = append(out, Finding{Field: c.Field, Passage: c.Passage, Rule: c.Rule, Statement: statement})
	}
	return out
}

// keyShapes is a finding for each key rule the text matches. It names the rule and withholds
// the passage, so the answer does not carry the key again.
func keyShapes(name, text string) []Finding {
	statement, _ := core.RuleStatement(core.RuleKeyShape)
	var out []Finding
	for _, rule := range core.KeyShapes(text) {
		out = append(out, Finding{Field: name, Rule: rule, Statement: statement, Withheld: true})
	}
	return out
}

func refusal(found []Finding) *Refusal {
	n := min(len(found), maxFindings)
	return &Refusal{Findings: found[:n], More: len(found) - n}
}
