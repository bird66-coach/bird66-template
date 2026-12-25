package app

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"mentor.example/server/core"
	"mentor.example/server/storage/console"
)

// Role is one semantic role of the theme: its name, the ground it is seen on, and the
// default theme's value for it.
type Role struct{ Name, Ground, Value string }

// Limits is what an image slot takes: the bytes of a file and the pixels of a side.
type Limits struct{ Bytes, Side int }

// Business is what the Business tab shows: the head draft's values, and what its form needs
// to know to change them. RevisionID is empty while nothing is stored.
type Business struct {
	RevisionID      string
	Name            string
	Tagline         string
	Domain          string
	IntendedPurpose string
	Colours         map[string]string // the roles the operator has set; never nil
	Logo            bool
	Backdrop        bool
	Profile         string // the stored name, empty while none is chosen
	CoursePosition  string // "hidden" or "shown" under wellbeing, and empty otherwise
	Defaults        []Role
	LogoLimits      Limits
	BackdropLimits  Limits
	Documents       MemberDocuments
}

// MemberDocuments is what the tab shows of the three texts a member reads: the head draft's,
// each empty while none is stored, the scaffold's drafts, which no member sees, and the
// versions the draft's would be recorded with. The notice has none here: the instance writes a
// part of it.
type MemberDocuments struct {
	Terms, PrivacyNotice, Suitability                      string
	TermsDefault, PrivacyNoticeDefault, SuitabilityDefault string
	TermsVersion, SuitabilityVersion                       string // empty while there is no such text
}

func memberDocuments(stored core.MemberDocuments) MemberDocuments {
	drafts := core.DraftDocuments()
	d := MemberDocuments{
		Terms: stored.Terms, PrivacyNotice: stored.PrivacyNotice, Suitability: stored.Suitability,
		TermsDefault: drafts.Terms, PrivacyNoticeDefault: drafts.PrivacyNotice, SuitabilityDefault: drafts.Suitability,
	}
	if stored.Terms != "" {
		d.TermsVersion = core.TermsVersion(stored.Purpose, stored.Terms)
	}
	if stored.Suitability != "" {
		d.SuitabilityVersion = core.SuitabilityVersion(stored.Suitability)
	}
	return d
}

// Business reads the head draft.
func (w *Writer) Business(ctx context.Context) (Business, error) {
	head, v, err := w.head(ctx)
	if err != nil {
		return Business{}, err
	}
	b := Business{
		RevisionID: head.RevisionID,
		Name:       v.business.Name, Tagline: v.business.Tagline, Domain: v.business.Domain,
		IntendedPurpose: v.purpose,
		Colours:         map[string]string{},
		Logo:            holds(head, core.SlotLogo), Backdrop: holds(head, core.SlotBackdrop),
		Profile: string(v.setting.Profile), CoursePosition: string(v.setting.CoursePosition),
		LogoLimits: limits(core.SlotLogo), BackdropLimits: limits(core.SlotBackdrop),
		Documents: memberDocuments(v.forMembers),
	}
	maps.Copy(b.Colours, v.business.Colours)
	for _, r := range core.ThemeRoles() {
		b.Defaults = append(b.Defaults, Role{Name: r.Name, Ground: string(r.Ground), Value: r.Value})
	}
	return b, nil
}

func holds(head console.Head, slot string) bool {
	for _, p := range core.ImagePaths(slot) {
		if slices.ContainsFunc(head.Files, func(f core.SnapshotFile) bool { return f.Path == p.Path }) {
			return true
		}
	}
	return false
}

func limits(slot string) Limits {
	l, _ := core.LimitsOf(slot)
	return Limits{Bytes: l.Bytes, Side: l.Side}
}

// Image returns the head draft's image in a slot, as stored, with the type it is served
// with. An empty type is no image: the slot is empty, or there is no such slot.
func (w *Writer) Image(ctx context.Context, slot string) (contentType string, body []byte, err error) {
	var paths []string
	types := map[string]string{}
	for _, p := range core.ImagePaths(slot) {
		paths = append(paths, p.Path)
		types[p.Path] = p.Type
	}
	if len(paths) == 0 {
		return "", nil, nil
	}
	path, body, err := w.store.HeadFile(ctx, paths)
	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrStore, err)
	}
	return types[path], body, nil
}

// DraftStylesheet is the head draft's colours as the stylesheet the console links: the
// operator sees the override before any member does.
func (w *Writer) DraftStylesheet(ctx context.Context) (string, error) {
	_, v, err := w.head(ctx)
	if err != nil {
		return "", err
	}
	css, err := core.ThemeCSS(v.business.Colours)
	if err != nil {
		return "", failed("stored colours")
	}
	return css, nil
}
