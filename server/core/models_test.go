package core

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

const modelFile = "{\n  \"model\": \"claude-opus-5-5\",\n  \"vendor\": \"anthropic\"\n}\n"

func TestTheModelList(t *testing.T) {
	want := []ModelRow{
		{Vendor: "anthropic", Model: "claude-opus-5-5", Capabilities: ModelCapabilities{"caching", "effort", "thinking"}, Window: 1_000_000,
			Price: ModelPrice{Input: 400, CacheWrite: 500, CacheRead: 20, Output: 2000}},
		{Vendor: "anthropic", Model: "claude-sonnet-5-5", Capabilities: ModelCapabilities{"caching", "effort", "thinking"}, Window: 1_000_000,
			Price: ModelPrice{Input: 200, CacheWrite: 250, CacheRead: 10, Output: 1000}},
		{Vendor: "anthropic", Model: "claude-haiku-4-5-20251001", Capabilities: ModelCapabilities{"caching", "thinking_off"}, Window: 200_000,
			Price: ModelPrice{Input: 100, CacheWrite: 125, CacheRead: 10, Output: 500}},
	}
	if got := Models(); !reflect.DeepEqual(got, want) {
		t.Errorf("the list is\n%+v\nwant\n%+v", got, want)
	}
	for _, r := range Models() {
		if fault := CheckModelPin(r.Vendor, r.Model); fault != "" {
			t.Errorf("%s is on the list and is refused as %s", r.Model, fault)
		}
	}
	// AC 4: the default is this one, with a row and nothing fuller.
	if row, ok := LookupModel("anthropic", DefaultCoachModel); DefaultCoachModel != "claude-opus-5-5" || !ok || row.Fuller != "" {
		t.Errorf("the default is %q, with a row %v, whose fuller form is %q", DefaultCoachModel, ok, row.Fuller)
	}
	if got := DefaultModelPin(); got != (ModelPin{Model: "claude-opus-5-5", Vendor: "anthropic"}) {
		t.Errorf("the default pin is %+v", got)
	}
	for _, a := range modelAliases {
		if _, ok := LookupModel(a.vendor, a.fuller); !ok {
			t.Errorf("%s stands for %s, which has no row", a.alias, a.fuller)
		}
	}
	Models()[0].Capabilities[0] = "changed"
	if row, _ := LookupModel("anthropic", "claude-opus-5-5"); row.Capabilities[0] != "caching" {
		t.Error("the list is shared with who reads it")
	}
}

func TestCheckModelPin(t *testing.T) {
	for _, c := range []struct {
		vendor string
		want   ShapeFault
		models []string
	}{
		{"anthropic", "", []string{"claude-opus-5-5", "claude-sonnet-5-5", "claude-haiku-4-5-20251001"}},
		{"anthropic", "model_retention", []string{
			"claude-fable-5", "CLAUDE-FABLE-5", "  fable-5  ", "claude-fable-5-20260901", "claude-fable-5-latest",
			"Claude-Fable-5-Preview", "anthropic/claude-fable-5", "claude-fable-5-1", "claude-fable-5-2", "claude-mythos-5",
			" Claude-Mythos-5-2 ", "claude-opus-5-6", "CLAUDE-OPUS-5-6-latest",
		}},
		{"anthropic", "model_alias", []string{"claude-haiku-4-5", "CLAUDE-HAIKU-4-5", "  claude-haiku-4-5\n"}},
		{"anthropic", "model_moving", []string{"claude-3-5-haiku-latest", "claude-opus-latest", " Claude-Sonnet-LATEST "}},
		{"anthropic", "model_unknown", []string{
			"", " ", "CLAUDE-OPUS-5-5", " claude-opus-5-5", "claude-opus-5-5 ", "claude-opus-5-5-x", "claude-opus-5",
			"claude-haiku-4-5-20251002", "Claude-Haiku-4-5-20251001", "gpt-9",
		}},
		{"openai", "model_unknown", []string{"claude-opus-5-5", "claude-haiku-4-5"}},
		{"", "model_unknown", []string{"claude-opus-5-5"}},
		{"openai", "model_retention", []string{"claude-fable-5"}},
	} {
		for _, m := range c.models {
			if got := CheckModelPin(c.vendor, m); got != c.want {
				t.Errorf("%q of %q is %q, want %q", m, c.vendor, got, c.want)
			}
		}
	}
	for model, want := range map[string]string{"claude-haiku-4-5": "claude-haiku-4-5-20251001", "claude-opus-5-5": "", "claude-next": ""} {
		if got := FullerModel("anthropic", model); got != want {
			t.Errorf("the fuller form of %q is %q, want %q", model, got, want)
		}
	}
}

// supersede gives the default's row a fuller form while a test runs.
func supersede(t *testing.T) {
	t.Helper()
	before := models
	t.Cleanup(func() { models = before })
	models = Models()
	models[0].Fuller = "claude-opus-5-5-20270101"
}

func TestASupersededPin(t *testing.T) {
	supersede(t)
	if got := CheckModelPin("anthropic", "claude-opus-5-5"); got != FaultModelAlias {
		t.Errorf("a model with a fuller form is %q, want %q", got, FaultModelAlias)
	}
	if got := FullerModel("anthropic", "claude-opus-5-5"); got != "claude-opus-5-5-20270101" {
		t.Errorf("its fuller form is %q", got)
	}
	files := map[string][]byte{PathModel: []byte(modelFile)}
	found, ran, err := CheckSnapshot(compile(t, testLists()), ProfileTeaching, files)
	if err != nil || len(found) != 0 || !reflect.DeepEqual(ran, []CheckRun{{Check: "shape", Kind: "model", Result: "passed"}}) {
		t.Errorf("a stored revision that names it: %+v, %+v, %v", found, ran, err)
	}
	if pin, ok, err := SnapshotModel(files); err != nil || !ok || pin.Model != "claude-opus-5-5" {
		t.Errorf("it reads as %+v, %v, %v", pin, ok, err)
	}
}

func TestCost(t *testing.T) {
	opus, _ := LookupModel("anthropic", "claude-opus-5-5")
	haiku, _ := LookupModel("anthropic", "claude-haiku-4-5-20251001")
	for _, c := range []struct {
		name string
		row  ModelRow
		used ModelUsage
		want int64
	}{
		{"nothing", opus, ModelUsage{}, 0},
		{"input", opus, ModelUsage{Uncached: 1_000_000}, 4_000_000},
		{"a cache write", opus, ModelUsage{CacheWrite: 1_000_000}, 5_000_000},
		{"a cache read", opus, ModelUsage{Cached: 1_000_000}, 200_000},
		{"output", opus, ModelUsage{Output: 1_000_000}, 20_000_000},
		{"all four", opus, ModelUsage{Cached: 1000, Uncached: 100, CacheWrite: 10, Output: 1}, 200 + 400 + 50 + 20},
		{"another model's", haiku, ModelUsage{Cached: 10, Uncached: 10, CacheWrite: 100, Output: 10}, 1 + 10 + 125 + 50},
		{"less than one", opus, ModelUsage{Cached: 1}, 1},
		{"exactly one", opus, ModelUsage{Cached: 5}, 1},
		{"a little over one", opus, ModelUsage{Cached: 6}, 2},
	} {
		if got := c.row.Cost(c.used); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

func TestTheModelFileIsPinnedAndStrict(t *testing.T) {
	pin := ModelPin{Model: "claude-opus-5-5", Vendor: "anthropic"}
	if got, err := Canonical(KindModel, pin); err != nil || string(got) != modelFile {
		t.Errorf("it is stored as %q, %v; want %q", got, err, modelFile)
	}
	if got, err := ParseModelPin([]byte(modelFile)); err != nil || got != pin {
		t.Errorf("it reads back as %+v, %v", got, err)
	}
	l := compile(t, testLists())
	for name, value := range map[string]any{
		"no pin": ModelPin{}, "a model with no row": ModelPin{Model: "claude-next", Vendor: "anthropic"},
		"an alias": ModelPin{Model: "claude-haiku-4-5", Vendor: "anthropic"}, "no vendor": ModelPin{Model: "claude-opus-5-5"}, "a text": "claude-opus-5-5",
	} {
		if got, err := Canonical(KindModel, value); !errors.Is(err, ErrKindValue) {
			t.Errorf("%s is stored as %q, %v; want ErrKindValue", name, got, err)
		}
		if _, err := l.CheckKind(KindModel, ProfileTeaching, value); !errors.Is(err, ErrKindValue) {
			t.Errorf("the check of %s: %v, want ErrKindValue", name, err)
		}
	}
	for name, body := range map[string]string{
		"nothing":               "",
		"not JSON":              "claude-opus-5-5",
		"null":                  "null\n",
		"an empty object":       "{}\n",
		"no vendor":             "{\n  \"model\": \"claude-opus-5-5\"\n}\n",
		"an unknown model":      strings.Replace(modelFile, "opus-5-5", "next", 1),
		"another vendor":        strings.Replace(modelFile, "\"anthropic\"", "\"openai\"", 1),
		"an unknown key":        strings.Replace(modelFile, "\n}", ",\n  \"region\": \"eu\"\n}", 1),
		"the keys another way":  "{\n  \"vendor\": \"anthropic\",\n  \"model\": \"claude-opus-5-5\"\n}\n",
		"a repeated key":        strings.Replace(modelFile, "{\n", "{\n  \"model\": \"claude-sonnet-5-5\",\n", 1),
		"more after it":         modelFile + modelFile,
		"a space after it":      modelFile + " ",
		"no newline":            strings.TrimSuffix(modelFile, "\n"),
		"on one line":           `{"model":"claude-opus-5-5","vendor":"anthropic"}` + "\n",
		"a key in another case": strings.Replace(modelFile, "\"model\"", "\"Model\"", 1),
	} {
		if got, err := ParseModelPin([]byte(body)); !errors.Is(err, ErrKindValue) || got != (ModelPin{}) {
			t.Errorf("%s: %+v, %v; want ErrKindValue and no pin", name, got, err)
		}
		files := map[string][]byte{PathModel: []byte(body)}
		if _, named, err := SnapshotModel(files); err == nil || named {
			t.Errorf("%s: the snapshot names a model %v, %v; want an error", name, named, err)
		}
		if _, _, err := CheckSnapshot(l, ProfileTeaching, files); !errors.Is(err, ErrKindValue) {
			t.Errorf("%s: the check of a snapshot: %v, want ErrKindValue", name, err)
		}
	}
	if pin, named, err := SnapshotModel(map[string][]byte{PathBusiness: nil}); err != nil || named || pin != (ModelPin{}) {
		t.Errorf("a snapshot with no model file: %+v, %v, %v; want none and no error", pin, named, err)
	}
}
