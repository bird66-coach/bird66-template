package core

import "testing"

func TestModelCapabilitiesHas(t *testing.T) {
	set := ModelCapabilities{CapabilityCaching, CapabilityThinking}
	if !set.Has(CapabilityCaching) || !set.Has(CapabilityThinking) {
		t.Fatal("a reported capability was not found")
	}
	if set.Has(CapabilityEffort) {
		t.Fatal("an unreported capability was found")
	}
	if (ModelCapabilities{}).Has(CapabilityCaching) {
		t.Fatal("the empty set reported a capability")
	}
}
