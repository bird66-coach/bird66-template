package core

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
)

// The processor terms kind: for each model vendor, voice vendor and named processor, the
// terms the operator has recorded, and the one answer to whether it may serve members
// (AD-18; D-6a, D-12, D-14).

// KindProcessorTerms is a list of ProcessorTerms.
const KindProcessorTerms Kind = "processor_terms"

// FieldProcessorTerms is the kind's one field.
const FieldProcessorTerms = "processor_terms"

// The parts of a record, as its stored keys and as a fault names them.
const (
	PartRole         = "role"
	PartVendor       = "vendor"
	PartHost         = "host"
	PartName         = "name"
	PartTermsVersion = "terms_version"
	PartTraining     = "training"
	PartHumanAccess  = "human_access"
	PartDPA          = "dpa"
	PartRetention    = "retention"
)

// The kind's bounds; a name's is the business name's.
const (
	maxProcessorTerms = 40
	maxTermsVersion   = 120
)

// The roles a party can have.
const (
	RoleModelVendor      = "model_vendor"
	RoleVoiceVendor      = "voice_vendor"
	RoleMailRelay        = "mail_relay"
	RoleOIDCClient       = "oidc_client"
	RoleIdentityProvider = "identity_provider"
	RoleGPUHost          = "gpu_host"
)

// The answers a record can give. An empty one is not recorded. Terms that set no limit on
// who can read what the party holds have no word, so the item stays missing.
const (
	TrainingOff           = "off"
	TrainingNotApplicable = "not_applicable"

	HumanAccessNone    = "none"
	HumanAccessLimited = "limited"

	RetentionZero          = "zero"
	RetentionModifiedAbuse = "modified_abuse_monitoring"
)

// Party is a vendor or a processor as the instance reaches it: its role, its vendor name
// where the role has one, and its host, a lower-case name alone.
type Party struct {
	Role   string `json:"role"`
	Vendor string `json:"vendor"`
	Host   string `json:"host"`
}

// ProcessorTerms is one party's processor terms record. DPA is the day the data processing
// agreement came into force, YYYY-MM-DD.
type ProcessorTerms struct {
	Party
	Name         string `json:"name"`
	TermsVersion string `json:"terms_version"`
	Training     string `json:"training"`
	HumanAccess  string `json:"human_access"`
	DPA          string `json:"dpa"`
	Retention    string `json:"retention"`
}

// PartyKind is one row of the table of parties: a role, with its vendor where it has one,
// and the answers a record for it may give.
type PartyKind struct {
	Role, Vendor string
	Training     []string
	HumanAccess  []string
	Retention    []string

	// NeedsRetention marks the party that may serve members only with one of its retention
	// answers recorded (D-6a).
	NeedsRetention bool
}

var (
	trainingOffAlone = []string{TrainingOff}
	trainingAnswers  = []string{TrainingOff, TrainingNotApplicable}
	accessAnswers    = []string{HumanAccessNone, HumanAccessLimited}
)

// partyKinds is every party a record can be made for, in the order records are stored in. A
// party that receives a member's words or voice shows that training is off; one that receives
// an address, a code or an identifier may answer that the question does not apply.
var partyKinds = []PartyKind{
	{Role: RoleModelVendor, Vendor: "anthropic", Training: trainingOffAlone, HumanAccess: accessAnswers, Retention: []string{RetentionZero}},
	{Role: RoleModelVendor, Vendor: "openai", Training: trainingOffAlone, HumanAccess: accessAnswers, Retention: []string{RetentionZero, RetentionModifiedAbuse}, NeedsRetention: true},
	{Role: RoleVoiceVendor, Vendor: "elevenlabs", Training: trainingOffAlone, HumanAccess: accessAnswers, Retention: []string{RetentionZero}},
	{Role: RoleMailRelay, Training: trainingAnswers, HumanAccess: accessAnswers},
	{Role: RoleOIDCClient, Training: trainingAnswers, HumanAccess: accessAnswers},
	{Role: RoleIdentityProvider, Training: trainingAnswers, HumanAccess: accessAnswers},
	{Role: RoleGPUHost, Training: trainingOffAlone, HumanAccess: accessAnswers},
}

// PartyKinds returns the table of parties.
func PartyKinds() []PartyKind {
	out := slices.Clone(partyKinds)
	for i := range out {
		out[i].Training = slices.Clone(out[i].Training)
		out[i].HumanAccess = slices.Clone(out[i].HumanAccess)
		out[i].Retention = slices.Clone(out[i].Retention)
	}
	return out
}

// ProcessorTermsLimits is how many records there may be, and how many characters a name and
// a terms version may have.
func ProcessorTermsLimits() (records, name, termsVersion int) {
	return maxProcessorTerms, maxName, maxTermsVersion
}

// kindOf is the party's place in the table, or -1.
func kindOf(p Party) int {
	return slices.IndexFunc(partyKinds, func(k PartyKind) bool { return k.Role == p.Role && k.Vendor == p.Vendor })
}

// TermsItem is one thing a party lacks before it may serve members.
type TermsItem string

const (
	// ItemUnknownParty is a role or a vendor the table does not hold.
	ItemUnknownParty TermsItem = "unknown_party"
	// ItemHostName is a party whose host is no host name, so that no record can name it.
	ItemHostName TermsItem = "host_name"
	// ItemRecord is a party no record covers.
	ItemRecord TermsItem = "record"

	ItemTermsVersion  TermsItem = "terms_version"
	ItemTrainingOff   TermsItem = "training_off"
	ItemHumanAccess   TermsItem = "human_access"
	ItemDPA           TermsItem = "dpa"
	ItemZeroRetention TermsItem = "zero_retention"
)

// MayServeMembers says whether a party may serve members on the strength of the records, and
// when it may not, what is missing, always in one order. What is needed is read from the
// party asked about and never from its record: a record cannot excuse itself. An answer
// outside the table counts as missing, so records that got past the reader still fail closed.
func MayServeMembers(p Party, records []ProcessorTerms) (bool, []TermsItem) {
	i := kindOf(p)
	if i < 0 {
		return false, []TermsItem{ItemUnknownParty}
	}
	if !partyHost(p.Host) {
		return false, []TermsItem{ItemHostName}
	}
	r, ok := RecordFor(p, records)
	if !ok {
		return false, []TermsItem{ItemRecord}
	}
	kind := partyKinds[i]
	var missing []TermsItem
	for _, need := range []struct {
		item TermsItem
		met  bool
	}{
		{ItemTermsVersion, strings.TrimSpace(r.TermsVersion) != ""},
		{ItemTrainingOff, slices.Contains(kind.Training, r.Training)},
		{ItemHumanAccess, slices.Contains(kind.HumanAccess, r.HumanAccess)},
		{ItemDPA, isDay(r.DPA)},
		{ItemZeroRetention, !kind.NeedsRetention || slices.Contains(kind.Retention, r.Retention)},
	} {
		if !need.met {
			missing = append(missing, need.item)
		}
	}
	return len(missing) == 0, missing
}

// RecordFor is the record that speaks for a party: the same role and vendor, and a host that
// covers the party's. Of several the longest host speaks, complete or not. None speaks for a
// host that is no host name.
func RecordFor(p Party, records []ProcessorTerms) (ProcessorTerms, bool) {
	var best ProcessorTerms
	found := false
	if !partyHost(p.Host) {
		return best, false
	}
	for _, r := range records {
		if r.Role == p.Role && r.Vendor == p.Vendor && covers(r.Host, p.Host) && (!found || len(r.Host) > len(best.Host)) {
			best, found = r, true
		}
	}
	return best, found
}

// covers reports whether a record made for one host speaks for another: the same, or one
// under it. A single label covers itself alone.
func covers(made, host string) bool {
	return made == host || strings.Contains(made, ".") && strings.HasSuffix(host, "."+made)
}

// PartyHost holds a typed host to a party's form and returns it lower-cased, without one
// trailing dot.
func PartyHost(text string) (string, error) {
	if err := textShape(text, maxHost+1, false); err != nil {
		return "", err
	}
	host := strings.TrimSuffix(asciiLower(text), ".")
	if len(host) > maxHost {
		return "", FaultTooLong
	}
	if !partyHost(host) {
		return "", FaultNotAHostName
	}
	return host, nil
}

// partyHost reports whether a host is one a record can name: labels of lower-case letters,
// digits and inner hyphens, at most 253 characters, the last label not all digits. One label
// is enough, as it is for the relay the configuration names; an address in numbers is not a
// name.
func partyHost(host string) bool {
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if !hostLabel(label) {
			return false
		}
	}
	return len(host) <= maxHost && !allDigits(labels[len(labels)-1])
}

func isDay(text string) bool {
	_, err := time.Parse(time.DateOnly, text)
	return err == nil
}

// Fault holds a party to the table and to a host's form, in that order, and returns the
// first part at fault with why.
func (p Party) Fault() (part string, fault error) {
	if kindOf(p) < 0 {
		if slices.ContainsFunc(partyKinds, func(k PartyKind) bool { return k.Role == p.Role }) {
			return PartVendor, FaultNotAParty
		}
		return PartRole, FaultNotAParty
	}
	if host, err := PartyHost(p.Host); err != nil {
		return PartHost, err
	} else if host != p.Host {
		return PartHost, FaultNotAHostName
	}
	return "", nil
}

// Fault holds a record to its party, to that party's row of the table and to its bounds, in
// one order, and returns the first part at fault with why. An unfinished record has no
// fault: what it must have is a party and a name.
func (r ProcessorTerms) Fault() (part string, fault error) {
	if part, fault := r.Party.Fault(); fault != nil {
		return part, fault
	}
	kind := partyKinds[kindOf(r.Party)]
	if err := textShape(r.Name, maxName, false); err != nil {
		return PartName, err
	}
	if !strings.ContainsFunc(r.Name, func(c rune) bool { return unicode.IsLetter(c) || unicode.IsDigit(c) }) {
		return PartName, FaultNoName
	}
	if err := textShape(r.TermsVersion, maxTermsVersion, false); err != nil {
		return PartTermsVersion, err
	}
	if r.Training != "" && !slices.Contains(kind.Training, r.Training) {
		return PartTraining, FaultNotAnAnswer
	}
	if r.HumanAccess != "" && !slices.Contains(kind.HumanAccess, r.HumanAccess) {
		return PartHumanAccess, FaultNotAnAnswer
	}
	if r.DPA != "" && !isDay(r.DPA) {
		return PartDPA, FaultNotADay
	}
	if r.Retention != "" && !slices.Contains(kind.Retention, r.Retention) {
		return PartRetention, FaultNotAnAnswer
	}
	return "", nil
}

// processorTermsFile is the stored form: every record with its nine keys.
type processorTermsFile struct {
	Records []ProcessorTerms `json:"records"`
}

// processorTermsValue is a value of the kind, in stored order: by the table's rows, and then
// by host in byte order.
func processorTermsValue(value any) ([]ProcessorTerms, error) {
	given, ok := value.([]ProcessorTerms)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a list of processor terms records", ErrKindValue, value)
	}
	if len(given) == 0 || len(given) > maxProcessorTerms {
		return nil, fmt.Errorf("%w: %d processor terms records", ErrKindValue, len(given))
	}
	records := slices.Clone(given)
	for _, r := range records {
		if part, fault := r.Fault(); fault != nil {
			return nil, fmt.Errorf("%w: a processor terms record's %s: %w", ErrKindValue, part, fault)
		}
	}
	slices.SortFunc(records, func(a, b ProcessorTerms) int {
		return cmp.Or(cmp.Compare(kindOf(a.Party), kindOf(b.Party)), strings.Compare(a.Host, b.Host))
	})
	for i := 1; i < len(records); i++ {
		if records[i].Party == records[i-1].Party {
			return nil, fmt.Errorf("%w: two processor terms records for one party", ErrKindValue)
		}
	}
	return records, nil
}

// checkProcessorTerms holds the records to their form. The lexicon does not read them: their
// texts are other companies' names and the titles of their terms. So it returns an error or
// nothing, and never a finding.
func checkProcessorTerms(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := processorTermsValue(value)
	return nil, err
}

func canonicalProcessorTerms(value any) ([]byte, error) {
	records, err := processorTermsValue(value)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(processorTermsFile{Records: records})
}

// ParseProcessorTerms reads a stored file of records back. It takes the canonical bytes of a
// valid list and nothing else.
func ParseProcessorTerms(body []byte) ([]ProcessorTerms, error) {
	refused := fmt.Errorf("%w: a processor terms file that does not read", ErrKindValue)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var f processorTermsFile
	if err := dec.Decode(&f); err != nil {
		return nil, refused
	}
	again, err := canonicalProcessorTerms(f.Records)
	if err != nil || !bytes.Equal(again, body) {
		return nil, refused // a missing key, a repeated one, another order and what follows fall here
	}
	return f.Records, nil
}

func readProcessorTerms(_ ContentPath, body []byte) (any, error) { return ParseProcessorTerms(body) }

// SnapshotProcessorTerms is a snapshot's records: none when it holds no such file. A file
// that does not read is an error, and never "none".
func SnapshotProcessorTerms(files map[string][]byte) ([]ProcessorTerms, error) {
	body, ok := files[PathProcessorTerms]
	if !ok {
		return nil, nil
	}
	return ParseProcessorTerms(body)
}
