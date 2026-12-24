package core

import "time"

// The types the three ports use. A port's signature uses only these, the predeclared
// types and context.Context, so no vendor's shape reaches past an adapter.

// ModelRequest is one model call: the assembled prompt and nothing about the member.
type ModelRequest struct {
	Model        string     // the pinned identifier
	System       []Block    // in the caller's order
	Conversation []Exchange // oldest first
	MaxTokens    int
	Effort       Effort // ignored for a model that does not report CapabilityEffort

	// Thinking is set per request, not per adapter. One adapter serves calls to models
	// that accept different reasoning settings, and a refused classifier call ends the
	// turn with nothing said. The caller states what it wants and the adapter renders it.
	// ThinkingAdaptive is ignored for a model that does not report CapabilityThinking.
	// ThinkingOff is refused for one that does not report CapabilityThinkingOff: left out in
	// silence, the model would think, and be slow, unseen.
	Thinking Thinking
}

// ModelChunk is one piece of a reply as it arrives.
type ModelChunk struct{ Text string }

// ModelResponse is what one model call returns.
type ModelResponse struct {
	Text       string    // the whole reply; empty when the vendor refused
	Model      string    // the identifier that answered
	Stop       ModelStop // how the reply ended; empty beside an error
	CostMicros int64     // what the call cost, in millionths of a US dollar
	Usage      ModelUsage

	Truncated bool // goes when the adapter answers Stop
}

// ModelStop is how a reply ended.
type ModelStop string

const (
	StopEnd     ModelStop = "end"     // the model had finished
	StopLength  ModelStop = "length"  // the call's own bound was reached
	StopContext ModelStop = "context" // the model's context was full
	StopRefused ModelStop = "refused" // the vendor declined, and the reply is not to be used
)

// ModelUsage is one call's token cost, as four separate figures that are never summed.
type ModelUsage struct{ Cached, Uncached, CacheWrite, Output int }

// Effort is how much reasoning a call asks for, in the core's own words.
type Effort string

const (
	EffortLow    Effort = "low"
	EffortMedium Effort = "medium"
	EffortHigh   Effort = "high"
)

// Thinking is the reasoning mode a call asks for, in the core's own words.
type Thinking string

const (
	ThinkingAdaptive Thinking = "adaptive"
	ThinkingOff      Thinking = "off"
)

// ModelCapability is one thing a model may support.
type ModelCapability string

const (
	CapabilityCaching  ModelCapability = "caching"
	CapabilityEffort   ModelCapability = "effort"
	CapabilityThinking ModelCapability = "thinking" // the model takes ThinkingAdaptive

	// CapabilityThinkingOff is a model that takes ThinkingOff. Some always think.
	CapabilityThinkingOff ModelCapability = "thinking_off"
)

// ModelCapabilities is the set reported for one model.
type ModelCapabilities []ModelCapability

// Has reports whether c is in the set.
func (s ModelCapabilities) Has(c ModelCapability) bool {
	for _, v := range s {
		if v == c {
			return true
		}
	}
	return false
}

// SpeakCapability is one thing a voice implementation's speak direction may support.
type SpeakCapability string

// ListenCapability is one thing a voice implementation's listen direction may support.
type ListenCapability string

// SpeakCapabilities is the speak direction's set.
type SpeakCapabilities []SpeakCapability

// ListenCapabilities is the listen direction's set.
type ListenCapabilities []ListenCapability

// VoiceCapabilities is the voice seam's two capability sets (D-9).
type VoiceCapabilities struct {
	Speak  SpeakCapabilities
	Listen ListenCapabilities
}

// Pack is the verified supplier pack. The loader fills it after every signature has
// verified; CheckPack holds its tables to core's own sets.
type Pack struct {
	Version    string
	Hash       string // SHA-256 of manifest.json, lowercase hex
	IssuedAt   time.Time
	Draft      bool
	Classifier string // the routing policy's classifier role
	Resources  []CrisisEntry
	Register   []Jurisdiction
	Lexicon    []LexiconList
	Routing    []RoutingRule
	Statements []PackStatement
}

// CrisisEntry is one row of the crisis resource table, keyed by country, language and age
// band. Country "ZZ" is the country-unknown row.
type CrisisEntry struct {
	Country   string
	Language  string
	AgeBands  []string
	Resources []CrisisResource
}

// CrisisResource is one service a crisis entry lists. An unused contact is "".
type CrisisResource struct {
	Name       string
	Phone      string
	Text       string
	URL        string
	Hours      string
	VerifiedOn time.Time // UTC midnight of the day the service's own page was read
	Operator   bool      // added by an operator overlay; a verified pack never sets it
}

// Jurisdiction is one row of the jurisdiction register.
type Jurisdiction struct {
	Code       string
	Decision   string
	Profiles   []string
	Conditions string
	Provisions []Provision
	Operator   bool // added by an operator overlay; a verified pack never sets it
}

// Provision is the law a register row rests on.
type Provision struct {
	Citation   string
	VerifiedOn time.Time
}

// LexiconList is one of the pack's lexicon lists. Rule is "" where no requirement names it.
// OperatorOption marks an approval list whose words an operator may permit in the operator's
// own copy; NewLexicon refuses it on any other list.
type LexiconList struct {
	ID             string
	Rule           string
	OperatorOption bool
	Terms          []LexiconTerm
}

// LexiconTerm is one term, in the case it was written in.
type LexiconTerm struct {
	Term            string
	Profiles        []string
	ClaimPhraseOnly bool
}

// RoutingRule says whether a route calls a model, and which role's: "none", "coach" or
// "escalation". The statement a route serves is StatementFor's, never the pack's.
type RoutingRule struct {
	Route Route
	Model string
}

// PackStatement is one signed crisis statement. KeyID and Signature are kept so they can
// be sent on to a client that verifies the statement itself.
type PackStatement struct {
	ID        Statement
	Locale    string
	Revision  int
	Text      string
	KeyID     string
	Signature string
	Operator  bool // added by an operator overlay; a verified pack never sets it
}
