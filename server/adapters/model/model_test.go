package model

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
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
	got, err := a.Stream(context.Background(), core.ModelRequest{Conversation: []core.Exchange{{Member: true, Text: "assembled prompt"}}}, collect.emit)
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if got.Text != "a plain reply." {
		t.Fatalf("text = %q, want the vendor's reply", got.Text)
	}
	if got.Model != testModel {
		t.Fatalf("model = %q, want the configured default model %q", got.Model, testModel)
	}
	if len(collect.chunks) != 1 || collect.chunks[0].Text != "a plain reply." {
		t.Fatalf("emit received %v, want the whole reply once", collect.chunks)
	}
}

func TestANilEmitIsAccepted(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, err := a.Stream(context.Background(), core.ModelRequest{Conversation: []core.Exchange{{Member: true, Text: "x"}}}, nil)
	if err != nil {
		t.Fatalf("Stream with a nil emit: %v", err)
	}
	if got.Text != "a plain reply." {
		t.Fatalf("text = %q, want the vendor's reply", got.Text)
	}
}

func TestAnEmitErrorIsReturned(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	stop := errors.New("the listener has gone")
	_, err = a.Stream(context.Background(), core.ModelRequest{Conversation: []core.Exchange{{Member: true, Text: "x"}}},
		func(core.ModelChunk) error { return stop })
	if !errors.Is(err, stop) {
		t.Fatalf("emit's error was not returned; got %v", err)
	}
}

// TestFableFiveRefusedAtTheAdapter is the per-call refusal. The configuration package
// refuses the model at load; this refuses it at the call. Neither is removed on the
// grounds that the other exists.
func TestFableFiveRefusedAtTheAdapter(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = a.Stream(context.Background(), core.ModelRequest{Model: "claude-fable-5", Conversation: []core.Exchange{{Member: true, Text: "x"}}}, nil)
	if !errors.Is(err, ErrForbiddenModel) {
		t.Fatalf("the forbidden model must be refused at the adapter; got %v", err)
	}
}

// TestAForbiddenDefaultModelIsRefusedAtConstruction is the refusal at New.
func TestAForbiddenDefaultModelIsRefusedAtConstruction(t *testing.T) {
	cfg := testConfig(t)
	cfg.DefaultModel = "claude-fable-5"
	if _, err := New(cfg); !errors.Is(err, ErrForbiddenModel) {
		t.Fatalf("a forbidden default model must be refused at construction; got %v", err)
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

// TestStreamHonoursCancellation: when the member leaves, the outbound call returns rather
// than continuing to hold a stream open.
func TestStreamHonoursCancellation(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.Stream(ctx, core.ModelRequest{Conversation: []core.Exchange{{Member: true, Text: "x"}}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled context must stop the model call; got %v", err)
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

// TestFableFiveRefusedAtTheAdapterUnderADatedIdentifier: the refusal holds under every
// identifier that names the model.
func TestFableFiveRefusedAtTheAdapterUnderADatedIdentifier(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("new: %v", err)
	}
	for _, model := range []string{"claude-fable-5-20260901", "Claude-Fable-5-Preview", "anthropic/claude-fable-5"} {
		if _, err := a.Stream(context.Background(), core.ModelRequest{Model: model, Conversation: []core.Exchange{{Member: true, Text: "x"}}}, nil); !errors.Is(err, ErrForbiddenModel) {
			t.Fatalf("adapter accepted %q; got err=%v", model, err)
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

// Effort and thinking are core's words; the adapter renders them in the vendor's.
func TestEffortAndThinkingAreMappedToTheVendorsWords(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	for _, tc := range []struct {
		effort       core.Effort
		thinking     core.Thinking
		wantEffort   any
		wantThinking any
	}{
		{core.EffortLow, core.ThinkingAdaptive, "low", "adaptive"},
		{core.EffortMedium, core.ThinkingOff, "medium", "disabled"},
		{core.EffortHigh, "", "high", nil},
		{"", "", nil, nil},
	} {
		if _, err := a.Stream(context.Background(), core.ModelRequest{
			Conversation: []core.Exchange{{Member: true, Text: "x"}}, MaxTokens: 16,
			Effort: tc.effort, Thinking: tc.thinking,
		}, nil); err != nil {
			t.Fatalf("Stream: %v", err)
		}
		body := v.lastRequest(t)
		var gotEffort, gotThinking any
		if oc, ok := body["output_config"].(map[string]any); ok {
			gotEffort = oc["effort"]
		}
		if th, ok := body["thinking"].(map[string]any); ok {
			gotThinking = th["type"]
		}
		if gotEffort != tc.wantEffort || gotThinking != tc.wantThinking {
			t.Errorf("effort %q thinking %q: wire carried effort %v thinking %v", tc.effort, tc.thinking, gotEffort, gotThinking)
		}
	}
}

func TestAnUnknownEffortIsRefused(t *testing.T) {
	var calls atomic.Int32
	v := newVendorFunc(t, func(w http.ResponseWriter, _ map[string]any) {
		calls.Add(1)
		writeMessage(w, "a plain reply.", "end_turn")
	})
	a, err := New(v.config())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = a.Stream(context.Background(), core.ModelRequest{Conversation: []core.Exchange{{Member: true, Text: "x"}}, Effort: "max"}, nil)
	if !errors.Is(err, ErrUnknownEffort) {
		t.Fatalf("an effort outside core's three must be refused; got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatal("the vendor was called with an effort the adapter refuses")
	}
}

func TestCapabilitiesReportsAllThree(t *testing.T) {
	a, err := New(testConfig(t))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	caps := a.Capabilities()
	for _, c := range []core.ModelCapability{core.CapabilityCaching, core.CapabilityEffort, core.CapabilityThinking} {
		if !caps.Has(c) {
			t.Errorf("the model adapter does not report %q", c)
		}
	}
}
