package app

import (
	"context"
	"slices"
	"time"

	"mentor.example/server/core"
)

// The processor terms as they are saved, one record at a time, and what the Vendors and
// processors tab reads (AD-18; FR-9, FR-57).

// ProcessorChange is one party and its record, which replaces the one it has or is added. A
// nil Record removes the party's.
type ProcessorChange struct {
	Role, Vendor, Host string
	Record             *ProcessorRecord
}

// ProcessorRecord is what the operator recorded of a party's terms. An empty value is not
// recorded, but for the name, which every record has.
type ProcessorRecord struct {
	Name         string
	TermsVersion string
	Training     string
	HumanAccess  string
	DPA          string
	Retention    string
}

// party is the change's party with its host in the stored form, or as it was typed when it
// has none: the party's own check then names it.
func (c ProcessorChange) party() core.Party {
	p := core.Party{Role: c.Role, Vendor: c.Vendor, Host: c.Host}
	if host, err := core.PartyHost(c.Host); err == nil {
		p.Host = host
	}
	return p
}

// earliestZone is the time zone a day begins in first, UTC+14.
const earliestZone = 14 * time.Hour

func processorShape(c Change, d desk) (func(*values), error) {
	party := c.Processor.party()
	given := c.Processor.Record
	if given == nil {
		if part, fault := party.Fault(); fault != nil {
			return nil, invalidPart(part, fault)
		}
		return func(v *values) { v.records = without(v.records, party) }, nil
	}
	record := core.ProcessorTerms{
		Party: party, Name: given.Name, TermsVersion: given.TermsVersion, Training: given.Training,
		HumanAccess: given.HumanAccess, DPA: given.DPA, Retention: given.Retention,
	}
	part, fault := record.Fault()
	// A day still to come is told before a fault in the retention, which stands after it. It
	// is read here alone: core has no clock, and a stored day only grows older. Two days in
	// this form compare as texts.
	if (fault == nil || part == core.PartRetention) && record.DPA > d.now.UTC().Add(earliestZone).Format(time.DateOnly) {
		return nil, &Invalid{Field: core.PartDPA, Reason: reasonDayInFuture}
	}
	if fault != nil {
		return nil, invalidPart(part, fault)
	}
	return func(v *values) { v.records = append(without(v.records, party), record) }, nil
}

func invalidPart(part string, fault error) error {
	if f, ok := fault.(core.ShapeFault); ok {
		return &Invalid{Field: part, Reason: string(f)}
	}
	return fault
}

func processorTexts(c Change) []part {
	r := c.Processor.Record
	if r == nil {
		return nil
	}
	return []part{{field: core.PartName, text: r.Name}, {field: core.PartTermsVersion, text: r.TermsVersion}}
}

// tooManyRecords bars one party more than there is room for. A record that replaces another
// takes no room.
func tooManyRecords(v values, c Change) string {
	most, _, _ := core.ProcessorTermsLimits()
	if c.Processor.Record != nil && len(without(v.records, c.Processor.party())) >= most {
		return reasonTooManyRecords
	}
	return ""
}

// without is the records but for one party's, in a slice of its own.
func without(records []core.ProcessorTerms, party core.Party) []core.ProcessorTerms {
	return slices.DeleteFunc(slices.Clone(records), func(r core.ProcessorTerms) bool { return r.Party == party })
}

// The three labels of a party. Only a model vendor can do anything without serving members:
// it can be judged on made-up conversations.
const (
	labelMayServe     = "may_serve"
	labelMayNotServe  = "may_not_serve"
	labelFixturesOnly = "fixtures_only"
)

// Standing is whether a party may serve members, and what is missing when it may not.
type Standing struct {
	MayServe bool
	Missing  []string // never nil
}

// ProcessorParty is one party as the tab shows it. Record is the draft's record that speaks
// for it, or nil, and RecordHost the host that record was made for. Draft is what the draft
// would let it do, Served what the served snapshot does, and Label follows Served.
type ProcessorParty struct {
	Role, Vendor, Host string
	InUse              bool
	Record             *ProcessorRecord
	RecordHost         string
	Draft, Served      Standing
	Label              string
}

// ProcessorOption is one kind of party a record can be made for, and the answers it takes.
type ProcessorOption struct {
	Role, Vendor                     string
	Training, HumanAccess, Retention []string // never nil
	NeedsRetention                   bool
}

// ProcessorLimits is how many records there may be, and the characters of two of their texts.
type ProcessorLimits struct{ Records, Name, TermsVersion int }

// Processors is what the Vendors and processors tab shows: the parties in use, and then
// every record of the head draft that speaks for none of them.
type Processors struct {
	RevisionID string
	Parties    []ProcessorParty
	Options    []ProcessorOption
	Limits     ProcessorLimits
}

// Processors reads the head draft's records beside what is served. inUse is the parties this
// instance is configured to reach. The platforms and the identity provider are in use too, of
// the draft and of what is served: their terms can then be recorded in the draft that
// registers them, and stay asked for until they are served no more.
func (w *Writer) Processors(ctx context.Context, inUse []core.Party, served *Served) (Processors, error) {
	head, v, err := w.head(ctx)
	if err != nil {
		return Processors{}, err
	}
	out := Processors{RevisionID: head.RevisionID}
	shown := map[core.Party]bool{}
	servedProvider, _ := served.Provider()
	inUse = slices.Concat(inUse, hostParties(v.platforms, v.provider), hostParties(served.Platforms(), servedProvider))
	for i, p := range inUse {
		if slices.Contains(inUse[:i], p) {
			continue
		}
		row := partyRow(p, v.records, served)
		row.InUse = true
		out.Parties = append(out.Parties, row)
		if r, ok := core.RecordFor(p, v.records); ok {
			shown[r.Party] = true
		}
	}
	for _, r := range v.records {
		if !shown[r.Party] {
			out.Parties = append(out.Parties, partyRow(r.Party, v.records, served))
		}
	}
	for _, k := range core.PartyKinds() {
		out.Options = append(out.Options, ProcessorOption{
			Role: k.Role, Vendor: k.Vendor, Training: listed(k.Training), HumanAccess: listed(k.HumanAccess),
			Retention: listed(k.Retention), NeedsRetention: k.NeedsRetention,
		})
	}
	out.Limits.Records, out.Limits.Name, out.Limits.TermsVersion = core.ProcessorTermsLimits()
	return out, nil
}

func partyRow(p core.Party, records []core.ProcessorTerms, served *Served) ProcessorParty {
	row := ProcessorParty{
		Role: p.Role, Vendor: p.Vendor, Host: p.Host,
		Draft:  standing(core.MayServeMembers(p, records)),
		Served: standing(served.MayServe(p)),
	}
	if r, ok := core.RecordFor(p, records); ok {
		row.RecordHost = r.Host
		row.Record = &ProcessorRecord{
			Name: r.Name, TermsVersion: r.TermsVersion, Training: r.Training,
			HumanAccess: r.HumanAccess, DPA: r.DPA, Retention: r.Retention,
		}
	}
	switch {
	case row.Served.MayServe:
		row.Label = labelMayServe
	case p.Role == core.RoleModelVendor:
		row.Label = labelFixturesOnly
	default:
		row.Label = labelMayNotServe
	}
	return row
}

func standing(may bool, missing []core.TermsItem) Standing {
	s := Standing{MayServe: may, Missing: []string{}}
	for _, item := range missing {
		s.Missing = append(s.Missing, string(item))
	}
	return s
}

func listed(words []string) []string { return append([]string{}, words...) }
