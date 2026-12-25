package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"mentor.example/server/core"
	storemember "mentor.example/server/storage/member"
)

// doorRow is one write the fake store took.
type doorRow struct {
	id, event, modality, version, consent string
	until                                 time.Time
}

// doorStore is a front-door store in memory. before, when it is set, runs inside each write,
// and asked inside each read.
type doorStore struct {
	rows   []doorRow
	reads  int
	err    error
	before func()
	asked  func()
}

func (s *doorStore) FrontDoorEvents(_ context.Context, id core.MemberID) (map[string]string, error) {
	s.reads++
	if s.asked != nil {
		s.asked()
	}
	if s.err != nil {
		return nil, s.err
	}
	out := map[string]string{}
	for _, r := range s.rows {
		if r.id == string(id) {
			out[r.event] = r.version
		}
	}
	return out, nil
}

// failWrites makes every write fail and leaves the reads.
type failWrites struct {
	*doorStore
	err error
}

func (s failWrites) AppendFrontDoorEvent(context.Context, core.MemberID, string, string, string) error {
	return s.err
}

func (s failWrites) AcceptTerms(context.Context, core.MemberID, core.Pseudonym, string, time.Time) error {
	return s.err
}

func (s *doorStore) AppendFrontDoorEvent(_ context.Context, id core.MemberID, event, modality, version string) error {
	if s.before != nil {
		s.before()
	}
	s.rows = append(s.rows, doorRow{id: string(id), event: event, modality: modality, version: version})
	return nil
}

func (s *doorStore) AcceptTerms(_ context.Context, id core.MemberID, consent core.Pseudonym, version string, until time.Time) error {
	if s.before != nil {
		s.before()
	}
	s.rows = append(s.rows, doorRow{id: string(id), event: core.EventTerms, version: version, consent: string(consent), until: until})
	return nil
}

// doorway is a front door over the fake store and a clock the test sets.
type doorway struct {
	*FrontDoor
	t       *testing.T
	store   *doorStore
	served  *Served
	now     time.Time
	ids     int
	counted map[core.MemberID]int
}

func fullSnapshot() Snapshot {
	return Snapshot{
		HasProfile: true, Profile: core.ProfileSetting{Profile: core.ProfileTeaching},
		Documents: core.MemberDocuments{Purpose: "Practice.", Terms: "Be kind.", PrivacyNotice: "We keep little.", Suitability: "Not for a crisis."},
	}
}

func newDoorway(t *testing.T) *doorway {
	d := &doorway{t: t, store: &doorStore{}, served: &Served{}, now: savedAt, counted: map[core.MemberID]int{}}
	d.served.Set(fullSnapshot())
	d.over(d.store, 30)
	return d
}

func (d *doorway) over(store frontDoorStore, days int) {
	d.FrontDoor = NewFrontDoor(FrontDoorSettings{
		Served: d.served, Store: store, RetentionDays: days, Now: func() time.Time { return d.now },
		NewID: func() (string, error) { d.ids++; return fmt.Sprintf("consent-%d", d.ids), nil },
		Allow: func(id core.MemberID, _ time.Time) bool {
			if d.counted[id] >= MaxFrontDoorWrites {
				return false
			}
			d.counted[id]++
			return true
		},
	})
}

func (d *doorway) publish(change func(*Snapshot)) {
	snap, _ := d.served.Current()
	change(&snap)
	d.served.Set(snap)
}

// wants asks for the member's next sheet and holds it to a step and its count; an empty step
// is none left.
func (d *doorway) wants(id core.MemberID, step core.Step, number, total int) Sheet {
	d.t.Helper()
	s, err := d.Next(context.Background(), id)
	if err != nil || s.Step != step || s.Number != number || s.Total != total {
		d.t.Fatalf("the next sheet is %q, %d of %d, %v; want %q, %d of %d", s.Step, s.Number, s.Total, err, step, number, total)
	}
	return s
}

// passes presses the member's next sheet, which must be step.
func (d *doorway) passes(id core.MemberID, step core.Step) Sheet {
	d.t.Helper()
	s, err := d.Next(context.Background(), id)
	if err != nil || s.Step != step {
		d.t.Fatalf("the next sheet is %q, %v; want %q", s.Step, err, step)
	}
	after, err := d.Press(context.Background(), id, step, s.Version)
	if err != nil {
		d.t.Fatalf("passing %s: %v", step, err)
	}
	return after
}

func (d *doorway) refuses(id core.MemberID, step core.Step, version string, want error) {
	d.t.Helper()
	before := len(d.store.rows)
	if s, err := d.Press(context.Background(), id, step, version); !errors.Is(err, want) || s != (Sheet{}) {
		d.t.Errorf("pressing %s: %+v, %v; want %v", step, s, err, want)
	}
	if n := len(d.store.rows); n != before {
		d.t.Errorf("a refused press on %s wrote %d rows", step, n-before)
	}
}

var allSteps = []core.Step{core.StepDisclosure, core.StepTerms, core.StepAdultsOnly, core.StepSuitability}

func TestTheFrontDoorRuns(t *testing.T) {
	const one, two = core.MemberID("one"), core.MemberID("two")
	ctx := context.Background()

	t.Run("a new member", func(t *testing.T) {
		d := newDoorway(t)
		s := d.wants(one, core.StepDisclosure, 1, 4)
		if s.Heading != core.Disclosure().Heading || s.Body != core.Disclosure().Body || s.Version != core.Disclosure().Version() || s.Purpose != "" {
			t.Errorf("the disclosure's sheet is %+v", s)
		}
		s = d.passes(one, core.StepDisclosure)
		if want := (Sheet{Step: core.StepTerms, Number: 2, Total: 4, Version: core.TermsVersion("Practice.", "Be kind."), Body: "Be kind.", Purpose: "Practice."}); s != want {
			t.Errorf("after the disclosure comes %+v, want %+v", s, want)
		}
		d.wants(one, core.StepTerms, 2, 4)
		s = d.passes(one, core.StepTerms)
		if want := (Sheet{Step: core.StepAdultsOnly, Number: 3, Total: 4, Version: core.AdultsOnly().Version(), Heading: core.AdultsOnly().Heading, Body: core.AdultsOnly().Body}); s != want {
			t.Errorf("after the terms comes %+v, want %+v", s, want)
		}
		s = d.passes(one, core.StepAdultsOnly)
		if want := (Sheet{Step: core.StepSuitability, Number: 4, Total: 4, Version: core.SuitabilityVersion("Not for a crisis."), Body: "Not for a crisis."}); s != want {
			t.Errorf("after the adults-only sheet comes %+v, want %+v", s, want)
		}
		if s = d.passes(one, core.StepSuitability); !s.Passed() {
			t.Errorf("after the last sheet comes %+v, want none", s)
		}
		d.wants(one, "", 0, 0)
		if len(d.runs) != 0 || len(d.inHand) != 0 {
			t.Errorf("%d runs and %d marks are left", len(d.runs), len(d.inHand))
		}
		want := []doorRow{
			{id: "one", event: "disclosure", modality: "text", version: core.Disclosure().Version()},
			{id: "one", event: "terms", version: core.TermsVersion("Practice.", "Be kind."), consent: "consent-1", until: savedAt.AddDate(0, 0, 30)},
			{id: "one", event: "attestation", version: core.SuitabilityVersion("Not for a crisis.")},
		}
		if !reflect.DeepEqual(d.store.rows, want) {
			t.Errorf("the writes are %+v, want %+v", d.store.rows, want)
		}
	})

	t.Run("one who has finished", func(t *testing.T) {
		d := newDoorway(t)
		for _, step := range allSteps {
			d.passes(one, step)
		}
		d.publish(func(s *Snapshot) { s.Documents.Terms = "Be kinder." })
		d.wants(one, core.StepTerms, 1, 1)
		if s := d.passes(one, core.StepTerms); !s.Passed() {
			t.Errorf("after the new terms comes %+v", s)
		}
		if got := d.store.rows[3].consent; got != "consent-2" {
			t.Errorf("the second acceptance is under %q, want a pseudonym of its own", got)
		}
		d.publish(func(s *Snapshot) { s.Documents.Purpose, s.Documents.Suitability = "Rehearsal.", "Nor for a fright." })
		d.wants(one, core.StepTerms, 1, 2)
		d.passes(one, core.StepTerms)
		d.wants(one, core.StepSuitability, 2, 2)
		d.now = d.now.Add(RunLifetime)
		d.wants(one, core.StepSuitability, 1, 1)
		if s := d.passes(one, core.StepSuitability); !s.Passed() {
			t.Errorf("after the new statement comes %+v", s)
		}
	})

	t.Run("a press that is not the next", func(t *testing.T) {
		d := newDoorway(t)
		first := d.wants(one, core.StepDisclosure, 1, 4)
		d.refuses(one, core.StepTerms, core.TermsVersion("Practice.", "Be kind."), ErrFrontDoorMoved)
		d.refuses(one, core.StepSuitability, core.SuitabilityVersion("Not for a crisis."), ErrFrontDoorMoved)
		d.refuses(one, core.StepDisclosure, "", ErrFrontDoorMoved)
		d.refuses(one, core.StepDisclosure, first.Version[1:]+"0", ErrFrontDoorMoved)
		if len(d.runs) != 0 {
			t.Error("a refused first press left a run")
		}
		terms := d.passes(one, core.StepDisclosure)
		d.refuses(one, core.StepDisclosure, first.Version, ErrFrontDoorMoved)
		// A text published while the member reads puts the sheet back, and what it follows too.
		d.publish(func(s *Snapshot) { s.Documents.Terms = "Be kinder." })
		d.refuses(one, core.StepTerms, terms.Version, ErrFrontDoorMoved)
		d.passes(one, core.StepTerms)
		d.passes(one, core.StepAdultsOnly)
		d.publish(func(s *Snapshot) { s.Documents.Terms = "Be kindest." })
		d.wants(one, core.StepTerms, 3, 4)
		d.passes(one, core.StepTerms)
		if s := d.passes(one, core.StepSuitability); !s.Passed() {
			t.Errorf("after the last sheet comes %+v", s)
		}
		d.refuses(one, core.StepSuitability, core.SuitabilityVersion("Not for a crisis."), ErrFrontDoorMoved)
	})

	t.Run("two presses at once", func(t *testing.T) {
		d := newDoorway(t)
		s := d.wants(one, core.StepDisclosure, 1, 4)
		asked := 0
		d.store.before = func() {
			d.store.before = nil
			asked++
			reads := d.store.reads
			if _, err := d.Press(ctx, one, core.StepDisclosure, s.Version); !errors.Is(err, ErrFrontDoorMoved) {
				t.Errorf("a second press meanwhile: %v, want ErrFrontDoorMoved", err)
			}
			if d.store.reads != reads {
				t.Error("the second press asked the store")
			}
			d.wants(one, core.StepDisclosure, 1, 4) // a read is not held up
			if _, err := d.Press(ctx, two, core.StepDisclosure, s.Version); err != nil {
				t.Errorf("another member's press meanwhile: %v", err)
			}
		}
		d.passes(one, core.StepDisclosure)
		if asked != 1 || len(d.store.rows) != 2 {
			t.Errorf("%d rows, want one of each member", len(d.store.rows))
		}
		// A decline while a press is in hand ends the run, and the press does not bring it back.
		d.store.before = func() { d.store.before = nil; d.Decline(one) }
		d.passes(one, core.StepTerms)
		d.wants(one, core.StepDisclosure, 1, 4)
	})

	t.Run("a run that ends while a press asks the store", func(t *testing.T) {
		for _, c := range []struct {
			name   string
			passed int // how many sheets first
			ends   func(*doorway)
		}{
			{"declined at the first sheet", 0, func(d *doorway) { d.Decline(one) }},
			{"declined at the terms", 1, func(d *doorway) { d.Decline(one) }},
			{"declined at the last sheet", 3, func(d *doorway) { d.Decline(one) }},
			{"out of its hour", 3, func(d *doorway) { d.now = d.now.Add(RunLifetime) }},
		} {
			d := newDoorway(t)
			for _, step := range allSteps[:c.passed] {
				d.passes(one, step)
			}
			s := d.wants(one, allSteps[c.passed], c.passed+1, len(allSteps))
			d.store.asked = func() { d.store.asked = nil; c.ends(d) }
			d.refuses(one, s.Step, s.Version, ErrFrontDoorMoved)
			if len(d.runs) > 0 && d.runs[one].live(d.now) || len(d.inHand) != 0 {
				t.Errorf("%s: a run or a mark is left", c.name)
			}
			d.wants(one, core.StepDisclosure, 1, len(allSteps))
		}
	})

	t.Run("a store that fails", func(t *testing.T) {
		d := newDoorway(t)
		first := d.wants(one, core.StepDisclosure, 1, 4)
		boom := errors.New("boom")
		healthy := d.FrontDoor
		fail := func(err error) {
			d.FrontDoor = &FrontDoor{set: healthy.set, runs: healthy.runs, inHand: healthy.inHand}
			d.set.Store = failWrites{d.store, err}
		}
		fail(boom)
		d.refuses(one, core.StepDisclosure, first.Version, ErrStore)
		if len(d.runs) != 0 || len(d.inHand) != 0 {
			t.Error("a first press that failed left a run or a mark")
		}
		fail(storemember.ErrNoMember)
		d.refuses(one, core.StepDisclosure, first.Version, ErrMemberGone)
		d.FrontDoor = healthy
		terms := d.passes(one, core.StepDisclosure)
		fail(boom)
		d.refuses(one, core.StepTerms, terms.Version, ErrStore)
		d.FrontDoor = healthy
		d.wants(one, core.StepTerms, 2, 4)
		d.passes(one, core.StepTerms)
		d.store.err = boom
		d.refuses(one, core.StepAdultsOnly, core.AdultsOnly().Version(), ErrStore)
		if _, err := d.Next(ctx, one); !errors.Is(err, ErrStore) {
			t.Errorf("a read the store fails: %v", err)
		}
		d.store.err = storemember.ErrNoMember
		if _, err := d.Next(ctx, one); !errors.Is(err, ErrMemberGone) {
			t.Errorf("a read for a member who is gone: %v", err)
		}
		d.store.err = nil
		d.wants(one, core.StepAdultsOnly, 3, 4)
	})

	t.Run("what ends a run", func(t *testing.T) {
		d := newDoorway(t)
		for _, step := range allSteps[:3] {
			d.passes(one, step)
			d.now = d.now.Add(RunLifetime - time.Second) // each press starts the hour again
		}
		d.wants(one, core.StepSuitability, 4, 4)
		d.now = d.now.Add(time.Second)
		d.wants(one, core.StepDisclosure, 1, 4)
		for i := range allSteps {
			for _, step := range allSteps[:i] {
				d.passes(two, step)
			}
			d.wants(two, allSteps[i], i+1, 4)
			before := len(d.store.rows)
			d.Decline(two)
			d.Decline(two) // there is no run, and that is no fault
			d.wants(two, core.StepDisclosure, 1, 4)
			if len(d.store.rows) != before {
				t.Error("a decline wrote a row")
			}
		}
	})

	t.Run("a member's share", func(t *testing.T) {
		d := newDoorway(t)
		for d.counted[one] < MaxFrontDoorWrites {
			d.passes(one, core.StepDisclosure)
			if d.counted[one] == MaxFrontDoorWrites {
				break
			}
			d.passes(one, core.StepTerms)
			d.passes(one, core.StepAdultsOnly)
			d.Decline(one)
		}
		d.Decline(one)
		if len(d.store.rows) != MaxFrontDoorWrites {
			t.Errorf("%d writes, want %d: the adults-only press is not one", len(d.store.rows), MaxFrontDoorWrites)
		}
		d.refuses(one, core.StepDisclosure, core.Disclosure().Version(), ErrTooManyPresses)
		if len(d.runs) != 0 {
			t.Error("a first press past the share left a run")
		}
		d.passes(two, core.StepDisclosure)
	})

	t.Run("ten thousand runs", func(t *testing.T) {
		d := newDoorway(t)
		v := core.Disclosure().Version()
		for i := range MaxRuns {
			if _, err := d.Press(ctx, core.MemberID(fmt.Sprint(i)), core.StepDisclosure, v); err != nil {
				t.Fatal(err)
			}
		}
		d.refuses(one, core.StepDisclosure, v, ErrFrontDoorFull)
		if d.counted[one] != 0 {
			t.Error("a press with no place was counted")
		}
		d.passes("7", core.StepTerms) // one who has a place goes on
		d.now = d.now.Add(RunLifetime)
		d.passes(one, core.StepDisclosure)
		if len(d.runs) != 1 {
			t.Errorf("%d runs are kept, want the one that is live", len(d.runs))
		}
	})
}

// lacking is a full snapshot without one part, and the words sign-up says for it.
var lacking = map[string]func(*Snapshot){
	MissingProfile:     func(s *Snapshot) { s.HasProfile = false },
	MissingPurpose:     func(s *Snapshot) { s.Documents.Purpose = "" },
	MissingTerms:       func(s *Snapshot) { s.Documents.Terms = "" },
	MissingPrivacy:     func(s *Snapshot) { s.Documents.PrivacyNotice = "" },
	MissingSuitability: func(s *Snapshot) { s.Documents.Suitability = "" },
}

func TestSignUpWaitsForEverything(t *testing.T) {
	d := newDoorway(t)
	if got := d.Missing(); len(got) != 0 {
		t.Errorf("with everything there, sign-up waits for %v", got)
	}
	for word, without := range lacking {
		snap := fullSnapshot()
		without(&snap)
		d.served.Set(snap)
		if got := d.Missing(); !slices.Equal(got, []string{word}) {
			t.Errorf("without its %s, sign-up waits for %v", word, got)
		}
	}
	d.served.Set(fullSnapshot())
	d.over(d.store, 0)
	if got := d.Missing(); !slices.Equal(got, []string{MissingRetention}) {
		t.Errorf("without the period, sign-up waits for %v", got)
	}
	if got := (&Served{}).SignUpMissing(0); !slices.Equal(got, []string{"retention", "profile", "purpose", "terms", "privacy", "suitability"}) {
		t.Errorf("with nothing there, sign-up waits for %v", got)
	}
}

func TestTheFrontDoorNeedsEveryDocument(t *testing.T) {
	const fresh, done = core.MemberID("fresh"), core.MemberID("done")
	ctx := context.Background()
	d := newDoorway(t)
	for _, step := range allSteps {
		d.passes(done, step)
	}
	closed := func(what string) {
		t.Helper()
		reads := d.store.reads
		for _, id := range []core.MemberID{fresh, done} {
			if s, err := d.Next(ctx, id); !errors.Is(err, ErrFrontDoorClosed) || s != (Sheet{}) {
				t.Errorf("%s: the read for %s gives %+v, %v; want it closed", what, id, s, err)
			}
			d.refuses(id, core.StepDisclosure, core.Disclosure().Version(), ErrFrontDoorClosed)
		}
		if d.store.reads != reads {
			t.Errorf("%s: the store was asked", what)
		}
	}
	for word, without := range lacking {
		snap := fullSnapshot()
		without(&snap)
		d.served.Set(snap)
		closed("no " + word)
	}
	d.served.now.Store(nil)
	closed("nothing served")

	// With the period alone missing, one with something left is stopped and one with nothing
	// left is not.
	d.served.Set(fullSnapshot())
	d.over(d.store, 0)
	if _, err := d.Next(ctx, fresh); !errors.Is(err, ErrFrontDoorClosed) {
		t.Errorf("no period, a new member: %v, want it closed", err)
	}
	d.refuses(fresh, core.StepDisclosure, core.Disclosure().Version(), ErrFrontDoorClosed)
	d.wants(done, "", 0, 0)
}

func TestThePrivacyNotice(t *testing.T) {
	d := newDoorway(t)
	n, ok := d.served.PrivacyNotice()
	own := core.NoticeAddition()
	want := "We keep little.\n\n" + own.Heading + "\n\n" + own.Body
	if options := core.PrivacyOptions(core.Options{}); len(options) > 0 {
		want += "\n\n" + strings.Join(options, "\n\n")
	}
	if !ok || n.Text != want || n.Version != core.TextVersion(want) {
		t.Errorf("the notice is %+v, %v; want %q", n, ok, want)
	}
	d.publish(func(s *Snapshot) { s.Documents.PrivacyNotice = "" })
	if n, ok := d.served.PrivacyNotice(); ok || n != (Notice{}) {
		t.Errorf("with none published there is %+v, %v", n, ok)
	}
}

func TestNewFrontDoorNeedsItsSettings(t *testing.T) {
	whole := func() FrontDoorSettings {
		return FrontDoorSettings{
			Served: &Served{}, Store: &doorStore{}, Now: time.Now,
			NewID: func() (string, error) { return "", nil },
			Allow: func(MemberID, time.Time) bool { return true },
		}
	}
	NewFrontDoor(whole()) // with every part it is made
	for name, without := range map[string]func(*FrontDoorSettings){
		"what is served": func(s *FrontDoorSettings) { s.Served = nil },
		"a store":        func(s *FrontDoorSettings) { s.Store = nil },
		"a clock":        func(s *FrontDoorSettings) { s.Now = nil },
		"identifiers":    func(s *FrontDoorSettings) { s.NewID = nil },
		"a limit":        func(s *FrontDoorSettings) { s.Allow = nil },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("a front door without %s was made", name)
				}
			}()
			set := whole()
			without(&set)
			NewFrontDoor(set)
		}()
	}
}

// TestTheMemberDocumentsAreSaved: the three texts by the one write path, and what each is
// refused for.
func TestTheMemberDocumentsAreSaved(t *testing.T) {
	b := newBench(t)
	drafts := core.DraftDocuments()
	first := b.read().Documents
	if first != (MemberDocuments{TermsDefault: drafts.Terms, PrivacyNoticeDefault: drafts.PrivacyNotice, SuitabilityDefault: drafts.Suitability}) {
		t.Errorf("with nothing stored the tab holds %+v", first)
	}
	for _, c := range []struct {
		field, path, draft string
		most               int
		of                 func(MemberDocuments) string
	}{
		{"member_terms", "member-terms.txt", drafts.Terms, core.MaxMemberTerms, func(d MemberDocuments) string { return d.Terms }},
		{"privacy_notice", "privacy-notice.txt", drafts.PrivacyNotice, core.MaxPrivacyNotice, func(d MemberDocuments) string { return d.PrivacyNotice }},
		{"suitability_statement", "suitability-statement.txt", drafts.Suitability, core.MaxSuitabilityStatement, func(d MemberDocuments) string { return d.Suitability }},
	} {
		for text, reason := range map[string]string{
			"":                                 "required",
			" \n ":                             "required",
			"12. 34.":                          "required",
			"DRAFT":                            "still_a_draft",
			"This is a DRAFT.":                 "still_a_draft",
			"Ask [ us.":                        "still_a_draft",
			"Ask ] us.":                        "still_a_draft",
			c.draft:                            "still_a_draft",
			"One\ttwo":                         "control_character",
			strings.Repeat("a", c.most+1):      "too_long",
			strings.Repeat("a", c.most) + "\r": "control_character",
		} {
			got := refused[*Invalid](b, c.field+" "+reason, Change{Field: c.field, Text: text})
			if got.Field != c.field || got.Reason != reason {
				t.Errorf("%s, %.20q: %s, want %s", c.field, text, got.Reason, reason)
			}
		}
		if r := refused[*Refusal](b, c.field, Change{Field: c.field, Text: professional}); r.Findings[0].Field != c.field || r.Findings[0].Rule != "CCR-10" {
			t.Errorf("%s: a claim is refused as %+v", c.field, r.Findings[0])
		}
		b.save(Change{Field: c.field, Text: "A draft may be written.\n\nIt is a second paragraph.\n"})
		if got := c.of(b.read().Documents); got != "A draft may be written.\n\nIt is a second paragraph." {
			t.Errorf("%s holds %q", c.field, got)
		}
		b.save(Change{Field: c.field, Text: strings.Repeat("é", c.most)})
		refused[*Invalid](b, c.field+" cleared", Change{Field: c.field})
		if got := b.paths(); !slices.Contains(got, c.path) {
			t.Errorf("%s is not at %s: %v", c.field, c.path, got)
		}
	}

	d := b.read().Documents
	if d.TermsVersion != core.TermsVersion("", d.Terms) || d.SuitabilityVersion != core.SuitabilityVersion(d.Suitability) {
		t.Errorf("the versions are %s and %s", d.TermsVersion, d.SuitabilityVersion)
	}
	b.save(Change{Field: "intended_purpose", Text: "A place to practise."})
	if after := b.read().Documents; after.TermsVersion != core.TermsVersion("A place to practise.", d.Terms) || after.SuitabilityVersion != d.SuitabilityVersion {
		t.Error("a new purpose must change the terms' version and leave the statement's")
	}
}

// TestTheServedDocumentsAreTheSnapshots holds what is served to the files of its snapshot, and
// a snapshot made by hand with a draft in it to being refused whole.
func TestTheServedDocumentsAreTheSnapshots(t *testing.T) {
	as := func(bodies map[string][]byte) (Snapshot, string, error) {
		return servable(core.Snapshot{RevisionID: "one", Bodies: bodies}, "", core.Pack{}, func(p core.Pack, _ map[string][]byte) (core.Pack, error) { return p, nil })
	}
	next, word, err := as(map[string][]byte{
		core.PathMemberTerms: []byte("Be kind.\n"), core.PathPrivacyNotice: []byte("We keep little.\n"), core.PathSuitabilityStatement: []byte("Not for an emergency.\n"),
	})
	want := core.MemberDocuments{Terms: "Be kind.", PrivacyNotice: "We keep little.", Suitability: "Not for an emergency."}
	if err != nil || next.Documents != want {
		t.Errorf("served %+v, %q, %v", next.Documents, word, err)
	}
	for _, path := range []string{core.PathMemberTerms, core.PathPrivacyNotice, core.PathSuitabilityStatement} {
		if next, word, err := as(map[string][]byte{path: []byte("DRAFT terms.\n")}); err == nil || word != wordSnapshotDamaged || next.RevisionID != "" {
			t.Errorf("%s holds a draft: %q, %v", path, word, err)
		}
	}
}
