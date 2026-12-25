package app

import (
	"errors"
	"fmt"
	"sync/atomic"

	"mentor.example/server/core"
)

var (
	// ErrServedColours is returned for colours that may not be served.
	ErrServedColours = errors.New("app: the colours do not pass the theme's checks")

	// ErrServedProfile is returned for a profile file that does not read as a whole setting.
	ErrServedProfile = errors.New("app: the profile is not one an instance can run under")

	// ErrServedProcessorTerms is returned for a file of processor terms records that does not
	// read.
	ErrServedProcessorTerms = errors.New("app: the processor terms records are not a whole list")

	// ErrServedModel is returned for a model file that does not read, or that names a model
	// this release has no row for.
	ErrServedModel = errors.New("app: the model is not one this release accepts")
)

// Snapshot is what the instance serves its members: one published revision whose commit
// passed, composed with the pack. It is made whole and replaced whole, so no reader meets
// one revision's colours with another's profile.
type Snapshot struct {
	RevisionID  string
	ContentHash string
	PromptHash  string              // the assembled prompt hash a session records
	Stylesheet  string              // the operator's colours, empty while no role is set
	Profile     core.ProfileSetting // the profile the snapshot names, the zero value while it names none
	HasProfile  bool
	Pack        core.Pack // the verified pack with the snapshot's additions
	Markets     core.Markets
	Limits      core.Limits // the defaults where the snapshot holds none, so there is always a ceiling
	Options     core.Options

	// ProcessorTerms is the snapshot's processor terms records, none while it holds no file
	// of them.
	ProcessorTerms []core.ProcessorTerms

	// Model is the model the snapshot names. HasModel is false for one published before
	// Story 5.3, and then no member may be answered (ErrNoModel).
	Model    core.ModelPin
	HasModel bool

	// Platforms are the platforms that sign members in through this instance, and Provider
	// the operator's own identity provider, the zero value while the snapshot names none.
	// Neither may serve before its records are complete (Served.PlatformMayServe, MayServe).
	Platforms []core.OIDCClient
	Provider  core.Federation

	// Documents are the texts a member reads at the front door, each empty while the snapshot
	// holds none. The front door is closed until all four are there.
	Documents core.MemberDocuments
}

// Served holds the served snapshot in memory. The zero value serves none: the member
// surfaces then show the default theme and no profile, and no member session may start,
// since Current is the only way to a composed pack. A draft never reaches it.
type Served struct{ now atomic.Pointer[Snapshot] }

// Current is the snapshot being served. False is that there is none, and a route that
// serves a member refuses.
func (s *Served) Current() (Snapshot, bool) {
	if snap := s.now.Load(); snap != nil {
		return *snap, true
	}
	return Snapshot{}, false
}

// Stylesheet is the override the member surfaces link, empty while no role is set and while
// no snapshot is served.
func (s *Served) Stylesheet() string {
	snap, _ := s.Current()
	return snap.Stylesheet
}

// Profile is the profile the front door runs under. False means that no snapshot is served
// or that the served one names no profile, and then there is none: teaching is not
// assumed, since a wellbeing instance's members give a consent that teaching's do not, and
// no member may sign up until the operator has chosen.
func (s *Served) Profile() (core.ProfileSetting, bool) {
	snap, _ := s.Current()
	return snap.Profile, snap.HasProfile
}

// Model is the model the served snapshot names. False means that nothing is served or that
// what is names none: the default is not assumed.
func (s *Served) Model() (core.ModelPin, bool) {
	snap, _ := s.Current()
	return snap.Model, snap.HasModel
}

// MayServe says whether a party may serve members, and when it may not, what is missing. It
// is read from the served snapshot's records and never from a draft's: with nothing served,
// or no records in what is, the answer is no.
func (s *Served) MayServe(p core.Party) (bool, []core.TermsItem) {
	snap, _ := s.Current()
	return core.MayServeMembers(p, snap.ProcessorTerms)
}

// Set replaces what is served, whole.
func (s *Served) Set(snap Snapshot) { s.now.Store(&snap) }

// stylesheet checks a snapshot's colours again and makes the member surfaces' stylesheet.
func stylesheet(colours map[string]string) (string, error) {
	stored, err := core.StoredColours(colours)
	if err != nil {
		return "", ErrServedColours
	}
	found, err := core.CheckColours(stored)
	if err != nil || len(found) > 0 {
		return "", ErrServedColours
	}
	css, err := core.ThemeCSS(stored)
	if err != nil {
		return "", ErrServedColours
	}
	return css, nil
}

// compose is core.CheckOverlays, as a value a test can put another in the place of.
type compose func(pack core.Pack, files map[string][]byte) (core.Pack, error)

// overlayWord is the word for a snapshot whose additions may not be served: a list the pack
// refuses, a served market with no cover, or a file this build does not read.
func overlayWord(err error) string {
	var uncovered core.UncoveredError
	switch {
	case errors.As(err, &uncovered):
		return wordMarketUncovered
	case errors.Is(err, core.ErrKindValue):
		return wordSnapshotDamaged
	}
	return wordOverlayRefused
}

// servable makes what is served from a verified snapshot, or says in one word why it may
// not be. The colours, the profile, the processor terms and the model are read again here,
// whatever passed when the snapshot was published: the release serving it may not be the one
// that checked it. An incomplete record is no reason to refuse a snapshot: MayServe answers
// for each party.
func servable(s core.Snapshot, promptHash string, pack core.Pack, with compose) (Snapshot, string, error) {
	composed, err := with(pack, s.Bodies)
	if err != nil {
		return Snapshot{}, overlayWord(err), fmt.Errorf("app: %w", err)
	}
	markets, errMarkets := core.SnapshotMarkets(s.Bodies)
	limits, errLimits := core.SnapshotLimits(s.Bodies)
	options, errOptions := core.SnapshotOptions(s.Bodies)
	if err := errors.Join(errMarkets, errLimits, errOptions); err != nil {
		return Snapshot{}, wordSnapshotDamaged, fmt.Errorf("app: %w", err)
	}
	var b core.Business
	if body, ok := s.Bodies[core.PathBusiness]; ok {
		if b, err = core.ParseBusiness(body); err != nil {
			return Snapshot{}, wordColoursRefused, ErrServedColours
		}
	}
	css, err := stylesheet(b.Colours)
	if err != nil {
		return Snapshot{}, wordColoursRefused, err
	}
	setting, chosen, err := core.SnapshotProfile(s.Bodies)
	if err != nil || (chosen && !setting.Valid()) {
		return Snapshot{}, wordProfileRefused, ErrServedProfile
	}
	records, err := core.SnapshotProcessorTerms(s.Bodies)
	if err != nil {
		return Snapshot{}, wordTermsRefused, ErrServedProcessorTerms
	}
	pin, named, err := core.SnapshotModel(s.Bodies)
	if err != nil {
		return Snapshot{}, wordModelRefused, ErrServedModel
	}
	platforms, errPlatforms := core.SnapshotOIDCClients(s.Bodies)
	provider, _, errProvider := core.SnapshotFederation(s.Bodies)
	documents, errDocuments := core.SnapshotMemberDocuments(s.Bodies)
	if err := errors.Join(errPlatforms, errProvider, errDocuments); err != nil {
		return Snapshot{}, wordSnapshotDamaged, fmt.Errorf("app: %w", err)
	}
	return Snapshot{
		RevisionID: s.RevisionID, ContentHash: s.ContentHash, PromptHash: promptHash,
		Stylesheet: css, Profile: setting, HasProfile: chosen, Pack: composed,
		Markets: markets, Limits: limits, Options: options,
		ProcessorTerms: records, Model: pin, HasModel: named,
		Platforms: platforms, Provider: provider, Documents: documents,
	}, "", nil
}
