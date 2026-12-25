package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"mentor.example/server/app"
	"mentor.example/server/core"
)

func notServed() (app.Snapshot, bool) { return app.Snapshot{}, false }

func noDraft(context.Context) (int, error) { return 0, app.ErrStore }

// TestTheOverviewShowsTheCeiling: only what is served is in force. The draft's ceiling stands
// beside it, and is the default while none is stored.
func TestTheOverviewShowsTheCeiling(t *testing.T) {
	b := newConsoleBench(t)
	ceilings := func(when string, served, draft any) {
		t.Helper()
		var o struct {
			Ceiling map[string]any `json:"spend_ceiling"`
		}
		b.get("/v1/console/overview", &o)
		if len(o.Ceiling) != 2 || o.Ceiling["served"] != served || o.Ceiling["draft"] != draft {
			t.Errorf("%s: the ceiling reads %v, want %v served and %v in the draft", when, o.Ceiling, served, draft)
		}
	}
	save := func(field, value string) {
		t.Helper()
		if code, body := b.post(marketsTab, field, value); code != http.StatusOK {
			t.Fatalf("%s = %s answered %d %s", field, value, code, body)
		}
	}
	serve := func() {
		t.Helper()
		got, err := b.pub.publisher.Publish(context.Background(), b.head)
		if err != nil {
			t.Fatal(err)
		}
		b.hub.Result(got.Commit, instanceBuild, "success")
		b.pub.publisher.Pass(context.Background())
	}
	b.hub.Result(b.hub.Head(), instanceBuild, "success")
	ceilings("with nothing stored", nil, 50.0)
	save("spend_ceiling_usd", `"75"`)
	ceilings("with a draft and nothing served", nil, 75.0)
	serve()
	ceilings("once it is served", 75.0, 75.0)
	save("spend_ceiling_usd", `"80"`)
	ceilings("with a later draft", 75.0, 80.0)

	o := overviewOf(&packState{}, false, noState, notServed, noDraft, signUpState{})(context.Background())
	if o.Ceiling.Served != nil || o.Ceiling.Draft != nil {
		t.Errorf("with no store the ceiling reads %+v", o.Ceiling)
	}
}

// TestLogScanPath8TheOverlays plants a service's name, a number, a statement and a place in
// saves that are stored, refused and invalid, and reads what the console wrote.
func TestLogScanPath8TheOverlays(t *testing.T) {
	b := newConsoleBench(t)
	const name, phone, text, place = "LOGSCAN-SERVICE-0001", "555 0177 0001", "LOGSCAN-STATEMENT", "US-WY"
	row := func(country, name string) string {
		return `[{"country":"` + country + `","language":"en","age_bands":["18_24","25_plus"],"services":[{"name":"` + name +
			`","phone":"` + phone + `","text":"","url":"","hours":"","verified_on":"2026-12-24"}]}]`
	}
	set := func(language string) string {
		return `[{"language":"` + language + `","risk_to_self":"` + text + `","risk_to_another":"b","medical_alcohol":"c","medical_sedative":"d","beyond_scope":"e"}]`
	}
	for _, c := range []struct {
		field, value string
		status       int
		quotes       string
	}{
		{"crisis_resources", row("AU", name), http.StatusOK, ""},
		{"crisis_resources", strings.Replace(row("US", name), `[{"name"`, `[],"x":[{"name"`, 1), http.StatusBadRequest, ""},
		{"crisis_resources", row("UK", name), http.StatusUnprocessableEntity, "not_a_country"},
		{"crisis_statements", set("en"), http.StatusUnprocessableEntity, text},
		{"crisis_statements", strings.Replace(set("fr"), text, text+" "+phone, 1), http.StatusUnprocessableEntity, text},
		{"crisis_statements", set("fr"), http.StatusOK, ""},
		{"closures", `[{"code":"` + place + `"}]`, http.StatusOK, ""},
		{"closures", `[{"code":"` + place + `"},{"code":"` + place + `"}]`, http.StatusUnprocessableEntity, "duplicate_row"},
	} {
		if code, body := b.post(marketsTab, c.field, c.value); code != c.status || !strings.Contains(body, c.quotes) {
			t.Fatalf("path 8 control: %s answered %d %s, want %d with %q", c.field, code, body, c.status, c.quotes)
		}
	}
	out := b.out.String()
	if !strings.Contains(out, `msg="draft refused" field=crisis_statements findings=1`) {
		t.Fatalf("path 8 control: the refused save's line is missing:\n%s", out)
	}
	banned := leaked(out)
	for _, v := range []string{name, phone, text, place} {
		if strings.Contains(out, v) {
			banned = append(banned, v)
		}
	}
	if len(banned) > 0 {
		t.Errorf("path 8: the console's log wrote %q:\n%s", banned, out)
	}
}

var control = regexp.MustCompile(`<(?i:input|select|textarea|button|option|a)\b|<[A-Z]|@render|contenteditable|onclick|bind:`)

// floorFault is what is wrong with a fixed block in the tab's source: it is not there once, it
// does not show its reason, or something in it can be operated. The block runs to its own
// closing tag, so nothing in it may be a div.
func floorFault(source, id string) string {
	at := strings.Split(source, `data-floor="`+id+`"`)
	if len(at) != 2 {
		return "is not in the source once"
	}
	open := strings.LastIndex(at[0], "<div")
	block, _, closed := strings.Cut(at[1], "</div>")
	switch {
	case open < 0 || strings.Contains(at[0][open:], ">") || !closed || strings.Contains(block, "<div"):
		return "is not a div with no other in it"
	case !strings.Contains(block, "{fixed."+id+"}"):
		return "does not show its reason"
	case control.MatchString(block):
		return "holds a control: " + control.FindString(block)
	}
	return ""
}

// TestFloorItemsAreNotControls reads the tab's source: what no operator can change is text
// with its reason, never a control, a disabled one included (UX-DR16).
func TestFloorItemsAreNotControls(t *testing.T) {
	raw, err := os.ReadFile("../../../web/console/MarketsAndSafety.svelte")
	if err != nil {
		t.Fatal(err)
	}
	items := core.FloorItems()
	if len(items) != 7 || strings.Count(string(raw), "data-floor=") != len(items) {
		t.Errorf("%d fixed items and %d blocks marked in the source, want seven of each", len(items), strings.Count(string(raw), "data-floor="))
	}
	for _, item := range items {
		if fault := floorFault(string(raw), item.ID); fault != "" {
			t.Errorf("the fixed block %s %s", item.ID, fault)
		}
		if item.Reason == "" {
			t.Errorf("the fixed item %s has no reason", item.ID)
		}
	}
	// The reading itself refuses what it is for.
	for block, bad := range map[string]bool{
		`<div class="floor" data-floor="x"><p>{fixed.x}</p></div>`:                             false,
		`<div data-floor="x"><p>{fixed.x}</p><input type="checkbox" checked disabled /></div>`: true,
		`<div data-floor="x"><p>Always on.</p></div>`:                                          true,
		`<div data-floor="x"><p>{fixed.x}</p><Toggle on /></div>`:                              true,
		`<div data-floor="x"><p>{fixed.x}</p>{@render number(row)}</div>`:                      true,
		`<button data-floor="x"><p>{fixed.x}</p></button></div>`:                               true,
		`<div data-floor="x"><div>{fixed.x}</div><button>Off</button></div>`:                   true,
		`<p>{fixed.x}</p>`: true,
	} {
		if fault := floorFault(block, "x"); (fault != "") != bad {
			t.Errorf("%s: %q, want a fault: %v", block, fault, bad)
		}
	}
}

// TestEveryRegionHasItsName: the browser names countries and languages, and not regions.
func TestEveryRegionHasItsName(t *testing.T) {
	raw, err := os.ReadFile("../../../web/console/copy.json")
	if err != nil {
		t.Fatal(err)
	}
	var table map[string]string
	if err := json.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	named := 0
	for key := range table {
		if strings.HasPrefix(key, "console.place.") && key != "console.place.unknown" {
			named++
		}
	}
	regions := core.Regions()
	if named != len(regions) {
		t.Errorf("%d regions are named, want %d", named, len(regions))
	}
	for _, code := range regions {
		if table["console.place."+code] == "" {
			t.Errorf("%s has no name", code)
		}
	}
}
