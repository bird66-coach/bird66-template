package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// The models this software accepts, and the model a revision names (FR-9; CCR-46; Story 5.3).
//
// A model is pinned to an identifier that names one model version. A shape cannot tell such
// an identifier from one that moves, so the accepted ones are a list, read from the vendors'
// own pages by a person. It is asked at a save, over a snapshot in CI, and by the adapter
// before a call. A new model joins it with a release.

// ModelRow is one model this software accepts.
type ModelRow struct {
	Vendor       string
	Model        string // the identifier, exactly as it is sent
	Capabilities ModelCapabilities
	Window       int // the context, in tokens
	Price        ModelPrice

	// Fuller is the identifier the vendor has since published in this one's place, empty for
	// a row that conforms. A row that has one is refused at a save and still read and served.
	Fuller string
}

// ModelPrice is a model's prices, in US cents for a million tokens.
type ModelPrice struct{ Input, CacheWrite, CacheRead, Output int }

// models is the list, as the vendor's pages gave it on 25 December 2026: the overview of
// models, the page on identifiers and versions, and the pages on prices, thinking and effort.
// A cache write is the five-minute one. A row is never removed: a stored revision that names
// it must go on reading.
var models = []ModelRow{
	{
		Vendor: "anthropic", Model: "claude-opus-5-5", Window: 1_000_000,
		Capabilities: ModelCapabilities{CapabilityCaching, CapabilityEffort, CapabilityThinking},
		Price:        ModelPrice{Input: 400, CacheWrite: 500, CacheRead: 20, Output: 2000},
	},
	{
		Vendor: "anthropic", Model: "claude-sonnet-5-5", Window: 1_000_000,
		Capabilities: ModelCapabilities{CapabilityCaching, CapabilityEffort, CapabilityThinking},
		Price:        ModelPrice{Input: 200, CacheWrite: 250, CacheRead: 10, Output: 1000},
	},
	{
		Vendor: "anthropic", Model: "claude-haiku-4-5-20251001", Window: 200_000,
		Capabilities: ModelCapabilities{CapabilityCaching, CapabilityThinkingOff},
		Price:        ModelPrice{Input: 100, CacheWrite: 125, CacheRead: 10, Output: 500},
	},
}

// modelAliases is the names a vendor resolves to another identifier, each with that one.
var modelAliases = []struct{ vendor, alias, fuller string }{
	{"anthropic", "claude-haiku-4-5", "claude-haiku-4-5-20251001"},
}

// retentionFragments mark the models that need 30 days' retention, which an instance may not
// use: every model call requires zero data retention. They are matched as substrings, since
// the rule is about the model and not about one spelling of its name.
var retentionFragments = []string{"fable-", "mythos-", "opus-5-6"}

// DefaultCoachModel is the model of a revision whose operator has chosen none (FR-9).
const DefaultCoachModel = "claude-opus-5-5"

// DefaultModelPin is DefaultCoachModel with its vendor, as a revision stores it.
func DefaultModelPin() ModelPin { return ModelPin{Model: DefaultCoachModel, Vendor: "anthropic"} }

// Models returns the list.
func Models() []ModelRow {
	out := slices.Clone(models)
	for i := range out {
		out[i].Capabilities = slices.Clone(out[i].Capabilities)
	}
	return out
}

// LookupModel is the row of a vendor's identifier, by the exact string, and whether there is
// one. A row that has a fuller form is found: what is stored goes on being served.
func LookupModel(vendor, model string) (ModelRow, bool) {
	for _, r := range Models() {
		if r.Vendor == vendor && r.Model == model {
			return r, true
		}
	}
	return ModelRow{}, false
}

// The faults of an identifier that may not be chosen.
const (
	FaultModelRetention ShapeFault = "model_retention" // it needs 30 days' retention
	FaultModelAlias     ShapeFault = "model_alias"     // the vendor has a fuller form of it
	FaultModelMoving    ShapeFault = "model_moving"    // the vendor points it at newer models
	FaultModelUnknown   ShapeFault = "model_unknown"   // no row holds it
)

// CheckModelPin says why an identifier may not be chosen for a vendor, or nothing. Case and
// outer spaces are ignored in choosing the reason, and only a row's exact string passes.
func CheckModelPin(vendor, model string) ShapeFault {
	read := strings.ToLower(strings.TrimSpace(model))
	if slices.ContainsFunc(retentionFragments, func(f string) bool { return strings.Contains(read, f) }) {
		return FaultModelRetention
	}
	for _, a := range modelAliases {
		if a.vendor == vendor && a.alias == read {
			return FaultModelAlias
		}
	}
	if strings.HasSuffix(read, "-latest") {
		return FaultModelMoving
	}
	row, ok := LookupModel(vendor, model)
	switch {
	case !ok:
		return FaultModelUnknown
	case row.Fuller != "":
		return FaultModelAlias
	}
	return ""
}

// FullerModel is the identifier to use in the place of one the vendor resolves to it, or has
// replaced with it, and empty for any other.
func FullerModel(vendor, model string) string {
	for _, a := range modelAliases {
		if a.vendor == vendor && a.alias == model {
			return a.fuller
		}
	}
	row, _ := LookupModel(vendor, model)
	return row.Fuller
}

// Cost is what a call cost, in millionths of a US dollar, rounded up. The vendor does not
// bill some refusals made before any text, so for those it can be a little high.
func (r ModelRow) Cost(u ModelUsage) int64 {
	// A cent for a million tokens is a hundredth of a millionth of a dollar for one.
	hundredths := int64(u.Uncached)*int64(r.Price.Input) + int64(u.CacheWrite)*int64(r.Price.CacheWrite) +
		int64(u.Cached)*int64(r.Price.CacheRead) + int64(u.Output)*int64(r.Price.Output)
	return (hundredths + 99) / 100
}

// KindModel is a ModelPin.
const KindModel Kind = "model"

// FieldModel is the kind's one field.
const FieldModel = "model"

// ModelPin is the model a revision names: a vendor and its identifier. The zero value is no
// model named, and is not stored.
type ModelPin struct {
	Model  string `json:"model"`
	Vendor string `json:"vendor"`
}

// modelValue is a value of the kind: a pin the list holds. A row with a fuller form is one,
// since a stored revision goes on reading; the save refuses it before it gets here.
func modelValue(value any) (ModelPin, error) {
	pin, ok := value.(ModelPin)
	if !ok {
		return ModelPin{}, fmt.Errorf("%w: %T is not a model pin", ErrKindValue, value)
	}
	if _, ok := LookupModel(pin.Vendor, pin.Model); !ok {
		return ModelPin{}, fmt.Errorf("%w: a model that is not on the list", ErrKindValue)
	}
	return pin, nil
}

// checkModel holds the pin to the list. There is no text in it for the lexicon to read, so
// it returns an error or nothing, and never a finding.
func checkModel(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	_, err := modelValue(value)
	return nil, err
}

func canonicalModel(value any) ([]byte, error) {
	pin, err := modelValue(value)
	if err != nil {
		return nil, err
	}
	return canonicalJSON(pin)
}

// ParseModelPin reads a stored model file back. It takes the canonical bytes of a pin on the
// list and nothing else.
func ParseModelPin(body []byte) (ModelPin, error) {
	refused := fmt.Errorf("%w: a model file that does not read", ErrKindValue)
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var pin ModelPin
	if err := dec.Decode(&pin); err != nil {
		return ModelPin{}, refused
	}
	again, err := canonicalModel(pin)
	if err != nil || !bytes.Equal(again, body) {
		return ModelPin{}, refused
	}
	return pin, nil
}

func readModel(_ ContentPath, body []byte) (any, error) { return ParseModelPin(body) }

// SnapshotModel is the model a snapshot names, and whether it names one: a revision stored
// before Story 5.3 does not. A file that does not read is an error, and never "none".
func SnapshotModel(files map[string][]byte) (ModelPin, bool, error) {
	body, ok := files[PathModel]
	if !ok {
		return ModelPin{}, false, nil
	}
	pin, err := ParseModelPin(body)
	return pin, err == nil, err
}
