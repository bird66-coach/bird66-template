package model

import (
	"context"
	"errors"
	"testing"

	"mentor.example/server/core"
)

// collector is an emit that keeps what it is handed.
type collector struct{ chunks []core.ModelChunk }

func (c *collector) emit(chunk core.ModelChunk) error {
	c.chunks = append(c.chunks, chunk)
	return nil
}

// testConfig points the real client at a vendor of our own (see anthropic_test.go). There
// is no in-adapter stub: a stub reachable from configuration is a stub that can reach
// production, and these tests are worth more when they drive the code that talks to the
// vendor.
func testConfig(t *testing.T) Config {
	t.Helper()
	return newVendor(t, "a plain reply.").config()
}

func TestAdapterStreamsThroughOneSignature(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var collect collector
	got, err := a.Stream(context.Background(), asking(), collect.emit)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if got.Text != "a plain reply." {
		t.Fatalf("text = %q, want the vendor's reply", got.Text)
	}
	if got.Model != testModel {
		t.Fatalf("model = %q, want the one asked for, %q", got.Model, testModel)
	}
	if len(collect.chunks) != 1 || collect.chunks[0].Text != "a plain reply." {
		t.Fatalf("emit received %v, want the reply's one piece", collect.chunks)
	}
}

func TestANilEmitIsAccepted(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, err := a.Stream(context.Background(), asking(), nil)
	if err != nil {
		t.Fatalf("Stream with a nil emit: %v", err)
	}
	if got.Text != "a plain reply." {
		t.Fatalf("text = %q, want the vendor's reply", got.Text)
	}
}

// A vendor name is read as validation reads it, so one that passes validation is one the
// adapter can construct.
func TestAVendorNameIsReadAsValidationReadsIt(t *testing.T) {
	cfg := testConfig(t)
	cfg.Vendor = " Anthropic "
	if _, err := New(cfg); err != nil {
		t.Fatalf("a vendor name that passes validation must construct; got %v", err)
	}
}

// TestVendorSelectionIsConfiguration: the vendor is chosen by a configuration value, and
// an unknown one fails at construction rather than requiring an edit elsewhere.
func TestVendorSelectionIsConfiguration(t *testing.T) {
	cfg := testConfig(t)
	cfg.Vendor = "a-vendor-with-no-client-yet"
	_, err := New(cfg)
	if !errors.Is(err, ErrUnsupportedVendor) {
		t.Fatalf("vendor selection must be driven by configuration; got %v", err)
	}
}

// TestRequestCarriesNoMemberIdentity asserts structurally that the type which crosses to
// the vendor has no member field to populate.
func TestRequestCarriesNoMemberIdentity(t *testing.T) {
	forbidden := []string{"Member", "MemberID", "UserID", "Email", "Name", "AccountID"}
	fields := map[string]bool{}
	for _, f := range structFields(core.ModelRequest{}) {
		fields[f] = true
	}
	for _, f := range forbidden {
		if fields[f] {
			t.Fatalf("core.ModelRequest has a %q field; no member name or identifier may ever leave for the vendor", f)
		}
	}
}

// TestTheModelCallHasNoToolCapability: the types that cross to and from the vendor have
// no field to put a tool in, so the absence holds by construction rather than by review.
// A generative tool that searches more than one website or database is a search service
// under the UK Online Safety Act. The wire-body half is TestNoToolsEverReachTheVendor.
func TestTheModelCallHasNoToolCapability(t *testing.T) {
	forbidden := map[string]string{
		"Tools":         "tool definitions",
		"Tool":          "a tool definition",
		"ToolChoice":    "tool selection",
		"ToolUse":       "tool invocation",
		"Functions":     "callable functions",
		"WebSearch":     "web search",
		"Search":        "a search capability",
		"Browse":        "browsing",
		"Browsing":      "browsing",
		"Retrieval":     "retrieval over an external source",
		"Connectors":    "vendor connectors",
		"MCPServers":    "external tool servers",
		"ServerToolUse": "vendor-hosted tools",
	}
	for what, value := range map[string]any{"core.ModelRequest": core.ModelRequest{}, "core.ModelResponse": core.ModelResponse{}} {
		for _, f := range structFields(value) {
			if why, bad := forbidden[f]; bad {
				t.Fatalf("%s has a %q field (%s); the model call enables no tools of any kind", what, f, why)
			}
		}
	}
}
