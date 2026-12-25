package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"mentor.example/server/core"
	storemember "mentor.example/server/storage/member"
)

// The front door runs here (FR-54): which sheet a member sees next, what a press records, and
// whether anybody new may sign up. The order of the steps and what is left of them are core's.

// The front door's errors, beside ErrStore. None carries a member, a pseudonym or a version.
var (
	// ErrFrontDoorClosed is a front door with something missing: nothing is served, or what is
	// served lacks the profile or one of the four texts, or the retention period is not set.
	ErrFrontDoorClosed = errors.New("app: the front door is closed")

	// ErrFrontDoorMoved is a press on a sheet that is not the member's next, or whose text has
	// changed since, or one made while another of the same member is in hand.
	ErrFrontDoorMoved = errors.New("app: that is not the member's next sheet")

	// ErrFrontDoorFull is a first press with no place free among the runs.
	ErrFrontDoorFull = errors.New("app: too many front doors are in hand")

	// ErrTooManyPresses is a member past their share of writes.
	ErrTooManyPresses = errors.New("app: the member has recorded too many steps")

	// ErrMemberGone is a member whose row is not there.
	ErrMemberGone = errors.New("app: the member is gone")
)

const (
	// RunLifetime is how long a run lives after its last press, and MaxRuns how many live at
	// once.
	RunLifetime = time.Hour
	MaxRuns     = 10_000

	// MaxFrontDoorWrites is how many writes a member has in any FrontDoorWindow. A log only
	// grows, so whatever a member can append needs a limit.
	MaxFrontDoorWrites = 40
	FrontDoorWindow    = 24 * time.Hour
)

// What sign-up can wait for, in the order it is named.
const (
	MissingRetention   = "retention"
	MissingProfile     = "profile"
	MissingPurpose     = "purpose"
	MissingTerms       = "terms"
	MissingPrivacy     = "privacy"
	MissingSuitability = "suitability"
)

// SignUpMissing is what still has to be there before anybody new may sign up: the retention
// period and, in what is served, the profile and the four texts. Empty is that they may.
func (s *Served) SignUpMissing(retentionDays int) []string {
	snap, _ := s.Current()
	missing := snap.frontDoorMissing()
	if retentionDays <= 0 {
		missing = append([]string{MissingRetention}, missing...)
	}
	return missing
}

// frontDoorMissing is what a snapshot lacks for the front door. The zero value lacks it all.
func (s Snapshot) frontDoorMissing() []string {
	var out []string
	for _, m := range []struct {
		word  string
		there bool
	}{
		{MissingProfile, s.HasProfile},
		{MissingPurpose, s.Documents.Purpose != ""},
		{MissingTerms, s.Documents.Terms != ""},
		{MissingPrivacy, s.Documents.PrivacyNotice != ""},
		{MissingSuitability, s.Documents.Suitability != ""},
	} {
		if !m.there {
			out = append(out, m.word)
		}
	}
	return out
}

// MemberID and Step are core's, for a package above this one that may not import core.
type (
	MemberID = core.MemberID
	Step     = core.Step
)

// StepOf is the step a word names, and whether it names one.
func StepOf(word string) (Step, bool) { return Step(word), core.IsStep(word) }

// NeedsAttesting reports whether a step is passed only by a member who attests to it.
func NeedsAttesting(s Step) bool { return s == core.StepSuitability }

// Notice is the privacy notice: the operator's text and, below it, the section the instance
// writes from what it knows of itself. Its version is of the whole.
type Notice struct{ Version, Text string }

// PrivacyNotice is the served notice. False is that the operator has published none.
func (s *Served) PrivacyNotice() (Notice, bool) {
	snap, _ := s.Current()
	if snap.Documents.PrivacyNotice == "" {
		return Notice{}, false
	}
	own := core.NoticeAddition()
	parts := append([]string{snap.Documents.PrivacyNotice, own.Heading, own.Body}, core.PrivacyOptions(snap.Options)...)
	text := strings.Join(parts, "\n\n")
	return Notice{Version: core.TextVersion(text), Text: text}, true
}

// frontDoorStore records the front door's steps and says which are recorded.
type frontDoorStore interface {
	FrontDoorEvents(ctx context.Context, id core.MemberID) (map[string]string, error)
	AppendFrontDoorEvent(ctx context.Context, id core.MemberID, event, modality, version string) error
	AcceptTerms(ctx context.Context, id core.MemberID, consent core.Pseudonym, version string, until time.Time) error
}

// FrontDoorSettings are what the composition root gives the front door.
type FrontDoorSettings struct {
	Served *Served
	Store  frontDoorStore

	// RetentionDays is how long the key of a consent record is kept, or 0 while the operator
	// has not set it. There is no default (D-2).
	RetentionDays int

	Now func() time.Time

	// NewID makes a new random identifier, and Allow counts one write of a member and says
	// whether it is within their share.
	NewID func() (string, error)
	Allow func(id core.MemberID, now time.Time) bool
}

// FrontDoor runs the front door. A run is one member's way through the sheets, in this
// process's memory: which steps they have passed, and at which versions. A restart, a decline,
// the last sheet or an hour's quiet ends it (AD-24).
type FrontDoor struct {
	set FrontDoorSettings

	mu     sync.Mutex
	runs   map[core.MemberID]*run
	inHand map[core.MemberID]*pressInHand // the members a press of whose is with the store
}

// pressInHand is a member's press while it is with the store, and whether the member declined
// before it came to its write.
type pressInHand struct{ declined bool }

type run struct {
	passed core.StepVersions
	last   time.Time
}

func (r *run) live(now time.Time) bool { return now.Sub(r.last) < RunLifetime }

// NewFrontDoor returns the front door. It panics without a part it cannot do without: that is
// a mistake of the composition root's, and is not left to a member's first press.
func NewFrontDoor(set FrontDoorSettings) *FrontDoor {
	if set.Served == nil || set.Store == nil || set.Now == nil || set.NewID == nil || set.Allow == nil {
		panic("app: NewFrontDoor was not given all it needs")
	}
	return &FrontDoor{set: set, runs: map[core.MemberID]*run{}, inHand: map[core.MemberID]*pressInHand{}}
}

// Missing is what sign-up waits for, empty when it is open.
func (f *FrontDoor) Missing() []string { return f.set.Served.SignUpMissing(f.set.RetentionDays) }

// Sheet is one sheet as a member sees it. The zero value is none: the front door is passed.
// Number and Total count the steps passed in this run and those left. Heading is there for the
// scaffold's own two texts, and Purpose for the terms.
type Sheet struct {
	Step          core.Step
	Number, Total int
	Version       string
	Heading, Body string
	Purpose       string
}

// Passed reports whether there is no sheet left.
func (s Sheet) Passed() bool { return s.Step == "" }

// open is the served texts with their versions, or ErrFrontDoorClosed when one is missing.
func (f *FrontDoor) open() (core.MemberDocuments, core.StepVersions, error) {
	snap, _ := f.set.Served.Current()
	if len(snap.frontDoorMissing()) > 0 {
		return core.MemberDocuments{}, nil, ErrFrontDoorClosed
	}
	d := snap.Documents
	return d, core.StepVersions{
		core.StepDisclosure:  core.Disclosure().Version(),
		core.StepTerms:       core.TermsVersion(d.Purpose, d.Terms),
		core.StepAdultsOnly:  core.AdultsOnly().Version(),
		core.StepSuitability: core.SuitabilityVersion(d.Suitability),
	}, nil
}

// recorded is what the log holds of a member's steps.
func (f *FrontDoor) recorded(ctx context.Context, id core.MemberID) (core.StepVersions, error) {
	events, err := f.set.Store.FrontDoorEvents(ctx, id)
	if err != nil {
		return nil, storeFault(err)
	}
	return core.StepVersions{
		core.StepDisclosure:  events[core.EventDisclosure],
		core.StepTerms:       events[core.EventTerms],
		core.StepSuitability: events[core.EventAttestation],
	}, nil
}

func storeFault(err error) error {
	if errors.Is(err, storemember.ErrNoMember) {
		return ErrMemberGone
	}
	return fmt.Errorf("%w: %w", ErrStore, err)
}

// Next is the sheet a member sees now.
func (f *FrontDoor) Next(ctx context.Context, id core.MemberID) (Sheet, error) {
	docs, current, err := f.open()
	if err != nil {
		return Sheet{}, err
	}
	recorded, err := f.recorded(ctx, id)
	if err != nil {
		return Sheet{}, err
	}
	f.mu.Lock()
	passed := f.passed(id)
	f.mu.Unlock()
	next := sheet(docs, recorded, passed, current)
	if !next.Passed() && f.set.RetentionDays <= 0 {
		return Sheet{}, ErrFrontDoorClosed
	}
	return next, nil
}

// passed is a copy of what the member's live run holds, empty for none. The caller holds the
// lock.
func (f *FrontDoor) passed(id core.MemberID) core.StepVersions {
	out := core.StepVersions{}
	if r := f.runs[id]; r != nil && r.live(f.set.Now()) {
		for step, version := range r.passed {
			out[step] = version
		}
	}
	return out
}

func sheet(docs core.MemberDocuments, recorded, passed, current core.StepVersions) Sheet {
	left := core.FrontDoorLeft(recorded, passed, current)
	if len(left) == 0 {
		return Sheet{}
	}
	n := core.FrontDoorPassed(passed, current)
	s := Sheet{Step: left[0], Number: n + 1, Total: n + len(left), Version: current[left[0]]}
	switch s.Step {
	case core.StepDisclosure:
		s.Heading, s.Body = core.Disclosure().Heading, core.Disclosure().Body
	case core.StepTerms:
		s.Purpose, s.Body = docs.Purpose, docs.Terms
	case core.StepAdultsOnly:
		s.Heading, s.Body = core.AdultsOnly().Heading, core.AdultsOnly().Body
	case core.StepSuitability:
		s.Body = docs.Suitability
	}
	return s
}

// Press passes one step at the version the member was shown, records it when it is one that is
// recorded, and returns what comes next. On every error nothing is recorded, and the run is as
// it was.
func (f *FrontDoor) Press(ctx context.Context, id core.MemberID, step core.Step, version string) (Sheet, error) {
	docs, current, err := f.open()
	if err != nil {
		return Sheet{}, err
	}
	// The mark goes up before the store is asked, so that two presses at once cannot both find
	// the same step to be the next.
	f.mu.Lock()
	if f.inHand[id] != nil {
		f.mu.Unlock()
		return Sheet{}, ErrFrontDoorMoved
	}
	mark := &pressInHand{}
	f.inHand[id] = mark
	passed := f.passed(id)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		delete(f.inHand, id)
		f.mu.Unlock()
	}()

	recorded, err := f.recorded(ctx, id)
	if err != nil {
		return Sheet{}, err
	}
	next, some := core.FrontDoorNext(recorded, passed, current)
	switch {
	case some && f.set.RetentionDays <= 0:
		return Sheet{}, ErrFrontDoorClosed
	case !some || next != step || current[step] != version:
		return Sheet{}, ErrFrontDoorMoved
	}

	r, made, err := f.place(id, mark, len(passed) > 0)
	if err != nil {
		return Sheet{}, err
	}
	if err := f.record(ctx, id, step, version); err != nil {
		if made {
			f.end(id, r)
		}
		return Sheet{}, err
	}
	if step.Event() != "" {
		recorded[step] = version
	}

	f.mu.Lock()
	// A decline while the press was in hand has ended the run, and it stays ended.
	if f.runs[id] == r {
		r.passed[step], r.last = version, f.set.Now()
	}
	passed = f.passed(id)
	f.mu.Unlock()
	after := sheet(docs, recorded, passed, current)
	if after.Passed() {
		f.end(id, r)
	}
	return after, nil
}

// place is the member's live run, or a new one in a free place, and whether it is new. A run
// that ended while the store was asked, by a decline or by its hour, is not begun again by the
// press that rested on it.
func (f *FrontDoor) place(id core.MemberID, mark *pressInHand, had bool) (r *run, made bool, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if mark.declined {
		return nil, false, ErrFrontDoorMoved
	}
	now := f.set.Now()
	if r := f.runs[id]; r != nil && r.live(now) {
		return r, false, nil
	}
	if had {
		return nil, false, ErrFrontDoorMoved
	}
	delete(f.runs, id)
	if len(f.runs) >= MaxRuns {
		for other, r := range f.runs {
			if !r.live(now) {
				delete(f.runs, other)
			}
		}
		if len(f.runs) >= MaxRuns {
			return nil, false, ErrFrontDoorFull
		}
	}
	r = &run{passed: core.StepVersions{}, last: now}
	f.runs[id] = r
	return r, true, nil
}

// end takes a run away, unless another has taken its place.
func (f *FrontDoor) end(id core.MemberID, r *run) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.runs[id] == r {
		delete(f.runs, id)
	}
}

// record writes what a step records, which for the adults-only sheet is nothing. Every write is
// counted before it is made, whatever becomes of it.
func (f *FrontDoor) record(ctx context.Context, id core.MemberID, step core.Step, version string) error {
	event := step.Event()
	if event == "" {
		return nil
	}
	now := f.set.Now()
	if !f.set.Allow(id, now) {
		return ErrTooManyPresses
	}
	var err error
	switch step {
	case core.StepTerms:
		consent, idErr := f.set.NewID()
		if idErr != nil {
			return failed("consent pseudonym")
		}
		// Each acceptance has a key of its own, kept for the period from the day of the press.
		err = f.set.Store.AcceptTerms(ctx, id, core.Pseudonym(consent), version, now.UTC().AddDate(0, 0, f.set.RetentionDays))
	case core.StepDisclosure:
		err = f.set.Store.AppendFrontDoorEvent(ctx, id, event, core.ModalityText, version)
	default:
		err = f.set.Store.AppendFrontDoorEvent(ctx, id, event, "", version)
	}
	if err != nil {
		return storeFault(err)
	}
	return nil
}

// Decline ends the member's run, if there is one, and stops a press that has not yet come to
// its write. What earlier sheets recorded stays recorded, and nothing later counts it until
// the front door has been finished.
func (f *FrontDoor) Decline(id core.MemberID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.runs, id)
	if mark := f.inHand[id]; mark != nil {
		mark.declined = true
	}
}
