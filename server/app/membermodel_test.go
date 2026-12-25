package app

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"mentor.example/server/core"
)

// fakeModel is a port that keeps what it is sent and answers as it is told.
type fakeModel struct {
	sent   []core.ModelRequest
	answer core.ModelResponse
	err    error
}

func (f *fakeModel) Stream(_ context.Context, req core.ModelRequest, emit func(core.ModelChunk) error) (core.ModelResponse, error) {
	f.sent = append(f.sent, req)
	if f.err == nil && f.answer.Text != "" {
		if err := emit(core.ModelChunk{Text: f.answer.Text}); err != nil {
			return core.ModelResponse{}, err
		}
	}
	return f.answer, f.err
}

func (f *fakeModel) Capabilities(string) core.ModelCapabilities { return nil }

var (
	modelParty = core.Party{Role: core.RoleModelVendor, Vendor: "anthropic", Host: "model.example"}
	opusPin    = core.ModelPin{Vendor: "anthropic", Model: "claude-opus-5-5"}
)

// completeRecord is a vendor's record with nothing missing.
func completeRecord() core.ProcessorTerms {
	return core.ProcessorTerms{Party: modelParty, Name: "Oakfield Models",
		TermsVersion: "v1", Training: "off", HumanAccess: "none", DPA: "2026-01-01", Retention: "zero"}
}

func TestMemberModelRefuses(t *testing.T) {
	port, served := &fakeModel{answer: core.ModelResponse{Text: "Take one step.", CostMicros: 7}}, &Served{}
	var costs []int64
	m := NewMemberModel(port, served, modelParty, func(micros int64) { costs = append(costs, micros) })
	prompt := core.Prompt{Conversation: []core.Exchange{{Member: true, Text: "Hello from jane@studio.example."}}}
	ask := func(pin core.ModelPin) error {
		t.Helper()
		_, err := m.Stream(context.Background(), pin, prompt, core.CallSettings{MaxTokens: 256}, func(core.ModelChunk) error { return nil })
		return err
	}
	mayNot := func(name string, err error, missing ...core.TermsItem) {
		t.Helper()
		var no *MayNotServe
		if !errors.As(err, &no) || !slices.Equal(no.Missing, missing) {
			t.Errorf("%s: %v, want a *MayNotServe with %v", name, err, missing)
		}
	}
	half, whole := completeRecord(), completeRecord()
	half.DPA = ""
	serves := func(records ...core.ProcessorTerms) { served.Set(Snapshot{RevisionID: "r", ProcessorTerms: records}) }

	// The pin is asked for first, then its vendor, then the terms: with everything wrong the
	// first is named.
	if err := ask(core.ModelPin{}); !errors.Is(err, ErrNoModel) {
		t.Errorf("no pin: %v, want ErrNoModel", err)
	}
	if err := ask(core.ModelPin{Vendor: "openai", Model: "claude-opus-5-5"}); !errors.Is(err, ErrVendorNotConfigured) {
		t.Errorf("another vendor's pin: %v, want ErrVendorNotConfigured", err)
	}
	mayNot("nothing served", ask(opusPin), core.ItemRecord)
	serves()
	mayNot("no record served", ask(opusPin), core.ItemRecord)
	serves(half)
	mayNot("a record not complete", ask(opusPin), core.ItemDPA)
	if len(port.sent) != 0 || len(costs) != 0 {
		t.Fatalf("a refused call reached the port %d times and reported %v", len(port.sent), costs)
	}

	serves(whole)
	if pin, named := served.Model(); named {
		t.Errorf("control: the served snapshot names %+v", pin)
	} else if err := ask(pin); !errors.Is(err, ErrNoModel) {
		t.Errorf("the pin of a served snapshot that names none: %v, want ErrNoModel", err)
	}
	if err := ask(opusPin); err != nil {
		t.Errorf("with a complete record: %v", err)
	}
	// The record is withdrawn between two calls of one session.
	serves()
	mayNot("after the record was withdrawn", ask(opusPin), core.ItemRecord)
	serves(whole)
	if err := ask(opusPin); err != nil {
		t.Errorf("with the record back: %v", err)
	}
	want := core.ModelRequest{Model: "claude-opus-5-5", MaxTokens: 256, Conversation: []core.Exchange{{Member: true, Text: "Hello from [email address]."}}}
	if len(port.sent) != 2 || !reflect.DeepEqual(port.sent[0], want) {
		t.Errorf("the port was sent %+v, want %+v twice", port.sent, want)
	}
}

func TestTheCostIsReported(t *testing.T) {
	served := &Served{}
	served.Set(Snapshot{RevisionID: "r", ProcessorTerms: []core.ProcessorTerms{completeRecord()}})
	row, _ := core.LookupModel("anthropic", "claude-opus-5-5")
	used := core.ModelUsage{Cached: 4000, Uncached: 120, CacheWrite: 300, Output: 42}
	lost := errors.New("the reply was cut off")
	for name, c := range map[string]struct {
		answer core.ModelResponse
		err    error
	}{
		"a reply":   {core.ModelResponse{Text: "Take one step.", Stop: core.StopEnd, Usage: used, CostMicros: row.Cost(used)}, nil},
		"a refusal": {core.ModelResponse{Stop: core.StopRefused, Usage: used, CostMicros: row.Cost(used)}, nil},
		"a failure": {core.ModelResponse{Usage: used, CostMicros: row.Cost(used)}, lost},
	} {
		port := &fakeModel{answer: c.answer, err: c.err}
		var costs []int64
		m := NewMemberModel(port, served, modelParty, func(micros int64) { costs = append(costs, micros) })
		got, err := m.Stream(context.Background(), opusPin, core.Prompt{}, core.CallSettings{}, func(core.ModelChunk) error { return nil })
		if got != c.answer || err != c.err {
			t.Errorf("%s: %+v, %v; want it as the port gave it", name, got, err)
		}
		if !slices.Equal(costs, []int64{3620}) {
			t.Errorf("%s: the cost was reported as %v, want 3620 once", name, costs)
		}
	}
}
