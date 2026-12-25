package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"mentor.example/server/adapters/model"
	"mentor.example/server/app"
	"mentor.example/server/config"
	"mentor.example/server/core"
	"mentor.example/server/infra/github/githubtest"
	"mentor.example/server/storage/secret"
)

// modelVendor is a vendor of the test's own that keeps the whole of each request.
type modelVendor struct {
	url string

	mu   sync.Mutex
	sent []sentRequest
}

// sentRequest is one request as it arrived: its line, every header, and its body.
type sentRequest struct {
	line, headers, body string
}

func (r sentRequest) all() string { return r.line + "\n" + r.headers + "\n" + r.body }

const modelAnswer = `event: message_start
data: {"type":"message_start","message":{"id":"msg_01example","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"usage":{"input_tokens":12,"output_tokens":1}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Take one step."}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":4}}

event: message_stop
data: {"type":"message_stop"}

`

// newModelVendor's address names its host localhost: an address in numbers can have no
// processor terms record.
func newModelVendor(t *testing.T) *modelVendor {
	t.Helper()
	v := &modelVendor{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var headers strings.Builder
		_ = r.Header.Write(&headers)
		v.mu.Lock()
		v.sent = append(v.sent, sentRequest{r.Method + " " + r.RequestURI + " " + r.Host, headers.String(), string(body)})
		v.mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, modelAnswer)
	}))
	t.Cleanup(server.Close)
	u, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	v.url = "http://localhost:" + u.Port()
	return v
}

func (v *modelVendor) requests() []sentRequest {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.sent)
}

func (v *modelVendor) config() config.Config {
	return config.Config{Model: config.ModelConfig{Vendor: "anthropic", Endpoint: v.url, APIKey: "placeholder-credential"}}
}

// servedWith is a served snapshot that names the default model, with the records given.
func servedWith(records ...core.ProcessorTerms) *app.Served {
	s := &app.Served{}
	s.Set(app.Snapshot{RevisionID: "r", Model: core.DefaultModelPin(), HasModel: true, ProcessorTerms: records})
	return s
}

func vendorRecord() core.ProcessorTerms {
	return core.ProcessorTerms{Party: core.Party{Role: core.RoleModelVendor, Vendor: "anthropic", Host: "localhost"},
		Name: "Example Models", TermsVersion: "v1", Training: "off", HumanAccess: "none", DPA: "2026-01-01", Retention: "zero"}
}

var sessionSettings = core.CallSettings{MaxTokens: 512, Effort: core.EffortLow, Thinking: core.ThinkingAdaptive}

func TestTheMemberModelIsWired(t *testing.T) {
	v := newModelVendor(t)
	served := servedWith()
	b, err := wire(v.config(), served)
	if err != nil {
		t.Fatal(err)
	}
	ask := func() (core.ModelResponse, error) {
		pin, _ := served.Model()
		return b.model.Stream(context.Background(), pin, core.Assemble(core.PromptInput{Conversation: []core.Exchange{{Member: true, Text: "Hello."}}}),
			sessionSettings, func(core.ModelChunk) error { return nil })
	}
	var no *app.MayNotServe
	if _, err := ask(); !errors.As(err, &no) || !slices.Equal(no.Missing, []core.TermsItem{core.ItemRecord}) || len(v.requests()) != 0 {
		t.Fatalf("with no terms record: %v, and the vendor saw %d requests", err, len(v.requests()))
	}
	served.Set(app.Snapshot{RevisionID: "r2", Model: core.DefaultModelPin(), HasModel: true, ProcessorTerms: []core.ProcessorTerms{vendorRecord()}})
	got, err := ask()
	if err != nil || got.Text != "Take one step." || got.Model != "claude-opus-5-5" || len(v.requests()) != 1 {
		t.Fatalf("with a complete record: %+v, %v, and the vendor saw %d requests", got, err, len(v.requests()))
	}
}

// account is one member's four values, which no model request may hold.
var account = map[string]string{
	"member_id": "mbr_7Qz4kd93XwPlanted",
	"pseudonym": "QuietHeronPlanted",
	"email":     "jane.planted+notes@studio.example",
	"ip":        "203.0.113.77",
}

// findings is every one of a text's values that a request holds: as it is written, in either
// case, percent-encoded, or in base64 at any place in a longer run.
func findings(r sentRequest, values map[string]string) []string {
	var out []string
	all, lower := r.all(), strings.ToLower(r.all())
	for name, value := range values {
		forms := []string{url.QueryEscape(value), url.PathEscape(value)}
		for _, code := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
			for shift := range 3 {
				// The first and the last characters of a run hold bits of what stands beside it.
				run := code.EncodeToString([]byte(strings.Repeat("x", shift) + value))
				from := []int{0, 2, 3}[shift]
				forms = append(forms, run[from:len(run)-1])
			}
		}
		if strings.Contains(lower, strings.ToLower(value)) || slices.ContainsFunc(forms, func(f string) bool { return strings.Contains(all, f) }) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// TestNoAccountValueReachesTheVendor sends a member's turn the whole way, from assembly to
// the wire, with the member's four values where a careless line would find them: in the
// context of the call, under the names a line would ask for; beside the conversation, in the
// record it is taken from; and, for the two an account may hold that a member may say, in
// the member's own words. Not one may be in the address, a header or the body.
func TestNoAccountValueReachesTheVendor(t *testing.T) {
	v := newModelVendor(t)
	served := servedWith(vendorRecord())
	b, err := wire(v.config(), served)
	if err != nil {
		t.Fatal(err)
	}
	member := struct {
		account map[string]string
		said    []core.Exchange
	}{account, []core.Exchange{
		{Member: true, Text: "Write to " + account["email"] + ", or " + account["ip"] + "."},
		{Text: "I will not need either."},
		{Member: true, Text: "It came from [" + account["ip"] + "]:443 and <" + account["email"] + ">"},
	}}
	ctx := context.Background()
	for name, value := range member.account {
		//nolint:staticcheck // a plain key is the one a careless line would ask for
		ctx = context.WithValue(ctx, name, value)
	}
	pin, _ := served.Model()
	prompt := core.Assemble(core.PromptInput{DialPosition: 2, TimeOfDay: "evening", Conversation: member.said})
	if _, err := b.model.Stream(ctx, pin, prompt, sessionSettings, func(core.ModelChunk) error { return nil }); err != nil {
		t.Fatal(err)
	}
	sent := v.requests()
	if len(sent) != 1 {
		t.Fatalf("the vendor saw %d requests, want one", len(sent))
	}
	if got := findings(sent[0], account); len(got) != 0 {
		t.Errorf("the request holds the member's %v:\n%s", got, sent[0].all())
	}
	if n := strings.Count(sent[0].body, "[email address]"); n != 2 || strings.Count(sent[0].body, "[IP address]") != 2 {
		t.Errorf("the member's words went as\n%s", sent[0].body)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(sent[0].body), &body); err != nil {
		t.Fatal(err)
	}
	var keys []string
	for key := range body {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	if want := []string{"max_tokens", "messages", "model", "output_config", "stream", "system", "thinking"}; !slices.Equal(keys, want) {
		t.Errorf("the body's keys are %v, want %v", keys, want)
	}

	// The control: the same request built by hand, with each value in it, once by the real
	// client and once in every place and form the search claims to read.
	bare, err := model.New(model.Config{Vendor: "anthropic", Endpoint: v.url, APIKey: "placeholder-credential"})
	if err != nil {
		t.Fatal(err)
	}
	for name, value := range account {
		planted := func(where string, send func() error) {
			t.Helper()
			before := len(v.requests())
			if err := send(); err != nil {
				t.Fatalf("control: %s %s: %v", name, where, err)
			}
			after := v.requests()
			if got := findings(after[len(after)-1], account); len(after) != before+1 || !slices.Equal(got, []string{name}) {
				t.Errorf("control: the member's %s %s is found as %v", name, where, got)
			}
		}
		planted("in a turn", func() error {
			_, err := bare.Stream(context.Background(), core.ModelRequest{Model: pin.Model, MaxTokens: 512, System: prompt.System,
				Conversation: []core.Exchange{{Member: true, Text: "It is " + value + "."}}}, nil)
			return err
		})
		post := func(target string, header, body string) func() error {
			return func() error {
				req, err := http.NewRequest(http.MethodPost, v.url+target, strings.NewReader(body))
				if err != nil {
					return err
				}
				req.Header.Set("X-Planted", header)
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					return err
				}
				return res.Body.Close()
			}
		}
		planted("in the address", post("/v1/messages?user="+url.QueryEscape(value), "", "{}"))
		planted("in a header", post("/v1/messages", strings.ToUpper(value), "{}"))
		for _, before := range []string{"", "a", "ab"} {
			planted("in base64", post("/v1/messages", "Basic "+base64.StdEncoding.EncodeToString([]byte(before+value+":x")), "{}"))
		}
	}
}

// TestASupersededPinIsLogged runs an instance whose list has since gained a fuller form of
// the served model. It serves the revision, and the log says so each time serving begins.
func TestASupersededPinIsLogged(t *testing.T) {
	super, base, prefix, superURL, schema := migrated(t)
	s := secret.Secrets{Current: newSecret(t)}
	runMigrator(t, superURL, schema, prefix, s)
	hub := githubtest.Start()
	defer hub.Close()
	cfg := connected(t, base, s, hub)
	id := draftOf(t, base, prefix, s, "Example Studio")
	hub.Result(land(t, super, base, prefix, s, hub, id), instanceBuild, "success")

	key, held := rand.Int63(), goodPack(t)
	run := func(fuller func(vendor, model string) string) string {
		t.Helper()
		c := startWith(t, cfg, prefix, key, held, func(o *options) { o.identity, o.gitHub, o.fuller = instanceBuild, hub.URL, fuller })
		waitFor(t, "the revision is served", func() bool { return strings.Contains(c.out.String(), `msg="revision served" revision=`+id) })
		c.stop(t)
		return c.out.String()
	}
	const line = "level=WARN msg=model_pin_superseded model=claude-opus-5-5\n"
	if out := run(nil); strings.Contains(out, "model_pin_superseded") || strings.Contains(out, "message withheld") {
		t.Errorf("a pin that is current is flagged:\n%s", out)
	}
	fuller := func(vendor, model string) string {
		if vendor == "anthropic" && model == "claude-opus-5-5" {
			return "claude-opus-5-5-20270101"
		}
		return ""
	}
	for range 2 {
		if out := run(fuller); strings.Count(out, line) != 1 {
			t.Errorf("the log holds the line %d times, want once:\n%s", strings.Count(out, line), out)
		}
	}
}
