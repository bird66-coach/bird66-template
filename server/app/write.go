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

// Change is one field and its new value. A field takes one of the four members: a text
// field Text, "colours" Colours, an image slot Image, "document_add" Document. An empty value
// clears the field, and for the middle two "empty" is a made, empty map or slice: nil is a
// member not handed in. A document is taken out by its identifier, in the Text of
// "document_remove".
type Change struct {
	Field    string
	Text     string
	Colours  map[string]string
	Image    []byte
	Document *Document
}

// Saved is a save that passed. Unchanged is one that would have stored what is stored
// already: RevisionID is then the head's, and empty when there is none. EmptyPages is how
// many pages of an uploaded PDF held no text and were left out.
type Saved struct {
	RevisionID string
	Unchanged  bool
	EmptyPages int
}

// Finding is one passage a check refused, the rule that refused it, and that rule stated.
// Withheld is a passage that is not repeated, because it is shaped like a key. Label is the
// operator's own name for the document the passage is in, and empty in every other field.
type Finding struct {
	Field     string
	Label     string
	Passage   string
	Rule      string
	Statement string
	Withheld  bool
}

// Refusal is a value the checks refused: at most twelve findings, or two hundred of an
// upload's, and the count of the rest. A refused profile carries every passage that does not
// pass under it, and none is counted.
type Refusal struct {
	Findings []Finding
	More     int
}

// Error names no passage and no field: a refusal's text can reach a log.
func (r *Refusal) Error() string { return "app: the checks refused the value" }

// Invalid is a value that is not of its field's shape, or that the draft has no place for:
// the field and one fixed word. Size and Room are a document's size and the room left for
// it, in words, when the word is "over_budget", and are zero otherwise.
type Invalid struct {
	Field, Reason string
	Size, Room    int
}

func (i *Invalid) Error() string { return "app: invalid value: " + i.Reason }

// The three reason words that are not a core.ShapeFault.
const (
	reasonUnknownField     = "unknown_field"
	reasonWrongValue       = "wrong_value"
	reasonNotInThisProfile = "not_in_this_profile"
)

// maxFindings is how many findings a refusal carries.
const maxFindings = 12

// values is what a change is laid over: the head's texts and its profile, and the image a
// save hands in; for a save of a document, the documents the head holds and the one that is
// added or removed. setting is the zero value while no profile is chosen.
type values struct {
	business  core.Business
	purpose   string
	setting   core.ProfileSetting
	image     core.BrandImage
	documents []kept
	upload    upload
}

// checkedUnder is the profile a draft is checked under: the one it holds, and teaching while
// none is chosen. That default is for drafts alone. The front door has none (Served).
func (v values) checkedUnder() core.Profile {
	if v.setting == (core.ProfileSetting{}) {
		return core.ProfileTeaching
	}
	return v.setting.Profile
}

type member uint8

const (
	takesText member = iota
	takesColours
	takesImage
	takesDocument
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
	// An uploaded document has none here: its shape is a file to read (Writer.open).
	shape func(c Change) (func(v *values), error)
	// value is the kind's value once laid, or nil when nothing is left to store.
	value func(v values) any

	// bar is the reason the head's own values refuse the field whatever it is given, or
	// empty. Nil is a field no head bars.
	bar func(v values) string
	// fault is why the draft has no place for the value once laid, or nil. Nil is a field
	// that always has one.
	fault func(w *Writer, v values) *Invalid
	// rechecks marks the field that decides what every check reads: a save of it checks the
	// whole draft again, and is refused for any passage in it.
	rechecks bool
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
		name: core.FieldPurpose, kind: core.KindIntendedPurpose, checks: textChecks,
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
	{
		name: core.FieldProfile, kind: core.KindProfile, checks: []string{core.CheckShape}, value: settingValue, rechecks: true,
		shape: func(c Change) (func(*values), error) {
			chosen, err := core.ChooseProfile(c.Text)
			return func(v *values) {
				if v.setting.Profile != chosen.Profile { // the same one again keeps its course position
					v.setting = chosen
				}
			}, err
		},
	},
	{
		name: core.FieldCoursePosition, kind: core.KindProfile, checks: []string{core.CheckShape}, value: settingValue,
		shape: func(c Change) (func(*values), error) {
			position, err := core.ChoosePosition(c.Text)
			return func(v *values) { v.setting.CoursePosition = position }, err
		},
		bar: func(v values) string {
			if v.setting.Profile != core.ProfileWellbeing {
				return reasonNotInThisProfile
			}
			return ""
		},
	},
	documentAdd,
	documentRemove,
}

func settingValue(v values) any { return v.setting }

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
		return c.Colours != nil && c.Text == "" && c.Image == nil && c.Document == nil
	case takesImage:
		return c.Image != nil && c.Text == "" && c.Colours == nil && c.Document == nil
	case takesDocument:
		return c.Document != nil && c.Text == "" && c.Colours == nil && c.Image == nil
	default:
		return c.Colours == nil && c.Image == nil && c.Document == nil
	}
}

// paths is every path the field's value may be stored at, all in one file table: one path,
// but for an image slot's two. A document's is made of its identifier.
func (f field) paths(v values) (paths []string, table string) {
	for _, p := range core.ContentPaths() {
		if p.Kind == f.kind && p.Slot == f.slot {
			paths, table = append(paths, p.Path), p.Table
		}
	}
	if f.kind == core.KindKnowledgeDocument {
		paths = []string{v.upload.id.Path()}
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
	store     *console.Store
	lexicon   func() *core.CompiledLexicon
	pack      func() (version, hash string)
	now       func() time.Time
	documents *reading
}

// NewWriter returns the write path over the console role's store. lexicon returns the lists
// compiled from the loaded pack, or nil while there are none; pack returns the loaded pack's
// version and hash; documents is what the knowledge base needs, and must name its Extract
// and its Random: NewWriter panics without them, at the composition root and not inside
// the first upload's request.
func NewWriter(store *console.Store, lexicon func() *core.CompiledLexicon, pack func() (version, hash string), now func() time.Time, documents DocumentSettings) *Writer {
	if documents.Extract == nil || documents.Random == nil {
		panic("app: NewWriter was given no extractor or no randomness")
	}
	return &Writer{store: store, lexicon: lexicon, pack: pack, now: now, documents: &reading{DocumentSettings: documents}}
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
	given, err := w.shape(ctx, f, change)
	if err != nil {
		var fault core.ShapeFault
		var invalid *Invalid
		switch {
		case errors.As(err, &fault):
			return Saved{}, &Invalid{Field: f.name, Reason: string(fault)}
		case errors.As(err, &invalid):
			invalid.Field = f.name
			return Saved{}, invalid
		case errors.Is(err, ErrBusy):
			return Saved{}, ErrBusy
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return Saved{}, err // the caller went away while its file was read: nothing failed
		}
		return Saved{}, failed("shape")
	}

	if slices.Contains(f.checks, core.CheckKeyShapes) {
		if found := keyShapes(f.name, given.text); len(found) > 0 {
			return Saved{}, refusal(found, maxFindings)
		}
	}

	head, held, err := w.head(ctx)
	if err != nil {
		return Saved{}, err
	}
	if parent != head.RevisionID {
		return Saved{}, ErrDraftMoved
	}

	if f.bar != nil {
		if reason := f.bar(held); reason != "" {
			return Saved{}, &Invalid{Field: f.name, Reason: reason}
		}
	}
	if f.kind == core.KindKnowledgeDocument {
		if held.documents, err = w.keptIn(ctx, head.RevisionID); err != nil {
			return Saved{}, err
		}
	}
	stored := held.setting
	given.lay(&held)
	if f.fault != nil {
		if invalid := f.fault(w, held); invalid != nil {
			invalid.Field = f.name
			return Saved{}, invalid
		}
	}
	paths, table := f.paths(held)
	if f.rechecks && held.setting == stored {
		return Saved{RevisionID: head.RevisionID, Unchanged: true}, nil
	}
	under := held.checkedUnder()
	value := f.value(held)
	ran := core.Passed(f.kind, f.ran(value != nil)...)
	if value != nil {
		found, err := lexicon.CheckKind(f.kind, under, value)
		if err != nil {
			return Saved{}, failed("check")
		}
		if f.takes == takesDocument {
			// The document alone was checked, so whatever was found is its own.
			if all := distinct(found); len(all) > 0 {
				return Saved{}, refusal(all, maxDocumentFindings)
			}
		} else if own := ownFindings(f, found); len(own) > 0 {
			return Saved{}, refusal(own, maxFindings)
		}
	}
	if f.rechecks {
		rest, err := w.recheck(ctx, lexicon, under, head.RevisionID, paths)
		if err != nil {
			return Saved{}, err
		}
		ran = append(ran, rest...)
	}

	draft := console.Draft{ParentID: head.RevisionID, NotCarried: paths}
	var files []core.SnapshotFile
	for _, have := range head.Files {
		if !slices.Contains(draft.NotCarried, have.Path) {
			files = append(files, have)
		}
	}
	if value != nil {
		written, err := f.file(value, paths[0], table)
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
	if draft.Checks, err = core.ChecksRecord(under, version, hash, f.name, ran); err != nil {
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
	return Saved{RevisionID: draft.RevisionID, EmptyPages: given.emptyPages}, nil
}

// given is a change whose shape is right: how it is laid over the head's values, the text
// that is read for keys, and the pages of an uploaded file that held nothing.
type given struct {
	lay        func(v *values)
	text       string
	emptyPages int
}

// shape holds a change to its field's shape. An upload's is the file read to its text.
func (w *Writer) shape(ctx context.Context, f field, change Change) (given, error) {
	if f.takes != takesDocument {
		lay, err := f.shape(change)
		return given{lay: lay, text: change.Text}, err
	}
	doc, emptyPages, err := w.open(ctx, *change.Document)
	return given{
		lay:  func(v *values) { v.upload = doc },
		text: doc.value.Name + "\n" + doc.value.Text, emptyPages: emptyPages,
	}, err
}

// recheck checks every file of a revision under a profile, but for the ones the save
// replaces, and returns the checks that ran. One failing passage anywhere is a refusal, and
// the refusal names them all: each once for each rule it breaks in each field, with no cut.
func (w *Writer) recheck(ctx context.Context, lexicon *core.CompiledLexicon, under core.Profile, revisionID string, replaced []string) ([]core.CheckRun, error) {
	files, err := w.store.Files(ctx, revisionID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStore, err)
	}
	for _, path := range replaced {
		delete(files, path)
	}
	found, ran, err := core.CheckSnapshot(lexicon, under, files)
	if err != nil {
		return nil, failed("stored files")
	}
	if all := distinct(found); len(all) > 0 {
		return nil, &Refusal{Findings: all}
	}
	return ran, nil
}

// distinct is each finding once: one passage that breaks one rule twice is one, and one in
// two documents is two, since the label is a part of it.
func distinct(found []core.Finding) []Finding {
	var out []Finding
	seen := map[Finding]bool{}
	for _, c := range found {
		if one := finding(c); !seen[one] {
			seen[one] = true
			out = append(out, one)
		}
	}
	return out
}

// changeKind is the kind of change a revision records, by the table its save wrote to.
func changeKind(table string) string {
	if table == core.TableConfiguration {
		return "configuration"
	}
	return "content"
}

// file is the value's canonical file at a path, or at an image's own.
func (f field) file(value any, path, table string) (console.File, error) {
	body, err := core.Canonical(f.kind, value)
	if err != nil {
		return console.File{}, err
	}
	if stored, ok := value.(core.BrandImage); ok {
		if path, err = core.ImagePath(stored); err != nil {
			return console.File{}, err
		}
	}
	return console.File{SnapshotFile: core.SnapshotFile{Path: path, SHA256: core.HashOf(body)}, Table: table, Body: body}, nil
}

// head reads the newest revision, the text values it holds and its profile. A profile file
// that is there and does not read is a failure: to go on would be to guess what to check.
func (w *Writer) head(ctx context.Context) (console.Head, values, error) {
	var texts []string
	for _, p := range core.ContentPaths() {
		if p.Slot == "" && p.Holds == nil {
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
	if v.setting, _, err = core.SnapshotProfile(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored profile file")
	}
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
		out = append(out, finding(c))
	}
	return out
}

// finding is a core finding as this package hands it on, with its rule stated.
func finding(c core.Finding) Finding {
	statement, _ := core.RuleStatement(c.Rule)
	return Finding{Field: c.Field, Label: c.Label, Passage: c.Passage, Rule: c.Rule, Statement: statement}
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

func refusal(found []Finding, most int) *Refusal {
	n := min(len(found), most)
	return &Refusal{Findings: found[:n], More: len(found) - n}
}
