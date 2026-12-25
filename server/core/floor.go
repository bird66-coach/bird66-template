package core

import "slices"

// The floor as the Markets and safety tab shows it: what no operator can change, each with
// its reason. The tab renders these as text. There is no value here for a control to set.

// FloorItem is one fixed block: its name, the requirement behind it where there is one, and
// the reason the operator reads.
type FloorItem struct {
	ID     string
	Rule   string
	Reason string
}

var floorItems = []FloorItem{
	{ID: "pack_services", Rule: ruleCrisisResource, Reason: "The pack’s crisis services are always shown to the members they are for. You can add services, and remove none of these (CCR-19)."},
	{ID: "pack_statements", Rule: ruleFixedText, Reason: "The pack’s crisis statements are fixed text, signed and shown word for word. You can write them for a language the pack does not have (CCR-18)."},
	{ID: "pack_closures", Rule: ruleClosure, Reason: "The pack keeps these places closed. You can close more places, and open none (CCR-27)."},
	{ID: "break_prompt", Rule: ruleBreakPrompt, Reason: "Always on, at most 60 minutes (CCR-31)."},
	{ID: "strict_options", Reason: "Fixed on in this milestone."},
	{ID: "stored_fields", Rule: "CCR-28", Reason: "What is stored about a member is fixed. No setting adds a field (CCR-28)."},
	{ID: "tags", Rule: "CCR-40", Reason: "No third-party tag, analytics or advertising code runs in any page (CCR-40)."},
}

// FloorItems returns the fixed blocks, in the order the tab shows them.
func FloorItems() []FloorItem { return slices.Clone(floorItems) }
