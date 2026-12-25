package model

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mentor.example/server/core"
)

const (
	opus   = "claude-opus-5-5"
	sonnet = "claude-sonnet-5-5"
	haiku  = "claude-haiku-4-5-20251001"
)

func member(text string) core.Exchange { return core.Exchange{Member: true, Text: text} }
func mentor(text string) core.Exchange { return core.Exchange{Text: text} }

func TestRequestsRefusedBeforeTheCall(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a := adapter(t, v.config())
	const spoken = "SPOKEN-BY-A-MEMBER"
	for name, c := range map[string]struct {
		change func(*core.ModelRequest)
		word   string
	}{
		"no model":                       {func(r *core.ModelRequest) { r.Model = "" }, "no_model"},
		"a model with no row":            {func(r *core.ModelRequest) { r.Model = "claude-next" }, "unknown_model"},
		"an alias":                       {func(r *core.ModelRequest) { r.Model = "claude-haiku-4-5" }, "unknown_model"},
		"a model that retains":           {func(r *core.ModelRequest) { r.Model = "claude-fable-5" }, "unknown_model"},
		"the same, dated":                {func(r *core.ModelRequest) { r.Model = "claude-fable-5-20260901" }, "unknown_model"},
		"a row in another case":          {func(r *core.ModelRequest) { r.Model = "Claude-Opus-5-5" }, "unknown_model"},
		"no bound":                       {func(r *core.ModelRequest) { r.MaxTokens = 0 }, "bound"},
		"a bound below nothing":          {func(r *core.ModelRequest) { r.MaxTokens = -1 }, "bound"},
		"an effort of the vendor's":      {func(r *core.ModelRequest) { r.Effort = "max" }, "effort"},
		"the same, where none is read":   {func(r *core.ModelRequest) { r.Model, r.Effort = haiku, "max" }, "effort"},
		"thinking off, Opus":             {func(r *core.ModelRequest) { r.Thinking = core.ThinkingOff }, "thinking_off"},
		"thinking off, Sonnet":           {func(r *core.ModelRequest) { r.Model, r.Thinking = sonnet, core.ThinkingOff }, "thinking_off"},
		"a way of thinking that is none": {func(r *core.ModelRequest) { r.Thinking = "enabled" }, "thinking"},
		"the same, in another case":      {func(r *core.ModelRequest) { r.Thinking = "Adaptive" }, "thinking"},
		"no turn":                        {func(r *core.ModelRequest) { r.Conversation = nil }, "no_conversation"},
		"turns of space alone":           {func(r *core.ModelRequest) { r.Conversation = []core.Exchange{member(" \n"), mentor("")} }, "no_conversation"},
		"the mentor first": {func(r *core.ModelRequest) {
			r.Conversation = []core.Exchange{member(" "), mentor("Welcome."), member(spoken)}
		}, "first_turn"},
		"the mentor last": {func(r *core.ModelRequest) {
			r.Conversation = []core.Exchange{member(spoken), mentor("Go on."), member("\t")}
		}, "last_turn"},
		"five cache markers": {func(r *core.ModelRequest) {
			for _, text := range strings.Split("abcde", "") {
				r.System = append(r.System, core.Block{Text: text, Cache: true})
			}
		}, "cache_markers"},
	} {
		got, err := a.Stream(context.Background(), asking(c.change), func(core.ModelChunk) error {
			t.Errorf("%s: something was handed on", name)
			return nil
		})
		if !errors.Is(err, ErrRequest) || !strings.HasSuffix(err.Error(), ": "+c.word) || strings.Contains(err.Error(), spoken) {
			t.Errorf("%s: %v, want ErrRequest with the word %s", name, err, c.word)
		}
		if got != (core.ModelResponse{}) {
			t.Errorf("%s: the response is %+v, want none", name, got)
		}
	}
	if n := v.calls(); n != 0 {
		t.Fatalf("the vendor was called %d times", n)
	}
	// The control: what is refused above differs from this by the one thing named.
	if _, err := a.Stream(context.Background(), asking(func(r *core.ModelRequest) {
		r.Conversation = []core.Exchange{member(spoken), mentor("Go on."), member("x")}
		for _, text := range strings.Split("abcd", "") {
			r.System = append(r.System, core.Block{Text: text, Cache: true})
		}
	}), nil); err != nil || v.calls() != 1 {
		t.Errorf("a request with nothing wrong: %v, and %d calls", err, v.calls())
	}
}

// wireBlocks is the system blocks of the last request: each one's text, and a star after
// it if it carries a cache marker.
func (v *vendor) wireBlocks(t *testing.T) []string {
	t.Helper()
	var out []string
	blocks, _ := v.lastRequest(t)["system"].([]any)
	for _, b := range blocks {
		block := b.(map[string]any)
		text := block["text"].(string)
		if mark, ok := block["cache_control"].(map[string]any); ok && mark["type"] == "ephemeral" {
			text += "*"
		}
		out = append(out, text)
	}
	return out
}

func TestAnEmptyBlocksMarkerMoves(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	a := adapter(t, v.config())
	plain := func(text string) core.Block { return core.Block{Text: text} }
	marked := func(text string) core.Block { return core.Block{Text: text, Cache: true} }
	for name, c := range map[string]struct {
		blocks []core.Block
		want   []string
	}{
		"in the middle":         {[]core.Block{plain("a"), plain("b"), marked(""), plain("c")}, []string{"a", "b*", "c"}},
		"at the end":            {[]core.Block{marked("a"), plain("b"), marked(" \n")}, []string{"a*", "b*"}},
		"at the start":          {[]core.Block{marked(""), plain("a"), plain("b")}, []string{"a", "b"}},
		"two in a row":          {[]core.Block{plain("a"), marked(""), marked(""), plain("b")}, []string{"a*", "b"}},
		"past an unmarked one":  {[]core.Block{plain("a"), plain(""), marked(""), plain("b")}, []string{"a*", "b"}},
		"onto a marked one":     {[]core.Block{marked("a"), marked(""), plain("b")}, []string{"a*", "b"}},
		"empty with no marker":  {[]core.Block{plain("a"), plain(""), plain("b")}, []string{"a", "b"}},
		"nothing but empty":     {[]core.Block{marked(""), plain(" ")}, nil},
		"five that become four": {[]core.Block{marked("a"), marked("b"), marked("c"), marked("d"), marked("")}, []string{"a*", "b*", "c*", "d*"}},
	} {
		before := slices.Clone(c.blocks)
		if _, err := a.Stream(context.Background(), asking(func(r *core.ModelRequest) { r.System = c.blocks }), nil); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if got := v.wireBlocks(t); !slices.Equal(got, c.want) {
			t.Errorf("%s: the wire carried %v, want %v", name, got, c.want)
		}
		if !slices.Equal(before, c.blocks) {
			t.Errorf("%s: the caller's blocks were changed", name)
		}
	}
}

func TestCapabilitiesPerModel(t *testing.T) {
	cfg := testConfig(t)
	cfg.Vendor = " Anthropic "
	a := adapter(t, cfg)
	for model, want := range map[string]core.ModelCapabilities{
		opus:               {"caching", "effort", "thinking"},
		sonnet:             {"caching", "effort", "thinking"},
		haiku:              {"caching", "thinking_off"},
		"claude-haiku-4-5": nil,
		"claude-fable-5":   nil,
		"claude-next":      nil,
		"":                 nil,
	} {
		if got := a.Capabilities(model); !slices.Equal(got, want) {
			t.Errorf("%q takes %v, want %v", model, got, want)
		}
	}
	if n := len(core.Models()); n != 3 {
		t.Errorf("the list has %d models and this test three: add the new one's row", n)
	}
}

// TestWhatEachModelIsSent holds the whole body for each model, each effort and each way of
// thinking: what the model does not take is not there, and nothing else is.
func TestWhatEachModelIsSent(t *testing.T) {
	v := newVendorFunc(t, func(w http.ResponseWriter, body map[string]any) {
		writeMessageAs(w, body["model"].(string), "a reply.")
	})
	a := adapter(t, v.config())
	for _, model := range []string{opus, sonnet, haiku} {
		for _, effort := range []core.Effort{"", core.EffortLow, core.EffortMedium, core.EffortHigh} {
			for _, thinking := range []core.Thinking{"", core.ThinkingAdaptive, core.ThinkingOff} {
				if thinking == core.ThinkingOff && model != haiku {
					continue // refused before the call
				}
				want := map[string]any{
					"model": model, "max_tokens": 256.0, "stream": true,
					"system":   []any{map[string]any{"type": "text", "text": "s", "cache_control": map[string]any{"type": "ephemeral"}}},
					"messages": []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": "x"}}}},
				}
				if effort != "" && model != haiku {
					want["output_config"] = map[string]any{"effort": string(effort)}
				}
				switch {
				case thinking == core.ThinkingAdaptive && model != haiku:
					want["thinking"] = map[string]any{"type": "adaptive"}
				case thinking == core.ThinkingOff:
					want["thinking"] = map[string]any{"type": "disabled"}
				}
				if _, err := a.Stream(context.Background(), asking(func(r *core.ModelRequest) {
					r.Model, r.Effort, r.Thinking, r.System = model, effort, thinking, []core.Block{{Text: "s", Cache: true}}
				}), nil); err != nil {
					t.Errorf("%s, effort %q, thinking %q: %v", model, effort, thinking, err)
					continue
				}
				if got := v.lastRequest(t); !reflect.DeepEqual(got, want) {
					had, _ := json.Marshal(got)
					wanted, _ := json.Marshal(want)
					t.Errorf("%s, effort %q, thinking %q: the wire carried\n%s\nwant\n%s", model, effort, thinking, had, wanted)
				}
			}
		}
	}
}

// Roles are kept, and an empty turn is left out: the vendor refuses one.
func TestTheConversationIsLabelled(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	if _, err := adapter(t, v.config()).Stream(context.Background(), asking(func(r *core.ModelRequest) {
		r.Conversation = []core.Exchange{member(""), member("one"), mentor("two"), mentor(" "), member("three")}
	}), nil); err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(v.lastRequest(t)["messages"])
	if want := `[{"content":[{"text":"one","type":"text"}],"role":"user"},{"content":[{"text":"two","type":"text"}],"role":"assistant"},{"content":[{"text":"three","type":"text"}],"role":"user"}]`; string(got) != want {
		t.Errorf("the wire carried\n%s\nwant\n%s", got, want)
	}
}

// TestTheAddressAndTheHeaders holds one call to one path and to a literal list of headers.
// The values change with the machine; they describe the server, and no member.
func TestTheAddressAndTheHeaders(t *testing.T) {
	v := newVendor(t, "a plain reply.")
	var lines []string
	var headers []http.Header
	inner := v.server.Config.Handler
	v.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lines, headers = append(lines, r.Method+" "+r.RequestURI), append(headers, r.Header.Clone())
		inner.ServeHTTP(w, r)
	})
	if _, err := adapter(t, v.config()).Stream(context.Background(), asking(), nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(lines, []string{"POST /v1/messages"}) {
		t.Fatalf("the calls were %v", lines)
	}
	var names []string
	for name := range headers[0] {
		names = append(names, name)
	}
	slices.Sort(names)
	want := []string{
		"Accept", "Accept-Encoding", "Anthropic-Version", "Content-Length", "Content-Type", "User-Agent", "X-Api-Key",
		"X-Stainless-Arch", "X-Stainless-Lang", "X-Stainless-Os", "X-Stainless-Package-Version", "X-Stainless-Retry-Count",
		"X-Stainless-Runtime", "X-Stainless-Runtime-Version",
	}
	if !slices.Equal(names, want) {
		t.Errorf("the headers are\n%q\nwant\n%q", names, want)
	}
}
