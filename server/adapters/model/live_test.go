//go:build live

package model

import (
	"bytes"
	"context"
	"flag"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"mentor.example/server/core"
)

// These tests call the vendor, and each run is billed: one short reply for each model of the
// list. No job runs them. They are run by the owner, with the owner's key:
//
//	LIVE_MODEL_KEY=… go test -tags live -count=1 -run TestLive ./adapters/model [-record]
//
// Without a key they fail and do not skip: whoever asks for the tag asks for the call.

var record = flag.Bool("record", false, "write the first live reply to testdata/"+recording)

func liveKey(t *testing.T) string {
	t.Helper()
	key := os.Getenv("LIVE_MODEL_KEY")
	if key == "" {
		t.Fatal("LIVE_MODEL_KEY is not set: a live test needs the vendor's key")
	}
	return key
}

// TestLiveTheListIsTheVendors asks the vendor's own list for each identifier: a row must
// answer as itself, and the known alias with its dated form.
func TestLiveTheListIsTheVendors(t *testing.T) {
	client := anthropic.NewClient(option.WithoutEnvironmentDefaults(), option.WithAPIKey(liveKey(t)),
		option.WithHTTPClient(&http.Client{Transport: newTransport()}))
	want := map[string]string{"claude-haiku-4-5": "claude-haiku-4-5-20251001"}
	for _, r := range core.Models() {
		want[r.Model] = r.Model
	}
	for asked, id := range want {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		got, err := client.Models.Get(ctx, asked, anthropic.ModelGetParams{})
		cancel()
		switch {
		case err != nil:
			t.Errorf("%s: %v", asked, describe(err))
		case got.ID != id:
			t.Errorf("%s answers as %q, want %q", asked, got.ID, id)
		}
	}
}

// TestLiveEachModelAnswersAsItself makes one call to each model of the list. Thinking
// counts against the bound, so it is not a small one.
func TestLiveEachModelAnswersAsItself(t *testing.T) {
	a := adapter(t, Config{Vendor: "anthropic", APIKey: liveKey(t)})
	kept := &keeper{next: a.http.Transport}
	a.http.Transport = kept
	for i, r := range core.Models() {
		var pieces []string
		got, err := a.Stream(context.Background(), core.ModelRequest{
			Model: r.Model, MaxTokens: 1024, Effort: core.EffortLow, Thinking: core.ThinkingAdaptive,
			System:       []core.Block{{Text: "Answer in one short sentence.", Cache: true}},
			Conversation: []core.Exchange{{Member: true, Text: "Name three colours."}},
		}, func(c core.ModelChunk) error {
			pieces = append(pieces, c.Text)
			return nil
		})
		if err != nil {
			t.Errorf("%s: %v", r.Model, err)
			continue
		}
		if got.Model != r.Model || got.Stop != core.StopEnd || got.Text == "" || strings.Join(pieces, "") != got.Text ||
			got.Usage.Output < 1 || got.CostMicros < 1 {
			t.Errorf("%s: %+v in %d pieces", r.Model, got, len(pieces))
		}
		t.Logf("%s: %d pieces, %+v, %d millionths of a dollar", r.Model, len(pieces), got.Usage, got.CostMicros)
		if i == 0 && *record {
			if err := os.WriteFile(filepath.Join("testdata", recording), kept.body.Bytes(), 0o644); err != nil {
				t.Error(err)
			}
		}
	}
	if t.Failed() && *record {
		t.Log("a run that failed may have recorded a reply that is not whole: do not keep it")
	}
	if !slices.ContainsFunc(core.Models(), func(r core.ModelRow) bool { return r.Model == core.DefaultCoachModel }) {
		t.Error("the default is not on the list, so nothing here called it")
	}
}

// keeper keeps the body of the last reply as it is read.
type keeper struct {
	next http.RoundTripper
	body bytes.Buffer
}

func (k *keeper) RoundTrip(r *http.Request) (*http.Response, error) {
	res, err := k.next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	k.body.Reset()
	res.Body = struct {
		io.Reader
		io.Closer
	}{io.TeeReader(res.Body, &k.body), res.Body}
	return res, nil
}
