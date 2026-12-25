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

// Change is one field and its new value. A field takes one of the members: a text field
// Text, "colours" Colours, an image slot Image, "document_add" Document, "persona" Persona,
// "processor_terms" Processor, "model" Model, "oidc_clients" Platform, "federation" Provider,
// and each list of the Markets and safety tab its own. An empty value
// clears the field, but for a limit and an option, which are set to another value and never
// cleared, for the model, which is changed and never cleared, since a revision always names one,
// and for the three texts a member reads at the front door, which are changed and never cleared.
// For the colours, an image and a list "empty" is a made, empty map or slice: nil is a member
// not handed in. A document is taken out by its identifier, in the Text of "document_remove".
// The persona holds its three texts together, and its reason is never empty. The processor
// terms are many records, and a change is of one.
type Change struct {
	Field      string
	Text       string
	Colours    map[string]string
	Image      []byte
	Document   *Document
	Persona    *PersonaTexts
	Processor  *ProcessorChange
	Model      *core.ModelPin
	Platform   *PlatformChange
	Provider   *ProviderChange
	Markets    []string
	Resources  []ResourceRow
	Statements []StatementSet
	Closures   []ClosureRow
}

// Saved is a save that passed. Unchanged is one that would have stored what is stored
// already: RevisionID is then the head's, and empty when there is none. EmptyPages is how
// many pages of an uploaded PDF held no text and were left out. ClientID is the platform a
// save acted on, and Secret the one made for it, which is kept nowhere and is in no other
// answer.
type Saved struct {
	RevisionID string
	Unchanged  bool
	EmptyPages int
	ClientID   string
	Secret     string
}

// Finding is one passage a check refused, the rule that refused it, and that rule stated.
// Label is the row of a list the passage is in, or the document, by the name its operator
// knows it by, and is empty for every other field. Withheld is a passage that is not
// repeated, because it is shaped like a key.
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
// the field, one fixed word, and in a list the row, counted from 1. Row is 0 for a field that
// is no list. Size and Room are a document's size and the room left for it, in words, when
// the word is "over_budget", and are zero otherwise.
type Invalid struct {
	Field, Reason string
	Row           int
	Size, Room    int
}

func (i *Invalid) Error() string { return "app: invalid value: " + i.Reason }

// The reason words that are not a core.ShapeFault.
const (
	reasonUnknownField     = "unknown_field"
	reasonWrongValue       = "wrong_value"
	reasonNotInThisProfile = "not_in_this_profile"
	reasonDayInFuture      = "day_in_future"
	reasonTooManyRecords   = "too_many_records"
)

// maxFindings is how many findings a refusal carries.
const maxFindings = 12

// values is what a change is laid over: the head's texts, its profile and its processor
// terms records, the model it names, and the image a save hands in; for a save of a document, the documents the
// head holds and the one that is added or removed. setting is the zero value while no
// profile is chosen, and pin while the revision names no model.
type values struct {
	business  core.Business
	purpose   string
	setting   core.ProfileSetting
	persona   core.Persona
	image     core.BrandImage
	records   []core.ProcessorTerms
	pin       core.ModelPin
	platforms []core.OIDCClient
	provider  core.Federation
	documents []kept
	upload    upload

	// forMembers are the three texts the operator writes for members, and the purpose again.
	forMembers core.MemberDocuments

	markets    core.Markets
	limits     core.Limits
	options    core.Options
	resources  []core.CrisisEntry
	statements []core.PackStatement
	closures   []core.Jurisdiction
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
	takesPersona
	takesProcessor
	takesModel
	takesPlatform
	takesProvider
	takesMarkets
	takesResources
	takesStatements
	takesClosures
)

// desk is what a value is read beside: the verified pack and the time of the save.
type desk struct {
	pack core.Pack
	now  time.Time
}

// field is one field an operator can save: the kind it is checked as, the slot it fills when
// that kind is an image, the member of a Change it takes, and the checks a save of it runs.
type field struct {
	name   string
	kind   core.Kind
	slot   string
	takes  member
	checks []string

	// shape holds the value to its field's shape and returns how it is laid over the head's.
	// A fault is a core.ShapeFault of the field, an *Invalid that names a part of it, or one
	// with its reason alone. Three fields have none here, since theirs needs what the Writer
	// holds: an uploaded document (Writer.open), a platform and the provider (hosts.go).
	shape func(c Change, d desk) (func(v *values), error)
	// texts are the parts the key shapes read. Nil is the one text the change holds.
	texts func(c Change) []part
	// value is the kind's value once laid, or nil when nothing is left to store.
	value func(v values) any

	// bar is the reason the head's own values refuse the change, or empty. Nil is a field no
	// head bars.
	bar func(v values, c Change) string
	// fault is why the draft has no place for the value once laid, or nil. Nil is a field
	// that always has one.
	fault func(w *Writer, v values) *Invalid
	// rechecks reports whether the value, once laid, narrows what every check lets through:
	// the save then checks the whole draft again, and is refused for any passage in it. Nil is
	// a field that decides nothing of the kind.
	rechecks func(v values) bool
	// force is the value in force, stored or default. A save that leaves it as it was stores
	// nothing. Nil is a field with no default, whose file says it.
	force func(v values) any
	// same reports that a value laid over the head's changes nothing worth a revision, though
	// its file would differ. Nil is a field whose file says all there is.
	same func(before, after values) bool

	// overlay is the changed list alone, as the pack is asked about it. Nil is no overlay.
	overlay func(v values) core.Overlays
	// option marks an option: a save of it appends the option_change event.
	option bool
}

// part is one text of a change, and what a finding in it carries: the field or the part of
// one it stands in, and in a list its row's label.
type part struct{ field, label, text string }

var textChecks = []string{core.CheckShape, core.CheckKeyShapes, core.CheckLexicon}

// fields is every field. A story that brings one adds its line here and its kind's path to
// core.ContentPaths. The Markets and safety tab's nine are in markets.go.
var fields = append(ownFields, safetyFields...)

func fieldAt(name string) int {
	return slices.IndexFunc(fields, func(f field) bool { return f.name == name })
}

// HasField reports whether a save knows the field.
func HasField(name string) bool { return fieldAt(name) >= 0 }

var ownFields = []field{
	{
		name: core.FieldName, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change, _ desk) (func(*values), error) {
			return func(v *values) { v.business.Name = c.Text }, core.NameShape(c.Text)
		},
	},
	{
		name: core.FieldTagline, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change, _ desk) (func(*values), error) {
			return func(v *values) { v.business.Tagline = c.Text }, core.TaglineShape(c.Text)
		},
	},
	{
		name: core.FieldDomain, kind: core.KindBusiness, checks: textChecks, value: businessValue,
		shape: func(c Change, _ desk) (func(*values), error) {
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
		shape: func(c Change, _ desk) (func(*values), error) {
			colours, err := core.StoredColours(c.Colours)
			return func(v *values) { v.business.Colours = colours }, err
		},
	},
	{
		name: core.FieldPurpose, kind: core.KindIntendedPurpose, checks: textChecks,
		shape: func(c Change, _ desk) (func(*values), error) {
			return func(v *values) { v.purpose = core.PurposeText(c.Text) }, core.PurposeShape(c.Text)
		},
		value: func(v values) any {
			if v.purpose == "" {
				return nil
			}
			return v.purpose
		},
	},
	memberDocument(core.KindMemberTerms, func(d *core.MemberDocuments) *string { return &d.Terms }),
	memberDocument(core.KindPrivacyNotice, func(d *core.MemberDocuments) *string { return &d.PrivacyNotice }),
	memberDocument(core.KindSuitabilityStatement, func(d *core.MemberDocuments) *string { return &d.Suitability }),
	imageField(core.SlotLogo),
	imageField(core.SlotBackdrop),
	{
		name: core.FieldProfile, kind: core.KindProfile, checks: []string{core.CheckShape}, value: settingValue,
		rechecks: func(values) bool { return true }, force: settingValue,
		shape: func(c Change, _ desk) (func(*values), error) {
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
		shape: func(c Change, _ desk) (func(*values), error) {
			position, err := core.ChoosePosition(c.Text)
			return func(v *values) { v.setting.CoursePosition = position }, err
		},
		bar: func(v values, _ Change) string {
			if v.setting.Profile != core.ProfileWellbeing {
				return reasonNotInThisProfile
			}
			return ""
		},
	},
	{
		name: core.FieldPersona, kind: core.KindPersona, takes: takesPersona,
		checks: append(slices.Clone(textChecks), core.CheckPersonaRules),
		shape: func(c Change, _ desk) (func(*values), error) {
			var fault core.ShapeFault
			field, err := core.PersonaShape(core.Persona(*c.Persona))
			if errors.As(err, &fault) {
				err = &Invalid{Field: field, Reason: string(fault)}
			}
			return func(v *values) { v.persona = core.Persona(*c.Persona) }, err
		},
		texts: func(c Change) (out []part) {
			for _, t := range core.Persona(*c.Persona).Texts() {
				out = append(out, part{field: t.Field, text: t.Text})
			}
			return out
		},
		value: func(v values) any { return v.persona },
		// A reason written later, for texts that stand as they were, is not the reason they
		// were written for (CCR-32).
		same: func(before, after values) bool { return after.persona.SaysTheSame(before.persona) },
	},
	{
		name: core.FieldProcessorTerms, kind: core.KindProcessorTerms, takes: takesProcessor,
		checks: []string{core.CheckShape, core.CheckKeyShapes},
		shape:  processorShape, texts: processorTexts, bar: tooManyRecords,
		value: func(v values) any {
			if len(v.records) == 0 {
				return nil
			}
			return v.records
		},
	},
	{
		name: core.FieldModel, kind: core.KindModel, takes: takesModel, checks: []string{core.CheckShape},
		shape: func(c Change, _ desk) (func(*values), error) {
			if fault := core.CheckModelPin(c.Model.Vendor, c.Model.Model); fault != "" {
				return nil, fault
			}
			return func(v *values) { v.pin = *c.Model }, nil
		},
		value: func(v values) any { return v.pin },
	},
	documentAdd,
	documentRemove,
	platformField,
	providerField,
}

// memberDocument is one of the three texts the operator writes for members. Its field bears its
// kind's name, and it is changed and never cleared: its shape refuses an empty one.
func memberDocument(kind core.Kind, of func(*core.MemberDocuments) *string) field {
	return field{
		name: string(kind), kind: kind, checks: textChecks,
		shape: func(c Change, _ desk) (func(*values), error) {
			return func(v *values) { *of(&v.forMembers) = core.MemberDocumentText(c.Text) }, core.MemberDocumentShape(kind, c.Text)
		},
		value: func(v values) any { return *of(&v.forMembers) },
	}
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
		shape: func(c Change, _ desk) (func(*values), error) {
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

// fits reports whether the member the change fills is the one the field takes. An empty text
// is a text, so it fits a field that takes one, and any other member handed in does not.
func (f field) fits(c Change) bool {
	for m, given := range map[member]bool{
		takesText: c.Text != "", takesColours: c.Colours != nil, takesImage: c.Image != nil, takesDocument: c.Document != nil, takesPersona: c.Persona != nil, takesProcessor: c.Processor != nil,
		takesPlatform: c.Platform != nil, takesProvider: c.Provider != nil,
		takesModel: c.Model != nil, takesMarkets: c.Markets != nil, takesResources: c.Resources != nil, takesStatements: c.Statements != nil, takesClosures: c.Closures != nil,
	} {
		if given != (m == f.takes) && !(m == takesText && f.takes == takesText) {
			return false
		}
	}
	return true
}

// read is the texts of a change that the key shapes read.
func (f field) read(c Change) []part {
	if f.texts != nil {
		return f.texts(c)
	}
	return []part{{field: f.name, text: c.Text}}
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
// value that is no longer there, and the pack is asked nothing of a list with no row, and the
// record says so (decision 7). The coverage rule does run: a list taken out can uncover a
// market. A record or a list removed holds no text, so the key shapes do not run whatever
// else is stored.
func (f field) ran(change Change, checked bool) []string {
	var out []string
	for _, c := range f.checks {
		switch {
		case c == core.CheckKeyShapes && len(f.read(change)) == 0:
		case checked:
			out = append(out, c)
		case c == core.CheckLexicon || c == core.CheckContrast || c == core.CheckCompose:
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
	pack      func() *core.Pack
	now       func() time.Time
	documents *reading
	hosts     HostSettings

	// window is the context of the model a draft names, in tokens. A test puts a smaller one
	// in its place.
	window func(core.ModelPin) int
}

// NewWriter returns the write path over the console role's store. lexicon returns the lists
// compiled from the loaded pack, or nil while there are none; pack returns the pack the
// loader verified, or nil while there is none; documents is what the knowledge base needs,
// and must name its Extract and its Random: NewWriter panics without them, at the composition
// root and not inside the first upload's request.
func NewWriter(store *console.Store, lexicon func() *core.CompiledLexicon, pack func() *core.Pack, now func() time.Time, documents DocumentSettings) *Writer {
	if documents.Extract == nil || documents.Random == nil {
		panic("app: NewWriter was given no extractor or no randomness")
	}
	return &Writer{store: store, lexicon: lexicon, pack: pack, now: now, documents: &reading{DocumentSettings: documents}, window: windowOf}
}

// Save checks one field's new value and stores a draft revision that holds it: the whole of
// the operator's content, with that one field changed. parent is the head the caller last
// read, empty when there was none. A failure is *Invalid, *Refusal or one of this package's
// errors, and on every failure nothing is stored.
func (w *Writer) Save(ctx context.Context, author Author, parent string, change Change) (Saved, error) {
	lexicon, pack := w.lexicon(), w.pack()
	if lexicon == nil || pack == nil {
		return Saved{}, ErrChecksUnavailable
	}
	now := w.now()

	i := fieldAt(change.Field)
	if i < 0 {
		return Saved{}, &Invalid{Reason: reasonUnknownField}
	}
	f := fields[i]
	if !f.fits(change) {
		return Saved{}, &Invalid{Field: f.name, Reason: reasonWrongValue}
	}
	given, err := w.shape(ctx, f, change, desk{pack: *pack, now: now})
	if err != nil {
		if bad := invalid(f.name, err); bad != nil {
			return Saved{}, bad
		}
		switch {
		case errors.Is(err, ErrBusy):
			return Saved{}, ErrBusy
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return Saved{}, err // the caller went away while its file was read: nothing failed
		case errors.Is(err, ErrStore), errors.Is(err, ErrNoAppOrigin):
			return Saved{}, err
		}
		return Saved{}, failed("shape")
	}

	if slices.Contains(f.checks, core.CheckKeyShapes) {
		var found []Finding
		for _, p := range given.parts {
			found = append(found, keyShapes(p)...)
		}
		if len(found) > 0 {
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
		if reason := f.bar(held, change); reason != "" {
			return Saved{}, &Invalid{Field: f.name, Reason: reason}
		}
	}
	if f.kind == core.KindKnowledgeDocument {
		if held.documents, err = w.keptIn(ctx, head.RevisionID); err != nil {
			return Saved{}, err
		}
	}
	before := held
	given.lay(&held)
	if f.fault != nil {
		if invalid := f.fault(w, held); invalid != nil {
			invalid.Field = f.name
			return Saved{}, invalid
		}
	}
	paths, table := f.paths(held)
	if f.force != nil && f.force(held) == f.force(before) {
		return Saved{RevisionID: head.RevisionID, Unchanged: true}, nil
	}
	under := held.checkedUnder()
	value := f.value(held)
	ran := core.Passed(f.kind, f.ran(change, value != nil)...)
	if value != nil {
		var opts []core.CheckOption
		if held.options.PermitsApprovalWords() {
			opts = append(opts, core.ApprovalWordsPermitted)
		}
		found, err := lexicon.CheckKind(f.kind, under, value, opts...)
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
	if err := composes(f, *pack, held); err != nil {
		return Saved{}, err
	}
	if slices.Contains(f.checks, core.CheckCoverage) {
		if err := covers(f, *pack, head.Bodies, held); err != nil {
			return Saved{}, err
		}
	}
	if f.rechecks != nil && f.rechecks(held) {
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
	was, err := core.ContentHash(head.Files)
	if err != nil {
		return Saved{}, failed("content hash")
	}
	if draft.ContentHash == was || f.same != nil && f.same(before, held) {
		return Saved{RevisionID: head.RevisionID, Unchanged: true}, nil
	}

	// A revision always names its model, so that a later release with another default moves
	// no instance. The default joins here, after the test for an unchanged save, and the hash
	// is made again.
	if !slices.ContainsFunc(files, func(have core.SnapshotFile) bool { return have.Path == core.PathModel }) {
		written, err := defaultModel()
		if err != nil {
			return Saved{}, failed("default model")
		}
		draft.Written = append(draft.Written, written)
		files = append(files, written.SnapshotFile)
		if draft.ContentHash, err = core.ContentHash(files); err != nil {
			return Saved{}, failed("content hash")
		}
		// Its one check ran in the making of it, and the record says so.
		ran = append(ran, core.Passed(core.KindModel, core.CheckShape)...)
	}

	if draft.RevisionID, err = core.RevisionID(head.RevisionID, files); err != nil {
		return Saved{}, failed("manifest")
	}
	if draft.Checks, err = core.ChecksRecord(under, pack.Version, pack.Hash, f.name, ran); err != nil {
		return Saved{}, failed("checks record")
	}
	draft.Author = author.Kind + ":" + author.ID
	draft.ChangeKind = changeKind(table)
	draft.CreatedAt = now.UTC()
	draft.OptionChange = f.option
	switch err := w.store.SaveDraft(ctx, draft); {
	case errors.Is(err, console.ErrParentTaken):
		return Saved{}, ErrDraftMoved
	case err != nil:
		return Saved{}, fmt.Errorf("%w: %w", ErrStore, err)
	}
	return Saved{RevisionID: draft.RevisionID, EmptyPages: given.emptyPages, ClientID: given.clientID, Secret: given.secret}, nil
}

// defaultModel is the file a revision gets when its operator has chosen no model.
func defaultModel() (console.File, error) {
	return field{kind: core.KindModel}.file(core.DefaultModelPin(), core.PathModel, core.TableConfiguration)
}

// given is a change whose shape is right: how it is laid over the head's values, the texts
// that are read for keys, the pages of an uploaded file that held nothing, and the platform
// acted on with the secret made for it.
type given struct {
	lay              func(v *values)
	parts            []part
	emptyPages       int
	clientID, secret string
}

// shape holds a change to its field's shape. An upload's is the file read to its text, which
// is read for keys with its name, under the field's own.
func (w *Writer) shape(ctx context.Context, f field, change Change, d desk) (given, error) {
	switch f.takes {
	case takesPlatform:
		return w.platform(*change.Platform)
	case takesProvider:
		return w.provider(*change.Provider)
	}
	if f.takes != takesDocument {
		lay, err := f.shape(change, d)
		return given{lay: lay, parts: f.read(change)}, err
	}
	doc, emptyPages, err := w.open(ctx, *change.Document)
	return given{
		lay:   func(v *values) { v.upload = doc },
		parts: []part{{field: f.name, text: doc.value.Name + "\n" + doc.value.Text}}, emptyPages: emptyPages,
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
	switch table {
	case core.TableConfiguration:
		return "configuration"
	case core.TableOverlay:
		return "overlay"
	case core.TableProcessorTerms:
		return "processor_terms"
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

// head reads the newest revision, the text values it holds, its profile, its processor terms
// records and its model. A profile file that is there and does not read is a failure: to go
// on would be to guess what to check. So is a file of records: to go on would be to drop
// them. So is a model file: the budget of the knowledge base is read from it. So are the
// platforms and the provider.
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
	if v.forMembers, err = core.SnapshotMemberDocuments(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored member document")
	}
	v.purpose = v.forMembers.Purpose
	if v.setting, _, err = core.SnapshotProfile(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored profile file")
	}
	if body, ok := head.Bodies[core.PathPersona]; ok {
		if v.persona, err = core.ParsePersona(body); err != nil {
			return console.Head{}, values{}, failed("stored persona file")
		}
	}
	if v.markets, err = core.SnapshotMarkets(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored markets file")
	}
	if v.limits, err = core.SnapshotLimits(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored limits file")
	}
	if v.options, err = core.SnapshotOptions(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored options file")
	}
	v.lists(head.Bodies)
	if v.records, err = core.SnapshotProcessorTerms(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored processor terms file")
	}
	if v.pin, _, err = core.SnapshotModel(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored model file")
	}
	if v.platforms, err = core.SnapshotOIDCClients(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored platforms file")
	}
	if v.provider, _, err = core.SnapshotFederation(head.Bodies); err != nil {
		return console.Head{}, values{}, failed("stored provider file")
	}
	return head, v, nil
}

// failed is a step of this package that went wrong. The word is fixed: the core error it
// stands for can quote a value, and an error's text can reach a log.
func failed(step string) error { return fmt.Errorf("%w: %s", ErrStore, step) }

// ownFindings keeps the findings in the field being saved. A finding in another field of the
// same kind passed when that field was saved and fails now because the lists or the pairs
// have changed: refusing for it would leave two such fields each barring the other's mending.
// A persona's three texts are one save, so a finding in any of them is its own.
func ownFindings(f field, found []core.Finding) []Finding {
	var out []Finding
	for _, c := range found {
		switch f.kind {
		case core.KindPersona:
		case core.KindBusiness:
			if c.Field != f.name {
				continue
			}
		default:
			c.Field = f.name // a kind that is one field names none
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
func keyShapes(p part) []Finding {
	statement, _ := core.RuleStatement(core.RuleKeyShape)
	var out []Finding
	for _, rule := range core.KeyShapes(p.text) {
		out = append(out, Finding{Field: p.field, Label: p.label, Rule: rule, Statement: statement, Withheld: true})
	}
	return out
}

func refusal(found []Finding, most int) *Refusal {
	n := min(len(found), most)
	return &Refusal{Findings: found[:n], More: len(found) - n}
}
